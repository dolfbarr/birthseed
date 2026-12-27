package sim

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

func clampStudioText(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if rs := []rune(s); len(rs) > maxRunes {
		return strings.TrimSpace(string(rs[:maxRunes]))
	}
	return s
}

func resolveBirthYearFromEraOrClock(ws *kernel.WorldState, birthEra string, startAge int) int {
	if y, err := strconv.Atoi(strings.TrimSpace(birthEra)); err == nil && y >= 1900 && y <= 2100 {
		return y
	}
	if ws != nil {
		return ws.Clock.Year(ws.Clock.Tick) - startAge
	}
	return 2026 - startAge
}

// applyStudioInnateOverrides applies balanced point-buy ("custom") or free sandbox ("sandbox")
// attribute overrides from Custom Birth Studio when active.
func applyStudioInnateOverrides(base modern.InnateAttributes, opts LaunchOptions) (modern.InnateAttributes, error) {
	if !allowLaunchOverrides(opts.Mode) {
		return base, nil
	}
	hasAny := opts.InnateIntellect > 0 || opts.InnatePhysique > 0 ||
		opts.InnateCharisma > 0 || opts.InnateWillpower > 0 || opts.InnateLuck > 0
	if !hasAny {
		return base, nil
	}
	cand := base.Normalized()
	if opts.InnateIntellect > 0 {
		cand.Intellect = opts.InnateIntellect
	}
	if opts.InnatePhysique > 0 {
		cand.Physique = opts.InnatePhysique
	}
	if opts.InnateCharisma > 0 {
		cand.Charisma = opts.InnateCharisma
	}
	if opts.InnateWillpower > 0 {
		cand.Willpower = opts.InnateWillpower
	}
	if opts.InnateLuck > 0 {
		cand.Luck = opts.InnateLuck
	}
	studioMode := strings.ToLower(strings.TrimSpace(opts.StudioMode))
	if studioMode == "" {
		studioMode = "sandbox"
	}
	if studioMode == "custom" {
		if !modern.ValidatePointBuyAttributes(cand) {
			return modern.InnateAttributes{}, fmt.Errorf("%w: point-buy attributes must be in [%d..%d] with sum <= %d", ErrInvalidCommand, modern.PointBuyStatMin, modern.PointBuyStatMax, modern.PointBuyTotalMax)
		}
		return cand.Normalized(), nil
	}
	return cand.Normalized(), nil
}

