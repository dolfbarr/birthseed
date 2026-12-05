package sim_test

import (
	"bytes"
	"math"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestV0102SideHustlesBuyItemDuplicateResignGateAndRSULifecycle(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(920, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       18,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)

	// 1. Toggle side hustle: Preview is read-only & applies gig_delivery (+14 BW), then stops cleanly.
	rawGig, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleGigDelivery})
	beforeSnap, _ := eng.EncodeSnapshot()
	prevGig := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rawGig})
	if !prevGig.Valid || len(prevGig.GuaranteedDeltas) != 2 {
		t.Fatalf("expected valid toggle_side_hustle preview with 2 deltas, got %+v", prevGig)
	}
	afterSnap, _ := eng.EncodeSnapshot()
	if !bytes.Equal(beforeSnap, afterSnap) {
		t.Fatal("Preview(toggle_side_hustle) mutated state or RNG")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rawGig}); err != nil {
		t.Fatalf("Apply(toggle_side_hustle): %v", err)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.ActiveSideHustle != modern.SideHustleGigDelivery || pc.BandwidthUsed < 14 {
		t.Fatalf("expected active gig_delivery +14 BW, got hustle=%q bw=%d", pc.ActiveSideHustle, pc.BandwidthUsed)
	}

	rawStop, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: ""})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rawStop}); err != nil {
		t.Fatalf("stop side hustle: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.ActiveSideHustle != "" {
		t.Fatalf("expected side hustle stopped, got %q", pc.ActiveSideHustle)
	}

	// Adult cannot select teen_part_time; consulting requires MinEdu 55.
	rawTeen, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleTeenPartTime})
	if prevTeen := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rawTeen}); prevTeen.Valid {
		t.Fatal("expected adult blocked from teen_part_time")
	}
	actor.BaseStats["core:stat:education"] = 30
	rawConsult, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleFreelanceConsulting})
	if prevConsult := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rawConsult}); prevConsult.Valid {
		t.Fatal("expected freelance_consulting blocked below edu 55")
	}
	actor.BaseStats["core:stat:education"] = 80

	// 2. Duplicate non-credential buy_item is blocked (E7 fix).
	rawLaptop, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLaptop}); err != nil {
		t.Fatalf("first used_laptop buy: %v", err)
	}
	if prevDup := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLaptop}); prevDup.Valid {
		t.Fatal("expected duplicate used_laptop purchase blocked")
	}

	// 3. Hire into R3 equity-eligible tech role -> RSU VestingSchedule granted, 12m cliff vests net shares,
	//    short-tenure / low-stress resign_job grants 0 stress relief and forfeits unvested RSUs.
	var nycID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:nyc" {
			nycID = cid
			break
		}
	}
	grantDegreeForTest(eng, modern.DegreeBachelors, "cs_ict", "USA")
	if !hireViaInterviewLoop(t, eng, "software_engineer", nycID, modern.RemoteOnsite) {
		t.Fatal("expected software_engineer hire via interview loop")
	}
	var sched *kernel.VestingSchedule
	for i := range ws.Contracts.Vesting {
		if ws.Contracts.Vesting[i].Recipient == actorID && ws.Contracts.Vesting[i].Active {
			sched = &ws.Contracts.Vesting[i]
			break
		}
	}
	if sched == nil || sched.TotalUnits <= 0 {
		t.Fatalf("expected active RSU VestingSchedule on R3 tech hire, got %+v", ws.Contracts.Vesting)
	}

	// Early resign (Tenure < 6 & Stress < 40) yields 0 stress relief and forfeits active RSUs.
	actor.BaseStats["core:stat:stress"] = 25
	stressBefore := actor.BaseStats["core:stat:stress"]
	resPlan, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResignJob})
	if err != nil {
		t.Fatalf("resign_job: %v", err)
	}
	if len(resPlan.GuaranteedDeltas) < 2 {
		t.Fatalf("expected >= 2 deltas in resign_job plan, got %+v", resPlan.GuaranteedDeltas)
	}
	if actor.BaseStats["core:stat:stress"] < stressBefore {
		t.Fatalf("expected zero stress relief on short-tenure/low-stress resign, before=%.1f after=%.1f",
			stressBefore, actor.BaseStats["core:stat:stress"])
	}
	if sched.Active {
		t.Fatal("expected unvested RSU forfeited upon voluntary resignation")
	}

	// Re-hire into R4 senior role, advance 12 months past cliff, verify net equity shares vested & conservation holds.
	if !hireViaInterviewLoop(t, eng, "senior_software_engineer", nycID, modern.RemoteOnsite) {
		t.Fatal("expected senior_software_engineer hire")
	}
	var activeSched *kernel.VestingSchedule
	for i := range ws.Contracts.Vesting {
		if ws.Contracts.Vesting[i].Recipient == actorID && ws.Contracts.Vesting[i].Active {
			activeSched = &ws.Contracts.Vesting[i]
		}
	}
	if activeSched == nil {
		t.Fatal("expected new active RSU schedule on R4 hire")
	}
	mktID := activeSched.TargetEntityID
	for step := 0; step < 13; step++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("rsu vest step %d: %v", step, err)
		}
	}
	edges := ws.Graph.FindBetween(actorID, mktID, kernel.RelOwns)
	if len(edges) == 0 || int64(math.Round(ws.Graph.Get(edges[0]).Meta["qty_millis"])) <= 0 {
		t.Fatalf("expected vested net RSU shares owned after 12m cliff, edges=%+v", edges)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation after RSU vesting: %v", err)
	}
}
