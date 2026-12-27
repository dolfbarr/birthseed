package sim

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave4MigrationAndMigrationV140(t *testing.T) {
	t.Parallel()

	t.Run("migration_core_visas_naturalization_ict_and_subsidiary", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45701, 34, 40_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. resolveAndPromoteCountryCity: SimLOD promotion + unknown ISO fallback!
		if cID, cityID, ok := eng.resolveAndPromoteCountryCity(ws, "FRA"); !ok || cID == 0 || cityID == 0 {
			t.Fatalf("expected FRA promoted via resolveAndPromoteCountryCity, got c=%d city=%d ok=%v", cID, cityID, ok)
		}
		if _, _, ok := eng.resolveAndPromoteCountryCity(ws, "ZZZ"); ok {
			t.Fatal("expected false for unknown ISO ZZZ")
		}

		// 2. inferVisaQualAndSector: CareerHistory PeakRung>=4 -> 3; legacy pc.Degrees -> 1!
		pcTier := pc
		pcTier.CareerHistory = []modern.TrackExperience{{TrackID: "tech", PeakRung: 5}}
		if qt, _, _, _, _ := inferVisaQualAndSector(pcTier, modern.CareerComponent{}, 50, "DEU"); qt != 3 {
			t.Fatalf("expected qualTier 3 for PeakRung 5, got %d", qt)
		}
		pcLegDeg := modern.PersonComponent{Degrees: []string{modern.DegreeBachelors}}
		if qt, _, _, _, _ := inferVisaQualAndSector(pcLegDeg, modern.CareerComponent{}, 50, "DEU"); qt < 1 {
			t.Fatalf("expected qualTier >= 1 for legacy Degrees, got %d", qt)
		}

		// 3. ApplyVisa branches:
		//    - Bilateral barrier & scar delta
		//    - Active career income + profitable business + >6m income window + DNV !meetsFin
		//    - US citizen spouse (hasUSSpouse)
		//    - Unstable target (Stability < 45)
		//    - Ancestry repatriation already held (Completed)
		//    - Execute with AccompanyFamily=true (engaged partner, divorced skipped, minor child vs adult child!) & onsite job severed!
		spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:m_sp", Alive: true})
		_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 32, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
			CitizenshipCountryID: pc.ResidenceCountryID, CitizenshipISO3s: []string{"USA"},
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelPartner, Strength: 0.9, Tags: []string{modern.StageEngaged}, Symmetric: true})

		exSp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:m_ex", Alive: true})
		_ = kernel.SetComponent(exSp, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: pc.ResidenceCountryID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: exSp.ID, Kind: kernel.RelSpouse, Strength: 0.1, Tags: []string{modern.StageDivorced}, Symmetric: true})

		minorCh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:m_ch1", Alive: true})
		_ = kernel.SetComponent(minorCh, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 8, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: minorCh.ID, Kind: kernel.RelChild})

		adultCh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:m_ch2", Alive: true})
		_ = kernel.SetComponent(adultCh, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 24, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultCh.ID, Kind: kernel.RelChild})

		// Profitable business (KindBusiness) + active onsite job + >6m trailing EBITDA!
		empFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:m_emp", Alive: true})
		_ = kernel.SetComponent(empFirm, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, SectorID: "tech",
			MonthlyRevenue: 2_000_000, MonthlyPayroll: 500_000,
			TrailingEBITDA: []kernel.Amount{800_000, 800_000, 800_000, 800_000, 800_000, 800_000, 800_000, 800_000},
		})
		empFirm2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:m_emp2", Alive: true})
		_ = kernel.SetComponent(empFirm2, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, SectorID: "finance",
			MonthlyRevenue: 2_000_000, MonthlyPayroll: 500_000,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: empFirm.ID, Kind: kernel.RelOwns})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: empFirm2.ID, Kind: kernel.RelOwns})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: empFirm.ID, Kind: kernel.RelEmployedBy})
		for cid := range eng.Bundle.Careers {
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
				CareerDefID: cid, EmployerID: empFirm.ID, Currency: cc.Currency, MonthlySalary: 900_000, RemoteTier: modern.RemoteOnsite,
			})
			break
		}

		pc.ActiveVisas = append(pc.ActiveVisas, modern.VisaRecord{CountryISO3: "FRA", Kind: modern.VisaAncestryRepatriation})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Already held ancestry repatriation -> ActionStatusCompleted.
		rawAnc, _ := MarshalPayload(ApplyVisaPayload{TargetISO3: "FRA", Kind: modern.VisaAncestryRepatriation})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdApplyVisa, Payload: rawAnc}); err == nil {
			t.Fatal("expected already-held ancestry repatriation block")
		}

		// Golden Visa with AccompanyFamily=true on PAN (instant PR -> VisaPermanentRes!) + GRC!
		for _, iso := range []string{"PAN", "GRC"} {
			rawGV, _ := MarshalPayload(ApplyVisaPayload{TargetISO3: iso, Kind: modern.VisaInvestor, AccompanyFamily: true})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplyVisa, Payload: rawGV})
		}

		// DNV with AccompanyFamily=true on HRV and PRT (exercises DNV income window + profitable business + family)!
		for _, iso := range []string{"HRV", "PRT"} {
			rawDNV, _ := MarshalPayload(ApplyVisaPayload{TargetISO3: iso, Kind: modern.VisaDigitalNomad, AccompanyFamily: true})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplyVisa, Payload: rawDNV})
		}

		// Bilateral scar delta on ApplyVisa + unstable target check.
		var deuID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if c2, ok, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry); ok && c2.ISO3 == "DEU" {
				deuID = cid
				break
			}
		}
		if deuID != 0 {
			ws.Graph.Add(kernel.Relation{From: pc.CitizenshipCountryID, To: deuID, Kind: kernel.RelHistoricalScar, Strength: -0.45, Symmetric: true})
			rawDE, _ := MarshalPayload(ApplyVisaPayload{TargetISO3: "DEU", Kind: modern.VisaSkilledWork, AccompanyFamily: true})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplyVisa, Payload: rawDE})
		}

		// TakeLanguageCourse: fill MaxActiveLanguageCourses -> blocked!
		pcL, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcL.ActiveLanguageCourses = []string{"fr", "de", "ja", "es"}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcL)
		rawLang, _ := MarshalPayload(TakeLanguageCoursePayload{LanguageID: "zh"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTakeLanguageCourse, Payload: rawLang}); err == nil {
			t.Fatal("expected max active language courses block")
		}

		// ApplyNaturalization: >48 rune AdoptedGivenEN/RU truncation, dual citizenship partial renunciation, bilateral fast-track (BRA->PRT / ARG->ESP), and denied loop!
		pcN, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcN.CitizenshipISO3s = []string{"USA", "BRA"}
		pcN.ResidencyMonths = 120
		pcN.LanguageFluencies = map[string]float64{"pt": 90, "ja": 90, "de": 90, "en": 100}
		if prtID, prtCity, ok := eng.resolveAndPromoteCountryCity(ws, "PRT"); ok {
			pcN.ResidenceCountryID = prtID
			pcN.ResidenceCityID = prtCity
			pcN.ActiveVisas = append(pcN.ActiveVisas, modern.VisaRecord{CountryISO3: "PRT", Kind: modern.VisaPermanentRes})
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcN)
			rawNatLong, _ := MarshalPayload(ApplyNaturalizationPayload{
				TargetISO3:          "PRT",
				AdoptLocalGivenName: true,
				AdoptedGivenEN:      strings.Repeat("X", 60),
				AdoptedGivenRU:      strings.Repeat("Я", 60),
			})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplyNaturalization, Payload: rawNatLong})
		}

		// RequestICT: GlobalCityID matching active city, Bundle.LookupMNC footprint, Execute spawning NEW sister firm!
		var mncID string
		for id := range eng.Bundle.MNCs {
			mncID = id
			break
		}
		if mncID != "" {
			empFC, _, _ := kernel.GetComponent[modern.FirmComponent](empFirm, eng.Components, modern.CompFirm)
			empFC.MNCGroupID = mncID
			empFC.MNCFootprintISO3s = nil // forces LookupMNC fallback!
			_ = kernel.SetComponent(empFirm, eng.Components, modern.CompFirm, empFC)
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: empFirm.ID, Kind: kernel.RelEmployedBy})
			for cid := range eng.Bundle.Careers {
				_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
					CareerDefID: cid, EmployerID: empFirm.ID, Currency: cc.Currency, MonthlySalary: 900_000, TenureMonths: 24, Rung: 3,
				})
				break
			}
			// Find a footprint country different from current residence and try ICT across ticks (covers both denied & sister spawn)!
			if mdef, okM := eng.Bundle.LookupMNC(mncID); okM {
				for _, fpISO := range mdef.FootprintISO3s {
					if fpISO != "PRT" {
						if _, tgtCityID, okC := eng.resolveAndPromoteCountryCity(ws, fpISO); okC {
							cEnt := ws.Entities.Get(tgtCityID)
							for i := 0; i < 6; i++ {
								ws.Clock.Tick = kernel.Tick(50 + i*15)
								pcReset, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
								pcReset.ICTCoolingOff = nil
								_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcReset)
								rawICT, _ := MarshalPayload(RequestICTPayload{GlobalCityID: cEnt.DefID, AccompanyFamily: true})
								_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdRequestICT, Payload: rawICT})
							}
							break
						}
					}
				}
			}
		}

		// OpenForeignSubsidiary: inactive biz, non-owned biz, insufficient cash, post-Plan seed drain (refunds setup fee & marks subEnt dead)!
		deadBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:dead_sub", Alive: false})
		rawBadSub1, _ := MarshalPayload(OpenForeignSubsidiaryPayload{BusinessID: deadBiz.ID, TargetISO3: "DEU"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOpenForeignSubsidiary, Payload: rawBadSub1}); err == nil {
			t.Fatal("expected inactive business error on OpenForeignSubsidiary")
		}
		npcBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:npc_sub", Alive: true})
		_ = kernel.SetComponent(npcBiz, eng.Components, modern.CompFirm, modern.FirmComponent{CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: false})
		rawBadSub2, _ := MarshalPayload(OpenForeignSubsidiaryPayload{BusinessID: npcBiz.ID, TargetISO3: "DEU"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOpenForeignSubsidiary, Payload: rawBadSub2}); err == nil {
			t.Fatal("expected non-player-owned business error on OpenForeignSubsidiary")
		}
		// Valid scaled player business -> Plan -> drain cash to just above setupFee so seed fails & refunds setupFee (3159-3163)!
		ownBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:own_sub", Alive: true})
		_ = kernel.SetComponent(ownBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true,
			Headcount: 35, MonthlyRevenue: 5_000_000, MNCFootprintISO3s: []string{cc.ISO3},
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: ownBiz.ID, Kind: kernel.RelOwns})
		rawSubOK, _ := MarshalPayload(OpenForeignSubsidiaryPayload{BusinessID: ownBiz.ID, TargetISO3: "DEU"})
		if hSub, okH := eng.handlers[CmdOpenForeignSubsidiary]; okH {
			if planSub, errP := hSub.Plan(ws, rawSubOK); errP == nil {
				wsDrain := v450CloneWorldState(t, eng)
				for _, rccy := range []kernel.ResourceID{cc.Currency, "usd", "eur"} {
					if b := wsDrain.Ledger.Balance(actor.ID, rccy); b > 0 {
						_ = wsDrain.Ledger.Transfer(wsDrain.Clock.Tick, actor.ID, cc.HouseholdPoolID, rccy, b, "test:drain_sub", false)
					}
				}
				ctxDrain := &kernel.TickContext{State: wsDrain, Components: eng.Components, Bus: eng.Bus}
				if errE := hSub.Execute(ctxDrain, planSub); errE == nil {
					t.Fatal("expected OpenForeignSubsidiary Execute failure after cash drain")
				}
			}
		}
	})

	t.Run("migration_v140_remittances_reunification_and_child_citizenship", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45702, 34, 15_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Find a foreign country entity for relative!
		var foreignCID, foreignCityID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if cid != pc.ResidenceCountryID {
				foreignCID = cid
				for _, ciID := range ws.Entities.ByKind(kernel.KindCity) {
					if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(ciID), eng.Components, modern.CompCity); ok && ci.CountryID == cid {
						foreignCityID = ciID
						break
					}
				}
				break
			}
		}

		// Stranger (not family) rejected by SetRemittance, SendRemittanceOneOff, SponsorFamilyReunification!
		stranger := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:rem_str", Alive: true})
		_ = kernel.SetComponent(stranger, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 50, ResidenceCountryID: foreignCID, ResidenceCityID: foreignCityID})
		for _, env := range []kernel.CommandEnvelope{
			{Type: CmdSetRemittance, Payload: mustJSON(SetRemittancePayload{RecipientID: stranger.ID, MonthlyAmount: 50_000})},
			{Type: CmdSendRemittanceOneOff, Payload: mustJSON(SendRemittanceOneOffPayload{RecipientID: stranger.ID, Amount: 50_000})},
			{Type: CmdSponsorRelativeVisa, Payload: mustJSON(SponsorRelativeVisaPayload{RelativeID: stranger.ID})},
		} {
			if _, err := eng.Apply(env); err == nil {
				t.Fatalf("expected non-family error on %s", env.Type)
			}
		}

		// Foreign parent -> test zero monthly_amount, insufficient funds, sanctions embargo, and valid remittance & reunification guards!
		parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:rem_par", Alive: true})
		_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 55, ResidenceCountryID: foreignCID, ResidenceCityID: foreignCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 70})
		ws.Graph.Add(kernel.Relation{From: parent.ID, To: actor.ID, Kind: kernel.RelChild, Strength: 70})

		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetRemittance, Payload: mustJSON(SetRemittancePayload{RecipientID: parent.ID, MonthlyAmount: 0})}); err == nil {
			t.Fatal("expected monthly_amount > 0 error")
		}
		// Sanctions embargo between residence & foreignCID blocks remittances & reunification!
		sancRel := ws.Graph.Add(kernel.Relation{From: pc.ResidenceCountryID, To: foreignCID, Kind: kernel.RelSanctions, Strength: 0.95, Symmetric: true})
		for _, env := range []kernel.CommandEnvelope{
			{Type: CmdSetRemittance, Payload: mustJSON(SetRemittancePayload{RecipientID: parent.ID, MonthlyAmount: 50_000})},
			{Type: CmdSendRemittanceOneOff, Payload: mustJSON(SendRemittanceOneOffPayload{RecipientID: parent.ID, Amount: 50_000})},
			{Type: CmdSponsorRelativeVisa, Payload: mustJSON(SponsorRelativeVisaPayload{RelativeID: parent.ID})},
		} {
			if _, err := eng.Apply(env); err == nil {
				t.Fatalf("expected sanctions embargo block on %s", env.Type)
			}
		}
		ws.Graph.Remove(sancRel.ID)

		// One-off remittance succeeds (and covers edge.Meta == nil init!).
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSendRemittanceOneOff, Payload: mustJSON(SendRemittanceOneOffPayload{RecipientID: parent.ID, Amount: 50_000})}); err != nil {
			t.Fatalf("SendRemittanceOneOff failed: %v", err)
		}
		// One-off remittance with amount > balance -> insufficient_funds!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSendRemittanceOneOff, Payload: mustJSON(SendRemittanceOneOffPayload{RecipientID: parent.ID, Amount: 999_999_999_00})}); err == nil {
			t.Fatal("expected insufficient_funds on huge SendRemittanceOneOff")
		}

		// Reunification guards: already in country, active queued count, parent age 65+, status ineligible, income floor!
		localPar := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:rem_loc", Alive: true})
		_ = kernel.SetComponent(localPar, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 70, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: localPar.ID, Kind: kernel.RelParent})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSponsorRelativeVisa, Payload: mustJSON(SponsorRelativeVisaPayload{RelativeID: localPar.ID})}); err == nil {
			t.Fatal("expected already_in_country block on reunification")
		}
		// Remove citizenship -> status ineligible!
		pcNoCit := pc
		pcNoCit.CitizenshipISO3s = []string{"ZZZ"}
		pcNoCit.CitizenshipCountryID = 0
		pcNoCit.ActiveVisas = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNoCit)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSponsorRelativeVisa, Payload: mustJSON(SponsorRelativeVisaPayload{RelativeID: parent.ID})}); err == nil {
			t.Fatal("expected status_ineligible block on reunification")
		}
		// Restore citizenship + add queued sponsorship + active career -> run valid SponsorRelativeVisa!
		pc.SponsoredRelatives = []modern.SponsorshipRecord{{RelativeID: 999, Status: modern.SponsorshipStatusQueued}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		for cid := range eng.Bundle.Careers {
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{CareerDefID: cid, EmployerID: 1, Currency: cc.Currency, MonthlySalary: 900_000})
			break
		}
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdSponsorRelativeVisa, Payload: mustJSON(SponsorRelativeVisaPayload{RelativeID: parent.ID})})

		// SetChildHeritagePlan: adult child blocked!
		adultChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:reg_adult", Alive: true})
		_ = kernel.SetComponent(adultChild, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 22, ResidenceCountryID: foreignCID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultChild.ID, Kind: kernel.RelChild})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetChildHeritagePlan, Payload: mustJSON(SetChildHeritagePlanPayload{ChildID: adultChild.ID, Plan: "bilingual_immersion"})}); err == nil {
			t.Fatal("expected child_not_minor block on SetChildHeritagePlan")
		}
	})
}