// applyCustomNameOverrides layers user-specified Custom Birth Studio name tokens on top of a sampled identity
// while applying the active cultural morphology system and CLDR display order.
func applyCustomNameOverrides(
	base statsdb.GeneratedIdentity,
	route statsdb.OnomasticsRoute,
	isFemale bool,
	birthYear int,
	opts LaunchOptions,
) statsdb.GeneratedIdentity {
	if !allowLaunchOverrides(opts.Mode) {
		return base
	}
	gEN := clampStudioText(opts.CustomGivenEN, 48)
	gRU := clampStudioText(opts.CustomGivenRU, 48)
	pEN := clampStudioText(opts.CustomPatronymicEN, 48)
	pRU := clampStudioText(opts.CustomPatronymicRU, 48)
	s1EN := clampStudioText(opts.CustomSurname1EN, 48)
	s1RU := clampStudioText(opts.CustomSurname1RU, 48)
	s2EN := clampStudioText(opts.CustomSurname2EN, 48)
	s2RU := clampStudioText(opts.CustomSurname2RU, 48)
	if gEN == "" && gRU == "" && pEN == "" && pRU == "" && s1EN == "" && s1RU == "" && s2EN == "" && s2RU == "" {
		return base
	}
	out := base
	if gEN != "" {
		out.FirstNameEN = gEN
		if gRU == "" {
			out.FirstNameRU = gEN
		}
	}
	if gRU != "" {
		out.FirstNameRU = gRU
		if gEN == "" {
			out.FirstNameEN = gRU
		}
	}
	if pEN != "" {
		out.PatronymicEN = pEN
		if pRU == "" {
			out.PatronymicRU = pEN
		}
	}
	if pRU != "" {
		out.PatronymicRU = pRU
		if pEN == "" {
			out.PatronymicEN = pRU
		}
	}
	if s1EN != "" {
		out.Surname1EN = statsdb.InflectSurnameBySystemEN(s1EN, route.MorphSystem, isFemale, false, birthYear)
		if s1RU == "" {
			out.Surname1RU = statsdb.InflectSurnameBySystemRU(s1EN, route.MorphSystem, isFemale, false, birthYear)
		}
	}
	if s1RU != "" {
		out.Surname1RU = statsdb.InflectSurnameBySystemRU(s1RU, route.MorphSystem, isFemale, false, birthYear)
		if s1EN == "" {
			out.Surname1EN = statsdb.InflectSurnameBySystemEN(s1RU, route.MorphSystem, isFemale, false, birthYear)
		}
	}
	if s2EN != "" {
		out.Surname2EN = s2EN
		if s2RU == "" {
			out.Surname2RU = s2EN
		}
	}
	if s2RU != "" {
		out.Surname2RU = s2RU
		if s2EN == "" {
			out.Surname2EN = s2RU
		}
	}
	order := out.NameOrder
	if order == "" {
		order = route.NameOrder
	}
	if order == "" {
		order = statsdb.NameOrderGivenFirst
	}
	out.NameOrder = order
	tok := statsdb.NameTokens{
		GivenEN:      out.FirstNameEN,
		GivenRU:      out.FirstNameRU,
		PatronymicEN: out.PatronymicEN,
		PatronymicRU: out.PatronymicRU,
		Surname1EN:   out.Surname1EN,
		Surname1RU:   out.Surname1RU,
		Surname2EN:   out.Surname2EN,
		Surname2RU:   out.Surname2RU,
		HonorificEN:  out.HonorificEN,
		HonorificRU:  out.HonorificRU,
		Order:        order,
	}
	out.FullNameEN = statsdb.FormatDisplayName(tok, "en")
	out.FullNameRU = statsdb.FormatDisplayName(tok, "ru")
	out.LastNameEN = strings.TrimSpace(out.Surname1EN + " " + out.Surname2EN)
	out.LastNameRU = strings.TrimSpace(out.Surname1RU + " " + out.Surname2RU)
	return out
}

// resolveMultipleBirthForLaunch resolves natural or Custom Birth Studio multiple-birth count & zygosity (F3).
func resolveMultipleBirthForLaunch(
	iso3, region string,
	motherAge int,
	opts LaunchOptions,
	rng *kernel.RNG,
) (count int, zygosity string) {
	if allowLaunchOverrides(opts.Mode) && strings.TrimSpace(opts.MultipleBirthMode) != "" {
		switch modern.NormalizeMultipleBirthMode(opts.MultipleBirthMode) {
		case modern.MultipleModeMZTwin:
			return 2, modern.ZygosityMZ
		case modern.MultipleModeDZTwin:
			return 2, modern.ZygosityDZ
		case modern.MultipleModeTriplet:
			return 3, modern.ZygosityTZ
		case modern.MultipleModeSingle:
			return 1, ""
		}
	}
	// Natural demographic roll only for Age-0 births (adult starts stay singleton unless explicitly requested).
	if opts.StartingAge > 0 {
		return 1, ""
	}
	return modern.SampleMultipleDelivery(iso3, region, motherAge, false, rng)
}

