package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV132FertilityDeliveryAndIVFCurves(t *testing.T) {
	t.Parallel()

	if p := modern.MonthlyTTCConceptionProb(25, 90, 20); p != 0.22 {
		t.Fatalf("expected 0.22 peak TTC prob at 25, got %.4f", p)
	}
	if p := modern.MonthlyTTCConceptionProb(46, 90, 20); p != 0.01 {
		t.Fatalf("expected 0.01 TTC prob at 46, got %.4f", p)
	}
	if p := modern.MonthlyTTCConceptionProb(49, 90, 20); p != 0 {
		t.Fatalf("expected 0 TTC prob at 49, got %.4f", p)
	}
	if pStressed := modern.MonthlyTTCConceptionProb(25, 45, 85); pStressed >= 0.15 {
		t.Fatalf("expected stressed/unhealthy 0.65x TTC penalty, got %.4f", pStressed)
	}

	raw32 := modern.DeliveryComplicationProb(32, false, modern.PrenatalPrepNone)
	prep32 := modern.DeliveryComplicationProb(32, false, modern.PrenatalPrepComprehensive)
	raw42 := modern.DeliveryComplicationProb(42, false, modern.PrenatalPrepNone)
	twin45 := modern.DeliveryComplicationProb(45, true, modern.PrenatalPrepStandard)
	if raw32 < 0.03 || raw32 > 0.08 || prep32 >= raw32 || raw42 <= raw32 || twin45 <= raw42 {
		t.Fatalf("unexpected smooth delivery complication curve: raw32=%.3f prep32=%.3f raw42=%.3f twin45=%.3f", raw32, prep32, raw42, twin45)
	}

	ivf30 := modern.IVFCycleSuccessProb(30, false, 90, 20)
	ivf37 := modern.IVFCycleSuccessProb(37, false, 90, 20)
	ivf42 := modern.IVFCycleSuccessProb(42, false, 90, 20)
	ivf46Poor := modern.IVFCycleSuccessProb(46, false, 40, 85)
	if ivf30 < 0.44 || ivf30 > 0.52 || modern.IVFCycleSuccessProb(46, true, 90, 20) != 0.45 {
		t.Fatalf("expected smooth SART/ASRM IVF cycle probabilities, got ivf30=%.3f", ivf30)
	}
	if !(ivf30 > ivf37 && ivf37 > ivf42 && ivf42 > ivf46Poor && ivf46Poor < 0.12) {
		t.Fatalf("unexpected monotonic IVF age/health decay: %.3f > %.3f > %.3f > %.3f", ivf30, ivf37, ivf42, ivf46Poor)
	}
	if modern.IVFCycleSuccessProb(19, false, 90, 20) != 0 {
		t.Fatal("expected underage IVF egg age guard = 0")
	}
	if modern.IVFSubsidyOOPMult("ISR") != 0.40 || modern.IVFSubsidyOOPMult("DEU") != 0.60 || modern.IVFSubsidyOOPMult("USA") != 1.00 {
		t.Fatal("unexpected IVF subsidy multipliers")
	}
}

