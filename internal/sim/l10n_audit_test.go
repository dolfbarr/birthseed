package sim_test

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

var (
	snakeTokenRe   = regexp.MustCompile(`\b[a-z][a-z0-9]*(?:_[a-z0-9]+)+\b`)
	keyPrefixLeak  = regexp.MustCompile(`\b(?:modern|core|ui|tab|hud)\.[a-z0-9_]+`)
	skipFieldNames = map[string]bool{
		"ID": true, "DefID": true, "IntentID": true, "CommandType": true, "ActionID": true,
		"TrackID": true, "Track": true, "Branch": true, "RemoteTier": true, "Keywords": true,
		"CountryISO3": true, "ISO3": true, "TargetISO3": true, "HomeISO3": true, "FromISO3": true, "ToISO3": true,
		"Currency": true, "RequiredCcy": true, "CashCurrency": true, "PriceCurrency": true, "Symbol": true,
		"Category": true, "Status": true, "StatusKey": true, "SectorID": true, "Sector": true,
		"Relation": true, "Stage": true, "Origin": true, "ChildOrigin": true, "Slot": true,
		"Kind": true, "TaxRegime": true, "VisaStatus": true, "IconMode": true, "Lang": true,
		"StoryletID": true, "ChoiceID": true, "TimelineID": true, "BranchA": true, "BranchB": true,
		"LCABranchID": true, "ReasonKey": true, "AutopilotPausedReasonKey": true, "AutopilotPreset": true,
		"BioSex": true, "Gender": true, "Orientation": true, "TransitionState": true,
		"ReligionID": true, "ReligiosityID": true, "UpbringingReligionID": true,
		"WillPreset": true, "TermLifeTier": true, "ContraceptionStance": true, "Mode": true,
		"FamilyWealthClass": true, "CandidateTracks": true, "PinLevel": true, "Key": true,
		"Traits": true, "EarnedTraits": true, "CongenitalTraits": true, "RevealedCongenitalTraits": true,
		"Tags": true, "ActionIDs": true, "PrimaryHeirKey": true, "HeirKind": true,
		"StoreAisle": true, "Aisle": true, "Resource": true, "AssetID": true,
		"JobSearchTargetTrack": true, "JobSearchTargetBranch": true, "JobSearchRemotePref": true,
		"Lifestyle": true, "LegalStatus": true, "CareerDefID": true, "PeakRoleID": true,
		"MaritalStatus": true, "HostAcceptance": true, "SameSexMarriageLaw": true,
		"GenderMedLaw": true, "GenderLGRLaw": true, "ConscriptionStatus": true,
		"Bracket": true, "PrenatalPrepTier": true, "SurrogacyLaw": true, "IVFLaw": true, "AdoptionLaw": true,
		"PlatformStyle": true, "Intent": true, "SearchRadius": true, "DivorceAccess": true,
		"BestVisaKind": true, "UnionTier": true, "BaseHeirship": true, "EffectiveHeirship": true,
		"LangID": true, "ActiveCourseLangID": true, "HostLangID": true,
		"CountryMaxTier": true, "TuitionRegime": true, "LaunchMode": true, "RelationTag": true,
		"PropertyClass": true, "PropertyTier": true, "UseMode": true, "HousingMode": true, "HousingTier": true,
		"GoalID": true, "CaseID": true, "Outcome": true, "FulfillmentRating": true,
		"ParentCareMode": true, "Species": true, "VisitedISO3s": true,
		"TargetCityDefID": true, "CityDefID": true,
		"LoanKind": true, "RateType": true, "Class": true, "Tier": true, "UnionSectorID": true,
		"WrapperArch": true, "WrapperKey": true, "TaxTreatment": true,
		"OffenseID": true, "ActiveRoutine": true,
		"Archetype": true, "LicenseTag": true, "ActiveSideHustle": true, "RacketID": true, "Role": true, "CaseStage": true,
		"CivicTrack": true, "PolicyID": true, "ActionKind": true, "TitleKey": true, "TrackMode": true,
		"FundingStage": true, "NextRoundStage": true, "Ticker": true, "AssetClass": true, "IPOBlockReason": true,
		"Strategy": true, "FoundationFocus": true, "Stipulation": true,
		"DeathCauseKey": true, "DriverKey": true, "GroupKey": true, "Severity": true, "Unit": true,
		"LockReason": true, "FocusKey": true, "ConditionKind": true, "PayloadJSON": true,
		"EthnicityID": true, "NextCareerID": true, "PresetKey": true,
		"BankingTier": true, "PriceBasis": true, "CommuteMode": true, "ShelterStage": true, "PaymentRail": true,
		"YouthAllowancePolicy": true, "Horizon": true,
	}
)

