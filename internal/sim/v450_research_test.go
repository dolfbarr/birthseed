package sim

import (
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV450ResearchPublishPatentAndSpinout(t *testing.T) {
	t.Parallel()

	// Pure helper unit tests: defaultPatentSector & patentTitleKeyForSector.
	hasAll := func(string) bool { return true }
	for _, tc := range []struct {
		major string
		want  string
	}{
		{"medicine_clinical", "healthcare"},
		{"elec_energy_eng", "energy"},
		{"civil_mech_eng", "real_estate"},
		{"economics_finance", "finance"},
		{"law_jurisprudence", "legal"},
		{"business_management", "consumer"},
		{"cs_ict", "tech"},
		{"other_major", "tech"},
	} {
		pc := modern.PersonComponent{EarnedDegrees: []modern.EarnedDegree{{MajorID: tc.major}}}
		if got := defaultPatentSector(pc, modern.CareerComponent{}, hasAll); got != tc.want {
			t.Fatalf("defaultPatentSector(%s) = %q want %q", tc.major, got, tc.want)
		}
	}
	if defaultPatentSector(modern.PersonComponent{}, modern.CareerComponent{EmployerID: 9, SectorID: "finance"}, hasAll) != "finance" {
		t.Fatal("career sector should take precedence in defaultPatentSector")
	}
	if patentTitleKeyForSector("bogus") != "modern.patent.sector.tech" || patentTitleKeyForSector("energy") != "modern.patent.sector.energy" {
		t.Fatal("patentTitleKeyForSector mismatch")
	}

	eng, err := NewPlayableModernEngine(4583, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     30,
		StartingCashUSD: 30_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	ws.Clock.Tick = 30
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:education"] = 92
	actor.BaseStats["core:stat:reputation"] = 60

	setPC := func(fn func(*modern.PersonComponent)) {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		fn(&pc)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}

	// Add a living professor with role:lab_pi to cover advisor fee discount + coauthor bonus + LabAdvisorID.
	prof := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prof.ID, Kind: kernel.RelProfessor, Strength: 85, Tags: []string{"role:lab_pi"}})

	// --- PublishPaper guards & execution ---
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPublishPaper, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad publish_paper JSON must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 16 })
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPublishPaper}); err == nil {
		t.Fatal("underage publish_paper must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 30; pc.LegalStatus = modern.LegalStatusIncarcerated })
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPublishPaper}); err == nil {
		t.Fatal("incarcerated publish_paper must fail")
	}
	setPC(func(pc *modern.PersonComponent) {
		pc.LegalStatus = modern.LegalStatusClean
		pc.EarnedDegrees = nil
		pc.Degrees = nil
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPublishPaper}); err == nil {
		t.Fatal("no grad degree / science job publish_paper must fail")
	}
	// Grant PhD + business_management + burnout (tests all odds factor branches), then publish and check cooldown.
	setPC(func(pc *modern.PersonComponent) {
		pc.EarnedDegrees = []modern.EarnedDegree{
			{Tier: modern.DegreePhD, MajorID: "cs_ict", InstitutionTier: modern.UniTier1GlobalElite},
			{Tier: modern.DegreeMBA, MajorID: "business_management", InstitutionTier: modern.UniTier2NationalFlagship},
		}
		pc.Innate = modern.InnateAttributes{Intellect: 16, Willpower: 14, Charisma: 14, Luck: 14}
		pc.ChronicBurnout = true
		pc.PublicationsCount = 1
		pc.LastPublishTick = 0
	})
	pubRaw, _ := MarshalPayload(PublishPaperPayload{Topic: "Distributed Consensus", AdvisorID: prof.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPublishPaper, Payload: pubRaw}); err != nil {
		t.Fatalf("PublishPaper: %v", err)
	}
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdPublishPaper, Payload: pubRaw}); p.Valid || p.Status != wire.ActionStatusCooldown {
		t.Fatalf("publish cooldown preview = %+v", p)
	}

	// --- FilePatent guards & execution (advance clock past cooldowns; loop RNG attempts if needed to guarantee a granted patent) ---
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFilePatent, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad file_patent JSON must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 16 })
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFilePatent}); err == nil {
		t.Fatal("underage file_patent must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 30; pc.LegalStatus = modern.LegalStatusIncarcerated })
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFilePatent}); err == nil {
		t.Fatal("incarcerated file_patent must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.LegalStatus = modern.LegalStatusClean })
	unkSec, _ := MarshalPayload(FilePatentPayload{SectorID: "not_a_sector"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFilePatent, Payload: unkSec}); err == nil {
		t.Fatal("unknown sector file_patent must fail")
	}
	// Run FilePatent attempts across ticks until at least one succeeds and one rejects (or cap 12 attempts).
	setPC(func(pc *modern.PersonComponent) { pc.ChronicBurnout = false })
	for attempt := 0; attempt < 12; attempt++ {
		ws.Clock.Tick += 30
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFilePatent}); err != nil {
			t.Fatalf("FilePatent attempt %d: %v", attempt, err)
		}
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if len(pcNow.Patents) > 0 {
			break
		}
	}
	// Verify cooldown immediately after filing.
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdFilePatent}); p.Valid || p.Status != wire.ActionStatusCooldown {
		t.Fatalf("patent cooldown preview = %+v", p)
	}

	// --- SpinoutDeepTech guards & execution ---
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSpinoutDeepTech, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad spinout JSON must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 16 })
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSpinoutDeepTech}); err == nil {
		t.Fatal("underage spinout must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 30; pc.LegalStatus = modern.LegalStatusIncarcerated })
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSpinoutDeepTech}); err == nil {
		t.Fatal("incarcerated spinout must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.LegalStatus = modern.LegalStatusClean })
	// Ensure a granted unlaunched patent exists.
	var patID string
	setPC(func(pc *modern.PersonComponent) {
		if len(pc.Patents) == 0 {
			pc.Patents = append(pc.Patents, modern.PatentRecord{ID: "pat_synth_1", TitleKey: "modern.patent.sector.tech", SectorID: "tech"})
		}
		patID = pc.Patents[0].ID
	})
	lowSeed, _ := MarshalPayload(SpinoutDeepTechPayload{PatentID: patID, SeedCapital: 100})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSpinoutDeepTech, Payload: lowSeed}); err == nil {
		t.Fatal("below-min seed spinout must fail")
	}
	badCity, _ := MarshalPayload(SpinoutDeepTechPayload{PatentID: patID, CityID: 999999})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSpinoutDeepTech, Payload: badCity}); err == nil {
		t.Fatal("invalid city spinout must fail")
	}
	// Attach an ActiveInvestorOffer to exercise investor seed matching + lockup path!
	inv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	soc.ActiveInvestorOffer = &modern.InvestorTermVoucher{
		InvestorID:     inv.ID,
		EquityBps:      1500,
		MatchMult:      1.0,
		MaxCheckLocal:  5_000_000,
		LaunchLogDelta: 0.40,
		ExpiresAt:      ws.Clock.Tick + 12,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)

	spinRaw, _ := MarshalPayload(SpinoutDeepTechPayload{PatentID: patID, HireManager: true})
	launched := false
	for attempt := 0; attempt < 10; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSpinoutDeepTech, Payload: spinRaw}); err != nil {
			t.Fatalf("SpinoutDeepTech attempt %d: %v", attempt, err)
		}
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcNow.Patents[0].SpinoutLaunched {
			launched = true
			break
		}
	}
	if !launched {
		t.Fatal("expected SpinoutDeepTech to launch within 10 attempts")
	}
	// Re-spinning out already-launched patent must fail.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSpinoutDeepTech, Payload: spinRaw}); err == nil {
		t.Fatal("already-launched patent spinout must fail")
	}
}
