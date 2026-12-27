package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapEducationEnrollChildSchoolAndCampaigns(t *testing.T) {
	t.Parallel()

	t.Run("parent_support_and_enroll_validation_matrix", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45240, 22, 100_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// QueryParentTuitionSupport: ineligible program + no living/low-trust parents.
		resBad := eng.QueryParentTuitionSupport("en", "bogus_tier", 500_000)
		if resBad.FullEligible || resBad.CopayEligible {
			t.Fatalf("expected ineligible tuition support program, got %+v", resBad)
		}
		// Lower strength of any spawned parents below 50 to test ineligible parent support path.
		for _, ePar := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
			if r := ws.Graph.Get(ePar.ID); r != nil {
				r.Strength = 20
			}
		}
		resNoPar := eng.QueryParentTuitionSupport("en", modern.DegreeBachelors, 500_000)
		if resNoPar.FullEligible || resNoPar.CopayEligible {
			t.Fatalf("expected ineligible without trusted parents, got %+v", resNoPar)
		}

		// distributeParentShares edge cases: zero target, cap clamp.
		if sh := distributeParentShares(nil, 0); len(sh) != 0 {
			t.Fatalf("expected empty shares for 0 target, got %+v", sh)
		}
		if sh := distributeParentShares([]qualifyingParentShare{
			{ParentID: 1, TotalCap: 100},
			{ParentID: 2, TotalCap: 200},
		}, 500); len(sh) != 2 || sh[0] != 100 || sh[1] != 400 {
			t.Fatalf("expected first parent clamped to TotalCap=100 and remainder 400, got %+v", sh)
		}

		// Validation branches in CmdEnrollEducation.
		pc.SchoolStatus = modern.SchoolStatusCompleted
		pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA"}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		badEnrolls := []EnrollEducationPayload{
			{Kind: "secondary_track", Track: "bogus_track"},
			{Kind: "degree", DegreeTier: "bogus_tier"},
			{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict"},                                            // already earned
			{Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "cs_ict", MinorMajorID: "economics_finance"},           // minor only for bachelors
			{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", MinorMajorID: "cs_ict"},                    // minor == major
			{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", MinorMajorID: "unknown_minor"},             // unknown minor
			{Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "cs_ict", TargetCountryISO3: "ZZZ"},                    // unknown destination
			{Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "cs_ict", PaymentMode: "bogus_pay"},                    // unknown payment_mode
			{Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "cs_ict", InstitutionTier: "bogus", SeatTrack: "none"}, // unavailable tier/seat
		}
		for _, pl := range badEnrolls {
			raw, _ := MarshalPayload(pl)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: raw}); err == nil {
				t.Fatalf("expected EnrollEducation validation error for %+v", pl)
			}
		}

		// Missing bachelor's prerequisite for Master's.
		pc.EarnedDegrees = nil
		pc.EnrolledDegree = ""
		pc.SchoolStatus = modern.SchoolStatusNightSchool
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawNS, _ := MarshalPayload(EnrollEducationPayload{Kind: "night_school"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: rawNS}); err == nil {
			t.Fatal("expected already-enrolled night school block")
		}
		pc.SchoolStatus = modern.SchoolStatusCompleted
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawNoBach, _ := MarshalPayload(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "cs_ict"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: rawNoBach}); err == nil {
			t.Fatal("expected bachelor's prerequisite error for masters")
		}

		// Insufficient cash check on EduPayCash.
		bal := ws.Ledger.Balance(actor.ID, cc.Currency)
		if bal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain_edu", false)
		}
		rawNoCash, _ := MarshalPayload(EnrollEducationPayload{
			Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict",
			InstitutionTier: modern.UniTier1GlobalElite, SeatTrack: modern.SeatElitePrivate, PaymentMode: modern.EduPayCash,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: rawNoCash}); err == nil {
			t.Fatal("expected insufficient cash error for elite private bachelor's")
		}
	})

	t.Run("study_abroad_with_lease_break_family_bond_redemption_and_letters", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45241, 23, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Add parent with bond + EUR/USD cash, spouse, active lease with deposit, recommendation letters (1 matching + 1 kept).
		parEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:edu_par", Alive: true})
		_ = kernel.SetComponent(parEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 52, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		_ = ws.Ledger.Mint(ws.Clock.Tick, parEnt.ID, cc.Currency, 2_000_000_00, "test:par_tuition")
		ws.Graph.Add(kernel.Relation{From: parEnt.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 90})

		spEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:edu_sp", Alive: true})
		_ = kernel.SetComponent(spEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 24, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: spEnt.ID, Kind: kernel.RelSpouse, Strength: 85})

		leaseC := ws.Contracts.Add(kernel.Contract{
			Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Amount: 200_000,
			Resource: cc.Currency, Active: true,
		})
		pc.PrimaryLeaseContractID = leaseC.ID
		pc.LeaseDepositHeld = 150_000
		pc.SchoolStatus = modern.SchoolStatusCompleted
		pc.SecondaryTrack = modern.TrackSTEM
		pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA"}}
		pc.LanguageFluencies = map[string]float64{"german": 85, "de": 85, "deu": 85, "english": 95, "en": 95, "eng": 95}
		actor.BaseStats["core:stat:education"] = 85
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		socComp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		socComp.ActiveLetters = []modern.RecommendationLetter{
			{ID: "l_acad", Category: "grad_phd", OddsLogDelta: 0.08, ExpiresAt: ws.Clock.Tick + 24},
			{ID: "l_career", Category: "career", OddsLogDelta: 0.06, ExpiresAt: ws.Clock.Tick + 24},
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, socComp)

		// Enroll abroad in DEU with AccompanyFamily=true + ParentsCopay (also triggers PromoteCountryToActive if needed & lease break fee).
		rawAbroad, _ := MarshalPayload(EnrollEducationPayload{
			Kind:              "degree",
			DegreeTier:        modern.DegreeMasters,
			MajorID:           "cs_ict",
			TargetCountryISO3: "DEU",
			AccompanyFamily:   true,
			PaymentMode:       modern.EduPayParentsCopay,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: rawAbroad}); err != nil {
			t.Fatalf("EnrollEducation study abroad DEU failed: %v", err)
		}
		socAfter, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		if len(socAfter.ActiveLetters) != 1 || socAfter.ActiveLetters[0].ID != "l_career" {
			t.Fatalf("expected academic letter consumed and career letter kept, got %+v", socAfter.ActiveLetters)
		}
	})

	t.Run("child_school_guards_campaigns_and_job_search_filter", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45242, 34, 2_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

		// SetChildSchool guards: non-child, dead child, adult child, then valid minor child plan switch.
		stranger := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:stranger", Alive: true})
		_ = kernel.SetComponent(stranger, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 10})
		deadChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:dead_ch", Alive: false})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadChild.ID, Kind: kernel.RelChild, Strength: 80})
		adultChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ad_ch", Alive: true})
		_ = kernel.SetComponent(adultChild, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 20})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultChild.ID, Kind: kernel.RelChild, Strength: 80})
		minorChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:min_ch", Alive: true})
		_ = kernel.SetComponent(minorChild, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 9, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: minorChild.ID, Kind: kernel.RelChild, Strength: 85})

		for _, badID := range []kernel.EntityID{stranger.ID, deadChild.ID, adultChild.ID} {
			raw, _ := MarshalPayload(SetChildSchoolPayload{ChildID: badID, Plan: modern.ChildSchoolPrivate})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetChildSchool, Payload: raw}); err == nil {
				t.Fatalf("expected SetChildSchool error for entity %d", badID)
			}
		}
		rawPriv, _ := MarshalPayload(SetChildSchoolPayload{ChildID: minorChild.ID, Plan: modern.ChildSchoolPrivate})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetChildSchool, Payload: rawPriv}); err != nil {
			t.Fatalf("SetChildSchool private failed: %v", err)
		}
		rawTut, _ := MarshalPayload(SetChildSchoolPayload{ChildID: minorChild.ID, Plan: modern.ChildSchoolTutored})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetChildSchool, Payload: rawTut}); err != nil {
			t.Fatalf("SetChildSchool switch to tutored failed: %v", err)
		}

		// RunCampaign venture_pitch during bankruptcy must fail; then succeed with pinned opps preserved & truncation to 4.
		pc.BankruptUntilTick = ws.Clock.Tick + 24
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawVent, _ := MarshalPayload(RunCampaignPayload{Kind: "venture_pitch"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRunCampaign, Payload: rawVent}); err == nil {
			t.Fatal("expected venture_pitch blocked during bankruptcy")
		}
		pc.BankruptUntilTick = 0
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		ws.Opportunities = []kernel.Opportunity{
			{ID: "pin_1", Kind: "job_offer", Pinned: true, ExpiresAt: ws.Clock.Tick + 10},
			{ID: "pin_2", Kind: "job_offer", Pinned: true, ExpiresAt: ws.Clock.Tick + 10},
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRunCampaign, Payload: rawVent}); err != nil {
			t.Fatalf("RunCampaign venture_pitch failed: %v", err)
		}
		if len(ws.Opportunities) > 4 {
			t.Fatalf("expected opportunities capped at 4, got %d", len(ws.Opportunities))
		}

		// ToggleJobSearch: invalid target_branch + filter change while already active.
		rawBadBr, _ := MarshalPayload(ToggleJobSearchPayload{Active: true, TargetBranch: "bogus_branch"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleJobSearch, Payload: rawBadBr}); err == nil {
			t.Fatal("expected invalid target_branch rejection")
		}
		rawOn, _ := MarshalPayload(ToggleJobSearchPayload{Active: true, TargetTrack: "tech", TargetBranch: "ic"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleJobSearch, Payload: rawOn}); err != nil {
			t.Fatalf("ToggleJobSearch enable failed: %v", err)
		}
		rawFilt, _ := MarshalPayload(ToggleJobSearchPayload{Active: true, TargetTrack: "finance", TargetBranch: "management", RemotePref: modern.RemoteGlobal})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleJobSearch, Payload: rawFilt}); err != nil {
			t.Fatalf("ToggleJobSearch filter update failed: %v", err)
		}
	})
}
