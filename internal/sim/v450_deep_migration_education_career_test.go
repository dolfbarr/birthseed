package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450DeepCareerEducationMigrationBranches(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45110, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     26,
		StartingCashUSD: 20_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: eng.Components}

	// --- 1. commands_career_v08.go: evaluateItemEligibility (FeatureGate, universal health, coastal city, retake cooldown, revoked/suspended, adaptation, B2 gate) ---
	resGate := eng.evaluateItemEligibility(ws, actor, pc, cc, kernel.ItemDef{ID: "future_x", FeatureGate: "v9.0"})
	if resGate.Eligible {
		t.Fatal("expected feature-gated item ineligible")
	}
	resUHC := eng.evaluateItemEligibility(ws, actor, pc, modern.CountryComponent{ISO3: "GBR", GDPPerCapitaUSD: 50_000_00}, kernel.ItemDef{ID: "basic_health_plan"})
	if resUHC.Eligible {
		t.Fatal("expected basic_health_plan ineligible in universal healthcare")
	}
	// Landlocked city for motor_yacht check.
	landCity := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCity, DefID: "world:city:che_zurich", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Zurich"), "ru": kernel.StrParam("Цюрих")}),
	})
	_ = kernel.SetComponent(landCity, eng.Components, modern.CompCity, modern.CityComponent{CountryID: pc.ResidenceCountryID})
	pcLand := pc
	pcLand.ResidenceCityID = landCity.ID
	resYacht := eng.evaluateItemEligibility(ws, actor, pcLand, modern.CountryComponent{ISO3: "CHE"}, kernel.ItemDef{ID: "motor_yacht"})
	if resYacht.Eligible || resYacht.RawErr != "requires_coastal_city" {
		t.Fatalf("expected coastal city block on yacht, got %+v", resYacht)
	}
	// Retake cooldown, revoked, suspended, foreign relicensing adaptation + B2 gate.
	pcCred := pc
	pcCred.LicenseRetakeCooldown = map[string]kernel.Tick{"bar_exam": ws.Clock.Tick + 6}
	if r := eng.evaluateItemEligibility(ws, actor, pcCred, cc, kernel.ItemDef{ID: "bar_exam"}); r.Eligible || r.CooldownMonths != 6 {
		t.Fatalf("expected retake cooldown, got %+v", r)
	}
	pcCred.LicenseRetakeCooldown = nil
	pcCred.RevokedCredTags = map[string]bool{"med_license": true}
	if r := eng.evaluateItemEligibility(ws, actor, pcCred, cc, kernel.ItemDef{ID: "med_board", GrantedTags: []string{"med_license"}}); r.Eligible {
		t.Fatal("expected revoked credential block")
	}
	pcCred.RevokedCredTags = nil
	pcCred.SuspendedCredUntil = map[string]kernel.Tick{"med_license": ws.Clock.Tick + 4}
	if r := eng.evaluateItemEligibility(ws, actor, pcCred, cc, kernel.ItemDef{ID: "med_board", GrantedTags: []string{"med_license"}}); r.Eligible || r.CooldownMonths != 4 {
		t.Fatalf("expected suspended credential block, got %+v", r)
	}
	// Owned foreign jurisdiction-scoped credential triggering adaptation-in-progress & B2 language gate.
	medEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "medical_license", Alive: true})
	_ = kernel.SetComponent(medEnt, eng.Components, modern.CompItem, modern.ItemComponent{DefID: "medical_license", JurisdictionISO3: "USA"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: medEnt.ID, Kind: kernel.RelOwns})
	pcCred.SuspendedCredUntil = nil
	pcCred.LicenseAdaptations = []modern.LicenseAdaptationState{{ItemDefID: "medical_license", TargetISO3: "DEU", MonthsLeft: 8}}
	_ = eng.evaluateItemEligibility(ws, actor, pcCred, modern.CountryComponent{ISO3: "DEU"}, kernel.ItemDef{ID: "medical_license", JurisdictionScoped: true})
	pcCred.LicenseAdaptations = nil
	pcCred.LanguageFluencies = map[string]float64{"deu": 10}
	_ = eng.evaluateItemEligibility(ws, actor, pcCred, modern.CountryComponent{ISO3: "DEU"}, kernel.ItemDef{ID: "medical_license", JurisdictionScoped: true})

	// --- 2. commands_career_v08.go: resolveJobInterviewOffer (accept, negotiate_comp win/hold/rescind, decline) + resolveCareerLayoffNotice (negotiate_transfer all 3 outcomes, paid_recovery_break, accept_severance_hunt) ---
	var firmID kernel.EntityID
	var cdef modern.CareerDef
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if fEnt := ws.Entities.Get(fid); fEnt != nil && fEnt.Alive {
			firmID = fid
			break
		}
	}
	for _, cd := range eng.Bundle.Careers {
		cdef = cd
		break
	}
	for i := 0; i < 20; i++ {
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcCur.ActiveInterview = &modern.InterviewState{
			CareerDefID: cdef.ID, FirmID: firmID, TargetCityID: pc.ResidenceCityID,
			TargetCountryID: pc.ResidenceCountryID, Currency: cc.Currency,
			RemoteTier: modern.RemoteRegional, EstSalary: 900_000, Stage: "offer",
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
		choice := "negotiate_comp"
		switch i {
		case 0:
			choice = "accept_offer"
		case 1:
			choice = "decline_offer"
		}
		eng.resolveJobInterviewOffer(ctx, choice)
	}
	for i := 0; i < 20; i++ {
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcCur.PendingLayoff = &modern.LayoffContext{
			CareerDefID: cdef.ID, SeveranceMonthly: 500_000, SeveranceMonths: 3, Currency: cc.Currency, IsBankruptcy: i%5 == 0,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: firmID, CareerDefID: cdef.ID, SectorID: cdef.SectorID, MonthlySalary: 900_000, Currency: cc.Currency, Rung: 2,
		})
		choice := "negotiate_transfer"
		switch i {
		case 0:
			choice = "paid_recovery_break"
		case 1:
			choice = "accept_severance_hunt"
		}
		eng.resolveCareerLayoffNotice(ctx, choice)
	}

	// --- 3. commands_education.go: RunCampaign job_hunt with MNC expat_posting + parental tuition payments + study abroad ---
	var mncFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); okF && fc.MNCGroupID != "" && len(fc.MNCFootprintISO3s) >= 2 {
			mncFirmID = fid
			break
		}
	}
	if mncFirmID != 0 {
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: mncFirmID, CareerDefID: cdef.ID, SectorID: cdef.SectorID, MonthlySalary: 1_200_000, Currency: cc.Currency, Rung: 3,
		})
		actor.BaseStats["core:stat:education"] = 85
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcCur.AgeYears = 30
		pcCur.EnrolledDegree = ""
		pcCur.EnrolledDegrees = nil
		pcCur.ExpatCooldownUntil = 0
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
		rawCamp, _ := MarshalPayload(RunCampaignPayload{Kind: "job_hunt"})
		_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdRunCampaign, Payload: rawCamp})
	}

	// Enroll education with parents_full, parents_copay, icl_loan, study abroad + GI Bill voucher.
	parentEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:rich_par", Alive: true})
	_ = kernel.SetComponent(parentEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 56, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, parentEnt.ID, cc.Currency, 20_000_000_00, "test:rich_parent")
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parentEnt.ID, Kind: kernel.RelParent, Strength: 90})

	pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCur.AgeYears = 20
	pcCur.FamilyWealthClass = modern.FamilyClassUltraWealthy
	pcCur.ParentTuitionGrantsUsed = 0
	pcCur.EnrolledDegree = ""
	pcCur.EnrolledDegrees = nil
	pcCur.EarnedDegrees = nil
	pcCur.LanguageFluencies = map[string]float64{"eng": 100, "deu": 90}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)

	for _, payMode := range []string{modern.EduPayParentsFull, modern.EduPayParentsCopay, modern.EduPayICLLoan} {
		pcT, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcT.EnrolledDegree = ""
		pcT.EnrolledDegrees = nil
		pcT.DegreeMonthsLeft = 0
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcT)
		rawEdu, _ := MarshalPayload(EnrollEducationPayload{
			Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", PaymentMode: payMode,
		})
		_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: rawEdu})
	}
	// Study abroad into DEU.
	pcT, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcT.EnrolledDegree = ""
	pcT.EnrolledDegrees = nil
	pcT.DegreeMonthsLeft = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcT)
	rawAbroad, _ := MarshalPayload(EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", TargetCountryISO3: "DEU",
	})
	_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: rawAbroad})
}
