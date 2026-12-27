package sim_test

import (
	"encoding/json"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV2160RetainOwnBugFixDualSurnamesAndPlayableMultiples(t *testing.T) {
	t.Parallel()

	// 1. Audited retain_own bug fix: ESP & CHN mothers retain distinct natal surname from father;
	// Spanish child inherits [Father1] [Mother1] dual surnames!
	for _, tc := range []struct {
		iso  string
		city string
		dual bool
	}{
		{"ESP", "world:city:esp_madrid", true},
		{"CHN", "world:city:chn_shanghai", false},
	} {
		eng, err := sim.NewPlayableModernEngine(2160501, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:            modern.LaunchModeCustomBirth,
			CountryISO3:     tc.iso,
			CityDefID:       tc.city,
			FamilyStructure: modern.FamilyStructTwoParents,
		})
		if err != nil {
			t.Fatalf("spawn %s: %v", tc.iso, err)
		}
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		var motherSur, fatherSur string
		for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
			par := ws.Entities.Get(e.To)
			parPC, _, _ := kernel.GetComponent[modern.PersonComponent](par, eng.Components, modern.CompPerson)
			if parPC.BiologicalSex == modern.BioSexFemale {
				motherSur = parPC.Surname1EN
			} else {
				fatherSur = parPC.Surname1EN
			}
		}
		if motherSur == "" || fatherSur == "" {
			t.Fatalf("%s expected both mother & father surnames, got m=%q f=%q", tc.iso, motherSur, fatherSur)
		}
		if strings.EqualFold(motherSur, fatherSur) {
			t.Fatalf("%s retain_own bug: mother surname %q equals father surname %q", tc.iso, motherSur, fatherSur)
		}
		if tc.dual && (pPC.Surname1EN != fatherSur || pPC.Surname2EN != motherSur) {
			t.Fatalf("ESP dual surname mismatch: child=(%q, %q) vs father=%q mother=%q", pPC.Surname1EN, pPC.Surname2EN, fatherSur, motherSur)
		}
	}

	// 2. Playable MZ Twin protagonist + Yoruba Taiwo/Kehinde naming + elevated sibling bond.
	engMZ, err := sim.NewPlayableModernEngine(2160502, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "NGA",
		CityDefID:         "modern:city:lagos",
		EthnicityOverride: "yoruba",
		MultipleBirthMode: modern.MultipleModeMZTwin,
		FamilyStructure:   modern.FamilyStructTwoParents,
	})
	if err != nil {
		t.Fatalf("spawn NGA MZ twin: %v", err)
	}
	wsMZ := engMZ.State
	pEnt := wsMZ.Entities.Get(wsMZ.ActiveActorID)
	pPC, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, engMZ.Components, modern.CompPerson)
	if pPC.MultipleBirthGroupID == 0 || pPC.Zygosity != modern.ZygosityMZ || pPC.BirthOrderInMultiple != 1 {
		t.Fatalf("expected MZ twin protagonist metadata, got group=%d zyg=%q ord=%d", pPC.MultipleBirthGroupID, pPC.Zygosity, pPC.BirthOrderInMultiple)
	}
	foundTwin := false
	for _, edge := range wsMZ.Graph.Outgoing(pEnt.ID, kernel.RelSibling) {
		sEnt := wsMZ.Entities.Get(edge.OtherEnd(pEnt.ID))
		sPC, _, _ := kernel.GetComponent[modern.PersonComponent](sEnt, engMZ.Components, modern.CompPerson)
		if sPC.MultipleBirthGroupID == pPC.MultipleBirthGroupID && sPC.BirthTick == pPC.BirthTick {
			foundTwin = true
			if sPC.BiologicalSex != pPC.BiologicalSex {
				t.Fatalf("MZ twins must share biological sex: player=%s twin=%s", pPC.BiologicalSex, sPC.BiologicalSex)
			}
			if edge.Strength < 85 {
				t.Fatalf("expected elevated MZ twin bond >= 85, got %.1f", edge.Strength)
			}
			if sPC.GivenNameEN != "Kehinde" {
				t.Fatalf("expected Yoruba second twin Kehinde, got %q", sPC.GivenNameEN)
			}
		}
	}
	if !foundTwin {
		t.Fatal("expected same-BirthTick MZ twin sibling entity")
	}

	// 3. Playable Triplets + Orphan Kinship + Orphan Foster family structures.
	engTrip, err := sim.NewPlayableModernEngine(2160503, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		MultipleBirthMode: modern.MultipleModeTriplet,
		FamilyStructure:   modern.FamilyStructOrphanKin,
	})
	if err != nil {
		t.Fatalf("spawn triplet orphan_kin: %v", err)
	}
	pTrip := engTrip.State.Entities.Get(engTrip.State.ActiveActorID)
	tripPC, _, _ := kernel.GetComponent[modern.PersonComponent](pTrip, engTrip.Components, modern.CompPerson)
	sameGroup := 0
	for _, e := range engTrip.State.Graph.Outgoing(pTrip.ID, kernel.RelSibling) {
		sPC, _, _ := kernel.GetComponent[modern.PersonComponent](engTrip.State.Entities.Get(e.OtherEnd(pTrip.ID)), engTrip.Components, modern.CompPerson)
		if sPC.MultipleBirthGroupID == tripPC.MultipleBirthGroupID && tripPC.MultipleBirthGroupID != 0 {
			sameGroup++
		}
	}
	if sameGroup != 2 {
		t.Fatalf("expected 2 triplet siblings, got %d", sameGroup)
	}
	if len(engTrip.State.Graph.Outgoing(pTrip.ID, kernel.RelGuardian)) == 0 {
		t.Fatal("expected kinship guardian relation for orphan_kin family structure")
	}
}