// spawnProtagonistMultiplesV2160 spawns same-BirthTick MZ/DZ twin or triplet sibling(s) for the protagonist (F3).
func (e *Engine) spawnProtagonistMultiplesV2160(
	playerID, motherID, fatherID kernel.EntityID,
	cc modern.CountryComponent,
	homeCityID, homeCountryID kernel.EntityID,
	startAge int,
	famWealth statsdb.FamilyWealthSample,
	lineage birthLineageInfo,
	count int,
	zygosity string,
	fatherGivenEN, fatherGivenRU string,
	guard *statsdb.NameGuard,
	famRNG *kernel.RNG,
) error {
	if count < 2 {
		return nil
	}
	ws := e.State
	playerEnt := ws.Entities.Get(playerID)
	if playerEnt == nil {
		return nil
	}
	pPC, okP, _ := kernel.GetComponent[modern.PersonComponent](playerEnt, e.Components, modern.CompPerson)
	if !okP {
		return nil
	}
	groupID := (uint64(max(ws.Clock.Tick+1, 1)) << 32) | uint64(playerID) // #nosec G115 -- non-negative tick
	pPC.MultipleBirthGroupID = groupID
	pPC.Zygosity = zygosity
	pPC.BirthOrderInMultiple = 1

	// Yoruba twin ritual naming for birth order 1 (Taiwo) if no custom name override was given.
	birthYear := ws.Clock.Year(pPC.BirthTick)
	if lineage.ChildRoute.HonorificSystem == "yoruba_twin" && pPC.GivenNameEN != "Taiwo" && pPC.Mode != modern.LaunchModeCustomBirth {
		if yEN, yRU, okY := statsdb.YorubaTwinGivenName(1); okY {
			pPC.GivenNameEN = yEN
			pPC.GivenNameRU = yRU
			tok := statsdb.NameTokens{
				GivenEN: yEN, GivenRU: yRU,
				PatronymicEN: pPC.PatronymicEN, PatronymicRU: pPC.PatronymicRU,
				Surname1EN: pPC.Surname1EN, Surname1RU: pPC.Surname1RU,
				Surname2EN: pPC.Surname2EN, Surname2RU: pPC.Surname2RU,
				Order: pPC.NameOrder,
			}
			pPC.FullNameEN = statsdb.FormatDisplayName(tok, "en")
			pPC.FullNameRU = statsdb.FormatDisplayName(tok, "ru")
			playerEnt.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(pPC.FullNameEN),
				"ru": kernel.StrParam(pPC.FullNameRU),
			})
			if guard != nil {
				guard.RecordPerson(yEN, pPC.FullNameEN, nil, "", nil, false, true)
			}
		}
	}
	if err := kernel.SetComponent(playerEnt, e.Components, modern.CompPerson, pPC); err != nil {
		return err
	}

	lifestyle := famWealth.LifestyleTier
	if lifestyle == "" {
		lifestyle = modern.LifestyleModest
	}
	schoolStatus := modern.SchoolStatusNotYet
	if startAge >= 18 {
		schoolStatus = modern.SchoolStatusCompleted
	} else if startAge >= 6 {
		schoolStatus = modern.SchoolStatusEnrolled
	}

	twinIDs := []kernel.EntityID{playerID}
	bondStrength := 82.0
	twinTag := "dz_twin"
	if zygosity == modern.ZygosityMZ {
		bondStrength = 88.0
		twinTag = "mz_twin"
	} else if count >= 3 {
		twinTag = "triplet"
	}

	for ord := 2; ord <= count; ord++ {
		tRNG := kernel.SplitRNG(ws.Seed, fmt.Sprintf("launch_mult_%d", ord), playerID, ws.Clock.Tick)
		var tSex, tGen, tOri string
		var tInnate modern.InnateAttributes
		var tLatent modern.LatentAptitudes
		var tCong, tRevCong []string
		var tTemp *modern.ChildhoodTemperament
		var tTraits []string

		if zygosity == modern.ZygosityMZ {
			tSex = pPC.BiologicalSex
			tGen = pPC.GenderIdentity
			tOri = pPC.RomanticOrientation
			tInnate = modern.CorrelatedMZInnate(pPC.Innate, tRNG)
			tLatent = modern.CorrelatedMZLatent(pPC.LatentAptitudes, tRNG)
			tCong = slices.Clone(pPC.CongenitalTraits)
			tRevCong = slices.Clone(pPC.RevealedCongenital)
			if pPC.Temperament != nil {
				cp := *pPC.Temperament
				tTemp = &cp
			}
			tTraits = slices.Clone(pPC.Traits)
		} else {
			tSex, tGen, tOri = modern.SampleIdentity(tRNG)
			apt := modern.SampleBirthAptitude(tRNG)
			tInnate = apt.Innate
			tLatent = modern.SampleLatentAptitudes(tRNG)
			tCong = apt.CongenitalTraits
			tRevCong = apt.RevealedCongenital
			if startAge >= 14 {
				tRevCong = slices.Clone(apt.CongenitalTraits)
			}
			tTraits = []string{"loyal"}
		}

		tIdent := statsdb.GenerateIdentityV2160(tRNG, statsdb.NameGenRequest{
			ISO3:                 cc.ISO3,
			HeritageID:           modern.PrimaryEthnicity(lineage.ChildHer),
			ReligionID:           string(lineage.PlayerRel),
			PoolOverride:         lineage.ChildRoute.PoolID,
			Sex:                  tSex,
			BirthYear:            birthYear,
			SurnameEN:            lineage.ChildSur1EN,
			SurnameRU:            lineage.ChildSur1RU,
			Surname2EN:           lineage.ChildSur2EN,
			Surname2RU:           lineage.ChildSur2RU,
			FatherGivenEN:        fatherGivenEN,
			FatherGivenRU:        fatherGivenRU,
			BirthOrderInMultiple: ord,
			BirthOrderInFamily:   ord,
			AgeYears:             startAge,
		}, guard)
		if guard != nil {
			guard.RecordPerson(tIdent.FirstNameEN, tIdent.FullNameEN, splitCSVTokens(tIdent.PyCSV), tIdent.Hz, splitCSVTokens(tIdent.SylCSV), false, true)
		}

		tRel, tObs := modern.InheritChildReligion(tRNG, lineage.MotherRel, lineage.FatherRel, lineage.MotherObs, lineage.FatherObs)
		tEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: fmt.Sprintf("modern:family:twin_%d", ord-1),
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(tIdent.FullNameEN),
				"ru": kernel.StrParam(tIdent.FullNameRU),
			}),
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":       95,
				"core:stat:stress":       5,
				"core:stat:education":    math.Round(playerEnt.BaseStats["core:stat:education"]),
				"core:stat:credit_score": 650,
				"core:stat:reputation":   5,
			},
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		tPC := modern.PersonComponent{
			FullNameEN:              tIdent.FullNameEN,
			FullNameRU:              tIdent.FullNameRU,
			GivenNameEN:             tIdent.FirstNameEN,
			GivenNameRU:             tIdent.FirstNameRU,
			Surname1EN:              tIdent.Surname1EN,
			Surname1RU:              tIdent.Surname1RU,
			Surname2EN:              tIdent.Surname2EN,
			Surname2RU:              tIdent.Surname2RU,
			PatronymicEN:            tIdent.PatronymicEN,
			PatronymicRU:            tIdent.PatronymicRU,
			HonorificEN:             tIdent.HonorificEN,
			HonorificRU:             tIdent.HonorificRU,
			NameOrder:               tIdent.NameOrder,
			NationalityEN:           tIdent.NationalityEN,
			NationalityRU:           tIdent.NationalityRU,
			BiologicalSex:           tSex,
			GenderIdentity:          tGen,
			RomanticOrientation:     tOri,
			TransitionState:         modern.TransitionNone,
			Heritage:                slices.Clone(lineage.ChildHer),
			CulturePoolID:           tIdent.Culture,
			SocialStratum:           pPC.SocialStratum,
			TraditionalLivelihoodID: pPC.TraditionalLivelihoodID,
			BirthUnregistered:       pPC.BirthUnregistered,
			StatelessCohortID:       pPC.StatelessCohortID,
			ReligionID:              string(tRel),
			UpbringingReligionID:    string(tRel),
			Religiosity:             string(tObs),
			BirthCityID:             homeCityID,
			BirthTick:               pPC.BirthTick,
			BirthMonth:              pPC.BirthMonth,
			AgeYears:                startAge,
			MultipleBirthGroupID:    groupID,
			Zygosity:                zygosity,
			BirthOrderInMultiple:    ord,
			FamilyStructure:         pPC.FamilyStructure,
			IsFosterChild:           pPC.IsFosterChild,
			CitizenshipCountryID:    homeCountryID,
			CitizenshipISO3s:        slices.Clone(pPC.CitizenshipISO3s),
			ResidenceCountryID:      homeCountryID,
			ResidenceCityID:         homeCityID,
			ResidencyMonths:         startAge * 12,
			TaxResidencyCountryID:   homeCountryID,
			LifestyleTier:           lifestyle,
			FamilyWealthClass:       string(famWealth.Class),
			BandwidthCap:            modern.PersonalBandwidthCap(tInnate, tCong),
			Innate:                  tInnate,
			LatentAptitudes:         tLatent,
			Temperament:             tTemp,
			CongenitalTraits:        tCong,
			RevealedCongenital:      tRevCong,
			SchoolStatus:            schoolStatus,
			Traits:                  tTraits,
		}
		if err := kernel.SetComponent(tEnt, e.Components, modern.CompPerson, tPC); err != nil {
			return err
		}

		// Link elevated sibling bond with every earlier multiple sibling (including protagonist).
		for _, otherID := range twinIDs {
			ws.Graph.Add(kernel.Relation{
				From:      otherID,
				To:        tEnt.ID,
				Kind:      kernel.RelSibling,
				Symmetric: true,
				Strength:  bondStrength,
				Tags:      []string{"twin", twinTag},
				CreatedAt: ws.Clock.Tick,
			})
		}
		if motherID != 0 {
			ws.Graph.Add(kernel.Relation{From: tEnt.ID, To: motherID, Kind: kernel.RelParent, Strength: 85, Tags: []string{"mother"}, CreatedAt: ws.Clock.Tick})
			ws.Graph.Add(kernel.Relation{From: motherID, To: tEnt.ID, Kind: kernel.RelChild, Strength: 85, CreatedAt: ws.Clock.Tick})
		}
		if fatherID != 0 {
			ws.Graph.Add(kernel.Relation{From: tEnt.ID, To: fatherID, Kind: kernel.RelParent, Strength: 82, Tags: []string{"father"}, CreatedAt: ws.Clock.Tick})
			ws.Graph.Add(kernel.Relation{From: fatherID, To: tEnt.ID, Kind: kernel.RelChild, Strength: 82, CreatedAt: ws.Clock.Tick})
		}
		modern.WireExtendedKinEdges(ws, motherID, fatherID, tEnt.ID)
		twinIDs = append(twinIDs, tEnt.ID)
	}

	chronKey := "modern.chron.born_twin"
	if count >= 3 {
		chronKey = "modern.chron.born_triplet"
	}
	zygKey := "modern.zygosity." + zygosity
	if zygosity == "" {
		zygKey = "modern.zygosity.dz"
	}
	ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextChronicleSeq(),
		ActorID:  playerID,
		Category: "family",
		Text: kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
			"Zygosity": kernel.RefParam(kernel.NewTextRef(zygKey, nil)),
			"Sibling":  kernel.EntityParam(twinIDs[1]),
		}),
	})
	_ = famRNG
	return nil
}

