package sim

import (
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/statsdb"
)

type birthLineageInfo struct {
	MotherHer   []modern.HeritageShare
	MotherPool  string
	MotherDecl  string
	MotherRel   modern.ReligionID
	MotherObs   modern.ReligiosityLevel
	FatherHer   []modern.HeritageShare
	FatherPool  string
	FatherDecl  string
	FatherRel   modern.ReligionID
	FatherObs   modern.ReligiosityLevel
	ChildHer    []modern.HeritageShare
	ChildPool   string
	ChildDecl   string
	FamilyPool  string
	FamilySurEN string
	FamilySurRU string
	PlayerRel   modern.ReligionID
	PlayerObs   modern.ReligiosityLevel
	SurnameNorm string
}

func buildBirthLineageV131(
	seed uint64,
	cityID kernel.EntityID,
	tick kernel.Tick,
	iso3, cityDefID string,
	opts LaunchOptions,
) birthLineageInfo {
	rng := kernel.SplitRNG(seed, "birth_lineage_v131", cityID, tick)

	motherEth := statsdb.SampleBirthEthnicity(iso3, cityDefID, true, rng)
	if opts.Mode == modern.LaunchModeCustomBirth && opts.EthnicityOverride != "" {
		if _, ok := statsdb.LookupEthnicity(opts.EthnicityOverride); ok {
			motherEth = opts.EthnicityOverride
		}
	}
	fatherEth := motherEth
	if opts.Mode != modern.LaunchModeCustomBirth || opts.EthnicityOverride == "" {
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

	resolvePoolDecl := func(ethID string) (string, string) {
		if spec, ok := statsdb.LookupEthnicity(ethID); ok {
			return spec.NamingPoolID, spec.DeclensionClass
		}
		return "", ""
	}
	motherPool, motherDecl := resolvePoolDecl(motherEth)
	fatherPool, fatherDecl := resolvePoolDecl(fatherEth)
	childPool, childDecl := resolvePoolDecl(modern.PrimaryEthnicity(childHer))
	if childPool == "" {
		childPool = fatherPool
		childDecl = fatherDecl
	}

	surnameNorm := modern.CountrySurnameNorm(iso3)
	familyPool, familyDecl := fatherPool, fatherDecl
	if surnameNorm == "matrilineal" && motherPool != "" {
		familyPool, familyDecl = motherPool, motherDecl
	}
	var famSurEN, famSurRU string
	if familyPool != "" {
		famSex := modern.BioSexMale
		if surnameNorm == "matrilineal" {
			famSex = modern.BioSexFemale
		}
		famIdent := statsdb.GenerateIdentityForPool(rng, iso3, familyPool, famSex, familyDecl)
		famSurEN = statsdb.InflectSurnameEN(famIdent.LastNameEN, familyDecl, false)
		famSurRU = statsdb.InflectSurnameRU(famIdent.LastNameRU, familyDecl, false)
	}

	rM, rF, oM, oF := modern.SampleParentPairReligions(rng, iso3, cityDefID, motherEth)
	rP, oP := modern.InheritChildReligion(rng, rM, rF, oM, oF)

	if opts.Mode == modern.LaunchModeCustomBirth {
		if opts.ReligionOverride != "" {
			cand := modern.ReligionID(opts.ReligionOverride)
			if slices.Contains(modern.AllCanonicalReligions(), cand) {
				rP = cand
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

	return birthLineageInfo{
		MotherHer:   motherHer,
		MotherPool:  motherPool,
		MotherDecl:  motherDecl,
		MotherRel:   rM,
		MotherObs:   oM,
		FatherHer:   fatherHer,
		FatherPool:  fatherPool,
		FatherDecl:  fatherDecl,
		FatherRel:   rF,
		FatherObs:   oF,
		ChildHer:    childHer,
		ChildPool:   childPool,
		ChildDecl:   childDecl,
		FamilyPool:  familyPool,
		FamilySurEN: famSurEN,
		FamilySurRU: famSurRU,
		PlayerRel:   rP,
		PlayerObs:   oP,
		SurnameNorm: surnameNorm,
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
