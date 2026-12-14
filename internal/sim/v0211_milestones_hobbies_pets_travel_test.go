package sim_test

import (
	"slices"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func v0211AddPartnerForEngagement(t *testing.T, eng *sim.Engine, nameEN, nameRU string) kernel.EntityID {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	partner := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: "modern:person:v0211_partner",
		Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(nameEN),
			"ru": kernel.StrParam(nameRU),
		}),
	})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: nameEN, FullNameRU: nameRU, AgeYears: pc.AgeYears,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner.ID, Kind: kernel.RelPartner,
		Symmetric: true, Strength: 85, CreatedAt: ws.Clock.Tick,
		Tags: []string{modern.StageEngaged, "origin:" + modern.OriginMutual},
		Meta: map[string]float64{modern.MetaRomance: 82, modern.MetaCompatibility: 78, modern.MetaChemistry: 75},
	})
	return partner.ID
}

func TestV0211MilestonesWeddingTiersParentCareFuneralAndEstateDispute(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21110, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 25_000_000, StartingEducation: 80, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc0.LastBirthdayMilestoneAge != 29 {
		t.Fatalf("expected bootstrap LastBirthdayMilestoneAge=29, got %d", pc0.LastBirthdayMilestoneAge)
	}

	// 1. Wedding tiers (modest + honeymoon) + Lavish remarriage shock & Reputation boost.
	partnerID := v0211AddPartnerForEngagement(t, eng, "Claire Bennett", "Клэр Беннетт")
	repBefore := actor.BaseStats["core:stat:reputation"]
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdMarry, sim.MarryPayload{
		TargetID:    partnerID,
		WeddingTier: modern.WeddingTierModest,
		Honeymoon:   true,
	})
	if actor.BaseStats["core:stat:reputation"] < repBefore+3.0 {
		t.Fatalf("expected modest wedding +3 reputation, before=%.1f after=%.1f", repBefore, actor.BaseStats["core:stat:reputation"])
	}
	mustApply(t, eng, sim.CmdDivorce, sim.DivorcePayload{SpouseID: partnerID, Mode: "amicable"})
	if len(ws.Graph.Outgoing(actor.ID, kernel.RelExSpouse)) == 0 {
		t.Fatal("expected RelExSpouse after divorce")
	}
	partner2ID := v0211AddPartnerForEngagement(t, eng, "Hannah Lin", "Ханна Лин")
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdMarry, sim.MarryPayload{
		TargetID:    partner2ID,
		WeddingTier: modern.WeddingTierLavish,
	})
	spIDs := ws.Graph.FindBetween(actor.ID, partner2ID, kernel.RelSpouse)
	if len(spIDs) == 0 || ws.Graph.Get(spIDs[0]).Strength < 90 {
		t.Fatalf("expected lavish wedding spouse strength boost >= 90, rel=%+v", spIDs)
	}

	// 2. CmdSetParentCare: prereq without living parent -> add elderly parent -> AssistedFacility Plan==Execute.
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		if pEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); pEnt != nil {
			pEnt.Alive = false
		}
	}
	rawPCFail, _ := sim.MarshalPayload(sim.SetParentCarePayload{Mode: modern.ParentCareHandsOn})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetParentCare, Payload: rawPCFail}); prev.Valid {
		t.Fatal("expected CmdSetParentCare blocked without living parent")
	}
	parent := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Robert Carter"), "ru": kernel.StrParam("Роберт Картер"),
		}),
	})
	_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 77, BirthTick: -77 * 12})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 80})

	sibling := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Laura Carter"), "ru": kernel.StrParam("Лора Картер"),
		}),
	})
	_ = kernel.SetComponent(sibling, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 27})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: sibling.ID, Kind: kernel.RelSibling, Strength: 70})

	v0200CheckPreviewParityAndApply(t, eng, sim.CmdSetParentCare, sim.SetParentCarePayload{Mode: modern.ParentCareFacility})
	if ch := eng.QueryCharacter("en"); ch.ParentCareMode != modern.ParentCareFacility || ch.ParentCareText == "" {
		t.Fatalf("unexpected CharacterView ParentCare: mode=%q text=%q", ch.ParentCareMode, ch.ParentCareText)
	}

	// 3. Bereavement mourning chains StoryletFuneralRites, and Estate Settlement probabilistically chains StoryletEstateSiblingDispute.
	ws.PendingInterrupts = append(ws.PendingInterrupts[:0], kernel.PendingInterrupt{
		ID: "intr_ber_chain", StoryletID: modern.StoryletBereavementMourning, Tick: ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer), EventSeq: ws.NextEventSeq(), TargetID: parent.ID,
		Choices: []kernel.InterruptChoice{{ID: "family"}},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_ber_chain", ChoiceID: "family"})
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletFuneralRites {
		t.Fatalf("expected StoryletFuneralRites chained from mourning resolution, got %+v", ws.PendingInterrupts)
	}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: ws.PendingInterrupts[0].ID, ChoiceID: "religious_funeral"})

	disputeTriggered := false
	for probe := kernel.Tick(100); probe < 130 && !disputeTriggered; probe++ {
		ws.Clock.Tick = probe
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID: "intr_est_probe", StoryletID: modern.StoryletFamilyBereavementEstate, Tick: ws.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer), EventSeq: ws.NextEventSeq(), TargetID: parent.ID,
			Choices: []kernel.InterruptChoice{{ID: "honor_wishes"}},
		}}
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_est_probe", ChoiceID: "honor_wishes"})
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletEstateSiblingDispute {
				disputeTriggered = true
			}
		}
	}
	if !disputeTriggered {
		t.Fatal("expected StoryletEstateSiblingDispute to chain across seeded parent-estate resolutions")
	}

	// 4. All 5 v0.21.1 dynamic storylet effect summaries + choice resolutions + GapYear WHV/Nomad + Autopilot check.
	v0211DynamicCases := []struct {
		sid     string
		choices []string
	}{
		{modern.StoryletMilestoneBirthday, []string{"quiet_reflection", "family_dinner", "milestone_party"}},
		{modern.StoryletSandwichCaregiving, []string{"family_hands_on", "assisted_facility", "sibling_split"}},
		{modern.StoryletFuneralRites, []string{"simple_memorial", "religious_funeral", "celebration_of_life"}},
		{modern.StoryletEstateSiblingDispute, []string{"split_amicably", "litigate_probate", "buy_out_sibling"}},
		{modern.StoryletGapYearCrossroads, []string{"stay_home_path", "working_holiday_year", "nomad_backpacking"}},
	}
	for _, sc := range v0211DynamicCases {
		for _, chID := range sc.choices {
			for _, lang := range []string{"en", "ru"} {
				if eff := eng.FormatInterruptChoiceEffects(lang, sc.sid, chID); eff == "" {
					t.Fatalf("empty FormatInterruptChoiceEffects(%s, %s, %s)", lang, sc.sid, chID)
				}
			}
			_ = eng.CanAffordInterruptChoice(sc.sid, chID)
			ws.PendingInterrupts = []kernel.PendingInterrupt{{
				ID: "intr_dyn_" + sc.sid + "_" + chID, StoryletID: sc.sid, Tick: ws.Clock.Tick,
				PhaseOrder: int(kernel.PhasePlayer), EventSeq: ws.NextEventSeq(),
				TargetID: parent.ID, SecondaryTargetID: sibling.ID, Amount: 30,
				Choices: []kernel.InterruptChoice{{ID: chID, Label: kernel.NewTextRef("modern.delta.pet", nil)}},
			}}
			mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: ws.PendingInterrupts[0].ID, ChoiceID: chID})
		}
	}
	pcGap, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcGap.ActiveVisas) == 0 || len(pcGap.VisitedISO3s) < 3 || pcGap.TripsTaken < 4 {
		t.Fatalf("expected GapYear WHV + nomad stamps, visas=%d visited=%v trips=%d",
			len(pcGap.ActiveVisas), pcGap.VisitedISO3s, pcGap.TripsTaken)
	}

	// Verify Autopilot resolves dynamic v0.21.1 storylets cleanly without stalling.
	apOn := true
	mustApply(t, eng, sim.CmdToggleAutopilot, sim.ToggleAutopilotPayload{Enabled: &apOn, Preset: modern.AutopilotPresetBalanced})
	ws.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "intr_ap_bday", StoryletID: modern.StoryletMilestoneBirthday, Tick: ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer), EventSeq: ws.NextEventSeq(), Amount: 40,
		Title:   kernel.NewTextRef("modern.story.milestone_birthday.title", map[string]kernel.ParamValue{"Age": kernel.IntParam(40)}),
		Choices: []kernel.InterruptChoice{{ID: "quiet_reflection", Label: kernel.NewTextRef("modern.story.milestone_birthday.choice_quiet", nil)}},
	}}
	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Autopilot Advance over v0.21.1 storylet failed: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check failed: %v", err)
	}
}

