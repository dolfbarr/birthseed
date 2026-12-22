package sim

import (
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

type birthLineageInfo struct {
	MotherHer   []modern.HeritageShare
	MotherPool  string
	MotherDecl  string
	MotherRoute statsdb.OnomasticsRoute
	MotherSurEN string
	MotherSurRU string
	MotherRel   modern.ReligionID
	MotherObs   modern.ReligiosityLevel
	FatherHer   []modern.HeritageShare
	FatherPool  string
	FatherDecl  string
	FatherRoute statsdb.OnomasticsRoute
	FatherSurEN string
	FatherSurRU string
	FatherRel   modern.ReligionID
	FatherObs   modern.ReligiosityLevel
	ChildHer    []modern.HeritageShare
	ChildPool   string
	ChildDecl   string
	ChildRoute  statsdb.OnomasticsRoute
	ChildSur1EN string
	ChildSur1RU string
	ChildSur2EN string
	ChildSur2RU string
	FamilyPool  string
	FamilySurEN string
	FamilySurRU string
	PlayerRel   modern.ReligionID
	PlayerObs   modern.ReligiosityLevel
	SurnameNorm string
	BirthYear   int
}

func buildBirthLineageV131(
	seed uint64,
	cityID kernel.EntityID,
	tick kernel.Tick,
	iso3, cityDefID string,
	birthYear int,
	opts LaunchOptions,
) birthLineageInfo {
	rng := kernel.SplitRNG(seed, "birth_lineage_v131", cityID, tick)

	motherEth := statsdb.SampleBirthEthnicity(iso3, cityDefID, true, rng)
	if allowLaunchOverrides(opts.Mode) && opts.EthnicityOverride != "" {
		if _, ok := statsdb.LookupEthnicity(opts.EthnicityOverride); ok {
			motherEth = opts.EthnicityOverride
		}
	}
	fatherEth := motherEth
	if allowLaunchOverrides(opts.Mode) && opts.SecondaryEthnicityOverride != "" {
		if _, ok := statsdb.LookupEthnicity(opts.SecondaryEthnicityOverride); ok {
			fatherEth = opts.SecondaryEthnicityOverride
		}
	} else if !allowLaunchOverrides(opts.Mode) || opts.EthnicityOverride == "" {
		if motherEth == "mixed_draw" || rng.Float64() < modern.CountryIntermarriageRate(iso3, cityDefID) {
			if motherEth == "mixed_draw" {
				motherEth = statsdb.SampleNonMixedBirthEthnicity(iso3, cityDefID, "", rng)
			}
			fatherEth = statsdb.SampleNonMixedBirthEthnicity(iso3, cityDefID, motherEth, rng)
		}
	}
	if motherEth == "mixed_draw" || motherEth == "" {
		motherEth = statsdb.SampleNonMixedBirthEthnicity(iso3, cityDefID, "", rng)
	}
	if fatherEth == "mixed_draw" || fatherEth == "" {
		fatherEth = motherEth
	}

	motherHer := modern.NormalizeHeritage([]modern.HeritageShare{{EthnicityID: motherEth, WeightBPS: 10_000}})
	fatherHer := modern.NormalizeHeritage([]modern.HeritageShare{{EthnicityID: fatherEth, WeightBPS: 10_000}})
	childHer := modern.BlendParentHeritage(motherHer, fatherHer)

	rM, rF, oM, oF := modern.SampleParentPairReligions(rng, iso3, cityDefID, motherEth)
	rP, oP := modern.InheritChildReligion(rng, rM, rF, oM, oF)

	if allowLaunchOverrides(opts.Mode) {
		if opts.ReligionOverride != "" {
			cand := modern.ReligionID(opts.ReligionOverride)
			if slices.Contains(modern.AllCanonicalReligions(), cand) {
				rP = cand
				rM = cand
				rF = cand
			}
		}
		if opts.ReligiosityOverride != "" {
			switch modern.ReligiosityLevel(opts.ReligiosityOverride) {
			case modern.ReligiositySecular, modern.ReligiosityCultural, modern.ReligiosityObservant, modern.ReligiosityDevout:
				oP = modern.ReligiosityLevel(opts.ReligiosityOverride)
			}
		}
		if rP == modern.ReligionUnaffiliated && (oP == modern.ReligiosityObservant || oP == modern.ReligiosityDevout) {
			oP = modern.ReligiosityCultural
		}
	}

	// Resolve composite (iso3, heritage, religion, city) onomastics routes for mother, father, and child.
	motherRoute := statsdb.ResolveOnomasticsRoute(iso3, motherEth, string(rM), cityDefID, birthYear-28)
	fatherRoute := statsdb.ResolveOnomasticsRoute(iso3, fatherEth, string(rF), cityDefID, birthYear-30)
	childRoute := statsdb.ResolveOnomasticsRoute(iso3, modern.PrimaryEthnicity(childHer), string(rP), cityDefID, birthYear)

	motherPool, motherDecl := motherRoute.PoolID, motherRoute.MorphSystem
	fatherPool, fatherDecl := fatherRoute.PoolID, fatherRoute.MorphSystem
	childPool, childDecl := childRoute.PoolID, childRoute.MorphSystem

	surnameNorm := modern.CountrySurnameNorm(iso3)
	if childRoute.WifeRetains && surnameNorm != "matrilineal" {
		surnameNorm = "retain_own"
	}

	// Sample distinct paternal and maternal natal surnames using Zipf-weighted Vose Alias tables.
	fatherSample := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
		ISO3:         iso3,
		HeritageID:   fatherEth,
		ReligionID:   string(rF),
		CityDefID:    cityDefID,
		PoolOverride: fatherPool,
		Sex:          modern.BioSexMale,
		BirthYear:    birthYear - 30,
	}, nil)
	fatherSurEN := statsdb.InflectSurnameBySystemEN(fatherSample.Surname1EN, fatherDecl, false, false, birthYear-30)
	fatherSurRU := statsdb.InflectSurnameBySystemRU(fatherSample.Surname1RU, fatherDecl, false, false, birthYear-30)

	motherSample := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
		ISO3:         iso3,
		HeritageID:   motherEth,
		ReligionID:   string(rM),
		CityDefID:    cityDefID,
		PoolOverride: motherPool,
		Sex:          modern.BioSexMale,
		BirthYear:    birthYear - 28,
	}, nil)
	motherSurEN := statsdb.InflectSurnameBySystemEN(motherSample.Surname1EN, motherDecl, false, false, birthYear-28)
	motherSurRU := statsdb.InflectSurnameBySystemRU(motherSample.Surname1RU, motherDecl, false, false, birthYear-28)
	if motherSurEN == fatherSurEN {
		// Ensure distinct maternal natal surname for dual-surname & retain_own families.
		mAlt := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
			ISO3:         iso3,
			HeritageID:   motherEth,
			ReligionID:   string(rM),
			CityDefID:    cityDefID,
			PoolOverride: motherPool,
			Sex:          modern.BioSexMale,
			BirthYear:    birthYear - 28,
		}, nil)
		if mAlt.Surname1EN != "" {
			motherSurEN = statsdb.InflectSurnameBySystemEN(mAlt.Surname1EN, motherDecl, false, false, birthYear-28)
			motherSurRU = statsdb.InflectSurnameBySystemRU(mAlt.Surname1RU, motherDecl, false, false, birthYear-28)
		}
	}

	// Determine child inherited surname(s): Spanish dual, Portuguese dual, matrilineal, or patrilineal.
	isMatrilineal := modern.IsMatrilinealCommunity(childHer, iso3)
	if !isMatrilineal && (childPool == "chinese" || iso3 == "CHN") {
		if rng.Float64() < statsdb.UrbanMatrilinealRateChina() {
			isMatrilineal = true
		}
	}
	var childSur1EN, childSur1RU, childSur2EN, childSur2RU string
	switch childRoute.DualSurname {
	case statsdb.DualSurnameSpanish:
		childSur1EN, childSur2EN = statsdb.ComposeSpanishDualSurname(fatherSurEN, motherSurEN)
		childSur1RU, childSur2RU = statsdb.ComposeSpanishDualSurname(fatherSurRU, motherSurRU)
	case statsdb.DualSurnamePortuguese:
		childSur1EN, childSur2EN = statsdb.ComposePortugueseDualSurname(motherSurEN, fatherSurEN)
		childSur1RU, childSur2RU = statsdb.ComposePortugueseDualSurname(motherSurRU, fatherSurRU)
	default:
		if isMatrilineal {
			childSur1EN, childSur1RU = motherSurEN, motherSurRU
		} else {
			childSur1EN, childSur1RU = fatherSurEN, fatherSurRU
		}
	}

	familyPool := fatherPool
	famSurEN, famSurRU := fatherSurEN, fatherSurRU
	if isMatrilineal && motherPool != "" {
		familyPool = motherPool
		famSurEN, famSurRU = motherSurEN, motherSurRU
	}

	return birthLineageInfo{
		MotherHer:   motherHer,
		MotherPool:  motherPool,
		MotherDecl:  motherDecl,
		MotherRoute: motherRoute,
		MotherSurEN: motherSurEN,
		MotherSurRU: motherSurRU,
		MotherRel:   rM,
		MotherObs:   oM,
		FatherHer:   fatherHer,
		FatherPool:  fatherPool,
		FatherDecl:  fatherDecl,
		FatherRoute: fatherRoute,
		FatherSurEN: fatherSurEN,
		FatherSurRU: fatherSurRU,
		FatherRel:   rF,
		FatherObs:   oF,
		ChildHer:    childHer,
		ChildPool:   childPool,
		ChildDecl:   childDecl,
		ChildRoute:  childRoute,
		ChildSur1EN: childSur1EN,
		ChildSur1RU: childSur1RU,
		ChildSur2EN: childSur2EN,
		ChildSur2RU: childSur2RU,
		FamilyPool:  familyPool,
		FamilySurEN: famSurEN,
		FamilySurRU: famSurRU,
		PlayerRel:   rP,
		PlayerObs:   oP,
		SurnameNorm: surnameNorm,
		BirthYear:   birthYear,
	}
}