func TestV132CanCarryIVFAndLawGatesAllCountries(t *testing.T) {
	t.Parallel()

	female := modern.PersonComponent{AgeYears: 34, BiologicalSex: modern.BioSexFemale}
	if ok, _ := modern.CanCarryIVF(female, true, 20, false); !ok {
		t.Fatal("expected fertile adult female eligible for IVF")
	}
	if ok, r := modern.CanCarryIVF(female, false, 20, false); ok || r != "not_alive" {
		t.Fatalf("expected dead guard, got ok=%v r=%s", ok, r)
	}
	young := female
	young.AgeYears = 19
	if ok, r := modern.CanCarryIVF(young, true, 20, false); ok || r != "underage" {
		t.Fatalf("expected <20 IVF underage guard, got ok=%v r=%s", ok, r)
	}
	old := female
	old.AgeYears = 49
	if ok, r := modern.CanCarryIVF(old, true, 20, false); ok || r != "age_limit" {
		t.Fatalf("expected >48 IVF age guard, got ok=%v r=%s", ok, r)
	}
	male := modern.PersonComponent{AgeYears: 34, BiologicalSex: modern.BioSexMale}
	if ok, r := modern.CanCarryIVF(male, true, 20, false); ok || r != "biological_sex" {
		t.Fatalf("expected BioSexMale guard on IVF carrier, got ok=%v r=%s", ok, r)
	}
	trans := female
	trans.TransitionState = modern.TransitionMedical
	if ok, r := modern.CanCarryIVF(trans, true, 20, false); ok || r != "medical_transition" {
		t.Fatalf("expected TransitionMedical without preservation/donor blocked, got ok=%v r=%s", ok, r)
	}
	trans.FertilityPreserved = true
	if ok, _ := modern.CanCarryIVF(trans, true, 20, false); !ok {
		t.Fatal("expected FertilityPreserved to unlock IVF carriage")
	}
	trans.FertilityPreserved = false
	if ok, _ := modern.CanCarryIVF(trans, true, 20, true); !ok {
		t.Fatal("expected DonorEgg to unlock IVF carriage")
	}
	preg := female
	preg.PregnancyMonthsLeft = 4
	if ok, r := modern.CanCarryIVF(preg, true, 20, false); ok || r != "already_pregnant" {
		t.Fatalf("expected active pregnancy concurrency lock, got ok=%v r=%s", ok, r)
	}
	pp := female
	pp.PostpartumCooldownUntilTick = kernel.Tick(25)
	if ok, r := modern.CanCarryIVF(pp, true, 22, false); ok || r != "postpartum_cooldown" {
		t.Fatalf("expected 3m postpartum cooldown lock, got ok=%v r=%s", ok, r)
	}

	if ok, _ := modern.CanAccessIVF("DEU", true, false, true); !ok {
		t.Fatal("expected DEU same-sex IVF permitted")
	}
	if ok, key := modern.CanAccessIVF("ITA", true, false, false); ok || key != "modern.err.ivf_same_sex_barred" {
		t.Fatalf("expected ITA same-sex IVF barred, got ok=%v key=%s", ok, key)
	}
	if ok, key := modern.CanAccessIVF("ECU", true, false, true); !ok {
		t.Fatalf("expected ECU equal-marriage SL IVF permitted, got ok=%v key=%s", ok, key)
	}
	if ok, key := modern.CanAccessIVF("NPL", true, false, true); !ok {
		t.Fatalf("expected NPL equal-marriage SL IVF permitted, got ok=%v key=%s", ok, key)
	}
	if ok, key := modern.CanAccessIVF("JPN", false, true, false); ok || key != "modern.err.ivf_married_required" {
		t.Fatalf("expected JPN single ART barred, got ok=%v key=%s", ok, key)
	}
	if ok, key := modern.CanAdoptChild("JPN", false, true); ok || key != "modern.err.adoption_married_required" {
		t.Fatalf("expected JPN single adoption barred, got ok=%v key=%s", ok, key)
	}
	if ok, key := modern.CanAdoptChild("RUS", true, false); ok || key != "modern.err.adoption_same_sex_barred" {
		t.Fatalf("expected RUS same-sex adoption barred, got ok=%v key=%s", ok, key)
	}

	for _, iso := range modern.AllIdentityFamilyLawISO3s() {
		for _, gest := range []bool{false, true} {
			fM, sM, pRatio := modern.ParentalLeavePolicyFor(iso, gest, 3)
			if fM <= 0 || sM <= 0 || pRatio < 0 || pRatio > 1 {
				t.Fatalf("invalid parental leave policy for %s gest=%v: (%d,%d,%.2f)", iso, gest, fM, sM, pRatio)
			}
		}
		mSurr, bpsSurr := modern.SurrogacyTerms(iso, false)
		if mSurr <= 0 || bpsSurr <= 0 {
			t.Fatalf("invalid surrogacy terms for %s", iso)
		}
	}
	if _, _, pUSA0 := modern.ParentalLeavePolicyFor("USA", false, 1); pUSA0 != 0 {
		t.Fatalf("expected USA unpaid leave for rung < 3, got %.2f", pUSA0)
	}
	if _, _, pUSA3 := modern.ParentalLeavePolicyFor("USA", true, 3); pUSA3 != 0.40 {
		t.Fatalf("expected USA rung>=3 partial leave 0.40, got %.2f", pUSA3)
	}
	if ok, _ := modern.CanAdoptChild("DEU", true, false); !ok {
		t.Fatal("expected DEU same-sex joint adoption allowed")
	}
	if ok, _ := modern.CanAdoptChild("USA", false, true); !ok {
		t.Fatal("expected USA single adult adoption allowed")
	}
	if ok, _ := modern.CanAccessIVF("FRA", false, true, false); !ok {
		t.Fatal("expected FRA single adult ART allowed")
	}
	if modern.DeliveryComplicationProb(41, false, modern.PrenatalPrepStandard) >= modern.DeliveryComplicationProb(41, false, modern.PrenatalPrepNone) {
		t.Fatal("expected standard prep to reduce age 40-44 delivery risk")
	}
	if m, bps := modern.SurrogacyTerms("DEU", true); m != 15 || bps != 180_000 {
		t.Fatalf("unexpected cross-border surrogacy terms: %d %d", m, bps)
	}
	for _, dom := range []bool{false, true} {
		for _, br := range []string{modern.AdoptBracketInfant, modern.AdoptBracketYoung, modern.AdoptBracketOlder} {
			mn, mx, bps := modern.AdoptionWaitlistRange(br, dom)
			if mn <= 0 || mx < mn || bps <= 0 {
				t.Fatalf("invalid adoption waitlist (%s intl=%v): %d %d %d", br, dom, mn, mx, bps)
			}
		}
	}

	// Verify OnParentalLeave pauses work stress in OngoingStressLoad cleanly.
	working := modern.OngoingStressLoad(modern.OngoingStressInput{
		AgeYears: 30, Employed: true, CareerRung: 5, SelfManagedBizCount: 1,
	})
	onLeave := modern.OngoingStressLoad(modern.OngoingStressInput{
		AgeYears: 30, Employed: true, CareerRung: 5, SelfManagedBizCount: 1, OnParentalLeave: true,
	})
	if onLeave.EffectiveTarget >= working.EffectiveTarget || onLeave.ConcurrentSwitchBW != 0 {
		t.Fatalf("expected OnParentalLeave to waive employed stress & switch BW: working=%+v leave=%+v", working, onLeave)
	}
}
