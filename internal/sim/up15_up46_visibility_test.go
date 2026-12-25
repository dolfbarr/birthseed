package sim

import (
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestUP15UP46QueryUIVisibilityTransitions(t *testing.T) {
	t.Parallel()

	opts := DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.StartingAge = 0
	opts.StartingCashUSD = 0

	eng, err := NewPlayableModernEngine(15046, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	setAge := func(age int) {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.AgeYears = age
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}

	// 1. Newborn (age 0) sees zero gated/adult panels.
	v0 := eng.QueryUIVisibilityWithSeen("", nil)
	if v0.IsAdult || v0.ShowFinanceSidebar || v0.ShowUniversity || v0.ShowDating ||
		v0.ShowParenting || v0.ShowElderCare || v0.ShowSecrets || v0.ShowHomestead ||
		v0.ShowJointBudget || v0.ShowTotalDebt {
		t.Fatalf("newborn leaked gated visibility flags: %+v", v0)
	}
	if len(v0.UnlockedPanels) != 0 {
		t.Fatalf("expected newborn unlocked=0, got %v", v0.UnlockedPanels)
	}

	// 2. Turning 14 unlocks life.career & money.* as NewUnlocks.
	setAge(14)
	v14 := eng.QueryUIVisibilityWithSeen("", v0.UnlockedPanels)
	for _, want := range []string{PanelLifeCareer, PanelMoney, PanelMoneyCashflow, PanelMoneyBalance} {
		if !slices.Contains(v14.NewUnlocks, want) {
			t.Fatalf("expected age 14 NewUnlocks to contain %q, got %v", want, v14.NewUnlocks)
		}
	}
	if !v14.ShowFinanceSidebar || v14.IsAdult {
		t.Fatalf("expected age 14 ShowFinanceSidebar=true IsAdult=false, got %+v", v14)
	}

	// 3. Turning 16 unlocks life.education.university & people.items.
	setAge(16)
	v16 := eng.QueryUIVisibilityWithSeen("", v14.UnlockedPanels)
	for _, want := range []string{PanelLifeEducationUniversity, PanelPeopleItems} {
		if !slices.Contains(v16.NewUnlocks, want) {
			t.Fatalf("expected age 16 NewUnlocks to contain %q, got %v", want, v16.NewUnlocks)
		}
	}

	// 4. Turning 18 unlocks adult panels (classroom filter hides people.crime).
	setAge(18)
	v18Class := eng.QueryUIVisibilityWithSeen("classroom", v16.UnlockedPanels)
	if slices.Contains(v18Class.UnlockedPanels, PanelPeopleCrime) {
		t.Fatalf("classroom content filter must hide people.crime")
	}
	v18 := eng.QueryUIVisibilityWithSeen("", v16.UnlockedPanels)
	for _, want := range []string{
		PanelLifeHealthAdult, PanelLifeHousing, PanelMoneyMarkets,
		PanelMoneyBusinesses, PanelWorldMobility, PanelWorldGeo,
		PanelPeopleSocialDating, PanelPeopleKinshipParenting,
		PanelPeopleCrime, PanelPeopleCivic, PanelPeopleLegacyEstate,
		PanelPeopleLegacyRetirement,
	} {
		if !slices.Contains(v18.NewUnlocks, want) {
			t.Fatalf("expected age 18 NewUnlocks to contain %q, got %v", want, v18.NewUnlocks)
		}
	}

	// 5. Parent turning 65 unlocks people.kinship.elder_care.
	parentEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parentEnt, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 65})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parentEnt.ID, Kind: kernel.RelParent, Strength: 0.8})
	vElder := eng.QueryUIVisibilityWithSeen("", v18.UnlockedPanels)
	if !vElder.ShowElderCare || !slices.Contains(vElder.NewUnlocks, PanelPeopleKinshipElderCare) {
		t.Fatalf("expected parent turning 65 to trigger elder_care unlock, got %+v", vElder)
	}

	// 6. Getting first secret unlocks people.secrets with SecretsCount >= 1.
	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, eng.Components)
	sc.Secrets = append(sc.Secrets, modern.SecretRecord{
		ID:        "sec-1",
		SubjectID: actor.ID,
		Category:  "finance",
		Kind:      "offshore_account",
		Severity:  55,
	})
	_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, sc)
	vSec := eng.QueryUIVisibilityWithSeen("", vElder.UnlockedPanels)
	if !vSec.ShowSecrets || vSec.SecretsCount < 1 || !slices.Contains(vSec.NewUnlocks, PanelPeopleSecrets) {
		t.Fatalf("expected first secret to unlock people.secrets, got %+v", vSec)
	}

	// 7. Owning eligible land unlocks life.housing.homestead.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	landEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(landEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID:        pc.ResidenceCityID,
		PropertyClass: modern.PropClassLandAgri,
		PropertyTier:  modern.TierSuburban,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: landEnt.ID, Kind: kernel.RelOwns, Strength: 1.0})
	vLand := eng.QueryUIVisibilityWithSeen("", vSec.UnlockedPanels)
	if !vLand.ShowHomestead || !slices.Contains(vLand.NewUnlocks, PanelLifeHousingHomestead) {
		t.Fatalf("expected owning land to unlock homestead, got %+v", vLand)
	}

	// 8. Partnering unlocks people.social.joint_budget.
	partnerEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partnerEnt, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 20})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partnerEnt.ID, Kind: kernel.RelPartner, Strength: 0.8})
	vPart := eng.QueryUIVisibilityWithSeen("", vLand.UnlockedPanels)
	if !vPart.ShowJointBudget || !slices.Contains(vPart.NewUnlocks, PanelPeopleSocialJointBudget) {
		t.Fatalf("expected partnering to unlock joint_budget, got %+v", vPart)
	}

	// 9. Crossing $2.5M Family Office threshold unlocks money.fo.
	var hhPoolID kernel.EntityID
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); okC {
			hhPoolID = cc.HouseholdPoolID
		}
	}
	_ = ws.Ledger.Transfer(ws.Clock.Tick, hhPoolID, actor.ID, kernel.ReserveCurrency, 300_000_000, "test_fo_threshold", true)
	vFO := eng.QueryUIVisibilityWithSeen("", vPart.UnlockedPanels)
	if !slices.Contains(vFO.NewUnlocks, PanelMoneyFO) {
		t.Fatalf("expected crossing $2.5M to unlock money.fo, got %+v", vFO)
	}
}
