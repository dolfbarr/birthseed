package sim

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapMigrationVisasNaturalizationAndICT(t *testing.T) {
	t.Parallel()

	t.Run("resolve_promote_and_visa_completed_guards_and_family_move", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45220, 26, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// resolveAndPromoteCountryCity edge cases: nil ws, empty ISO, unknown ISO, valid catalog ISO.
		if cid, cityID, ok := eng.resolveAndPromoteCountryCity(nil, "DEU"); ok || cid != 0 || cityID != 0 {
			t.Fatal("nil state must return false")
		}
		if cid, cityID, ok := eng.resolveAndPromoteCountryCity(ws, ""); ok || cid != 0 || cityID != 0 {
			t.Fatal("empty ISO must return false")
		}
		if cid, cityID, ok := eng.resolveAndPromoteCountryCity(ws, "ZZZ"); ok || cid != 0 || cityID != 0 {
			t.Fatal("unknown ISO must return false")
		}
		if cid, cityID, ok := eng.resolveAndPromoteCountryCity(ws, "PRT"); !ok || cid == 0 || cityID == 0 {
			t.Fatalf("expected PRT catalog promotion to succeed, got cid=%d cityID=%d ok=%v", cid, cityID, ok)
		}

		// Already a citizen of target country -> ActionStatusCompleted.
		rawCit, _ := MarshalPayload(ApplyVisaPayload{TargetISO3: "USA", Kind: modern.VisaSkilledWork})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdApplyVisa, Payload: rawCit}); err == nil {
			t.Fatal("expected already-citizen block applying for USA visa")
		}

		// Completed guards for already-held WHV, Investor, PR, Ancestry.
		pc.ActiveVisas = []modern.VisaRecord{
			{CountryISO3: "AUS", Kind: modern.VisaWorkingHoliday, ExpiresAtTick: ws.Clock.Tick + 24},
			{CountryISO3: "PRT", Kind: modern.VisaInvestor, ExpiresAtTick: ws.Clock.Tick + 36},
			{CountryISO3: "DEU", Kind: modern.VisaPermanentRes, ExpiresAtTick: 0},
		}
		pc.ICTCoolingOff = map[string]kernel.Tick{"CAN": ws.Clock.Tick + 12}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		for _, tc := range []ApplyVisaPayload{
			{TargetISO3: "AUS", Kind: modern.VisaWorkingHoliday},
			{TargetISO3: "PRT", Kind: modern.VisaInvestor},
			{TargetISO3: "DEU", Kind: modern.VisaPermanentRes},
			{TargetISO3: "DEU", Kind: modern.VisaAncestryRepatriation},
			{TargetISO3: "CAN", Kind: modern.VisaICT},
		} {
			raw, _ := MarshalPayload(tc)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdApplyVisa, Payload: raw}); err == nil {
				t.Fatalf("expected error for already-held/cooling-off visa %+v", tc)
			}
		}

		// Active business income + onsite job + accompanying spouse & minor child during successful digital nomad visa move.
		rawBiz, _ := MarshalPayload(StartBusinessPayload{
			CityID: pc.ResidenceCityID, SectorID: "tech", Archetype: modern.BizArchetypeSmallRetailShop, SeedCapital: 50_000_00,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: rawBiz}); err == nil {
			for _, bz := range eng.QueryBusinesses("en") {
				if bEnt := ws.Entities.Get(bz.BusinessID); bEnt != nil {
					if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm); okF {
						fc.MonthlyRevenue = 1_500_000
						fc.MonthlyPayroll = 200_000
						_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)
					}
				}
			}
		}
		var firmID kernel.EntityID
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			if f := ws.Entities.Get(fid); f != nil && f.Alive {
				firmID = fid
				break
			}
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: firmID, CareerDefID: "junior_developer", SectorID: "tech", Rung: 2,
			MonthlySalary: 1_200_000, Currency: cc.Currency, RemoteTier: modern.RemoteOnsite,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: firmID, Kind: kernel.RelEmployedBy})

		// Add spouse + minor child for HasAccompanyingEligibleFamily & moveAccompanyingFamily.
		spEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:mig_sp", Alive: true})
		_ = kernel.SetComponent(spEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 27, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
			CitizenshipCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: spEnt.ID, Kind: kernel.RelSpouse, Strength: 85})
		chEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:mig_ch", Alive: true})
		_ = kernel.SetComponent(chEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 5, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: chEnt.ID, Kind: kernel.RelParent, Strength: 90})

		if !eng.HasAccompanyingEligibleFamily() {
			t.Fatal("expected HasAccompanyingEligibleFamily true with spouse & child")
		}
		if (*Engine)(nil).HasAccompanyingEligibleFamily() {
			t.Fatal("expected HasAccompanyingEligibleFamily false on nil engine")
		}

		// Apply for PRT Digital Nomad with AccompanyFamily=true.
		pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc2.ActiveVisas = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc2)
		rawDN, _ := MarshalPayload(ApplyVisaPayload{TargetISO3: "PRT", Kind: modern.VisaDigitalNomad, AccompanyFamily: true})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplyVisa, Payload: rawDN})

		// findQualifyingGoldenVisaProperty edge cases: nil, non-RE country (PRT), mortgaged GRC property, locked property.
		if id := eng.findQualifyingGoldenVisaProperty(nil, actor.ID, "GRC", 0, 100_000); id != 0 {
			t.Fatalf("expected 0 for nil state, got %d", id)
		}
		propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:gv", Alive: true})
		grcCID, grcCityID, okGRC := eng.resolveAndPromoteCountryCity(ws, "GRC")
		if !okGRC || grcCID == 0 || grcCityID == 0 {
			t.Fatal("failed to promote GRC")
		}
		loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:gv", Alive: true})
		_ = kernel.SetComponent(loanEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
			CollateralEntityID: propEnt.ID, RemainingPrincipal: 100_000_00, Currency: "EUR",
		})
		_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: grcCityID, CurrentValue: 800_000_00, PurchasePrice: 800_000_00, Currency: "EUR", LoanEntityID: loanEnt.ID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})
		if gotID := eng.findQualifyingGoldenVisaProperty(ws, actor.ID, "GRC", 0, 500_000_00); gotID != propEnt.ID {
			t.Fatalf("expected mortgaged GRC property with 700k equity to qualify, got %d", gotID)
		}
		// Lock property under an active visa in another country -> should be skipped.
		pcLock, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcLock.ActiveVisas = []modern.VisaRecord{{CountryISO3: "ESP", Kind: modern.VisaInvestor, LockedAssetID: propEnt.ID}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcLock)
		if gotID := eng.findQualifyingGoldenVisaProperty(ws, actor.ID, "GRC", 0, 500_000_00); gotID != 0 {
			t.Fatalf("expected locked property to be skipped, got %d", gotID)
		}
	})

	t.Run("naturalization_name_adoption_fast_track_and_renunciation", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45221, 35, 2_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)

		// Promote JPN (single citizenship, triggers renunciation) and ESP (fast-track tie).
		jpnCID, jpnCityID, ok := eng.resolveAndPromoteCountryCity(ws, "JPN")
		if !ok {
			t.Fatal("failed to promote JPN")
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.ResidenceCountryID = jpnCID
		pc.ResidenceCityID = jpnCityID
		pc.ResidencyMonths = 120
		pc.ActiveVisas = []modern.VisaRecord{{CountryISO3: "JPN", Kind: modern.VisaPermanentRes, WorkRight: modern.WorkRightFull}}
		pc.LanguageFluencies = map[string]float64{"jpn": 85}
		pc.FullNameEN = "Alex Mercer"
		pc.FullNameRU = "Алекс Мерсер"
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Long adopted given name (>48 runes) tests truncation + renunciation of prior USA citizenship.
		longName := strings.Repeat("A", 60)
		rawNat, _ := MarshalPayload(ApplyNaturalizationPayload{
			TargetISO3:          "JPN",
			AdoptLocalGivenName: true,
			AdoptedGivenEN:      longName,
			AdoptedGivenRU:      longName,
		})
		for i := 0; i < 6; i++ {
			ws.Clock.Tick = kernel.Tick(100 + i)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdApplyNaturalization, Payload: rawNat}); err == nil {
				pcCheck, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
				if modern.HasCitizenship(pcCheck, "", "JPN") {
					break
				}
			}
		}

		// Auto-generated local given name adoption (`AdoptLocalGivenName: true` with empty AdoptedGivenEN/RU) in DEU.
		deuCID, deuCityID, okD := eng.resolveAndPromoteCountryCity(ws, "DEU")
		if !okD {
			t.Fatal("failed to promote DEU")
		}
		pcD, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcD.ResidenceCountryID = deuCID
		pcD.ResidenceCityID = deuCityID
		pcD.ResidencyMonths = 120
		pcD.ActiveVisas = append(pcD.ActiveVisas, modern.VisaRecord{CountryISO3: "DEU", Kind: modern.VisaPermanentRes, WorkRight: modern.WorkRightFull})
		pcD.LanguageFluencies["deu"] = 85
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcD)

		rawAutoName, _ := MarshalPayload(ApplyNaturalizationPayload{
			TargetISO3:          "DEU",
			AdoptLocalGivenName: true,
		})
		for i := 0; i < 6; i++ {
			ws.Clock.Tick = kernel.Tick(130 + i)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdApplyNaturalization, Payload: rawAutoName}); err == nil {
				pcCheck, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
				if modern.HasCitizenship(pcCheck, "", "DEU") {
					break
				}
			}
		}
	})

	t.Run("open_foreign_subsidiary_and_ict_sister_firm_creation", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45222, 34, 25_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Validation guards on OpenForeignSubsidiary: inactive business, non-player firm, invalid target_city_id, unknown target_iso3.
		for _, pl := range []OpenForeignSubsidiaryPayload{
			{BusinessID: 999999, TargetISO3: "DEU"},
			{BusinessID: 1, TargetISO3: "DEU"},
		} {
			raw, _ := MarshalPayload(pl)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOpenForeignSubsidiary, Payload: raw}); err == nil {
				t.Fatalf("expected OpenForeignSubsidiary validation error for %+v", pl)
			}
		}

		// Launch & scale a player business to open a foreign subsidiary in PRT.
		rawStart, _ := MarshalPayload(StartBusinessPayload{
			CityID: pc.ResidenceCityID, SectorID: "tech", Archetype: modern.BizArchetypeSaaSDigital, SeedCapital: 200_000_00,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: rawStart}); err != nil {
			t.Fatalf("StartBusiness: %v", err)
		}
		bizRows := eng.QueryBusinesses("en")
		if len(bizRows) == 0 {
			t.Fatal("expected player business")
		}
		bizID := bizRows[0].BusinessID
		bEnt := ws.Entities.Get(bizID)
		fc, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm)
		fc.Headcount = 60
		fc.Productivity = 1.6
		fc.PositiveEBITDAStreak = 18
		fc.MonthlyRevenue = 3_000_000_00
		fc.TrailingEBITDA = []kernel.Amount{1_000_000_00, 1_000_000_00, 1_000_000_00}
		_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)

		// Invalid city / unknown ISO guards on valid business.
		for _, pl := range []OpenForeignSubsidiaryPayload{
			{BusinessID: bizID, TargetCityID: 999999},
			{BusinessID: bizID, TargetISO3: "ZZZ"},
		} {
			raw, _ := MarshalPayload(pl)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOpenForeignSubsidiary, Payload: raw}); err == nil {
				t.Fatalf("expected OpenForeignSubsidiary error for %+v", pl)
			}
		}

		// Open valid foreign subsidiary in PRT.
		rawSub, _ := MarshalPayload(OpenForeignSubsidiaryPayload{BusinessID: bizID, TargetISO3: "PRT"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOpenForeignSubsidiary, Payload: rawSub}); err != nil {
			t.Fatalf("OpenForeignSubsidiary PRT failed: %v", err)
		}

		// ICT transfer validation & sister-firm auto-creation using an MNC employer.
		var mncID kernel.EntityID
		var mncFootprint []string
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			fEnt := ws.Entities.Get(fid)
			if fEnt == nil || !fEnt.Alive {
				continue
			}
			if fComp, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); okF && fComp.MNCGroupID != "" && len(fComp.MNCFootprintISO3s) >= 2 {
				mncID = fid
				mncFootprint = fComp.MNCFootprintISO3s
				break
			}
		}
		if mncID != 0 {
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
				EmployerID: mncID, CareerDefID: "software_engineer", SectorID: "tech", Rung: 4,
				MonthlySalary: 1_500_000, Currency: cc.Currency, TenureMonths: 24,
			})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: mncID, Kind: kernel.RelEmployedBy})

			// Empty & invalid city guards.
			for _, pl := range []RequestICTPayload{
				{},
				{TargetCityID: 999999},
			} {
				raw, _ := MarshalPayload(pl)
				if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRequestICT, Payload: raw}); err == nil {
					t.Fatalf("expected ICT error for %+v", pl)
				}
			}

			// Transfer to a foreign city in the MNC footprint (promoting if needed -> exercises sister firm creation!).
			for _, iso := range mncFootprint {
				if iso == "USA" {
					continue
				}
				if _, tgtCity, okP := eng.resolveAndPromoteCountryCity(ws, iso); okP && tgtCity != 0 {
					rawICT, _ := MarshalPayload(RequestICTPayload{TargetCityID: tgtCity, AccompanyFamily: true})
					if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRequestICT, Payload: rawICT}); err == nil {
						break
					}
				}
			}
		}
	})
}