func splitCSVTokens(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// WireNamePool serves query.name_pool for the Custom Birth Studio (F4):
// resolves cultural pool metadata, returns searchable era-weighted given names and Zipf surnames,
// performs a seeded 1-click dice roll, and renders a live EN/RU inflected CLDR preview.
func (e *Engine) WireNamePool(req wire.NamePoolRequestDTO) wire.NamePoolResponseDTO {
	iso := strings.ToUpper(strings.TrimSpace(req.ISO3))
	if iso == "" {
		iso = "USA"
	}
	sex := strings.ToLower(strings.TrimSpace(req.BiologicalSex))
	if sex != modern.BioSexFemale && sex != modern.BioSexMale {
		sex = modern.BioSexFemale
	}
	isFemale := sex == modern.BioSexFemale
	birthYear := 2026
	if y, err := strconv.Atoi(strings.TrimSpace(req.BirthEra)); err == nil && y >= 1900 && y <= 2100 {
		birthYear = y
	}
	limit := req.Limit
	if limit <= 0 || limit > 120 {
		limit = 40
	}

	insp := statsdb.QueryNamePool(iso, req.EthnicityID, req.ReligionID, req.CityDefID, sex, birthYear, req.Query, limit)
	given := make([]wire.NamePoolEntryDTO, 0, len(insp.GivenNames))
	for _, g := range insp.GivenNames {
		given = append(given, wire.NamePoolEntryDTO{EN: g.EN, RU: g.RU})
	}
	surnames := make([]wire.NamePoolEntryDTO, 0, len(insp.Surnames))
	for _, s := range insp.Surnames {
		surnames = append(surnames, wire.NamePoolEntryDTO{EN: s.EN, RU: s.RU})
	}
	topEth := statsdb.TopCountryEthnicities(iso, 24)
	ethList := make([]wire.NamePoolEntryDTO, 0, len(topEth))
	for _, sp := range topEth {
		if sp.ID == "" {
			continue
		}
		ruLbl := sp.LabelRU
		if ruLbl == "" {
			ruLbl = sp.LabelEN
		}
		ethList = append(ethList, wire.NamePoolEntryDTO{ID: sp.ID, EN: sp.LabelEN, RU: ruLbl})
	}

	seed, _ := req.Seed.ParseUint64()
	if seed == 0 {
		seed = 2160
	}
	rollRNG := kernel.SplitRNG(seed, "studio_name_roll_v2160", 0, kernel.Tick(birthYear))
	fatherEN := strings.TrimSpace(req.PreviewFatherEN)
	fatherRU := strings.TrimSpace(req.PreviewFatherRU)
	if fatherEN == "" && insp.PatronymicSystem != "" {
		fSample := statsdb.GenerateIdentityV2160(rollRNG, statsdb.NameGenRequest{
			ISO3:       iso,
			HeritageID: req.EthnicityID,
			ReligionID: req.ReligionID,
			CityDefID:  req.CityDefID,
			Sex:        modern.BioSexMale,
			BirthYear:  birthYear - 28,
		}, nil)
		fatherEN = fSample.FirstNameEN
		fatherRU = fSample.FirstNameRU
	}
	rolled := statsdb.GenerateIdentityV2160(rollRNG, statsdb.NameGenRequest{
		ISO3:          iso,
		HeritageID:    req.EthnicityID,
		ReligionID:    req.ReligionID,
		CityDefID:     req.CityDefID,
		Sex:           sex,
		BirthYear:     birthYear,
		Married:       req.Married,
		FatherGivenEN: fatherEN,
		FatherGivenRU: fatherRU,
	}, nil)

	pGivenEN := clampStudioText(req.PreviewGivenEN, 48)
	pGivenRU := clampStudioText(req.PreviewGivenRU, 48)
	if pGivenEN == "" && pGivenRU == "" {
		pGivenEN, pGivenRU = rolled.FirstNameEN, rolled.FirstNameRU
	} else if pGivenRU == "" {
		pGivenRU = pGivenEN
	} else if pGivenEN == "" {
		pGivenEN = pGivenRU
	}

	pSur1EN := clampStudioText(req.PreviewSurname1EN, 48)
	pSur1RU := clampStudioText(req.PreviewSurname1RU, 48)
	if pSur1EN == "" && pSur1RU == "" {
		pSur1EN, pSur1RU = rolled.Surname1EN, rolled.Surname1RU
	} else {
		if pSur1RU == "" {
			pSur1RU = pSur1EN
		}
		if pSur1EN == "" {
			pSur1EN = pSur1RU
		}
		pSur1EN = statsdb.InflectSurnameBySystemEN(pSur1EN, insp.MorphSystem, isFemale, req.Married, birthYear)
		pSur1RU = statsdb.InflectSurnameBySystemRU(pSur1RU, insp.MorphSystem, isFemale, req.Married, birthYear)
	}

	pSur2EN := clampStudioText(req.PreviewSurname2EN, 48)
	pSur2RU := clampStudioText(req.PreviewSurname2RU, 48)
	if pSur2EN == "" && pSur2RU == "" && insp.DualSurname != "" {
		pSur2EN, pSur2RU = rolled.Surname2EN, rolled.Surname2RU
	} else if pSur2RU == "" && pSur2EN != "" {
		pSur2RU = pSur2EN
	} else if pSur2EN == "" && pSur2RU != "" {
		pSur2EN = pSur2RU
	}

	pPatEN := clampStudioText(req.PreviewPatronymEN, 48)
	pPatRU := clampStudioText(req.PreviewPatronymRU, 48)
	if pPatEN == "" && pPatRU == "" {
		pPatEN, pPatRU = rolled.PatronymicEN, rolled.PatronymicRU
	} else if pPatRU == "" {
		pPatRU = pPatEN
	} else if pPatEN == "" {
		pPatEN = pPatRU
	}

	tok := statsdb.NameTokens{
		GivenEN:      pGivenEN,
		GivenRU:      pGivenRU,
		PatronymicEN: pPatEN,
		PatronymicRU: pPatRU,
		Surname1EN:   pSur1EN,
		Surname1RU:   pSur1RU,
		Surname2EN:   pSur2EN,
		Surname2RU:   pSur2RU,
		Order:        insp.NameOrder,
	}
	return wire.NamePoolResponseDTO{
		PoolID:            insp.PoolID,
		DeclensionClass:   insp.MorphSystem,
		DisplayOrder:      insp.NameOrder,
		DualSurname:       insp.DualSurname,
		PatronymicStyle:   insp.PatronymicSystem,
		WifeRetains:       insp.WifeRetains,
		GivenNames:        given,
		Surnames:          surnames,
		Ethnicities:       ethList,
		PreviewFullNameEN: statsdb.FormatDisplayName(tok, "en"),
		PreviewFullNameRU: statsdb.FormatDisplayName(tok, "ru"),
		PreviewSurname1EN: pSur1EN,
		PreviewSurname1RU: pSur1RU,
		PreviewPatronymEN: pPatEN,
		PreviewPatronymRU: pPatRU,
		RolledGivenEN:     rolled.FirstNameEN,
		RolledGivenRU:     rolled.FirstNameRU,
		RolledSurname1EN:  rolled.Surname1EN,
		RolledSurname1RU:  rolled.Surname1RU,
		RolledSurname2EN:  rolled.Surname2EN,
		RolledSurname2RU:  rolled.Surname2RU,
		RolledPatronymEN:  rolled.PatronymicEN,
		RolledPatronymRU:  rolled.PatronymicRU,
	}
}

// WireWildcardRoll generates a deterministic, high-character 1-click fun premise for Custom Birth Studio (F4).
func (e *Engine) WireWildcardRoll(req wire.WildcardRollRequestDTO) wire.WildcardRollResponseDTO {
	seed, _ := req.Seed.ParseUint64()
	if seed == 0 {
		seed = 216042
	}
	rng := kernel.SplitRNG(seed, "studio_wildcard_v2160", 0, 0)

	cities := e.QueryLaunchSandboxCities("en", "", 250)
	chosenISO, chosenCityID, chosenCityEN, chosenCountryEN := "JPN", "modern:city:tokyo", "Tokyo", "Japan"
	chosenCityRU, chosenCountryRU := chosenCityEN, chosenCountryEN
	if len(cities) > 0 {
		idx := rng.IntN(len(cities))
		c := cities[idx]
		chosenISO = c.CountryISO3
		chosenCityID = c.CityID
		chosenCityEN = c.CityName
		chosenCountryEN = c.CountryName
		ruCities := e.QueryLaunchSandboxCities("ru", c.CityName, 10)
		for _, rc := range ruCities {
			if rc.CityID == c.CityID {
				chosenCityRU = rc.CityName
				chosenCountryRU = rc.CountryName
				break
			}
		}
	}

	eras := []string{BirthEra1960, BirthEra1980, BirthEra2000, BirthEra2026}
	era := eras[rng.IntN(len(eras))]
	birthYear, _ := strconv.Atoi(era)
	birthMonth := 1 + rng.IntN(12)

	bioSex, genderID, orient := modern.SampleIdentity(rng)
	wealthClasses := []string{"extreme_poverty", "working_class", "middle_class", "affluent", "ultra_wealthy"}
	famClass := wealthClasses[rng.IntN(len(wealthClasses))]

	famStructs := []string{
		modern.FamilyStructTwoParents,
		modern.FamilyStructTwoParents,
		modern.FamilyStructSingleParent,
		modern.FamilyStructOrphanKin,
		modern.FamilyStructOrphanFoster,
	}
	famStruct := famStructs[rng.IntN(len(famStructs))]

	multModes := []string{
		modern.MultipleModeSingle,
		modern.MultipleModeSingle,
		modern.MultipleModeMZTwin,
		modern.MultipleModeDZTwin,
		modern.MultipleModeTriplet,
	}
	multMode := multModes[rng.IntN(len(multModes))]

	eth1 := statsdb.SampleNonMixedBirthEthnicity(chosenISO, chosenCityID, "", rng)
	eth2 := ""
	if rng.Float64() < 0.30 {
		cand2 := statsdb.SampleNonMixedBirthEthnicity(chosenISO, chosenCityID, eth1, rng)
		if cand2 != "" && cand2 != eth1 {
			eth2 = cand2
		}
	}
	rel, obs := modern.SampleBirthReligion(rng, chosenISO, chosenCityID, eth1)

	ident := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
		ISO3:       chosenISO,
		HeritageID: eth1,
		ReligionID: string(rel),
		CityDefID:  chosenCityID,
		Sex:        bioSex,
		BirthYear:  birthYear,
	}, nil)

	// Generate a balanced 55-point-buy spread with 1 standout strength and 1 quirk.
	stats := [5]int{10, 10, 10, 10, 10}
	hi := rng.IntN(5)
	lo := (hi + 1 + rng.IntN(4)) % 5
	stats[hi] = 14 + rng.IntN(3) // 14..16
	stats[lo] = 7 + rng.IntN(2)  // 7..8
	// Spend remaining points to land cleanly inside <= 55 budget.
	sum := stats[0] + stats[1] + stats[2] + stats[3] + stats[4]
	for sum < 55 {
		k := rng.IntN(5)
		if stats[k] < 15 {
			stats[k]++
			sum++
		}
	}
	for sum > 55 {
		k := rng.IntN(5)
		if stats[k] > 6 {
			stats[k]--
			sum--
		}
	}

	dto := wire.LaunchOptionsDTO{
		Mode:                       modern.LaunchModeCustomBirth,
		CountryISO3:                chosenISO,
		CityDefID:                  chosenCityID,
		BirthEra:                   era,
		BirthMonth:                 birthMonth,
		FamilyWealthClass:          famClass,
		BiologicalSex:              bioSex,
		GenderIdentity:             genderID,
		RomanticOrientation:        orient,
		EthnicityOverride:          eth1,
		SecondaryEthnicityOverride: eth2,
		ReligionOverride:           string(rel),
		ReligiosityOverride:        string(obs),
		FamilyStructure:            famStruct,
		MultipleBirthMode:          multMode,
		StudioMode:                 "custom",
		CustomGivenEN:              ident.FirstNameEN,
		CustomGivenRU:              ident.FirstNameRU,
		CustomSurname1EN:           ident.Surname1EN,
		CustomSurname1RU:           ident.Surname1RU,
		CustomSurname2EN:           ident.Surname2EN,
		CustomSurname2RU:           ident.Surname2RU,
		InnateIntellect:            stats[0],
		InnatePhysique:             stats[1],
		InnateCharisma:             stats[2],
		InnateWillpower:            stats[3],
		InnateLuck:                 stats[4],
	}

	bgEN := e.launchOptionLabel("en", "modern.background."+famClass, famClass)
	bgRU := e.launchOptionLabel("ru", "modern.background."+famClass, famClass)
	premiseEN := fmt.Sprintf("%s · %s, %s (%s) · %s", ident.FullNameEN, chosenCityEN, chosenCountryEN, era, bgEN)
	premiseRU := fmt.Sprintf("%s · %s, %s (%s) · %s", ident.FullNameRU, chosenCityRU, chosenCountryRU, era, bgRU)
	if multMode != modern.MultipleModeSingle {
		mEN := e.launchOptionLabel("en", "ui.studio.mult."+multMode, multMode)
		mRU := e.launchOptionLabel("ru", "ui.studio.mult."+multMode, multMode)
		premiseEN += " · " + mEN
		premiseRU += " · " + mRU
	}

	return wire.WildcardRollResponseDTO{
		Seed:       wire.NewSeedStr(seed),
		PremiseEN:  premiseEN,
		PremiseRU:  premiseRU,
		FullNameEN: ident.FullNameEN,
		FullNameRU: ident.FullNameRU,
		Launch:     dto,
	}
}