func TestV2160CustomBirthStudioRoundTripHRTAndNaturalizationAdoptedName(t *testing.T) {
	t.Parallel()

	// 1. Custom Birth Studio full round-trip via LaunchOptionsDTO.
	dto := wire.LaunchOptionsDTO{
		Mode:                       modern.LaunchModeCustomBirth,
		CountryISO3:                "POL",
		CityDefID:                  "world:city:pol_warsaw",
		BirthEra:                   "1980",
		BirthMonth:                 7,
		BiologicalSex:              modern.BioSexFemale,
		EthnicityOverride:          "polish",
		SecondaryEthnicityOverride: "ukrainian",
		FamilyStructure:            modern.FamilyStructSingleParent,
		BirthRegisteredOverride:    "registered",
		CustomGivenEN:              "Zofia",
		CustomSurname1EN:           "Kowalski",
		StudioMode:                 "custom",
		InnateIntellect:            15,
		InnatePhysique:             10,
		InnateCharisma:             10,
		InnateWillpower:            10,
		InnateLuck:                 10,
	}
	opts, err := sim.ParseLaunchOptionsDTO(dto)
	if err != nil {
		t.Fatalf("ParseLaunchOptionsDTO: %v", err)
	}
	eng, err := sim.NewPlayableModernEngine(2160601, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("spawn studio custom: %v", err)
	}
	pEnt := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, eng.Components, modern.CompPerson)
	if pc.GivenNameEN != "Zofia" || pc.Surname1EN != "Kowalska" {
		t.Fatalf("expected Polish feminine inflection Zofia Kowalska, got %q %q (%q)", pc.GivenNameEN, pc.Surname1EN, pc.FullNameEN)
	}
	if pc.BirthMonth != 7 {
		t.Fatalf("expected BirthMonth=7, got %d", pc.BirthMonth)
	}
	if len(pc.Heritage) < 2 {
		t.Fatalf("expected 50/50 dual heritage from SecondaryEthnicityOverride, got %+v", pc.Heritage)
	}
	if pc.Innate.Intellect != 15 {
		t.Fatalf("expected Point-Buy Intellect=15, got %d", pc.Innate.Intellect)
	}
	if len(eng.State.Graph.Outgoing(pEnt.ID, kernel.RelParent)) != 1 {
		t.Fatalf("expected 1 parent for single_parent structure, got %d", len(eng.State.Graph.Outgoing(pEnt.ID, kernel.RelParent)))
	}

	// Point-buy budget overflow (> 55) must be rejected cleanly.
	badOpts := opts
	badOpts.InnatePhysique = 16 // sum = 61 > 55
	if _, err := sim.NewPlayableModernEngine(2160602, kernel.CadenceMonthly, badOpts); err == nil {
		t.Fatal("expected Point-Buy sum > 55 to return error")
	}

	// 2. WireNamePool & WireWildcardRoll.
	np := eng.WireNamePool(wire.NamePoolRequestDTO{
		ISO3: "LTU", BiologicalSex: "female", BirthEra: "2026",
		PreviewGivenEN: "Gabija", PreviewSurname1EN: "Kazlauskas", Married: false,
	})
	if np.PreviewSurname1EN != "Kazlauskaitė" || len(np.GivenNames) == 0 || len(np.Surnames) == 0 {
		t.Fatalf("unexpected LTU WireNamePool preview: %+v", np)
	}
	wc := eng.WireWildcardRoll(wire.WildcardRollRequestDTO{Lang: "en", Seed: wire.NewSeedStr(216099)})
	if wc.Launch.CountryISO3 == "" || wc.FullNameEN == "" || wc.PremiseEN == "" {
		t.Fatalf("unexpected WireWildcardRoll response: %+v", wc)
	}

	// 3. CmdToggleHRT two-phase Plan == Execute parity.
	engAdult, err := sim.NewPlayableModernEngine(2160603, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		BiologicalSex:   modern.BioSexFemale,
		StartingAge:     42,
		StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("spawn adult female: %v", err)
	}
	aEnt := engAdult.State.Entities.Get(engAdult.State.ActiveActorID)
	aPC, _, _ := kernel.GetComponent[modern.PersonComponent](aEnt, engAdult.Components, modern.CompPerson)
	aPC.MenopauseOccurred = true
	aPC.MenopauseAgeMonths = 41 * 12
	_ = kernel.SetComponent(aEnt, engAdult.Components, modern.CompPerson, aPC)

	prev := engAdult.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleHRT})
	if !prev.Valid || len(prev.GuaranteedDeltas) == 0 || prev.GuaranteedDeltas[0].After != "On" {
		t.Fatalf("unexpected toggle_hrt preview: %+v", prev)
	}
	if _, err := engAdult.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleHRT}); err != nil {
		t.Fatalf("Apply toggle_hrt: %v", err)
	}
	aPC, _, _ = kernel.GetComponent[modern.PersonComponent](aEnt, engAdult.Components, modern.CompPerson)
	if !aPC.HRTActive {
		t.Fatal("expected HRTActive=true after CmdToggleHRT")
	}

	// 4. Naturalization with AdoptLocalGivenName recorded in IdentityHistory.
	engNat, err := sim.NewPlayableModernEngine(2160604, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "CHN",
		CityDefID:       "world:city:chn_shanghai",
		BiologicalSex:   modern.BioSexMale,
		StartingAge:     28,
		StartingCashUSD: 1_500_000,
	})
	if err != nil {
		t.Fatalf("spawn naturalization actor: %v", err)
	}
	nEnt := engNat.State.Entities.Get(engNat.State.ActiveActorID)
	nPC, _, _ := kernel.GetComponent[modern.PersonComponent](nEnt, engNat.Components, modern.CompPerson)
	// Grant sufficient stay & English fluency for USA naturalization.
	if nPC.CountryStayMonths == nil {
		nPC.CountryStayMonths = make(map[string]int)
	}
	nPC.CountryStayMonths["USA"] = 120
	if nPC.LanguageFluencies == nil {
		nPC.LanguageFluencies = make(map[string]float64)
	}
	nPC.LanguageFluencies["english"] = 90.0
	nPC.LanguageFluencies["en"] = 90.0
	_ = kernel.SetComponent(nEnt, engNat.Components, modern.CompPerson, nPC)

	natRaw, _ := json.Marshal(sim.ApplyNaturalizationPayload{
		TargetISO3:          "USA",
		AdoptLocalGivenName: true,
		AdoptedGivenEN:      "Daniel",
		AdoptedGivenRU:      "Даниэль",
	})
	if _, err := engNat.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: natRaw}); err != nil {
		t.Fatalf("ApplyNaturalization with AdoptLocalGivenName: %v", err)
	}
	nPC, _, _ = kernel.GetComponent[modern.PersonComponent](nEnt, engNat.Components, modern.CompPerson)
	foundNatHist := false
	for _, rec := range nPC.IdentityHistory {
		if rec.Reason == "naturalization" && rec.AdoptedLocalGiven && rec.TargetISO3 == "USA" {
			foundNatHist = true
			break
		}
	}
	if nPC.GivenNameEN != "Daniel" || !foundNatHist {
		t.Fatalf("expected adopted local given name Daniel & naturalization IdentityHistory, got given=%q hist=%+v", nPC.GivenNameEN, nPC.IdentityHistory)
	}
}