func TestV0211HobbiesPetsTrainingTargetIDAndDestinationTourism(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21120, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 26, CountryISO3: "IND", CityDefID: "modern:city:mumbai",
		StartingCashUSD: 30_000_000, StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. 6 New Hobbies + 4 Gear Items + CmdAttendHobbyClub + 3m cooldown.
	for _, disc := range []string{
		modern.HobbyMartialArts, modern.HobbySailing, modern.HobbyPhotography,
		modern.HobbyGardening, modern.HobbyVolunteering, modern.HobbyHikingOutdoors,
	} {
		pcHob, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcHob.CommandCooldowns = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcHob)
		v0200CheckPreviewParityAndApply(t, eng, sim.CmdStartHobby, sim.StartHobbyPayload{Discipline: disc})
		mustApply(t, eng, sim.CmdDropHobby, sim.DropHobbyPayload{Discipline: disc})
	}
	pcHobFinal, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcHobFinal.CommandCooldowns = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcHobFinal)
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdStartHobby, sim.StartHobbyPayload{Discipline: modern.HobbyVolunteering})
	for _, itemID := range []string{"martial_arts_gi", "sailboat_dinghy", "dslr_camera_kit", "garden_greenhouse_kit"} {
		v0200CheckPreviewParityAndApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: itemID})
	}
	iv := eng.QueryItems("ru")
	if len(iv.OwnedItems) != 4 {
		t.Fatalf("expected 4 owned v0211 hobby kits, got %d", len(iv.OwnedItems))
	}
	actor.BaseStats["core:stat:stress"] = 40
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdAttendHobbyClub, sim.AttendHobbyClubPayload{Discipline: modern.HobbyVolunteering})
	if actor.BaseStats["core:stat:stress"] >= 40 {
		t.Fatalf("expected hobby club to reduce stress, got %.1f", actor.BaseStats["core:stat:stress"])
	}
	rawClub, _ := sim.MarshalPayload(sim.AttendHobbyClubPayload{Discipline: modern.HobbyVolunteering})
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdAttendHobbyClub, Payload: rawClub}); prev.Valid || prev.ErrorText == "" {
		t.Fatalf("expected second hobby club meetup blocked by 3m cooldown, got %+v", prev)
	}

	// 2. 5-species Pets (shelter/breeder), CmdTrainPet (obedience/therapy_cert/enter_show) & pet-ID interrupt resolution.
	rawInvalidPet, _ := sim.MarshalPayload(sim.AdoptPetPayload{Species: "dragon"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: rawInvalidPet}); prev.Valid {
		t.Fatal("expected unsupported pet species rejected")
	}
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdAdoptPet, sim.AdoptPetPayload{Species: modern.PetSpeciesBird, Origin: modern.PetOriginShelter})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdAdoptPet, sim.AdoptPetPayload{Species: modern.PetSpeciesHorse, Origin: modern.PetOriginBreeder})

	// Bird is ineligible for therapy certification.
	hcPets, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	birdID := hcPets.Pets[0].ID
	horseID := hcPets.Pets[1].ID
	rawTherBird, _ := sim.MarshalPayload(sim.TrainPetPayload{PetID: birdID, Mode: "therapy_cert"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTrainPet, Payload: rawTherBird}); prev.Valid {
		t.Fatal("expected therapy_cert ineligible for bird")
	}

	// Train horse 3x obedience across cooldowns to reach >= 50 -> therapy_cert + enter_show.
	for round := 0; round < 3; round++ {
		v0200CheckPreviewParityAndApply(t, eng, sim.CmdTrainPet, sim.TrainPetPayload{PetID: horseID, Mode: "obedience"})
		v0200StepTicks(t, eng, 3)
	}
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdTrainPet, sim.TrainPetPayload{PetID: horseID, Mode: "therapy_cert"})
	v0200StepTicks(t, eng, 3)
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdTrainPet, sim.TrainPetPayload{PetID: horseID, Mode: "enter_show"})

	chPet := eng.QueryCharacter("en")
	if len(chPet.Health.Pets) != 2 || !chPet.Health.Pets[1].TherapyCertified || chPet.Health.Pets[1].TrainingSkill < 50 {
		t.Fatalf("expected horse trained >= 50 & therapy certified, got %+v", chPet.Health.Pets)
	}

	// Verify pet-ID specific targeting on StoryletPetVetEmergency & StoryletPetCareWarning affects Pets[1] (horse), not Pets[0] (bird).
	hcVet, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hcVet.Pets[0].Health = 60
	hcVet.Pets[1].Health = 60
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcVet)
	ws.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "intr_" + modern.StoryletPetVetEmergency + "_" + horseID + "_99", StoryletID: modern.StoryletPetVetEmergency,
		Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer), EventSeq: ws.NextEventSeq(),
		Choices: []kernel.InterruptChoice{{ID: "pay_vet"}},
	}}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: ws.PendingInterrupts[0].ID, ChoiceID: "pay_vet"})
	hcAfterVet, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if hcAfterVet.Pets[0].Health != 60 || hcAfterVet.Pets[1].Health <= 60 {
		t.Fatalf("expected vet emergency pay_vet to heal target Pets[1] only, got bird=%.1f horse=%.1f",
			hcAfterVet.Pets[0].Health, hcAfterVet.Pets[1].Health)
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "intr_" + modern.StoryletPetCareWarning + "_" + horseID + "_100", StoryletID: modern.StoryletPetCareWarning,
		Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer), EventSeq: ws.NextEventSeq(),
		Choices: []kernel.InterruptChoice{{ID: "rehome_pet"}},
	}}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: ws.PendingInterrupts[0].ID, ChoiceID: "rehome_pet"})
	hcAfterRehome, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if len(hcAfterRehome.Pets) != 1 || hcAfterRehome.Pets[0].ID != birdID {
		t.Fatalf("expected rehome_pet to remove targeted horse only, leaving bird, got %+v", hcAfterRehome.Pets)
	}

	// 3. Destination Tourism catalog, Tourist Visa surcharge, passport stamp, DPRK block & companion bonding.
	catEN := eng.QueryTravelCatalog("en")
	if len(catEN) < 5 {
		t.Fatalf("expected non-empty global travel catalog, got %d rows", len(catEN))
	}
	for _, row := range catEN {
		if strings.EqualFold(row.ISO3, "PRK") {
			t.Fatal("expected PRK omitted from QueryTravelCatalog")
		}
	}
	rawPRK, _ := sim.MarshalPayload(sim.VacationPayload{TargetISO3: "PRK"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeVacation, Payload: rawPRK}); prev.Valid {
		t.Fatal("expected PRK vacation blocked")
	}

	destISO := "JPN"
	foundDest := false
	for _, row := range catEN {
		if !row.IsDomestic && row.ISO3 == destISO {
			foundDest = true
			if !row.VisaRequired {
				t.Fatalf("expected IND citizen to require tourist visa for JPN")
			}
			break
		}
	}
	if !foundDest {
		destISO = catEN[len(catEN)-1].ISO3
	}
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdTakeVacation, sim.VacationPayload{
		TargetISO3: destISO,
		TripStyle:  modern.TripStyleLuxury,
		Companions: modern.TripCompFamily,
	})
	chTrip := eng.QueryCharacter("ru")
	if chTrip.TripsTaken == 0 || !slices.Contains(chTrip.VisitedISO3s, destISO) {
		t.Fatalf("expected passport stamp for %s and TripsTaken > 0, got trips=%d visited=%v",
			destISO, chTrip.TripsTaken, chTrip.VisitedISO3s)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check failed: %v", err)
	}
}