func stepReligiosityUpOne(lvl modern.ReligiosityLevel, rel modern.ReligionID) modern.ReligiosityLevel {
	var next modern.ReligiosityLevel
	switch lvl {
	case modern.ReligiositySecular:
		next = modern.ReligiosityCultural
	case modern.ReligiosityCultural:
		next = modern.ReligiosityObservant
	case modern.ReligiosityObservant:
		next = modern.ReligiosityDevout
	default:
		next = lvl
	}
	if rel == modern.ReligionUnaffiliated && (next == modern.ReligiosityObservant || next == modern.ReligiosityDevout) {
		return modern.ReligiosityCultural
	}
	return next
}

func (e *Engine) reconcileIdentityLawAndBeliefOnLoad(simVersion string) {
	if e == nil || e.State == nil || e.State.Entities == nil {
		return
	}
	_ = simVersion
	ws := e.State
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		if ent == nil {
			continue
		}
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry)
		if !ok || cc.ISO3 == "" {
			continue
		}
		if cc.IdentityFamilyLaw == nil {
			if law, okLaw := modern.IdentityFamilyLawFor(cc.ISO3); okLaw {
				lawCopy := law
				cc.IdentityFamilyLaw = &lawCopy
				_ = kernel.SetComponent(ent, e.Components, modern.CompCountry, cc)
			}
		}
	}
	if ws.ActiveActorID != 0 {
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil && actor.Alive {
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
				iso := "USA"
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okCC && cc.ISO3 != "" {
						iso = cc.ISO3
					}
				}
				cityDefID := ""
				if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
					cityDefID = cityEnt.DefID
				}
				if modern.EnsurePersonReligion(ws.Seed, actor.ID, &pc, iso, cityDefID) {
					_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
				}
			}
		}
	}
}