func TestGate2SimRuntimeL10nAudit(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(14450, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 32, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 8_000_000, StartingEducation: 85,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Attach rich state (spouse, child, pet, habit, hobby, property, passive income, bond) so every DTO populates.
	spouse := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:spouse", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Elena Weber"), "ru": kernel.StrParam("Елена Вебер")}),
	})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Elena Weber", FullNameRU: "Елена Вебер", AgeYears: 31, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85, Tags: []string{modern.StageMarried}, CreatedAt: 1})

	child := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:child", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Jonas Weber"), "ru": kernel.StrParam("Йонас Вебер")}),
	})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Jonas Weber", FullNameRU: "Йонас Вебер", AgeYears: 4, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: child.ID, Kind: kernel.RelChild, Symmetric: false, Strength: 95,
		Tags: []string{"birth:natural"}, Meta: map[string]float64{"coparent_id": float64(spouse.ID)}, CreatedAt: 1,
	})
	ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 95, CreatedAt: 1})
	ws.Graph.Add(kernel.Relation{From: child.ID, To: spouse.ID, Kind: kernel.RelParent, Strength: 95, CreatedAt: 1})

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true, NameRef: kernel.NewTextRef("modern.property.primary", nil)})
	_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: "eur", PurchasePrice: 30_000_000, CurrentValue: 32_000_000, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns, CreatedAt: 1})

	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance: %v", err)
	}

	var violations []string
	checkString := func(lang, path, s string) {
		if s == "" {
			return
		}
		if strings.Contains(s, "[missing:") {
			violations = append(violations, fmt.Sprintf("[%s] %s contains [missing:]: %q", lang, path, s))
		}
		if strings.Contains(s, "{{") || strings.Contains(s, "}}") {
			violations = append(violations, fmt.Sprintf("[%s] %s contains unresolved template marker: %q", lang, path, s))
		}
		if keyPrefixLeak.MatchString(s) {
			violations = append(violations, fmt.Sprintf("[%s] %s leaks raw locale key: %q", lang, path, s))
		}
		if snakeTokenRe.MatchString(s) {
			violations = append(violations, fmt.Sprintf("[%s] %s leaks raw snake_case token: %q", lang, path, s))
		}
		if lang == "ru" {
			for _, hack := range []string{"(а)", "(ась)", "(ая)", "(це)"} {
				if strings.Contains(s, hack) {
					violations = append(violations, fmt.Sprintf("[ru] %s contains gender slash hack %q: %q", path, hack, s))
				}
			}
			for _, enLeak := range []string{"cannot relocate", "insufficient funds", "Action Blocked", "Available in Sandbox", "Switch perspective", "Passed licensing exam", "Retake in 3 months"} {
				if strings.Contains(s, enLeak) {
					violations = append(violations, fmt.Sprintf("[ru] %s leaks English phrase %q: %q", path, enLeak, s))
				}
			}
		}
	}

	var walkValue func(lang, path string, v reflect.Value, seen map[uintptr]bool)
	walkValue = func(lang, path string, v reflect.Value, seen map[uintptr]bool) {
		if !v.IsValid() {
			return
		}
		switch v.Kind() {
		case reflect.Interface, reflect.Pointer:
			if v.IsNil() {
				return
			}
			if v.Kind() == reflect.Pointer {
				ptr := v.Pointer()
				if seen[ptr] {
					return
				}
				seen[ptr] = true
			}
			walkValue(lang, path, v.Elem(), seen)
		case reflect.Struct:
			tpe := v.Type()
			if tpe == reflect.TypeOf(kernel.TextRef{}) || tpe == reflect.TypeOf(kernel.CommandEnvelope{}) {
				return
			}
			for i := 0; i < v.NumField(); i++ {
				f := tpe.Field(i)
				if !f.IsExported() || skipFieldNames[f.Name] {
					continue
				}
				walkValue(lang, path+"."+f.Name, v.Field(i), seen)
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walkValue(lang, fmt.Sprintf("%s[%d]", path, i), v.Index(i), seen)
			}
		case reflect.Map:
			for _, k := range v.MapKeys() {
				walkValue(lang, fmt.Sprintf("%s[%v]", path, k.Interface()), v.MapIndex(k), seen)
			}
		case reflect.String:
			checkString(lang, path, v.String())
		default:
			// Primitive non-string kinds carry no localizable text.
		}
	}

	for _, lang := range []string{"en", "ru"} {
		seen := make(map[uintptr]bool)
		walkValue(lang, "QueryHUD", reflect.ValueOf(eng.QueryHUD(lang, "main")), seen)
		walkValue(lang, "QueryDesk", reflect.ValueOf(eng.QueryDesk(lang, 20)), seen)
		walkValue(lang, "QueryCharacter", reflect.ValueOf(eng.QueryCharacter(lang)), seen)
		walkValue(lang, "QuerySocial", reflect.ValueOf(eng.QuerySocial(lang)), seen)
		walkValue(lang, "QueryBusinesses", reflect.ValueOf(eng.QueryBusinesses(lang)), seen)
		walkValue(lang, "QueryMarkets", reflect.ValueOf(eng.QueryMarkets(lang, 0, 0)), seen)
		walkValue(lang, "QueryItems", reflect.ValueOf(eng.QueryItems(lang)), seen)
		walkValue(lang, "QueryCredentials", reflect.ValueOf(eng.QueryCredentials(lang, true)), seen)
		walkValue(lang, "QuerySubscriptions", reflect.ValueOf(eng.QuerySubscriptions(lang)), seen)
		walkValue(lang, "QueryWorld", reflect.ValueOf(eng.QueryWorld(lang)), seen)
		walkValue(lang, "QueryLifeSummary", reflect.ValueOf(eng.QueryLifeSummary(lang)), seen)
		walkValue(lang, "QueryIdentityOverview", reflect.ValueOf(eng.QueryIdentityOverview(lang)), seen)
		walkValue(lang, "QueryEstateOverview", reflect.ValueOf(eng.QueryEstateOverview(lang)), seen)
		walkValue(lang, "QueryMobilityOverview", reflect.ValueOf(eng.QueryMobilityOverview(lang, "USA")), seen)
		walkValue(lang, "QueryFamilyPlanOverview", reflect.ValueOf(eng.QueryFamilyPlanOverview(lang)), seen)
		walkValue(lang, "QueryEducationCatalog", reflect.ValueOf(eng.QueryEducationCatalog(lang)), seen)
		walkValue(lang, "QueryCashflow", reflect.ValueOf(eng.QueryCashflow(lang)), seen)
		walkValue(lang, "QueryLoans", reflect.ValueOf(eng.QueryLoans(lang)), seen)
		walkValue(lang, "QueryHousingSummary", reflect.ValueOf(eng.QueryHousingSummary(lang)), seen)
		walkValue(lang, "QueryRetirement", reflect.ValueOf(eng.QueryRetirement(lang)), seen)
		walkValue(lang, "QueryCrimeLegal", reflect.ValueOf(eng.QueryCrimeLegal(lang)), seen)
		walkValue(lang, "QueryCivicOffice", reflect.ValueOf(eng.QueryCivicOffice(lang)), seen)
		walkValue(lang, "QueryFamilyTree", reflect.ValueOf(eng.QueryFamilyTree(lang)), seen)
		walkValue(lang, "QueryBucketList", reflect.ValueOf(eng.QueryBucketList(lang)), seen)
		walkValue(lang, "QueryCivilLegal", reflect.ValueOf(eng.QueryCivilLegal(lang)), seen)
		walkValue(lang, "QueryVitalStatus", reflect.ValueOf(eng.QueryVitalStatus(lang)), seen)
		walkValue(lang, "QueryLifestyleOptions", reflect.ValueOf(eng.QueryLifestyleOptions(lang)), seen)
		walkValue(lang, "QueryChroniclePage", reflect.ValueOf(eng.QueryChroniclePage(lang, "all", 0, 20)), seen)
		walkValue(lang, "QueryAssetLiquidationOptions", reflect.ValueOf(eng.QueryAssetLiquidationOptions(lang, 0)), seen)
		walkValue(lang, "QueryCountryEthnicities", reflect.ValueOf(sim.QueryCountryEthnicities(lang, "DEU", "modern:city:berlin")), seen)

		if lrv, lErr := eng.BuildLifeReviewView(lang); lErr == nil {
			walkValue(lang, "BuildLifeReviewView", reflect.ValueOf(lrv), seen)
		}
		for _, statID := range []kernel.StatID{"core:stat:health", "core:stat:stress", "core:stat:education", "core:stat:reputation"} {
			walkValue(lang, "InspectActorStat."+string(statID), reflect.ValueOf(eng.InspectActorStat(lang, statID)), seen)
		}

		hub := eng.QueryActionsHub(lang, sim.ActionHubContext{})
		walkValue(lang, "QueryActionsHub", reflect.ValueOf(hub), seen)
		for _, cat := range hub.Categories {
			for _, act := range cat.Actions {
				if act.Command != nil {
					prev := eng.Preview(lang, *act.Command)
					walkValue(lang, "Preview("+act.ID+")", reflect.ValueOf(prev), seen)
				}
			}
		}

		// Explicitly audit TransitionStep previews (PT-015) across steps.
		for _, step := range []string{"social", "clinical_care", "legal_marker"} {
			trRaw, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: step, TargetGender: modern.GenderNonBinary})
			prevTR := eng.Preview(lang, kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: trRaw})
			walkValue(lang, "TransitionStep("+step+")", reflect.ValueOf(prevTR), seen)
		}

		// Audit Error localization coverage on domain & relocation tokens.
		for _, errCode := range []string{
			"already_unaffiliated", "whv_same_country", "whv_free_move_held", "whv_age_under_18",
			"discreet_mode_requires_partner", "transition_lgr_requires_clinical",
			"close_rel_active_secondaries", "no residential market quote available",
			"cannot relocate while incarcerated", "cannot relocate during compulsory military service",
			"entry restricted or re-entry ban active for DEU",
			"requires valid visa or free-movement rights for DEU",
			"modern.err.icl_unavailable", "insufficient mental bandwidth",
			"no living local parent for co-residence", "commercial real estate cannot be primary residence",
			"ltv above 85% blocks refinancing", "exceeds available revolving credit limit",
			"civic_illicit_requires_underworld_tie", "private practice requires an active local professional license",
			"franchise unit pricing is locked by franchisor", "franchise network requires headcount >= 30",
			"incorporation requires 12+ months in side hustle (0/12)", "rideshare driving requires an owned vehicle",
			"ipo_lockup", "ipo_prereqs_unmet", "funding_cooldown", "funding_prereqs_unmet",
			"funding_founder_floor", "max_cofounders", "no_eligible_cofounder",
			"cannot_acquire_own_employer", "no_eligible_target_firm", "lbo_covenant_exceeded",
			"sbloc_collateral_locked", "sbloc_min_collateral_unmet", "sbloc_ltv_50_exceeded",
			"philanthropy_arrears_or_bankruptcy", "foundation_min_corpus", "child_trust_cooldown",
			"angel_accredited_required", "lp_qualified_required",
			"item_is_protected_heirloom", "item_not_heirloom_eligible",
			"no_living_sibling", "hobby_not_competitive",
		} {
			rendered := eng.FormatCommandErrorText(lang, errCode)
			checkString(lang, "FormatCommandErrorText("+errCode+")", rendered)
			if rendered == "" || rendered == errCode {
				violations = append(violations, fmt.Sprintf("[%s] FormatCommandErrorText returned unmapped code %q", lang, errCode))
			}
		}
	}

	if len(violations) > 0 {
		t.Fatalf("Gate 2 Sim Runtime L10n Audit failed (%d violation(s)):\n- %s", len(violations), strings.Join(violations, "\n- "))
	}
}
