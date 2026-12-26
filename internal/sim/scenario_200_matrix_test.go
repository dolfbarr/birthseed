package sim_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/packs"
)

var (
	scenario200BundleOnce sync.Once
	scenario200Bundle     *packs.LoadedBundle
	scenario200BundleErr  error
)

func loadScenario200Bundle(t *testing.T) *packs.LoadedBundle {
	t.Helper()
	scenario200BundleOnce.Do(func() {
		scenario200Bundle, scenario200BundleErr = packs.LoadEmbeddedModern()
	})
	if scenario200BundleErr != nil {
		t.Fatalf("load modern-2026 pack: %v", scenario200BundleErr)
	}
	return scenario200Bundle.ShallowClone()
}

type scenarioProbeSpec struct {
	CommandType     string
	Label           string
	BuildPayload    func(eng *sim.Engine) json.RawMessage
	ExpectReject    bool
	CheckCrossing   bool
	CheckCrimeMutEx bool
}

type scenario200Spec struct {
	ID                string
	Title             string
	Group             string // PAT-01..PAT-16 or FAM-01..FAM-19
	Verdict           string // "Full" or "Partial"
	CountryISO3       string
	CityDefID         string
	ScenarioID        string
	StartingAge       int
	BirthEra          string
	StartingCashUSD   kernel.Amount // < 0 means default sampled cash
	StartingEducation float64
	WealthClass       string
	BioSex            string
	Gender            string
	Orientation       string
	FamilyStructure   string
	MultipleBirth     string
	SocialStratum     string
	TradLivelihood    string
	BirthRegistered   string
	BankingTier       string
	Disability        string
	Religion          string
	Religiosity       string
	Ironman           bool
	ExpectedCareers   []string
	Probes            []scenarioProbeSpec
	CheckEarlyFIRE    bool
	CheckEraScaling   bool
	CheckCatalogEnums bool
}

type probeOutcomeRecord struct {
	Command       string `json:"command"`
	Executed      bool   `json:"executed"`
	ValidPreview  bool   `json:"valid_preview"`
	RejectedAsExp bool   `json:"rejected_as_expected,omitempty"`
	ErrorEN       string `json:"error_en,omitempty"`
	ErrorRU       string `json:"error_ru,omitempty"`
	OpaqueBlocked bool   `json:"opaque_blocked,omitempty"`
}

type scenarioRunRecord struct {
	ID                  string               `json:"id"`
	Title               string               `json:"title"`
	Group               string               `json:"group"`
	MatrixVerdict       string               `json:"matrix_verdict"`
	CountryRequested    string               `json:"country_requested"`
	CountryActual       string               `json:"country_actual"`
	CityActual          string               `json:"city_actual"`
	ActorNameEN         string               `json:"actor_name_en"`
	Currency            string               `json:"currency"`
	StartingAge         int                  `json:"starting_age"`
	BirthEra            string               `json:"birth_era"`
	ScenarioID          string               `json:"scenario_id,omitempty"`
	TicksSimulated      int                  `json:"ticks_simulated"`
	DiedEarly           bool                 `json:"died_early,omitempty"`
	DeathTick           int64                `json:"death_tick,omitempty"`
	DeathCause          string               `json:"death_cause,omitempty"`
	FinalAge            int                  `json:"final_age"`
	FinalHealth         float64              `json:"final_health"`
	FinalStress         float64              `json:"final_stress"`
	FinalNetWorthUSD    int64                `json:"final_net_worth_usd"`
	SFCConserved        bool                 `json:"sfc_conserved"`
	ChronicleCount      int                  `json:"chronicle_count"`
	L10nCleanEN         bool                 `json:"l10n_clean_en"`
	L10nCleanRU         bool                 `json:"l10n_clean_ru"`
	Age0CatalogAdultCnt int                  `json:"age0_catalog_adult_cnt,omitempty"`
	JanTempC            int                  `json:"jan_temp_c"`
	JulTempC            int                  `json:"jul_temp_c"`
	Latitude            float64              `json:"latitude"`
	JanSeason           string               `json:"jan_season"`
	Probes              []probeOutcomeRecord `json:"probes"`
	Diagnostics         []string             `json:"diagnostics,omitempty"`
	DurationMs          int64                `json:"duration_ms"`
}

// Reusable command probe builders.
func s200Marshal(v any) json.RawMessage {
	raw, _ := sim.MarshalPayload(v)
	return raw
}

func firstEquityMarketID(eng *sim.Engine) kernel.EntityID {
	for _, mid := range eng.State.Entities.ByKind(kernel.KindMarket) {
		ent := eng.State.Entities.Get(mid)
		if ent != nil && ent.Alive {
			return mid
		}
	}
	return 0
}

func actorCityID(eng *sim.Engine) kernel.EntityID {
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	if actor == nil {
		return 0
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	return pc.ResidenceCityID
}

func firstKnownPersonID(eng *sim.Engine, relKind string) kernel.EntityID {
	ws := eng.State
	if relKind != "" {
		for _, e := range ws.Graph.Outgoing(ws.ActiveActorID, relKind) {
			if other := e.OtherEnd(ws.ActiveActorID); other != 0 {
				return other
			}
		}
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		if pid != ws.ActiveActorID {
			if ent := ws.Entities.Get(pid); ent != nil && ent.Alive {
				return pid
			}
		}
	}
	return 0
}

func firstOwnedBusinessID(eng *sim.Engine) kernel.EntityID {
	for _, e := range eng.State.Graph.Outgoing(eng.State.ActiveActorID, kernel.RelOwns) {
		ent := eng.State.Entities.Get(e.OtherEnd(eng.State.ActiveActorID))
		if ent != nil && ent.Alive && ent.Kind == kernel.KindBusiness {
			return ent.ID
		}
	}
	return 0
}

func firstOwnedPropertyID(eng *sim.Engine) kernel.EntityID {
	for _, e := range eng.State.Graph.Outgoing(eng.State.ActiveActorID, kernel.RelOwns) {
		ent := eng.State.Entities.Get(e.OtherEnd(eng.State.ActiveActorID))
		if ent != nil && ent.Alive && ent.Kind == kernel.KindProperty {
			return ent.ID
		}
	}
	return 0
}

func pApplyVisa(iso3, kind string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdApplyVisa,
		Label:       fmt.Sprintf("apply_visa(%s:%s)", iso3, kind),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ApplyVisaPayload{TargetISO3: iso3, Kind: kind})
		},
	}
}

func pIrregularCrossing(iso3 string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType:   sim.CmdAttemptIrregularCrossing,
		Label:         fmt.Sprintf("attempt_irregular_crossing(%s)", iso3),
		CheckCrossing: true,
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			_, _ = eng.PromoteCountryToActive(iso3)
			return s200Marshal(sim.AttemptIrregularCrossingPayload{TargetISO3: iso3})
		},
	}
}

func pNaturalization(iso3 string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdApplyNaturalization,
		Label:       fmt.Sprintf("apply_naturalization(%s)", iso3),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ApplyNaturalizationPayload{TargetISO3: iso3})
		},
	}
}

func pRegularization() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdApplyRegularization,
		Label:       "apply_regularization",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ApplyRegularizationPayload{})
		},
	}
}

func pAppealDeportation() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdAppealDeportation,
		Label:       "appeal_deportation",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.AppealDeportationPayload{})
		},
	}
}

func pAttemptDefection() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdAttemptDefection,
		Label:       "attempt_defection",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.AttemptDefectionPayload{UseBroker: false})
		},
	}
}

func pApplyJob(careerID string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdApplyJob,
		Label:       fmt.Sprintf("apply_job(%s)", careerID),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ApplyJobPayload{CareerDefID: careerID, TargetCityID: actorCityID(eng)})
		},
	}
}

func pStartBusiness(sectorID, archetype string, seedUSD kernel.Amount) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdStartBusiness,
		Label:       fmt.Sprintf("start_business(%s)", archetype),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.StartBusinessPayload{
				CityID:      actorCityID(eng),
				SectorID:    sectorID,
				SeedCapital: seedUSD,
				Archetype:   archetype,
			})
		},
	}
}

func pBuyAsset() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdBuyAsset,
		Label:       "buy_asset",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.BuyAssetPayload{MarketID: firstEquityMarketID(eng), Qty: 1})
		},
	}
}

func pTakeMortgage() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdTakeMortgage,
		Label:       "take_mortgage",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.TakeMortgagePayload{
				CityID:        actorCityID(eng),
				PurchasePrice: 20_000_000,
				DownPayment:   4_000_000,
				IsPrimary:     true,
				UseMode:       "primary",
				PropertyClass: "residential",
				PropertyTier:  "apartment_1br",
			})
		},
	}
}

func pBorrowMoneylender() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdBorrowMoneylender,
		Label:       "borrow_moneylender",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.BorrowMoneylenderPayload{AmountLocal: 50_000, TermMonths: 12})
		},
	}
}

func pDayLabor() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdDayLabor,
		Label:       "day_labor",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.DayLaborPayload{})
		},
	}
}

func pEnterShelter(stage string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdEnterShelter,
		Label:       fmt.Sprintf("enter_shelter(%s)", stage),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.EnterShelterPayload{TargetStage: stage})
		},
	}
}

func pApplyWelfare(prog string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdApplyWelfare,
		Label:       fmt.Sprintf("apply_welfare(%s)", prog),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ApplyWelfarePayload{Program: prog})
		},
	}
}

func pToggleSideHustle(hustleID string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdToggleSideHustle,
		Label:       fmt.Sprintf("toggle_side_hustle(%s)", hustleID),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ToggleSideHustlePayload{HustleID: hustleID})
		},
	}
}

func pEstablishHomestead(kind string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdEstablishHomestead,
		Label:       fmt.Sprintf("establish_homestead(%s)", kind),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.EstablishHomesteadPayload{PropertyID: firstOwnedPropertyID(eng), Kind: kind})
		},
	}
}

func pSwitchAltDwelling(mode string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdSwitchAlternativeDwelling,
		Label:       fmt.Sprintf("switch_alternative_dwelling(%s)", mode),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.SwitchAlternativeDwellingPayload{Mode: mode})
		},
	}
}

func pCommitOffense(offenseID string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType:     sim.CmdCommitOffense,
		Label:           fmt.Sprintf("commit_offense(%s)", offenseID),
		CheckCrimeMutEx: true,
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.CommitOffensePayload{OffenseID: offenseID})
		},
	}
}

func pJoinSyndicate(archetype string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdJoinSyndicate,
		Label:       fmt.Sprintf("join_syndicate(%s)", archetype),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.JoinSyndicatePayload{Archetype: archetype})
		},
	}
}

func pManageSyndicateRacket(racketID string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdManageSyndicateRacket,
		Label:       fmt.Sprintf("manage_syndicate_racket(%s)", racketID),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ManageSyndicateRacketPayload{RacketID: racketID, FrontFirmID: firstOwnedBusinessID(eng)})
		},
	}
}

func pAppealWrongfulReject(forgedID string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType:  sim.CmdAppealWrongfulConviction,
		Label:        fmt.Sprintf("appeal_wrongful_conviction(%s)", forgedID),
		ExpectReject: true,
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.AppealWrongfulConvictionPayload{ConvictionID: forgedID})
		},
	}
}

func pSetParentCare(mode string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdSetParentCare,
		Label:       fmt.Sprintf("set_parent_care(%s)", mode),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.SetParentCarePayload{Mode: mode})
		},
	}
}

func pBecomeFosterParent() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdBecomeFosterParent,
		Label:       "become_foster_parent",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.BecomeFosterParentPayload{})
		},
	}
}

func pAcceptKinship() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdAcceptKinshipGuardianship,
		Label:       "accept_kinship_guardianship",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.AcceptKinshipGuardianshipPayload{})
		},
	}
}

func pDivorce(mode string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdDivorce,
		Label:       fmt.Sprintf("divorce(%s)", mode),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.DivorcePayload{SpouseID: firstKnownPersonID(eng, kernel.RelSpouse), Mode: mode})
		},
	}
}

func pStartAffair() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdStartAffair,
		Label:       "start_affair",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.StartAffairPayload{TargetID: firstKnownPersonID(eng, "")})
		},
	}
}

func pMarry() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdMarry,
		Label:       "marry",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.MarryPayload{TargetID: firstKnownPersonID(eng, "")})
		},
	}
}

func pTakeLifeVow(vowID string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdTakeLifeVow,
		Label:       fmt.Sprintf("take_life_vow(%s)", vowID),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.TakeLifeVowPayload{VowID: vowID})
		},
	}
}

func pToggleRitual(ritualID string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdToggleRitual,
		Label:       fmt.Sprintf("toggle_ritual(%s)", ritualID),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ToggleRitualPayload{RitualID: ritualID})
		},
	}
}

func pCompeteOlympics(discipline string, para bool) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdCompeteOlympics,
		Label:       fmt.Sprintf("compete_olympics(%s)", discipline),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.CompeteOlympicsPayload{DisciplineID: discipline, Paralympic: para})
		},
	}
}

func pEnterProDraft(leagueID string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdEnterProDraft,
		Label:       fmt.Sprintf("enter_pro_draft(%s)", leagueID),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.EnterProDraftPayload{LeagueID: leagueID})
		},
	}
}

func pAuditionIdol() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdAuditionIdol,
		Label:       "audition_idol",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.AuditionIdolPayload{AgencyTier: "mid_tier"})
		},
	}
}

func pAuditionSymphony() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdAuditionSymphony,
		Label:       "audition_symphony",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.AuditionSymphonyPayload{Instrument: "violin"})
		},
	}
}

func pScheduleBout(discipline string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdScheduleBoutOrSeason,
		Label:       fmt.Sprintf("schedule_bout_or_season(%s)", discipline),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ScheduleBoutOrSeasonPayload{DisciplineID: discipline})
		},
	}
}

func pStartCreative(medium string, budgetUSD kernel.Amount) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdStartCreativeProject,
		Label:       fmt.Sprintf("start_creative_project(%s)", medium),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.StartCreativeProjectPayload{Medium: medium, BudgetUSD: budgetUSD})
		},
	}
}

func pSetCreatorPolicy(policy string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdSetCreatorChannelPolicy,
		Label:       fmt.Sprintf("set_creator_channel_policy(%s)", policy),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.SetCreatorChannelPolicyPayload{Policy: policy, Niche: modern.CreatorNicheTechEssays})
		},
	}
}

func pStartPrototype(domain string, budgetUSD kernel.Amount) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdStartPrototype,
		Label:       fmt.Sprintf("start_prototype(%s)", domain),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.StartPrototypePayload{Domain: domain, BudgetUSD: budgetUSD})
		},
	}
}

func pPublishPaper() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdPublishPaper,
		Label:       "publish_paper",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.PublishPaperPayload{Topic: "Frontier Analysis"})
		},
	}
}

func pDeclareCandidacy(rung int) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdDeclareCandidacy,
		Label:       fmt.Sprintf("declare_candidacy(r%d)", rung),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.DeclareCandidacyPayload{TargetRung: rung})
		},
	}
}

func pApplyCivicAppt(rung int) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdApplyCivicAppointment,
		Label:       fmt.Sprintf("apply_civic_appointment(r%d)", rung),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ApplyCivicAppointmentPayload{TargetRung: rung})
		},
	}
}

func pLobbyPolicy(target string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdLobbyPolicy,
		Label:       fmt.Sprintf("lobby_policy(%s)", target),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.LobbyPolicyPayload{Target: target})
		},
	}
}

func pChangeBelief(mode, rel string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdChangeBelief,
		Label:       fmt.Sprintf("change_belief(%s)", mode),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ChangeBeliefPayload{Mode: mode, TargetReligion: rel})
		},
	}
}

func pRequestAccommodation(mode string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdRequestAccommodation,
		Label:       fmt.Sprintf("request_accommodation(%s)", mode),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.RequestAccommodationPayload{Mode: mode})
		},
	}
}

func pManageSpecialNeeds(plan string, hiki bool) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdManageSpecialNeedsCare,
		Label:       fmt.Sprintf("manage_special_needs_care(%s,hiki=%v)", plan, hiki),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ManageSpecialNeedsCarePayload{Plan: plan, HikikomoriReentry: hiki})
		},
	}
}

func pUpdateRoutineHabits(sleep, diet float64) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdUpdateRoutineHabits,
		Label:       "update_routine_habits",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.UpdateRoutineHabitsPayload{SleepQuality: sleep, DietQuality: diet})
		},
	}
}

func pRetire() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdRetire,
		Label:       "retire",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return nil
		},
	}
}

func pRegisterBirth() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdRegisterBirth,
		Label:       "register_birth",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.RegisterBirthPayload{UseLegalAid: true})
		},
	}
}

func pToggleAutopilot(enabled bool) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdToggleAutopilot,
		Label:       fmt.Sprintf("toggle_autopilot(%v)", enabled),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			en := enabled
			return s200Marshal(sim.ToggleAutopilotPayload{Enabled: &en})
		},
	}
}

func pOpenMobileWallet() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdOpenMobileWallet,
		Label:       "open_mobile_wallet",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return nil
		},
	}
}

func pSwapRetailFX(targetCcy, dir string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdSwapRetailFX,
		Label:       fmt.Sprintf("swap_retail_fx(%s:%s)", targetCcy, dir),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.SwapRetailFXPayload{TargetCurrency: targetCcy, Direction: dir, AmountLocal: 100_000})
		},
	}
}

func pTakeCivilServiceExam() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdTakeCivilServiceExam,
		Label:       "take_civil_service_exam",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.TakeCivilServiceExamPayload{})
		},
	}
}

func pApplyMilitaryAcademy(branch string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdApplyMilitaryAcademy,
		Label:       fmt.Sprintf("apply_military_academy(%s)", branch),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ApplyMilitaryAcademyPayload{Branch: branch})
		},
	}
}

func pEnrollApprenticeship(spec string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdEnrollApprenticeship,
		Label:       fmt.Sprintf("enroll_apprenticeship(%s)", spec),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.EnrollApprenticeshipPayload{TradeSpec: spec})
		},
	}
}

func pEnrollEducation(kind, tier, major string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdEnrollEducation,
		Label:       fmt.Sprintf("enroll_education(%s:%s)", tier, major),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.EnrollEducationPayload{Kind: kind, DegreeTier: tier, MajorID: major})
		},
	}
}

func pManageUnion(join bool) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdManageUnion,
		Label:       "manage_union",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ManageUnionPayload{Join: join})
		},
	}
}

func pCreateFoundation() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdCreateFoundation,
		Label:       "create_foundation",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.CreateFoundationPayload{Amount: 50_000_000, Focus: "education"})
		},
	}
}

func pEstablishFO() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdEstablishFamilyOffice,
		Label:       "establish_family_office",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.EstablishFamilyOfficePayload{GPSeedAmount: 100_000_000, Strategy: "balanced"})
		},
	}
}

func pDonateCharity() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdDonateCharity,
		Label:       "donate_charity",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.DonateCharityPayload{Amount: 50_000, Cause: "community"})
		},
	}
}

func pStartPassionProject(kind string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdStartPassionProject,
		Label:       fmt.Sprintf("start_passion_project(%s)", kind),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.StartPassionProjectPayload{Kind: kind})
		},
	}
}

func pSetRestaurantOps() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdSetRestaurantOps,
		Label:       "set_restaurant_ops",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.SetRestaurantOpsPayload{
				BusinessID:        firstOwnedBusinessID(eng),
				MenuTier:          "bistro",
				OriginCuisineISO3: "LOCAL",
				KitchenFOHRatio:   0.5,
				HygieneBudgetTier: "strict",
			})
		},
	}
}

func pToggleDiscreet() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdToggleDiscreetMode,
		Label:       "toggle_discreet_mode",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ToggleDiscreetModePayload{TargetID: firstKnownPersonID(eng, "")})
		},
	}
}

func pToggleBucketGoal() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdToggleBucketGoal,
		Label:       "toggle_bucket_goal",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ToggleBucketGoalPayload{GoalID: "dual_citizenship"})
		},
	}
}

func pFileBankruptcy() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdFileBankruptcy,
		Label:       "file_bankruptcy",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.FileBankruptcyPayload{})
		},
	}
}

func pChangeHousing(mode, tier string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdChangeHousing,
		Label:       fmt.Sprintf("change_housing(%s)", mode),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ChangeHousingPayload{Mode: mode, Tier: tier})
		},
	}
}

func pCancerScreening(prog string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdCancerScreening,
		Label:       fmt.Sprintf("cancer_screening(%s)", prog),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.CancerScreeningPayload{Program: prog})
		},
	}
}

func pClinicWorkup(mode string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdVisitClinicWorkup,
		Label:       fmt.Sprintf("visit_clinic_workup(%s)", mode),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.VisitClinicWorkupPayload{Mode: mode})
		},
	}
}

func pRehabProgram(kind, mode string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdRehabProgram,
		Label:       fmt.Sprintf("rehab_program(%s:%s)", kind, mode),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.RehabProgramPayload{Kind: kind, Mode: mode})
		},
	}
}

func pFileCivilLawsuit() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdFileCivilLawsuit,
		Label:       "file_civil_lawsuit",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.FileCivilLawsuitPayload{Kind: modern.CivilKindWrongfulTerm, RetainCounsel: true})
		},
	}
}

func pHirePI() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdHirePI,
		Label:       "hire_pi",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.HirePIPayload{TargetID: firstKnownPersonID(eng, ""), Tier: 1})
		},
	}
}

func pOffshoreTransfer() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdOffshoreTransfer,
		Label:       "offshore_transfer",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.OffshoreTransferPayload{Direction: "deposit", AmountUSD: 1_000_000, Jurisdiction: "CHE"})
		},
	}
}

func pSetChildCare(tier string) scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdSetChildCare,
		Label:       fmt.Sprintf("set_child_care(%s)", tier),
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.SetChildCarePayload{Tier: tier})
		},
	}
}

func pSanctionsLicense() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdApplySanctionsLicense,
		Label:       "apply_sanctions_license",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.ApplySanctionsLicensePayload{})
		},
	}
}

func pDraftLegislation() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdDraftLegislation,
		Label:       "draft_legislation",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.DraftLegislationPayload{PolicyID: modern.CivicPolicyCivicInfraBill})
		},
	}
}

func pFoundParty() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdFoundPoliticalParty,
		Label:       "found_political_party",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.FoundPoliticalPartyPayload{Name: "Civic Reform Front", EconAxis: 0.1, InstAxis: 0.2})
		},
	}
}

func pLaunchProxyFight() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdLaunchProxyFight,
		Label:       "launch_proxy_fight",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.LaunchProxyFightPayload{BusinessID: firstOwnedBusinessID(eng)})
		},
	}
}

func pTakePrivateLBO() scenarioProbeSpec {
	return scenarioProbeSpec{
		CommandType: sim.CmdTakePrivateLBO,
		Label:       "take_private_lbo",
		BuildPayload: func(eng *sim.Engine) json.RawMessage {
			return s200Marshal(sim.TakePrivateLBOPayload{BusinessID: firstOwnedBusinessID(eng), LeveragePct: 40})
		},
	}
}

// scenario200Matrix enumerates ALL 200 scenarios rated Full (34) or Partial (166)
// in docs/research/global_life_simulation/08_v300_feasibility_matrix.md.
var scenario200Matrix = []scenario200Spec{
	// === SHARD 1: PAT-01 .. PAT-04 (35 Partial, 0 Full) ===
	// PAT-01 (12)
	{ID: "SC-001", Title: "Zurich Private-Banking Heir & the Alpine Care Penalty", Group: "PAT-01", Verdict: "Partial", CountryISO3: "CHE", StartingAge: 0, StartingCashUSD: -1, BioSex: "female", WealthClass: "ultra_wealthy", CheckCatalogEnums: true, Probes: []scenarioProbeSpec{pRegisterBirth(), pEstablishFO(), pSetChildCare("daycare"), pRetire()}},
	{ID: "SC-002", Title: "Muscat Royal-Adjacent Heiress Under Sharia Personal Status", Group: "PAT-01", Verdict: "Partial", CountryISO3: "OMN", CityDefID: "world:city:omn_muscat", StartingAge: 0, StartingCashUSD: -1, BioSex: "female", WealthClass: "affluent", Probes: []scenarioProbeSpec{pRegisterBirth(), pApplyVisa("GBR", "skilled_work"), pDivorce("khula")}},
	{ID: "SC-003", Title: "Seoul Chaebol Succession War & Conscription Detour", Group: "PAT-01", Verdict: "Partial", CountryISO3: "KOR", StartingAge: 26, StartingCashUSD: -1, BioSex: "male", WealthClass: "ultra_wealthy", Probes: []scenarioProbeSpec{pEstablishFO(), pLaunchProxyFight(), pCommitOffense(modern.OffenseEmbezzlement)}},
	{ID: "SC-004", Title: "The Black Widow Infiltrator of Monaco & Offshore Estates", Group: "PAT-01", Verdict: "Partial", CountryISO3: "MCO", StartingAge: 28, StartingCashUSD: -1, BioSex: "female", WealthClass: "working_class", Probes: []scenarioProbeSpec{pMarry(), pHirePI(), pOffshoreTransfer(), pFileCivilLawsuit()}},
	{ID: "SC-005", Title: "Manhattan Wall Street & Ivy League Credential Escalator", Group: "PAT-01", Verdict: "Partial", CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 24, StartingCashUSD: -1, BioSex: "female", WealthClass: "affluent", StartingEducation: 78, Probes: []scenarioProbeSpec{pApplyJob("junior_analyst"), pBuyAsset(), pTakePrivateLBO(), pEstablishFO()}},
	{ID: "SC-006", Title: "Singapore Meritocratic Scholar-Bureaucrat & CPF Dynamo", Group: "PAT-01", Verdict: "Partial", CountryISO3: "SGP", CityDefID: "modern:city:singapore", StartingAge: 22, StartingCashUSD: -1, BioSex: "male", StartingEducation: 76, Probes: []scenarioProbeSpec{pTakeCivilServiceExam(), pApplyCivicAppt(1), pApplyJob("policy_analyst"), pTakeMortgage()}},
	{ID: "SC-007", Title: "Beijing Party-State SOE Nomenklatura Cadre", Group: "PAT-01", Verdict: "Partial", CountryISO3: "CHN", CityDefID: "world:city:chn_beijing", StartingAge: 26, StartingCashUSD: -1, BioSex: "male", SocialStratum: "hukou_urban", Probes: []scenarioProbeSpec{pTakeCivilServiceExam(), pApplyCivicAppt(1), pSetParentCare("family_hands_on")}},
	{ID: "SC-008", Title: "Mumbai Industrialist Daughter & the Hindu Undivided Family", Group: "PAT-01", Verdict: "Partial", CountryISO3: "IND", CityDefID: "world:city:ind_mumbai", StartingAge: 24, StartingCashUSD: -1, BioSex: "female", WealthClass: "ultra_wealthy", SocialStratum: "general_forward", Probes: []scenarioProbeSpec{pStartBusiness("services", "small_retail_shop", 1_000_000), pFileCivilLawsuit(), pMarry()}},
	{ID: "SC-009", Title: "Moscow Siloviki-Adjacent Oligarch & Sanctions Arbitrageur", Group: "PAT-01", Verdict: "Partial", CountryISO3: "RUS", CityDefID: "modern:city:moscow", StartingAge: 32, StartingCashUSD: -1, BioSex: "male", WealthClass: "ultra_wealthy", Probes: []scenarioProbeSpec{pOffshoreTransfer(), pSanctionsLicense(), pBuyAsset(), pDonateCharity()}},
	{ID: "SC-010", Title: "Tel Aviv Unit 8200 Cyber-Founder to Global Exit", Group: "PAT-01", Verdict: "Partial", CountryISO3: "ISR", CityDefID: "world:city:isr_tel_aviv", StartingAge: 23, StartingCashUSD: -1, BioSex: "male", Gender: "non_binary", StartingEducation: 72, Probes: []scenarioProbeSpec{pApplyJob("security_analyst"), pStartBusiness("tech", "saas_digital", 500_000), pBuyAsset()}},
	{ID: "SC-011", Title: "Oslo Central Banker & Sovereign-Fund Steward in a High-Trust State", Group: "PAT-01", Verdict: "Partial", CountryISO3: "NOR", StartingAge: 32, StartingCashUSD: -1, BioSex: "female", StartingEducation: 82, Probes: []scenarioProbeSpec{pApplyJob("policy_analyst"), pApplyCivicAppt(1), pDraftLegislation()}},
	{ID: "SC-013", Title: "Sao Paulo 10-Generation Coffee-to-Media Dynasty & Shadow Power Broker", Group: "PAT-01", Verdict: "Partial", CountryISO3: "BRA", CityDefID: "modern:city:sao_paulo", StartingAge: 34, StartingCashUSD: -1, BioSex: "male", WealthClass: "ultra_wealthy", Probes: []scenarioProbeSpec{pEstablishFO(), pLobbyPolicy("tax_relief"), pApplyVisa("PRT", "investor")}},

	// PAT-02 (4)
	{ID: "SC-018", Title: "Salinizing Sundarbans Delta: Slow-Onset Climate Abandonment", Group: "PAT-02", Verdict: "Partial", CountryISO3: "BGD", StartingAge: 24, StartingCashUSD: -1, BioSex: "female", WealthClass: "extreme_poverty", Probes: []scenarioProbeSpec{pBorrowMoneylender(), pEstablishHomestead("permaculture_garden"), pDayLabor()}},
	{ID: "SC-021", Title: "Bihar Dalit Brick-Kiln Household & Catastrophic Debt Bondage", Group: "PAT-02", Verdict: "Partial", CountryISO3: "IND", StartingAge: 22, StartingCashUSD: -1, BioSex: "male", WealthClass: "extreme_poverty", SocialStratum: "sc_dalit", Probes: []scenarioProbeSpec{pBorrowMoneylender(), pDayLabor(), pApplyWelfare("basic_aid")}},
	{ID: "SC-025", Title: "Rural Guatemala Indigenous Coffee Smallholder & Drought-Debt Collapse", Group: "PAT-02", Verdict: "Partial", CountryISO3: "GTM", StartingAge: 22, StartingCashUSD: -1, BioSex: "female", WealthClass: "extreme_poverty", TradLivelihood: modern.LivelihoodMayaMilpa, Probes: []scenarioProbeSpec{pBorrowMoneylender(), pDayLabor(), pIrregularCrossing("USA")}},
	{ID: "SC-026", Title: "Bulgarian Segregated Roma Settlement: Intergenerational Exclusion Inside the EU", Group: "PAT-02", Verdict: "Partial", CountryISO3: "BGR", StartingAge: 20, StartingCashUSD: -1, BioSex: "female", WealthClass: "extreme_poverty", Probes: []scenarioProbeSpec{pEnrollApprenticeship("elec_hvac"), pApplyJob("clinical_nurse"), pApplyWelfare("basic_aid")}},

	// PAT-03 (12)
	{ID: "SC-027", Title: "Lagos Megacity Street-Market Hustle & Ajo Savings Pools", Group: "PAT-03", Verdict: "Partial", CountryISO3: "NGA", CityDefID: "modern:city:lagos", StartingAge: 24, StartingCashUSD: -1, BioSex: "female", BankingTier: "unbanked", WealthClass: "working_class", Probes: []scenarioProbeSpec{pOpenMobileWallet(), pDayLabor(), pBorrowMoneylender(), pToggleSideHustle(modern.SideHustleDigitalMicroshop)}},
	{ID: "SC-028", Title: "Dhaka Garment-Subcontract Pieceworker & Microfinance Tightrope", Group: "PAT-03", Verdict: "Partial", CountryISO3: "BGD", CityDefID: "world:city:bgd_dhaka", StartingAge: 23, StartingCashUSD: -1, BioSex: "female", BankingTier: "unbanked", WealthClass: "working_class", Probes: []scenarioProbeSpec{pDayLabor(), pBorrowMoneylender(), pApplyVisa("SAU", "guest_worker")}},
	{ID: "SC-029", Title: "Hardcore $0 Street-to-Homestead Rags-to-Riches in the American Rust Belt", Group: "PAT-03", Verdict: "Partial", CountryISO3: "USA", StartingAge: 18, StartingCashUSD: 0, BioSex: "male", FamilyStructure: modern.FamilyStructOrphanFoster, WealthClass: "extreme_poverty", Probes: []scenarioProbeSpec{pDayLabor(), pApplyWelfare("basic_aid"), pEnterShelter("public_shelter"), pSwitchAltDwelling("off_grid_cabin")}},
	{ID: "SC-031", Title: "Lima Informal Combi & Street-Food Vendor Navigating Palanca and Extortion", Group: "PAT-03", Verdict: "Partial", CountryISO3: "PER", StartingAge: 26, StartingCashUSD: -1, BioSex: "male", BankingTier: "unbanked", Probes: []scenarioProbeSpec{pDayLabor(), pToggleSideHustle(modern.SideHustleRideshareDriver), pBorrowMoneylender()}},
	{ID: "SC-032", Title: "London Algorithmic Delivery Courier Under Zero-Hours Precarity", Group: "PAT-03", Verdict: "Partial", CountryISO3: "GBR", CityDefID: "modern:city:london", StartingAge: 24, StartingCashUSD: -1, BioSex: "male", WealthClass: "working_class", Probes: []scenarioProbeSpec{pToggleSideHustle(modern.SideHustleGigDelivery), pManageUnion(true), pEnrollApprenticeship("elec_hvac")}},
	{ID: "SC-033", Title: "Cairo Micro-Workshop Mechanic & Conscription-Delayed Breadwinner", Group: "PAT-03", Verdict: "Partial", CountryISO3: "EGY", StartingAge: 23, StartingCashUSD: -1, BioSex: "male", WealthClass: "working_class", Probes: []scenarioProbeSpec{pDayLabor(), pToggleSideHustle(modern.SideHustleSkilledHandyman), pApplyVisa("SAU", "guest_worker")}},
	{ID: "SC-034", Title: "Jakarta Motorcycle-Taxi (Ojek) Driver Riding Platform & Monsoon Volatility", Group: "PAT-03", Verdict: "Partial", CountryISO3: "IDN", StartingAge: 25, StartingCashUSD: -1, BioSex: "male", BankingTier: "mobile_money", Probes: []scenarioProbeSpec{pToggleSideHustle(modern.SideHustleRideshareDriver), pBorrowMoneylender(), pDayLabor()}},
	{ID: "SC-035", Title: "Caracas Dollarized Barter & Hyperinflation Side-Hustler", Group: "PAT-03", Verdict: "Partial", CountryISO3: "VEN", StartingAge: 30, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pSwapRetailFX("usd", "buy"), pApplyJob("school_teacher"), pApplyVisa("COL", "asylum")}},
	{ID: "SC-036", Title: "Rio de Janeiro Favela Solo Mother Navigating Crossfire & Benefit Cliffs", Group: "PAT-03", Verdict: "Partial", CountryISO3: "BRA", CityDefID: "world:city:bra_rio_de_janeiro", StartingAge: 25, StartingCashUSD: -1, BioSex: "female", FamilyStructure: modern.FamilyStructSingleParent, WealthClass: "extreme_poverty", Probes: []scenarioProbeSpec{pApplyWelfare("basic_aid"), pDayLabor(), pEnrollEducation("degree", "bachelors", "pharmacy_nursing")}},
	{ID: "SC-037", Title: "Jangmadang Female Grey-Market Trader in a Command Economy", Group: "PAT-03", Verdict: "Partial", CountryISO3: "PRK", StartingAge: 28, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pAttemptDefection(), pDayLabor()}},
	{ID: "SC-038", Title: "Undocumented Crossing & Shadow Roofing Work in the North American Corridor", Group: "PAT-03", Verdict: "Partial", CountryISO3: "MEX", StartingAge: 22, StartingCashUSD: -1, BioSex: "male", WealthClass: "working_class", Probes: []scenarioProbeSpec{pIrregularCrossing("USA"), pRegularization(), pAppealDeportation(), pDayLabor()}},
	{ID: "SC-039", Title: "Nairobi Jua Kali Solar-Repair Artisan & Chama Micro-Lender", Group: "PAT-03", Verdict: "Partial", CountryISO3: "KEN", CityDefID: "world:city:ken_nairobi", StartingAge: 26, StartingCashUSD: -1, BioSex: "female", BankingTier: "unbanked", Probes: []scenarioProbeSpec{pOpenMobileWallet(), pToggleSideHustle(modern.SideHustleSkilledHandyman), pBorrowMoneylender()}},

	// PAT-04 (7)
	{ID: "SC-043", Title: "Kyiv to Warsaw: Ukrainian Mother Under Temporary Protection & Wartime Separation", Group: "PAT-04", Verdict: "Partial", CountryISO3: "UKR", StartingAge: 30, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pApplyVisa("POL", "asylum"), pDayLabor(), pSetChildCare("daycare")}},
	{ID: "SC-044", Title: "Kuwait's Stateless Bidoon: Born Paperless in a Wealthy Petrostate", Group: "PAT-04", Verdict: "Partial", CountryISO3: "KWT", StartingAge: 22, StartingCashUSD: -1, BioSex: "male", BirthRegistered: "unregistered", Probes: []scenarioProbeSpec{pRegisterBirth(), pDayLabor(), pApplyVisa("GBR", "asylum")}},
	{ID: "SC-046", Title: "Mediterranean Crossing & the German Asylum Reception Gauntlet", Group: "PAT-04", Verdict: "Partial", CountryISO3: "DEU", ScenarioID: "refugee_to_founder", StartingCashUSD: -1, Probes: []scenarioProbeSpec{pNaturalization("DEU"), pRegularization(), pAppealDeportation(), pEnrollApprenticeship("elec_hvac")}},
	{ID: "SC-047", Title: "Bogota Self-Settled Venezuelan Doctor Navigating Credential Erasure", Group: "PAT-04", Verdict: "Partial", CountryISO3: "VEN", StartingAge: 30, StartingCashUSD: -1, BioSex: "female", StartingEducation: 82, Probes: []scenarioProbeSpec{pIrregularCrossing("COL"), pApplyJob("attending_physician"), pToggleSideHustle(modern.SideHustleGigDelivery)}},
	{ID: "SC-048", Title: "Dominican-Born of Haitian Descent: Stripped of Nationality by Court Ruling", Group: "PAT-04", Verdict: "Partial", CountryISO3: "DOM", StartingAge: 20, StartingCashUSD: -1, BioSex: "female", BirthRegistered: "unregistered", Probes: []scenarioProbeSpec{pRegisterBirth(), pAppealDeportation(), pDayLabor()}},
	{ID: "SC-050", Title: "Kampala to Amsterdam: Persecuted Ugandan LGBTQ+ Asylum Seeker", Group: "PAT-04", Verdict: "Partial", CountryISO3: "UGA", StartingAge: 24, StartingCashUSD: -1, BioSex: "male", Gender: "non_binary", Orientation: "gay", Probes: []scenarioProbeSpec{pToggleDiscreet(), pApplyVisa("NLD", "asylum"), pNaturalization("NLD")}},
	{ID: "SC-052", Title: "El Salvador to U.S. Border Asylum Detention & Safe-Third-Country Limbo", Group: "PAT-04", Verdict: "Partial", CountryISO3: "SLV", StartingAge: 24, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pIrregularCrossing("USA"), pApplyVisa("USA", "asylum"), pAppealDeportation(), pRegularization()}},

	// === SHARD 2: PAT-05 .. PAT-08 (5 Full, 35 Partial) ===
	// PAT-05 (12)
	{ID: "SC-053", Title: "Filipino Domestic Worker Mother in the Gulf Kafala System", Group: "PAT-05", Verdict: "Partial", CountryISO3: "PHL", StartingAge: 28, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pApplyVisa("KWT", "guest_worker"), pDivorce("annulment"), pDayLabor()}},
	{ID: "SC-054", Title: "Tajik Seasonal Construction Migrant on the Moscow Corridor", Group: "PAT-05", Verdict: "Partial", CountryISO3: "TJK", StartingAge: 24, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyVisa("RUS", "guest_worker"), pIrregularCrossing("RUS"), pDayLabor()}},
	{ID: "SC-056", Title: "Indian Software Engineer on the H-1B 60-Day Layoff Clock", Group: "PAT-05", Verdict: "Full", CountryISO3: "IND", StartingAge: 26, StartingCashUSD: -1, BioSex: "male", StartingEducation: 78, Probes: []scenarioProbeSpec{pApplyJob("software_engineer"), pApplyVisa("USA", "skilled_work"), pNaturalization("USA")}},
	{ID: "SC-057", Title: "Nepali Infrastructure Guest Worker in Doha", Group: "PAT-05", Verdict: "Partial", CountryISO3: "NPL", StartingAge: 25, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyVisa("QAT", "guest_worker"), pBorrowMoneylender(), pDayLabor()}},
	{ID: "SC-058", Title: "Polish Pediatric Nurse Navigating Post-Brexit UK Residency", Group: "PAT-05", Verdict: "Full", CountryISO3: "POL", StartingAge: 27, StartingCashUSD: -1, BioSex: "female", StartingEducation: 75, Probes: []scenarioProbeSpec{pApplyJob("clinical_nurse"), pApplyVisa("GBR", "skilled_work"), pTakeMortgage()}},
	{ID: "SC-059", Title: "Arriving in Madrid with $0 on an Irregular Crossing", Group: "PAT-05", Verdict: "Full", CountryISO3: "SEN", StartingAge: 23, StartingCashUSD: 0, BioSex: "male", WealthClass: "extreme_poverty", Probes: []scenarioProbeSpec{pIrregularCrossing("ESP"), pRegularization(), pDayLabor(), pAppealDeportation()}},
	{ID: "SC-060", Title: "Mexican Seasonal Greenhouse Worker on the Canadian SAWP Circuit", Group: "PAT-05", Verdict: "Partial", CountryISO3: "MEX", StartingAge: 28, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyVisa("CAN", "guest_worker"), pApplyJob("farm_operations_tech"), pDayLabor()}},
	{ID: "SC-061", Title: "Kenyan Registered Nurse Bridging to the UK Under Black Tax Pressure", Group: "PAT-05", Verdict: "Partial", CountryISO3: "KEN", StartingAge: 27, StartingCashUSD: -1, BioSex: "female", StartingEducation: 74, Probes: []scenarioProbeSpec{pApplyJob("clinical_nurse"), pApplyVisa("GBR", "skilled_work"), pNaturalization("GBR")}},
	{ID: "SC-062", Title: "Ni-Vanuatu Seasonal Horticulture Worker in Regional Australia", Group: "PAT-05", Verdict: "Partial", CountryISO3: "VUT", StartingAge: 25, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyVisa("AUS", "guest_worker"), pDayLabor(), pStartBusiness("services", "small_retail_shop", 500_000)}},
	{ID: "SC-063", Title: "Third-Culture Moroccan-French Engineer Returning to Casablanca", Group: "PAT-05", Verdict: "Partial", CountryISO3: "FRA", StartingAge: 28, StartingCashUSD: -1, BioSex: "female", StartingEducation: 78, Probes: []scenarioProbeSpec{pApplyVisa("MAR", "skilled_work"), pStartBusiness("tech", "saas_digital", 500_000)}},
	{ID: "SC-064", Title: "Moldovan Live-In Eldercare Worker (Badante) in Northern Italy", Group: "PAT-05", Verdict: "Partial", CountryISO3: "MDA", StartingAge: 36, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pApplyVisa("ITA", "guest_worker"), pRegularization(), pDayLabor()}},
	{ID: "SC-065", Title: "Digital Nomad & 10 Countries in One Lifetime Geo-Arbitrage Runner", Group: "PAT-05", Verdict: "Full", CountryISO3: "PRT", ScenarioID: "global_nomad_bucket_master", StartingCashUSD: -1, Probes: []scenarioProbeSpec{pApplyVisa("JPN", "digital_nomad"), pToggleBucketGoal(), pSwitchAltDwelling("camper_van")}},

	// PAT-06 (10)
	{ID: "SC-066", Title: "Buenos Aires Schoolteacher Surviving Triple-Digit Peso Collapse", Group: "PAT-06", Verdict: "Partial", CountryISO3: "ARG", StartingAge: 34, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pApplyJob("school_teacher"), pSwapRetailFX("usd", "buy"), pManageUnion(true)}},
	{ID: "SC-067", Title: "Istanbul Civil Engineer Squeezed by Lira Devaluation & Rent Wars", Group: "PAT-06", Verdict: "Partial", CountryISO3: "TUR", ScenarioID: "high_fx_survivor", StartingCashUSD: -1, Probes: []scenarioProbeSpec{pSwapRetailFX("usd", "buy"), pApplyJob("structural_engineer"), pApplyVisa("DEU", "skilled_work")}},
	{ID: "SC-069", Title: "Cairo Public Accountant Absorbing Pound Devaluation & Subsidy Cuts", Group: "PAT-06", Verdict: "Partial", CountryISO3: "EGY", StartingAge: 30, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyJob("staff_accountant"), pTakeCivilServiceExam(), pApplyVisa("ARE", "skilled_work")}},
	{ID: "SC-070", Title: "Toronto Renter vs. Leveraged Duplex Landlord in a Housing Crisis", Group: "PAT-06", Verdict: "Partial", CountryISO3: "CAN", StartingAge: 32, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pTakeMortgage(), pChangeHousing("rent", "apartment_1br"), pBuyAsset()}},
	{ID: "SC-072", Title: "Zurich Engineer Caught in the Swiss 1.5-Earner Motherhood Penalty", Group: "PAT-06", Verdict: "Partial", CountryISO3: "CHE", CityDefID: "world:city:che_zurich", StartingAge: 33, StartingCashUSD: -1, BioSex: "female", StartingEducation: 78, Probes: []scenarioProbeSpec{pApplyJob("structural_engineer"), pSetChildCare("daycare"), pRetire()}},
	{ID: "SC-073", Title: "Johannesburg Logistics Owner Surviving Load-Shedding & Rand Volatility", Group: "PAT-06", Verdict: "Partial", CountryISO3: "ZAF", CityDefID: "world:city:zaf_johannesburg", StartingAge: 35, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pStartBusiness("services", "small_retail_shop", 1_000_000), pApplyVisa("AUS", "skilled_work")}},
	{ID: "SC-075", Title: "Ohio Auto-Plant Technician Hit by EV Retooling & Medical Debt", Group: "PAT-06", Verdict: "Partial", CountryISO3: "USA", StartingAge: 42, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyJob("cnc_machinist"), pManageUnion(true), pCancerScreening("colonoscopy"), pFileBankruptcy()}},
	{ID: "SC-076", Title: "Silicon Valley Engineer Chasing FIRE at 35—and Meeting Sequence Risk", Group: "PAT-06", Verdict: "Partial", CountryISO3: "USA", StartingAge: 35, StartingCashUSD: 300_000_000, BioSex: "male", StartingEducation: 82, CheckEarlyFIRE: true, Probes: []scenarioProbeSpec{pBuyAsset(), pRetire()}},
	{ID: "SC-077", Title: "Seoul Chaebol Manager Facing Burnout, Jeonse Fraud & Forced Early Exit", Group: "PAT-06", Verdict: "Partial", CountryISO3: "KOR", StartingAge: 44, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pStartBusiness("services", "hospitality_venue", 2_000_000), pTakeMortgage(), pRetire()}},
	{ID: "SC-078", Title: "London Mid-Life Analyst Displaced by AI & Reinventing at 41", Group: "PAT-06", Verdict: "Partial", CountryISO3: "GBR", CityDefID: "modern:city:london", StartingAge: 41, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pApplyJob("data_analyst"), pApplyWelfare("unemployment"), pEnrollApprenticeship("elec_hvac"), pEnrollEducation("degree", "masters", "cs_ict")}},

	// PAT-07 (12)
	{ID: "SC-079", Title: "31-Year-Old Italian Architecture Graduate Living with Parents", Group: "PAT-07", Verdict: "Partial", CountryISO3: "ITA", CityDefID: "world:city:ita_milan", StartingAge: 31, StartingCashUSD: -1, BioSex: "male", StartingEducation: 76, Probes: []scenarioProbeSpec{pApplyJob("project_architect"), pTakeCivilServiceExam(), pChangeHousing("rent", "studio")}},
	{ID: "SC-080", Title: "Croatian 29-Year-Old Trapped by Touristified Rents & Reinstated Conscription", Group: "PAT-07", Verdict: "Partial", CountryISO3: "HRV", StartingAge: 29, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyJob("hotel_front_desk_lead"), pToggleSideHustle(modern.SideHustleGigDelivery), pChangeHousing("rent", "studio")}},
	{ID: "SC-081", Title: "21-Year-Old Danish Student Moving Out Under Gender-Neutral Conscription", Group: "PAT-07", Verdict: "Partial", CountryISO3: "DNK", CityDefID: "world:city:dnk_aarhus", StartingAge: 21, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pEnrollEducation("degree", "bachelors", "cs_ict"), pChangeHousing("roommates", "studio")}},
	{ID: "SC-082", Title: "South Korean Youth Caught Between 18-Month Conscription & Hell Joseon", Group: "PAT-07", Verdict: "Partial", CountryISO3: "KOR", StartingAge: 18, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pTakeCivilServiceExam(), pAuditionIdol(), pEnterProDraft("kbo"), pApplyMilitaryAcademy("officer")}},
	{ID: "SC-083", Title: "Singaporean Young Adult Navigating 24-Month NS & the HDB BTO Marriage Clock", Group: "PAT-07", Verdict: "Partial", CountryISO3: "SGP", StartingAge: 18, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pMarry(), pTakeMortgage(), pBuyAsset()}},
	{ID: "SC-084", Title: "Osaka Hikikomori Confronting the 8050 Crisis", Group: "PAT-07", Verdict: "Partial", CountryISO3: "JPN", CityDefID: "world:city:jpn_osaka", StartingAge: 32, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pManageSpecialNeeds("", true), pSetParentCare("family_hands_on"), pDayLabor()}},
	{ID: "SC-085", Title: "Chinese Graduate Lying Flat (Tangping) as a Full-Time Child", Group: "PAT-07", Verdict: "Partial", CountryISO3: "CHN", StartingAge: 24, StartingCashUSD: -1, BioSex: "female", StartingEducation: 74, Probes: []scenarioProbeSpec{pTakeCivilServiceExam(), pSetParentCare("family_hands_on"), pToggleSideHustle(modern.SideHustleFreelanceConsulting)}},
	{ID: "SC-086", Title: "Israeli 18-Year-Old Navigating Gender-Neutral Draft & Reserve Disruptions", Group: "PAT-07", Verdict: "Partial", CountryISO3: "ISR", CityDefID: "world:city:isr_tel_aviv", StartingAge: 18, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pApplyJob("software_engineer"), pStartBusiness("tech", "saas_digital", 500_000), pApplyVisa("DEU", "skilled_work")}},
	{ID: "SC-087", Title: "Swiss Apprentice Balancing Male Conscription & Early Debt-Free Independence", Group: "PAT-07", Verdict: "Full", CountryISO3: "CHE", StartingAge: 18, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pEnrollApprenticeship("elec_hvac"), pApplyJob("apprentice_tradesperson"), pChangeHousing("rent", "studio")}},
	{ID: "SC-088", Title: "US Millennial Graduate Squeezed by Non-Dischargeable Student Debt", Group: "PAT-07", Verdict: "Partial", CountryISO3: "USA", StartingAge: 26, StartingCashUSD: -1, BioSex: "female", StartingEducation: 74, Probes: []scenarioProbeSpec{pEnrollEducation("degree", "masters", "economics_finance"), pFileBankruptcy(), pChangeHousing("rent", "studio")}},
	{ID: "SC-090", Title: "Coming Out to a Conservative Family: Acceptance vs. Disownment", Group: "PAT-07", Verdict: "Partial", CountryISO3: "POL", StartingAge: 20, StartingCashUSD: -1, BioSex: "male", Orientation: "gay", Probes: []scenarioProbeSpec{pToggleDiscreet(), pApplyJob("line_cook_barista"), pMarry()}},
	{ID: "SC-091", Title: "Tunisian Female STEM Graduate Facing the MENA Education-Employment Paradox", Group: "PAT-07", Verdict: "Partial", CountryISO3: "TUN", StartingAge: 24, StartingCashUSD: -1, BioSex: "female", StartingEducation: 76, Probes: []scenarioProbeSpec{pApplyJob("structural_engineer"), pTakeCivilServiceExam(), pApplyVisa("FRA", "skilled_work")}},

	// PAT-08 (6)
	{ID: "SC-094", Title: "Filipino Chief Mate on a Flag-of-Convenience Container Ship", Group: "PAT-08", Verdict: "Partial", CountryISO3: "PHL", StartingAge: 30, StartingCashUSD: -1, BioSex: "male", ExpectedCareers: []string{"deck_cadet", "ship_navigation_officer", "merchant_marine_captain"}, Probes: []scenarioProbeSpec{pApplyJob("ship_navigation_officer"), pTakeMortgage()}},
	{ID: "SC-096", Title: "Western Australian Pilbara FIFO Iron-Ore Haul-Truck Operator", Group: "PAT-08", Verdict: "Partial", CountryISO3: "AUS", StartingAge: 28, StartingCashUSD: -1, BioSex: "female", ExpectedCareers: []string{"mine_technician", "mining_engineer", "mining_operations_director"}, Probes: []scenarioProbeSpec{pApplyJob("mine_technician"), pTakeMortgage()}},
	{ID: "SC-098", Title: "Siberian Arctic Gas-Field Vakhta Rotational Technician", Group: "PAT-08", Verdict: "Partial", CountryISO3: "RUS", StartingAge: 32, StartingCashUSD: -1, BioSex: "male", ExpectedCareers: []string{"field_technician", "plant_engineer", "mine_technician"}, Probes: []scenarioProbeSpec{pApplyJob("field_technician"), pTakeMortgage()}},
	{ID: "SC-100", Title: "Chilean High-Altitude Andean Copper & Lithium Rotational Geologist", Group: "PAT-08", Verdict: "Partial", CountryISO3: "CHL", StartingAge: 31, StartingCashUSD: -1, BioSex: "female", ExpectedCareers: []string{"mine_technician", "mining_engineer"}, Probes: []scenarioProbeSpec{pApplyJob("mining_engineer"), pTakeMortgage()}},
	{ID: "SC-103", Title: "Fijian UN Peacekeeping Soldier Cycling Through Middle East Buffer Zones", Group: "PAT-08", Verdict: "Partial", CountryISO3: "FJI", StartingAge: 27, StartingCashUSD: -1, BioSex: "male", ExpectedCareers: []string{"enlisted_specialist", "non_commissioned_officer", "commissioned_officer"}, Probes: []scenarioProbeSpec{pApplyJob("enlisted_specialist"), pApplyMilitaryAcademy("officer")}},
	{ID: "SC-104", Title: "Indian Foreign Service Diplomat on Rotating Hardship Postings", Group: "PAT-08", Verdict: "Partial", CountryISO3: "IND", CityDefID: "world:city:ind_new_delhi", StartingAge: 28, StartingCashUSD: -1, BioSex: "female", StartingEducation: 80, ExpectedCareers: []string{"foreign_service_officer", "senior_diplomat", "ambassador_policy_director"}, Probes: []scenarioProbeSpec{pTakeCivilServiceExam(), pApplyJob("foreign_service_officer")}},

	// === SHARD 3: PAT-09 .. PAT-12 (1 Full, 37 Partial) ===
	// PAT-09 (10)
	{ID: "SC-105", Title: "Favela Youth in the Crossfire of Faction Turf and Police Raids", Group: "PAT-09", Verdict: "Partial", CountryISO3: "BRA", CityDefID: "world:city:bra_rio_de_janeiro", StartingAge: 19, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pCommitOffense(modern.OffensePettyTheft), pJoinSyndicate("cartel"), pChangeBelief("convert", "protestant")}},
	{ID: "SC-106", Title: "Swept Up Under the State of Exception: Mass-Detention Limbo", Group: "PAT-09", Verdict: "Partial", CountryISO3: "SLV", CityDefID: "world:city:slv_san_salvador", StartingAge: 24, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pAppealWrongfulReject("latest"), pIrregularCrossing("USA")}},
	{ID: "SC-107", Title: "Borderland Extortion and Reluctant Cartel Logistics", Group: "PAT-09", Verdict: "Partial", CountryISO3: "MEX", StartingAge: 28, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pEstablishHomestead("heritage_orchard"), pCommitOffense(modern.OffenseSmugglingRun), pJoinSyndicate("cartel"), pManageSyndicateRacket("smuggling_corridor")}},
	{ID: "SC-109", Title: "Revolving-Door Parole, Cash Bail, and Collateral Exclusion", Group: "PAT-09", Verdict: "Partial", CountryISO3: "USA", StartingAge: 26, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pCommitOffense(modern.OffenseBurglary), pDayLabor(), pEnrollApprenticeship("elec_hvac")}},
	{ID: "SC-110", Title: "Wrongful Conviction and a 22-Year DNA Exoneration Fight", Group: "PAT-09", Verdict: "Partial", CountryISO3: "USA", StartingAge: 30, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pAppealWrongfulReject("wc_forged_110"), pAppealWrongfulReject("latest")}},
	{ID: "SC-111", Title: "From Cape Flats Parolee to Elected Municipal Reformer", Group: "PAT-09", Verdict: "Partial", CountryISO3: "ZAF", CityDefID: "world:city:zaf_cape_town", StartingAge: 32, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pDeclareCandidacy(1), pFoundParty(), pDayLabor()}},
	{ID: "SC-113", Title: "Witness Protection: Total Identity Wipe in a Strange Town", Group: "PAT-09", Verdict: "Partial", CountryISO3: "ITA", CityDefID: "world:city:ita_naples", StartingAge: 30, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pJoinSyndicate("mafia_camorra"), pCommitOffense(modern.OffenseAutoTheft)}},
	{ID: "SC-114", Title: "Public Philanthropist by Day, Illicit Smuggling Boss by Night", Group: "PAT-09", Verdict: "Partial", CountryISO3: "NGA", CityDefID: "modern:city:lagos", StartingAge: 36, StartingCashUSD: -1, BioSex: "male", WealthClass: "affluent", Probes: []scenarioProbeSpec{pCreateFoundation(), pCommitOffense(modern.OffenseSmugglingRun), pJoinSyndicate("cartel")}},
	{ID: "SC-115", Title: "Procurement Official Climbing the Kleptocratic Kickback Ladder", Group: "PAT-09", Verdict: "Partial", CountryISO3: "KAZ", CityDefID: "world:city:kaz_almaty", StartingAge: 34, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyCivicAppt(1), pOffshoreTransfer(), pCommitOffense(modern.OffenseEmbezzlement)}},
	{ID: "SC-117", Title: "Rock-Bottom Sabotage to Honest Comeback at Age 30", Group: "PAT-09", Verdict: "Partial", CountryISO3: "CAN", StartingAge: 28, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pEnterShelter("public_shelter"), pRehabProgram(modern.HabitAlcohol, "outpatient"), pDayLabor(), pEnrollApprenticeship("elec_hvac")}},

	// PAT-10 (13)
	{ID: "SC-118", Title: "Sandwich-Generation Daughter in a Super-Aged Tokyo Suburb", Group: "PAT-10", Verdict: "Partial", CountryISO3: "JPN", CityDefID: "modern:city:tokyo", StartingAge: 42, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pSetParentCare("family_hands_on"), pSetChildCare("daycare"), pRetire()}},
	{ID: "SC-119", Title: "Familistic Care Crunch Between Frail Parents and a Co-Residing Adult Son", Group: "PAT-10", Verdict: "Partial", CountryISO3: "ITA", CityDefID: "world:city:ita_naples", StartingAge: 48, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pSetParentCare("in_home_aide"), pRetire()}},
	{ID: "SC-120", Title: "Midlife Career vs. Memory-Care Exhaustion in the American Suburbs", Group: "PAT-10", Verdict: "Partial", CountryISO3: "USA", StartingAge: 46, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pSetParentCare("assisted_facility"), pBuyAsset()}},
	{ID: "SC-121", Title: "Black Tax First-Generation Earner Carrying an Extended Household", Group: "PAT-10", Verdict: "Partial", CountryISO3: "ZAF", CityDefID: "world:city:zaf_johannesburg", StartingAge: 30, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pSetParentCare("family_hands_on"), pBorrowMoneylender(), pApplyVisa("GBR", "skilled_work")}},
	{ID: "SC-122", Title: "Urban Professional Tethered by Mobile-Money Kin Requests", Group: "PAT-10", Verdict: "Partial", CountryISO3: "KEN", CityDefID: "world:city:ken_nairobi", StartingAge: 31, StartingCashUSD: -1, BioSex: "female", BankingTier: "unbanked", Probes: []scenarioProbeSpec{pOpenMobileWallet(), pBorrowMoneylender(), pTakeMortgage()}},
	{ID: "SC-123", Title: "Skip-Generation Grandmother Raising Left-Behind Grandchildren Under Hukou Limits", Group: "PAT-10", Verdict: "Partial", CountryISO3: "CHN", StartingAge: 58, StartingCashUSD: -1, BioSex: "female", SocialStratum: "hukou_rural", Probes: []scenarioProbeSpec{pAcceptKinship(), pSetParentCare("family_hands_on"), pRetire()}},
	{ID: "SC-124", Title: "Licensed Foster Carer and Sudden Kinship Guardian in a Crowded Home", Group: "PAT-10", Verdict: "Partial", CountryISO3: "AUS", CityDefID: "world:city:aus_brisbane", StartingAge: 36, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pBecomeFosterParent(), pAcceptKinship(), pManageSpecialNeeds("early_intervention", false)}},
	{ID: "SC-125", Title: "Solo Mother Fighting Family Court and Welfare Benefit Cliffs", Group: "PAT-10", Verdict: "Partial", CountryISO3: "GBR", CityDefID: "world:city:gbr_leeds", StartingAge: 29, StartingCashUSD: -1, BioSex: "female", FamilyStructure: modern.FamilyStructSingleParent, Probes: []scenarioProbeSpec{pDivorce("contested"), pApplyWelfare("basic_aid"), pSetChildCare("daycare")}},
	{ID: "SC-126", Title: "Patrilocal Daughter-in-Law Bound to Eldercare and a Disabled Child", Group: "PAT-10", Verdict: "Partial", CountryISO3: "IND", StartingAge: 27, StartingCashUSD: -1, BioSex: "female", SocialStratum: "sc_dalit", Probes: []scenarioProbeSpec{pManageSpecialNeeds("early_intervention", false), pSetParentCare("family_hands_on"), pToggleSideHustle(modern.SideHustleDigitalMicroshop)}},
	{ID: "SC-127", Title: "Swiss 1.5-Earner Mother Trapped by Childcare Costs and Pension Gaps", Group: "PAT-10", Verdict: "Partial", CountryISO3: "CHE", CityDefID: "world:city:che_zurich", StartingAge: 34, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pSetChildCare("daycare"), pDivorce("amicable"), pEnrollEducation("degree", "masters", "economics_finance")}},
	{ID: "SC-128", Title: "Secret Second Family Across Two Cities Where Divorce Is Illegal", Group: "PAT-10", Verdict: "Partial", CountryISO3: "PHL", CityDefID: "world:city:phl_manila", StartingAge: 36, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pStartAffair(), pDivorce("amicable"), pHirePI()}},
	{ID: "SC-129", Title: "Sole Breadwinner Son Under Conscription Delay and Nafaqah Duty", Group: "PAT-10", Verdict: "Partial", CountryISO3: "EGY", CityDefID: "world:city:egy_alexandria", StartingAge: 24, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pSetParentCare("family_hands_on"), pToggleSideHustle(modern.SideHustleSkilledHandyman), pApplyVisa("SAU", "guest_worker")}},
	{ID: "SC-130", Title: "Divorced Mother Navigating Sectarian Custody Courts and Crisis Collapse", Group: "PAT-10", Verdict: "Partial", CountryISO3: "LBN", CityDefID: "world:city:lbn_beirut", StartingAge: 33, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pDivorce("contested"), pSetParentCare("family_hands_on"), pApplyJob("clinical_nurse")}},

	// PAT-11 (12)
	{ID: "SC-131", Title: "Employer-Insurance Cliff and Medical Bankruptcy After a Cancer Diagnosis", Group: "PAT-11", Verdict: "Partial", CountryISO3: "USA", StartingAge: 44, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pCancerScreening("mammography"), pClinicWorkup("symptom_workup"), pFileBankruptcy()}},
	{ID: "SC-132", Title: "Autoimmune Diagnosis Under Universal Single-Payer Healthcare", Group: "PAT-11", Verdict: "Partial", CountryISO3: "SWE", CityDefID: "world:city:swe_gothenburg", StartingAge: 36, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pApplyJob("licensed_architect"), pClinicWorkup("symptom_workup"), pUpdateRoutineHabits(80, 80)}},
	{ID: "SC-133", Title: "Catastrophic Out-of-Pocket Cardiac Surgery Wiping Out Smallholder Equity", Group: "PAT-11", Verdict: "Partial", CountryISO3: "IND", StartingAge: 48, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pClinicWorkup("symptom_workup"), pBorrowMoneylender(), pEstablishHomestead("permaculture_garden")}},
	{ID: "SC-134", Title: "Garment Worker's Chronic Respiratory Illness Under Out-of-Pocket Drug Costs", Group: "PAT-11", Verdict: "Partial", CountryISO3: "BGD", CityDefID: "world:city:bgd_dhaka", StartingAge: 34, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pClinicWorkup("symptom_workup"), pDayLabor(), pBorrowMoneylender()}},
	{ID: "SC-135", Title: "Male Excess Mortality: Industrial Wear, Alcohol Coping, and Early Cardiac Risk", Group: "PAT-11", Verdict: "Partial", CountryISO3: "RUS", StartingAge: 46, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyJob("cnc_machinist"), pRehabProgram(modern.HabitAlcohol, "outpatient"), pUpdateRoutineHabits(75, 70)}},
	{ID: "SC-136", Title: "Sugarcane Cutter's Chronic Kidney Disease in the Heat Belt", Group: "PAT-11", Verdict: "Partial", CountryISO3: "NIC", StartingAge: 36, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pDayLabor(), pClinicWorkup("symptom_workup"), pRequestAccommodation("workplace_iep")}},
	{ID: "SC-137", Title: "Silicosis, Multidrug-Resistant TB, and Cross-Border Mine Retrenchment", Group: "PAT-11", Verdict: "Partial", CountryISO3: "LSO", StartingAge: 40, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyJob("mine_technician"), pApplyVisa("ZAF", "guest_worker"), pApplyWelfare("basic_aid")}},
	{ID: "SC-139", Title: "Olympic Gymnastics Prodigy Sidelined by a Spinal Injury at 21", Group: "PAT-11", Verdict: "Partial", CountryISO3: "ROU", CityDefID: "world:city:rou_bucharest", StartingAge: 21, StartingCashUSD: -1, BioSex: "female", Disability: modern.DisabilityPresetMobilityG2, Probes: []scenarioProbeSpec{pCompeteOlympics("swimming", true), pRequestAccommodation("workplace_iep"), pEnrollEducation("degree", "bachelors", "psychology_social")}},
	{ID: "SC-140", Title: "Autistic Adult Navigating Sensory Overload, Accommodations, and Bereavement Memory", Group: "PAT-11", Verdict: "Full", CountryISO3: "NLD", CityDefID: "world:city:nld_utrecht", StartingAge: 28, StartingCashUSD: -1, BioSex: "female", Gender: "non_binary", Disability: modern.DisabilityPresetAutism, Probes: []scenarioProbeSpec{pRequestAccommodation("workplace_iep"), pRequestAccommodation("late_diagnosis"), pUpdateRoutineHabits(85, 80)}},
	{ID: "SC-141", Title: "Insulin Rationing Under Sanctions and Hyperinflationary Drug Shortages", Group: "PAT-11", Verdict: "Partial", CountryISO3: "IRN", CityDefID: "world:city:irn_isfahan", StartingAge: 27, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pSanctionsLicense(), pApplyVisa("DEU", "skilled_work"), pClinicWorkup("symptom_workup")}},
	{ID: "SC-142", Title: "Ten Years of Bedroom Isolation (Hikikomori) Colliding with the 8050 Crisis", Group: "PAT-11", Verdict: "Partial", CountryISO3: "JPN", CityDefID: "world:city:jpn_osaka", StartingAge: 34, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pManageSpecialNeeds("", true), pDayLabor(), pSetParentCare("family_hands_on")}},
	{ID: "SC-143", Title: "The 112-Year Witness: Supercentenarian Longevity in Sardinia", Group: "PAT-11", Verdict: "Partial", CountryISO3: "ITA", StartingAge: 78, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pUpdateRoutineHabits(90, 90), pToggleRitual("evening_journaling"), pRetire()}},

	// PAT-12 (3)
	{ID: "SC-154", Title: "Breaking Caste Endogamy and Surviving a Village Khap Social Boycott", Group: "PAT-12", Verdict: "Partial", CountryISO3: "IND", CityDefID: "world:city:ind_new_delhi", StartingAge: 25, StartingCashUSD: -1, BioSex: "female", SocialStratum: "sc_dalit", Probes: []scenarioProbeSpec{pMarry(), pChangeBelief("step_back", "")}},
	{ID: "SC-155", Title: "Boarding-House Pressure Cooker: Twelve Erratic Residents Under One Roof", Group: "PAT-12", Verdict: "Partial", CountryISO3: "NZL", CityDefID: "world:city:nzl_auckland", StartingAge: 26, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pSwitchAltDwelling("intentional_cohousing"), pDayLabor()}},
	{ID: "SC-156", Title: "Caught Between Conservative Parish Policing and Assertive Laicite", Group: "PAT-12", Verdict: "Partial", CountryISO3: "FRA", CityDefID: "world:city:fra_paris", StartingAge: 25, StartingCashUSD: -1, BioSex: "female", Religion: string(modern.ReligionSunniIslam), Religiosity: string(modern.ReligiosityDevout), Probes: []scenarioProbeSpec{pApplyJob("school_teacher"), pChangeBelief("deepen_practice", ""), pApplyVisa("GBR", "skilled_work")}},

	// === SHARD 4: PAT-13 .. PAT-16 (12 Full, 20 Partial) ===
	// PAT-13 (7)
	{ID: "SC-157", Title: "Grassroots Organizer to Head of State", Group: "PAT-13", Verdict: "Full", CountryISO3: "CHL", CityDefID: "world:city:chl_valparaiso", StartingAge: 30, StartingCashUSD: -1, BioSex: "female", StartingEducation: 75, Probes: []scenarioProbeSpec{pFoundParty(), pDeclareCandidacy(1), pDraftLegislation()}},
	{ID: "SC-158", Title: "Underground Journalist & Draft-Age Dissident Under Military Junta", Group: "PAT-13", Verdict: "Partial", CountryISO3: "MMR", CityDefID: "world:city:mmr_mandalay", StartingAge: 24, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyJob("junior_reporter"), pAttemptDefection(), pIrregularCrossing("THA")}},
	{ID: "SC-159", Title: "Wartime Conscription Emigre & Relocated Engineer", Group: "PAT-13", Verdict: "Partial", CountryISO3: "RUS", CityDefID: "modern:city:moscow", StartingAge: 27, StartingCashUSD: -1, BioSex: "male", StartingEducation: 76, Probes: []scenarioProbeSpec{pApplyJob("software_engineer"), pApplyVisa("SRB", "skilled_work"), pSanctionsLicense()}},
	{ID: "SC-161", Title: "Intelligence & Defense Whistleblower in Permanent Exile", Group: "PAT-13", Verdict: "Partial", CountryISO3: "USA", StartingAge: 31, StartingCashUSD: -1, BioSex: "male", StartingEducation: 80, Probes: []scenarioProbeSpec{pApplyJob("junior_defense_analyst"), pAttemptDefection(), pApplyVisa("ISL", "asylum")}},
	{ID: "SC-163", Title: "Unelected Power Broker, Shadow Lobbyist & Media Baron", Group: "PAT-13", Verdict: "Partial", CountryISO3: "ITA", StartingAge: 42, StartingCashUSD: -1, BioSex: "male", WealthClass: "ultra_wealthy", Probes: []scenarioProbeSpec{pLobbyPolicy("pro_market_tilt"), pHirePI(), pLaunchProxyFight()}},
	{ID: "SC-165", Title: "Radical Climate & Labor Activist: Litigation vs. Direct Action", Group: "PAT-13", Verdict: "Partial", CountryISO3: "ZAF", CityDefID: "world:city:zaf_johannesburg", StartingAge: 29, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pManageUnion(true), pFileCivilLawsuit(), pDeclareCandidacy(1)}},
	{ID: "SC-169", Title: "Public School Teacher Rising to District Superintendent Under Patronage Capture", Group: "PAT-13", Verdict: "Partial", CountryISO3: "MEX", StartingAge: 35, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pApplyJob("school_teacher"), pManageUnion(true), pApplyCivicAppt(1)}},

	// PAT-14 (12)
	{ID: "SC-170", Title: "Olympic Prodigy Sidelined by Catastrophic Injury at 21", Group: "PAT-14", Verdict: "Partial", CountryISO3: "CHN", StartingAge: 20, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pCompeteOlympics("swimming", false), pApplyJob("youth_coach")}},
	{ID: "SC-171", Title: "Youth Football Academy Gamble from Coastal Brazil to Europe", Group: "PAT-14", Verdict: "Partial", CountryISO3: "BRA", CityDefID: "modern:city:sao_paulo", StartingAge: 18, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pEnterProDraft("soccer_pyramid"), pApplyVisa("PRT", "skilled_work")}},
	{ID: "SC-172", Title: "Viral Bedroom Streamer & Attention-Economy Burnout", Group: "PAT-14", Verdict: "Partial", CountryISO3: "CAN", StartingAge: 21, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pSetCreatorPolicy("consistent"), pToggleSideHustle(modern.SideHustleCreatorChannel), pBuyAsset()}},
	{ID: "SC-173", Title: "Uncompromising Indie Filmmaker & Novelist Refusing Commercial Cuts", Group: "PAT-14", Verdict: "Partial", CountryISO3: "FRA", CityDefID: "world:city:fra_paris", StartingAge: 27, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pStartCreative("book_doc", 150_000), pStartCreative("film", 500_000), pStartPassionProject("handbuilt_violin")}},
	{ID: "SC-174", Title: "Nobel-Race Frontier Scientist in the Cutthroat Tenure Pipeline", Group: "PAT-14", Verdict: "Partial", CountryISO3: "DEU", CityDefID: "world:city:deu_munich", StartingAge: 30, StartingCashUSD: -1, BioSex: "female", StartingEducation: 85, Probes: []scenarioProbeSpec{pPublishPaper(), pStartPrototype("biotech_kit", 2_000_000), pApplyJob("research_assistant")}},
	{ID: "SC-175", Title: "High-Stakes Emergency Trauma Surgeon Under Malpractice & Moral Injury", Group: "PAT-14", Verdict: "Full", CountryISO3: "USA", StartingAge: 30, StartingCashUSD: -1, BioSex: "female", StartingEducation: 88, Probes: []scenarioProbeSpec{pApplyJob("medical_resident"), pUpdateRoutineHabits(65, 70), pFileCivilLawsuit()}},
	{ID: "SC-176", Title: "Tech Startup Founder Riding Venture Boom-or-Bust Cycles", Group: "PAT-14", Verdict: "Full", CountryISO3: "ISR", CityDefID: "world:city:isr_tel_aviv", StartingAge: 26, StartingCashUSD: -1, BioSex: "male", StartingEducation: 78, Probes: []scenarioProbeSpec{pStartBusiness("tech", "saas_digital", 500_000), pBuyAsset(), pFileBankruptcy()}},
	{ID: "SC-177", Title: "K-Pop Idol Trainee on the Multi-Year Debt & Contract Treadmill", Group: "PAT-14", Verdict: "Full", CountryISO3: "KOR", StartingAge: 17, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pAuditionIdol(), pToggleRitual("evening_journaling")}},
	{ID: "SC-178", Title: "Near-Miss Conservatory Violinist Pivoting Careers at Age 30", Group: "PAT-14", Verdict: "Full", CountryISO3: "AUT", StartingAge: 28, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pAuditionSymphony(), pEnrollEducation("degree", "bachelors", "economics_finance"), pApplyJob("musician_session_player")}},
	{ID: "SC-179", Title: "Blue-Collar Master Welder & Port Union Organizer", Group: "PAT-14", Verdict: "Partial", CountryISO3: "AUS", StartingAge: 26, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pEnrollApprenticeship("industrial_cnc"), pApplyJob("cnc_machinist"), pManageUnion(true), pDeclareCandidacy(1)}},
	{ID: "SC-180", Title: "Celebrity Philanthropist & Public Hypocrite Surviving a Leaked Scandal", Group: "PAT-14", Verdict: "Partial", CountryISO3: "ARE", StartingAge: 38, StartingCashUSD: -1, BioSex: "male", WealthClass: "ultra_wealthy", Probes: []scenarioProbeSpec{pCreateFoundation(), pOffshoreTransfer(), pCommitOffense(modern.OffenseShellTaxFraud)}},
	{ID: "SC-182", Title: "Esports Prodigy Facing the Age-23 Reflex Cliff & Mandatory National Service", Group: "PAT-14", Verdict: "Full", CountryISO3: "SGP", StartingAge: 19, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pApplyJob("esports_rookie"), pBuyAsset()}},

	// PAT-15 (2)
	{ID: "SC-188", Title: "Last Master Artisan of a Hollowed-Out Japanese Mountain Village", Group: "PAT-15", Verdict: "Partial", CountryISO3: "JPN", StartingAge: 58, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pStartPassionProject("handbuilt_violin"), pStartBusiness("services", "small_retail_shop", 500_000), pRetire()}},
	{ID: "SC-194", Title: "Left-Behind Elders Raising Grandchildren in a Hollowed-Out Rural Village", Group: "PAT-15", Verdict: "Partial", CountryISO3: "CHN", StartingAge: 62, StartingCashUSD: -1, BioSex: "female", SocialStratum: "hukou_rural", Probes: []scenarioProbeSpec{pAcceptKinship(), pEstablishHomestead("permaculture_garden"), pRetire()}},

	// PAT-16 (11)
	{ID: "SC-196", Title: "Perpetual Van-Life Nomad & Seasonal Adventure Guide", Group: "PAT-16", Verdict: "Partial", CountryISO3: "NZL", StartingAge: 24, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pSwitchAltDwelling("camper_van"), pDayLabor(), pApplyVisa("CAN", "digital_nomad")}},
	{ID: "SC-197", Title: "Off-Grid Solar, Well & Timber Homesteader Escaping Urban Burnout", Group: "PAT-16", Verdict: "Full", CountryISO3: "PRT", StartingAge: 34, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pSwitchAltDwelling("off_grid_cabin"), pEstablishHomestead("permaculture_garden"), pToggleSideHustle(modern.SideHustleSkilledHandyman)}},
	{ID: "SC-198", Title: "Digital Nomad & Multi-Passport Sovereign Tax Optimizer", Group: "PAT-16", Verdict: "Full", CountryISO3: "EST", CityDefID: "world:city:est_tallinn", StartingAge: 27, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pStartBusiness("tech", "saas_digital", 500_000), pApplyVisa("PRT", "digital_nomad"), pOffshoreTransfer(), pNaturalization("PRT")}},
	{ID: "SC-199", Title: "10 Countries in One Lifetime Global Nomad Odyssey", Group: "PAT-16", Verdict: "Full", CountryISO3: "NLD", StartingAge: 26, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pToggleBucketGoal(), pApplyVisa("JPN", "digital_nomad"), pNaturalization("JPN")}},
	{ID: "SC-200", Title: "Secular Ascetic & Radical Minimalist Vow Outside Consumption", Group: "PAT-16", Verdict: "Full", CountryISO3: "JPN", StartingAge: 30, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pTakeLifeVow(modern.VowMinimalist4Items), pTakeLifeVow(modern.VowZeroDebt), pToggleRitual("evening_journaling"), pDonateCharity()}},
	{ID: "SC-201", Title: "No-Job Hustler Zero-Employment Lifetime Challenge", Group: "PAT-16", Verdict: "Full", CountryISO3: "USA", StartingAge: 25, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pDayLabor(), pToggleSideHustle(modern.SideHustleDigitalMicroshop), pStartCreative("book_doc", 150_000), pBuyAsset()}},
	{ID: "SC-203", Title: "Same City, Three Birth Cohorts (1960 vs. 2000 vs. 2026)", Group: "PAT-16", Verdict: "Partial", CountryISO3: "GBR", StartingAge: 20, BirthEra: "1960", StartingCashUSD: -1, BioSex: "male", CheckEraScaling: true, Probes: []scenarioProbeSpec{pEnrollEducation("degree", "bachelors", "economics_finance"), pChangeHousing("rent", "studio"), pBuyAsset()}},
	{ID: "SC-204", Title: "Controlled-Inequality A/B Twins & What If Timeline-Branch Lab", Group: "PAT-16", Verdict: "Full", CountryISO3: "DNK", CityDefID: "world:city:dnk_aarhus", StartingAge: 21, StartingCashUSD: -1, BioSex: "female", MultipleBirth: modern.MultipleModeMZTwin, Probes: []scenarioProbeSpec{pEnrollEducation("degree", "bachelors", "cs_ict"), pApplyWelfare("unemployment"), pChangeHousing("rent", "studio")}},
	{ID: "SC-205", Title: "Pure Trait-Locked Ironman (Volatile Chaos vs. Unbreakable Saint)", Group: "PAT-16", Verdict: "Partial", CountryISO3: "POL", CityDefID: "world:city:pol_krakow", StartingAge: 25, StartingCashUSD: -1, BioSex: "female", Ironman: true, Probes: []scenarioProbeSpec{pTakeLifeVow(modern.VowRadicalGenerous), pDonateCharity()}},
	{ID: "SC-206", Title: "Global Genealogy Spread (100 Descendants Multi-Continent Tree)", Group: "PAT-16", Verdict: "Partial", CountryISO3: "ARG", StartingAge: 24, StartingCashUSD: -1, BioSex: "male", Probes: []scenarioProbeSpec{pMarry(), pStartAffair(), pApplyVisa("ITA", "skilled_work")}},
	{ID: "SC-207", Title: "Hands-Off RealLives Biographical Observer (Weighted Global Birth-Lottery)", Group: "PAT-16", Verdict: "Partial", CountryISO3: "NGA", CityDefID: "modern:city:lagos", StartingAge: 0, StartingCashUSD: -1, BioSex: "female", Probes: []scenarioProbeSpec{pToggleAutopilot(true), pRegisterBirth()}},

	// === SHARD 5: CAR-01 .. CAR-78 (16 Full, 39 Partial = 55) ===
	// FAM-01 (3)
	{ID: "CAR-01", Title: "The Split-Second Alley Stop (Beat Patrol)", Group: "FAM-01", Verdict: "Partial", CountryISO3: "USA", StartingAge: 24, StartingCashUSD: -1, ExpectedCareers: []string{"police_patrol_officer"}, Probes: []scenarioProbeSpec{pApplyJob("police_patrol_officer"), pManageUnion(true)}},
	{ID: "CAR-02", Title: "The Golden 48 & the Compromised Witness (Homicide Detective)", Group: "FAM-01", Verdict: "Partial", CountryISO3: "USA", StartingAge: 32, StartingCashUSD: -1, ExpectedCareers: []string{"criminal_detective", "police_commissioner"}, Probes: []scenarioProbeSpec{pApplyJob("criminal_detective"), pManageUnion(true)}},
	{ID: "CAR-04", Title: "The Envelope in the Locker (Internal Affairs vs Corrupt Precinct)", Group: "FAM-01", Verdict: "Partial", CountryISO3: "USA", StartingAge: 34, StartingCashUSD: -1, ExpectedCareers: []string{"criminal_detective", "police_commissioner"}, Probes: []scenarioProbeSpec{pApplyJob("criminal_detective"), pHirePI()}},

	// FAM-02 (2)
	{ID: "CAR-05", Title: "The Sagging Truss Roof (Municipal Structure Fire)", Group: "FAM-02", Verdict: "Partial", CountryISO3: "USA", StartingAge: 26, StartingCashUSD: -1, ExpectedCareers: []string{"firefighter_rescue", "emergency_battalion_chief"}, Probes: []scenarioProbeSpec{pApplyJob("firefighter_rescue"), pManageUnion(true)}},
	{ID: "CAR-07", Title: "Hour 18 on the Private Rig (Urban Paramedic)", Group: "FAM-02", Verdict: "Partial", CountryISO3: "USA", StartingAge: 23, StartingCashUSD: -1, ExpectedCareers: []string{"paramedic_responder"}, Probes: []scenarioProbeSpec{pApplyJob("paramedic_responder"), pEnrollEducation("degree", "bachelors", "pharmacy_nursing")}},

	// FAM-03 (4)
	{ID: "CAR-09", Title: "Two Bleeding Patients, One Operating Room (ER / Trauma Surgeon)", Group: "FAM-03", Verdict: "Partial", CountryISO3: "USA", StartingAge: 30, StartingCashUSD: -1, StartingEducation: 86, ExpectedCareers: []string{"surgical_resident", "emergency_physician", "attending_surgeon", "senior_surgeon", "chief_of_surgery"}, Probes: []scenarioProbeSpec{pApplyJob("surgical_resident"), pApplyJob("emergency_physician"), pFileCivilLawsuit()}},
	{ID: "CAR-10", Title: "The Only Doctor for 120 Kilometers (Rural Primary-Care Physician)", Group: "FAM-03", Verdict: "Partial", CountryISO3: "CAN", StartingAge: 32, StartingCashUSD: -1, StartingEducation: 85, ExpectedCareers: []string{"medical_resident", "attending_physician"}, Probes: []scenarioProbeSpec{pApplyJob("attending_physician"), pStartBusiness("healthcare", "private_practice", 1_000_000)}},
	{ID: "CAR-11", Title: "Short-Staffed 1:4 ICU Ratio & Travel Arbitrage (ICU / Travel Nurse)", Group: "FAM-03", Verdict: "Partial", CountryISO3: "USA", StartingAge: 27, StartingCashUSD: -1, StartingEducation: 74, ExpectedCareers: []string{"clinical_nurse", "senior_clinical_nurse", "nurse_practitioner", "director_of_nursing"}, Probes: []scenarioProbeSpec{pApplyJob("clinical_nurse"), pManageUnion(true)}},
	{ID: "CAR-12", Title: "The Unconfirmed Cluster Before the Festival (Epidemiologist / Psychiatrist)", Group: "FAM-03", Verdict: "Partial", CountryISO3: "GBR", StartingAge: 33, StartingCashUSD: -1, StartingEducation: 84, ExpectedCareers: []string{"clinical_psychologist", "senior_clinical_psychologist", "behavioral_health_director", "chief_medical_officer"}, Probes: []scenarioProbeSpec{pApplyJob("clinical_psychologist"), pStartBusiness("healthcare", "private_practice", 800_000)}},

	// FAM-04 (4)
	{ID: "CAR-13", Title: "The 115-Case Docket & the Trial Penalty (Public Defender)", Group: "FAM-04", Verdict: "Partial", CountryISO3: "USA", StartingAge: 28, StartingCashUSD: -1, StartingEducation: 82, ExpectedCareers: []string{"public_defender"}, Probes: []scenarioProbeSpec{pApplyJob("public_defender"), pFileCivilLawsuit()}},
	{ID: "CAR-14", Title: "The Flawed Lab Report Before Election Day (Ambitious Prosecutor / DA)", Group: "FAM-04", Verdict: "Partial", CountryISO3: "USA", StartingAge: 32, StartingCashUSD: -1, StartingEducation: 84, ExpectedCareers: []string{"assistant_prosecutor", "senior_prosecutor", "attorney_general"}, Probes: []scenarioProbeSpec{pApplyJob("assistant_prosecutor"), pDeclareCandidacy(1)}},
	{ID: "CAR-15", Title: "Year 7 Up-or-Out & the Toxic Client (BigLaw Associate -> Equity Partner)", Group: "FAM-04", Verdict: "Partial", CountryISO3: "USA", StartingAge: 29, StartingCashUSD: -1, StartingEducation: 85, ExpectedCareers: []string{"junior_legal_associate", "legal_associate", "senior_litigation_counsel", "senior_corporate_counsel", "managing_law_partner", "in_house_counsel", "general_counsel_clo"}, Probes: []scenarioProbeSpec{pApplyJob("junior_legal_associate"), pStartBusiness("services", "private_practice", 1_000_000)}},
	{ID: "CAR-16", Title: "Sentencing Under Public Outrage (Trial / Appellate Judge)", Group: "FAM-04", Verdict: "Partial", CountryISO3: "USA", StartingAge: 42, StartingCashUSD: -1, StartingEducation: 88, ExpectedCareers: []string{"trial_judge", "appellate_judge", "supreme_court_justice"}, Probes: []scenarioProbeSpec{pApplyJob("trial_judge"), pApplyCivicAppt(1)}},

	// FAM-05 (3)
	{ID: "CAR-17", Title: "The Failing Bridge vs the Stadium Deal (Local Mayor / Councilor)", Group: "FAM-05", Verdict: "Full", CountryISO3: "USA", ScenarioID: "clean_hands_politician", StartingCashUSD: -1, Probes: []scenarioProbeSpec{pDeclareCandidacy(1), pLobbyPolicy("pro_market_tilt")}},
	{ID: "CAR-18", Title: "The Budget Vote & the Poison-Pill Amendment (National Legislator / Minister)", Group: "FAM-05", Verdict: "Full", CountryISO3: "DEU", StartingAge: 35, StartingCashUSD: -1, StartingEducation: 78, Probes: []scenarioProbeSpec{pFoundParty(), pDeclareCandidacy(1), pDraftLegislation()}},
	{ID: "CAR-19", Title: "Cables from a Collapsing Capital (Career Diplomat / Ambassador)", Group: "FAM-05", Verdict: "Partial", CountryISO3: "USA", StartingAge: 29, StartingCashUSD: -1, StartingEducation: 80, ExpectedCareers: []string{"policy_analyst", "foreign_service_officer", "senior_diplomat", "ambassador_policy_director"}, Probes: []scenarioProbeSpec{pTakeCivilServiceExam(), pApplyJob("foreign_service_officer")}},

	// FAM-06 (3)
	{ID: "CAR-21", Title: "Year 5 of the Tenure Clock & the Rival Preprint (PhD / Postdoc / Professor)", Group: "FAM-06", Verdict: "Partial", CountryISO3: "JPN", ScenarioID: "tokyo_polyglot_scholar", StartingCashUSD: -1, ExpectedCareers: []string{"research_assistant", "postdoc_researcher", "university_lecturer", "university_professor", "university_dean"}, Probes: []scenarioProbeSpec{pPublishPaper(), pApplyJob("research_assistant")}},
	{ID: "CAR-22", Title: "The Phase II Toxicity Signal (Biotech / Clinical R&D Director)", Group: "FAM-06", Verdict: "Partial", CountryISO3: "USA", StartingAge: 34, StartingCashUSD: -1, StartingEducation: 85, ExpectedCareers: []string{"biotech_crop_scientist", "lab_director"}, Probes: []scenarioProbeSpec{pStartPrototype("biotech_kit", 2_000_000), pPublishPaper(), pApplyJob("lab_director")}},
	{ID: "CAR-24", Title: "The Altered Image in the Mentor's Landmark Paper (Whistleblower / Fraud Scandal)", Group: "FAM-06", Verdict: "Partial", CountryISO3: "GBR", StartingAge: 29, StartingCashUSD: -1, StartingEducation: 84, ExpectedCareers: []string{"postdoc_researcher"}, Probes: []scenarioProbeSpec{pApplyJob("postdoc_researcher"), pPublishPaper(), pHirePI()}},

	// FAM-07 (2)
	{ID: "CAR-25", Title: "The Ambiguous Compound & the Discharge Cliff (Enlisted Combat Soldier -> Veteran)", Group: "FAM-07", Verdict: "Partial", CountryISO3: "USA", StartingAge: 20, StartingCashUSD: -1, ExpectedCareers: []string{"enlisted_specialist", "non_commissioned_officer"}, Probes: []scenarioProbeSpec{pApplyJob("enlisted_specialist"), pEnrollEducation("degree", "bachelors", "cs_ict")}},
	{ID: "CAR-26", Title: "The Red-X Aircraft & the Promotion Board (Career Officer / Military Pilot)", Group: "FAM-07", Verdict: "Partial", CountryISO3: "USA", StartingAge: 19, StartingCashUSD: -1, ExpectedCareers: []string{"commissioned_officer", "military_aviator", "senior_command_officer"}, Probes: []scenarioProbeSpec{pApplyMilitaryAcademy("aviator"), pApplyJob("commissioned_officer")}},

	// FAM-08 (4)
	{ID: "CAR-29", Title: "The Short Envelope & the Suspected Wire (Street Crew Soldier -> Capo)", Group: "FAM-08", Verdict: "Full", CountryISO3: "ITA", CityDefID: "world:city:ita_naples", StartingAge: 24, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pJoinSyndicate("mafia_camorra"), pManageSyndicateRacket("protection_extortion"), pCommitOffense(modern.OffenseStreetRobbery)}},
	{ID: "CAR-30", Title: "The Seized Container at the Port (Transnational Smuggling / Cartel Logistics)", Group: "FAM-08", Verdict: "Full", CountryISO3: "COL", ScenarioID: "medellin_underworld_kingpin", StartingCashUSD: -1, Probes: []scenarioProbeSpec{pJoinSyndicate("cartel"), pManageSyndicateRacket("smuggling_corridor"), pCommitOffense(modern.OffenseSmugglingRun)}},
	{ID: "CAR-31", Title: "The Audit on the Restaurant Chain (White-Collar Money Launderer / Front Operator)", Group: "FAM-08", Verdict: "Full", CountryISO3: "USA", StartingAge: 32, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pJoinSyndicate("white_collar_ring"), pStartBusiness("services", "hospitality_venue", 1_000_000), pManageSyndicateRacket("illicit_finance_skim")}},
	{ID: "CAR-32", Title: "The Hospital Network Encryption Error (Cybercrime / Ransomware Syndicate Operator)", Group: "FAM-08", Verdict: "Partial", CountryISO3: "RUS", StartingAge: 26, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pJoinSyndicate("cyber_syndicate"), pManageSyndicateRacket("cyber_fraud_ops"), pOffshoreTransfer()}},

	// FAM-09 (4)
	{ID: "CAR-33", Title: "The Quiet Alarm & the Waking Homeowner (Lone Burglar / Pickpocket)", Group: "FAM-09", Verdict: "Full", CountryISO3: "USA", StartingAge: 24, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pCommitOffense(modern.OffenseBurglary), pAppealWrongfulReject("car33_forged")}},
	{ID: "CAR-34", Title: "The Mark Who Asks for Verification (Solo Con Artist / Forger)", Group: "FAM-09", Verdict: "Partial", CountryISO3: "GBR", StartingAge: 29, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pCommitOffense(modern.OffenseEmbezzlement), pCommitOffense(modern.OffenseShellTaxFraud)}},
	{ID: "CAR-35", Title: "The Unpatched Exchange & the Bug-Bounty Fork (Lone-Wolf Black-Hat / Scammer)", Group: "FAM-09", Verdict: "Partial", CountryISO3: "USA", StartingAge: 25, StartingCashUSD: -1, ExpectedCareers: []string{"bug_bounty_specialist", "open_source_maintainer", "security_analyst", "security_architect"}, Probes: []scenarioProbeSpec{pApplyJob("bug_bounty_specialist"), pCommitOffense(modern.OffenseInsiderTrading)}},
	{ID: "CAR-36", Title: "The Local Crew Finds Your Stash (Survivalist Black-Market Broker / Poacher)", Group: "FAM-09", Verdict: "Partial", CountryISO3: "USA", StartingAge: 28, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pCommitOffense(modern.OffenseFenceGoods), pCommitOffense(modern.OffenseSmugglingRun)}},

	// FAM-10 (4)
	{ID: "CAR-37", Title: "Friday Payroll & the Personal Guarantee (Neighborhood Family-Shop Owner)", Group: "FAM-10", Verdict: "Full", CountryISO3: "USA", StartingAge: 34, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pStartBusiness("services", "small_retail_shop", 1_000_000), pFileBankruptcy()}},
	{ID: "CAR-38", Title: "The Down-Round Term Sheet & Co-Founder Split (VC-Backed Tech Founder)", Group: "FAM-10", Verdict: "Full", CountryISO3: "USA", StartingAge: 27, StartingCashUSD: -1, StartingEducation: 78, Probes: []scenarioProbeSpec{pStartBusiness("tech", "saas_digital", 1_000_000), pBuyAsset()}},
	{ID: "CAR-39", Title: "The Whispered Channel Check & the Drawdown Limit (Investment Banker / Quant)", Group: "FAM-10", Verdict: "Partial", CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 28, StartingCashUSD: -1, StartingEducation: 82, ExpectedCareers: []string{"junior_analyst", "senior_quant_analyst", "vp_finance"}, Probes: []scenarioProbeSpec{pApplyJob("junior_analyst"), pCommitOffense(modern.OffenseInsiderTrading), pEstablishFO()}},
	{ID: "CAR-40", Title: "The Turnaround Mandate & the Pension Liability (Corporate Climber / Turnaround CEO)", Group: "FAM-10", Verdict: "Full", CountryISO3: "USA", StartingAge: 44, StartingCashUSD: -1, WealthClass: "ultra_wealthy", ExpectedCareers: []string{"vp_of_engineering", "vp_finance", "chief_commercial_officer"}, Probes: []scenarioProbeSpec{pLaunchProxyFight(), pTakePrivateLBO(), pEstablishFO()}},

	// FAM-11 (4)
	{ID: "CAR-41", Title: "The Unpermitted Panel & the Fixed-Price Bid (Master Electrician / Contractor)", Group: "FAM-11", Verdict: "Partial", CountryISO3: "USA", StartingAge: 26, StartingCashUSD: -1, ExpectedCareers: []string{"apprentice_tradesperson", "licensed_electrician", "master_tradesperson"}, Probes: []scenarioProbeSpec{pEnrollApprenticeship("elec_hvac"), pApplyJob("apprentice_tradesperson"), pToggleSideHustle(modern.SideHustleSkilledHandyman)}},
	{ID: "CAR-42", Title: "The Automation Line & the Strike Vote (Unionized Factory / Port Worker)", Group: "FAM-11", Verdict: "Partial", CountryISO3: "DEU", StartingAge: 32, StartingCashUSD: -1, ExpectedCareers: []string{"cnc_machinist", "industrial_plant_superintendent", "field_technician"}, Probes: []scenarioProbeSpec{pApplyJob("cnc_machinist"), pManageUnion(true)}},
	{ID: "CAR-43", Title: "The Minimum-Fuel Diversion & the Class-1 Medical (Commercial Airline Pilot)", Group: "FAM-11", Verdict: "Partial", CountryISO3: "USA", StartingAge: 29, StartingCashUSD: -1, ExpectedCareers: []string{"flight_cadet_officer", "commercial_first_officer", "airline_captain", "fleet_operations_director"}, Probes: []scenarioProbeSpec{pApplyJob("flight_cadet_officer"), pClinicWorkup("symptom_workup")}},
	{ID: "CAR-44", Title: "Month 7 at Sea & the Magic Pipe (Merchant Seafarer / Offshore Saturation Diver)", Group: "FAM-11", Verdict: "Partial", CountryISO3: "PHL", StartingAge: 30, StartingCashUSD: -1, ExpectedCareers: []string{"deck_cadet", "ship_navigation_officer", "merchant_marine_captain"}, Probes: []scenarioProbeSpec{pApplyJob("deck_cadet"), pApplyJob("ship_navigation_officer")}},

	// FAM-12 (1)
	{ID: "CAR-45", Title: "The Failing Grade & the District Graduation Metric (Public School Teacher -> Principal)", Group: "FAM-12", Verdict: "Partial", CountryISO3: "USA", StartingAge: 28, StartingCashUSD: -1, StartingEducation: 72, ExpectedCareers: []string{"junior_educator", "school_teacher", "senior_educator", "school_principal"}, Probes: []scenarioProbeSpec{pApplyJob("school_teacher"), pManageUnion(true)}},

	// FAM-13 (4)
	{ID: "CAR-49", Title: "The Leaked Oligarch Files & the Libel Threat (Investigative Journalist)", Group: "FAM-13", Verdict: "Partial", CountryISO3: "GBR", StartingAge: 30, StartingCashUSD: -1, ExpectedCareers: []string{"junior_reporter", "journalist_correspondent", "senior_managing_editor", "chief_media_officer"}, Probes: []scenarioProbeSpec{pApplyJob("journalist_correspondent"), pFileCivilLawsuit()}},
	{ID: "CAR-50", Title: "Final Cut vs the Studio Distribution Check (Indie Filmmaker / Literary Author)", Group: "FAM-13", Verdict: "Full", CountryISO3: "USA", StartingAge: 29, StartingCashUSD: -1, ExpectedCareers: []string{"director_indie_short", "director_studio_visionary", "writer_freelance_essayist", "writer_literary_laureate", "published_author_musician"}, Probes: []scenarioProbeSpec{pStartCreative("film", 500_000), pStartCreative("book_doc", 150_000)}},
	{ID: "CAR-51", Title: "The Break-Even Tour & the Label 360 Deal (Touring Musician / Performing Artist)", Group: "FAM-13", Verdict: "Full", CountryISO3: "KOR", StartingAge: 20, StartingCashUSD: -1, ExpectedCareers: []string{"musician_session_player", "musician_hof_virtuoso", "idol_trainee", "idol_solo_producer", "symphony_section_musician", "symphony_conductor"}, Probes: []scenarioProbeSpec{pStartCreative("music_album", 250_000), pAuditionIdol(), pAuditionSymphony()}},
	{ID: "CAR-52", Title: "The Algorithm Cliff & the Predatory Sponsor (Viral Digital Creator / Influencer)", Group: "FAM-13", Verdict: "Full", CountryISO3: "USA", StartingAge: 22, StartingCashUSD: -1, ExpectedCareers: []string{"indie_creator"}, Probes: []scenarioProbeSpec{pSetCreatorPolicy("aggressive"), pToggleSideHustle(modern.SideHustleCreatorChannel)}},

	// FAM-14 (4)
	{ID: "CAR-53", Title: "Contract Year & the Partial ACL Tear (Youth Academy -> Pro Team Athlete)", Group: "FAM-14", Verdict: "Full", CountryISO3: "USA", StartingAge: 20, StartingCashUSD: -1, ExpectedCareers: []string{"pro_athlete_rookie", "pro_athlete_legend"}, Probes: []scenarioProbeSpec{pEnterProDraft("nba"), pScheduleBout("pro_team_circuit")}},
	{ID: "CAR-54", Title: "The Brutal Weight Cut & the Short-Notice Bout (Combat-Sports Fighter)", Group: "FAM-14", Verdict: "Full", CountryISO3: "USA", StartingAge: 24, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pScheduleBout("pro_combat_mma"), pScheduleBout("pro_boxing")}},
	{ID: "CAR-55", Title: "Fourth Place by 0.08 Seconds & the Stipend Cut (Olympic Niche Athlete)", Group: "FAM-14", Verdict: "Full", CountryISO3: "USA", StartingAge: 22, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pCompeteOlympics(modern.SportDisciplineTrackAndField, false), pCompeteOlympics("swimming", false)}},
	{ID: "CAR-56", Title: "Age 23 Burnout & the Roster Drop (Pro Esports Player -> Coach Pivot)", Group: "FAM-14", Verdict: "Partial", CountryISO3: "KOR", StartingAge: 21, StartingCashUSD: -1, ExpectedCareers: []string{"esports_rookie", "esports_hall_of_famer", "youth_coach", "club_head_coach"}, Probes: []scenarioProbeSpec{pApplyJob("esports_rookie"), pSetCreatorPolicy("consistent")}},

	// FAM-15 (3)
	{ID: "CAR-57", Title: "The Late Monsoon & the Predatory Seed Loan (Smallholder Cash-Crop Farmer)", Group: "FAM-15", Verdict: "Partial", CountryISO3: "IND", StartingAge: 32, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pEstablishHomestead("permaculture_garden"), pBorrowMoneylender()}},
	{ID: "CAR-58", Title: "The Input Spike & the Agribusiness Consolidator (Commercial Rancher / Agribusiness)", Group: "FAM-15", Verdict: "Partial", CountryISO3: "USA", StartingAge: 34, StartingCashUSD: -1, ExpectedCareers: []string{"farm_operations_tech", "precision_agronomist", "biotech_crop_scientist", "agritech_director"}, Probes: []scenarioProbeSpec{pApplyJob("farm_operations_tech"), pBuyAsset()}},
	{ID: "CAR-60", Title: "The FIFO Golden Handcuffs vs the Collapsing Shaft (FIFO Industrial / Artisanal Miner)", Group: "FAM-15", Verdict: "Partial", CountryISO3: "AUS", StartingAge: 28, StartingCashUSD: -1, ExpectedCareers: []string{"mine_technician", "mining_engineer", "site_superintendent", "mining_operations_director"}, Probes: []scenarioProbeSpec{pApplyJob("mine_technician"), pTakeMortgage()}},

	// FAM-16 (2)
	{ID: "CAR-61", Title: "The Michelin Star & the 4% Margin (Line Cook -> Restaurateur)", Group: "FAM-16", Verdict: "Full", CountryISO3: "FRA", CityDefID: "world:city:fra_paris", StartingAge: 28, StartingCashUSD: -1, ExpectedCareers: []string{"line_cook_barista", "sous_chef", "executive_chef"}, Probes: []scenarioProbeSpec{pApplyJob("line_cook_barista"), pStartBusiness("services", "hospitality_venue", 1_000_000), pSetRestaurantOps()}},
	{ID: "CAR-63", Title: "The 4.68 Rating & the Transmissions Bill (Algorithmic Delivery / Ride-Hail Driver)", Group: "FAM-16", Verdict: "Partial", CountryISO3: "USA", StartingAge: 27, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pToggleSideHustle(modern.SideHustleGigDelivery), pToggleSideHustle(modern.SideHustleRideshareDriver), pDayLabor()}},

	// FAM-17 (1)
	{ID: "CAR-67", Title: "The Foundation Grant & Mission Drift (Nonprofit / Foundation Director)", Group: "FAM-17", Verdict: "Partial", CountryISO3: "USA", StartingAge: 42, StartingCashUSD: -1, WealthClass: "ultra_wealthy", Probes: []scenarioProbeSpec{pCreateFoundation(), pDonateCharity()}},

	// FAM-18 (1)
	{ID: "CAR-69", Title: "The Municipal Sweep & the Formalization Cliff (Informal Street Vendor / Repair Tech)", Group: "FAM-18", Verdict: "Partial", CountryISO3: "MEX", StartingAge: 26, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pDayLabor(), pToggleSideHustle(modern.SideHustleDigitalMicroshop), pBorrowMoneylender()}},

	// FAM-19 (2)
	{ID: "CAR-76", Title: "The 12-Year Tonewood & the Trembling Hand (Master Luthier / Independent Horologist)", Group: "FAM-19", Verdict: "Partial", CountryISO3: "ITA", StartingAge: 34, StartingCashUSD: -1, ExpectedCareers: []string{"artist_master_sculptor", "master_tradesperson"}, Probes: []scenarioProbeSpec{pStartPassionProject("handbuilt_violin"), pApplyJob("master_tradesperson")}},
	{ID: "CAR-78", Title: "Invisible Labor, Remote Caretaking & the Midlife Cliff (Homemaker / Remote Caretaker)", Group: "FAM-19", Verdict: "Partial", CountryISO3: "USA", StartingAge: 36, StartingCashUSD: -1, Probes: []scenarioProbeSpec{pSetChildCare("family"), pSetParentCare("family_hands_on"), pSwitchAltDwelling("off_grid_cabin"), pEstablishHomestead("permaculture_garden")}},
}

// TestScenario200MatrixMatchesFeasibilityDoc parses docs/research/global_life_simulation/08_v300_feasibility_matrix.md
// and enforces exact 1:1 parity with all 200 Full (34) + Partial (166) scenario rows (zero missing, zero duplicates, zero Gap rows).
func TestScenario200MatrixMatchesFeasibilityDoc(t *testing.T) {
	t.Parallel()

	docPath := filepath.Join("..", "..", "docs", "research", "global_life_simulation", "08_v300_feasibility_matrix.md")
	raw, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("read feasibility matrix %s: %v", docPath, err)
	}

	rowRe := regexp.MustCompile(`^\|\s*` + "`" + `((?:SC|CAR)-\d+)` + "`" + `\s*\|`)
	cleanCell := func(s string) string {
		s = strings.TrimSpace(s)
		s = strings.Trim(s, "*` ")
		return strings.TrimSpace(s)
	}

	type docEntry struct {
		ID      string
		Group   string
		Verdict string
	}
	docPlayable := make(map[string]docEntry)
	docGaps := make(map[string]bool)
	fullCnt, partialCnt, gapCnt := 0, 0, 0

	for _, line := range strings.Split(string(raw), "\n") {
		m := rowRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 5 {
			t.Fatalf("malformed table row for %s: %s", m[1], line)
		}
		id := cleanCell(parts[1])
		group := cleanCell(parts[3])
		verdict := cleanCell(parts[4])

		if _, dup := docPlayable[id]; dup || docGaps[id] {
			t.Fatalf("duplicate scenario ID %q in feasibility matrix doc", id)
		}
		switch verdict {
		case "Full":
			fullCnt++
			docPlayable[id] = docEntry{ID: id, Group: group, Verdict: verdict}
		case "Partial":
			partialCnt++
			docPlayable[id] = docEntry{ID: id, Group: group, Verdict: verdict}
		case "Gap":
			gapCnt++
			docGaps[id] = true
		default:
			t.Fatalf("unexpected verdict %q for %s in row: %s", verdict, id, line)
		}
	}

	if fullCnt != 34 || partialCnt != 166 || fullCnt+partialCnt != 200 {
		t.Fatalf("feasibility doc counts mismatch: Full=%d (want 34), Partial=%d (want 166), Gap=%d (want 86), Playable=%d (want 200)",
			fullCnt, partialCnt, gapCnt, fullCnt+partialCnt)
	}
	if gapCnt != 86 {
		t.Fatalf("feasibility doc Gap count = %d, want 86", gapCnt)
	}

	seen := make(map[string]bool, len(scenario200Matrix))
	goFull, goPartial := 0, 0
	for _, sc := range scenario200Matrix {
		if seen[sc.ID] {
			t.Fatalf("duplicate scenario ID %q in scenario200Matrix", sc.ID)
		}
		seen[sc.ID] = true
		if docGaps[sc.ID] {
			t.Fatalf("scenario200Matrix includes Gap scenario %q", sc.ID)
		}
		de, ok := docPlayable[sc.ID]
		if !ok {
			t.Fatalf("scenario200Matrix includes unknown ID %q not in feasibility doc", sc.ID)
		}
		if sc.Verdict != de.Verdict {
			t.Fatalf("%s verdict mismatch: Go=%q doc=%q", sc.ID, sc.Verdict, de.Verdict)
		}
		if sc.Group != de.Group {
			t.Fatalf("%s group mismatch: Go=%q doc=%q", sc.ID, sc.Group, de.Group)
		}
		if sc.Verdict == "Full" {
			goFull++
		} else {
			goPartial++
		}
	}

	var missing []string
	for id := range docPlayable {
		if !seen[id] {
			missing = append(missing, id)
		}
	}
	slices.Sort(missing)
	if len(missing) > 0 {
		t.Fatalf("scenario200Matrix missing %d playable IDs from feasibility doc: %v", len(missing), missing)
	}
	if len(scenario200Matrix) != 200 || goFull != 34 || goPartial != 166 {
		t.Fatalf("scenario200Matrix totals = %d (Full=%d, Partial=%d), want 200 (34 Full, 166 Partial)",
			len(scenario200Matrix), goFull, goPartial)
	}
}

func containsRawL10nLeak(s string) (bool, string) {
	markers := []string{"{{g:", "{{prep:", "{{pl:", "{{", "[missing:", "[object Object]", "modern.chron.", "modern.err.", "modern.story."}
	for _, m := range markers {
		if strings.Contains(s, m) {
			return true, m
		}
	}
	return false, ""
}

func s200ResolvePendingInterrupts(eng *sim.Engine) error {
	for guard := 0; guard < 16 && len(eng.State.PendingInterrupts) > 0; guard++ {
		head := eng.State.PendingInterrupts[0]
		if len(head.Choices) == 0 {
			eng.State.PendingInterrupts = eng.State.PendingInterrupts[1:]
			continue
		}
		resolved := false
		for _, ch := range head.Choices {
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
				InterruptID: head.ID,
				ChoiceID:    ch.ID,
			})
			env := kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}
			if eng.Preview("en", env).Valid {
				if _, err := eng.Apply(env); err == nil {
					resolved = true
					break
				}
			}
		}
		if !resolved {
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
				InterruptID: head.ID,
				ChoiceID:    head.Choices[0].ID,
			})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
				return fmt.Errorf("resolve interrupt %s (%s): %w", head.ID, head.StoryletID, err)
			}
		}
	}
	return nil
}

func buildLaunchOptions(sc scenario200Spec) sim.LaunchOptions {
	if sc.ScenarioID != "" {
		return sim.LaunchOptions{
			ScenarioID:      sc.ScenarioID,
			StartingCashUSD: -1,
		}
	}
	return sim.LaunchOptions{
		Mode:                          modern.LaunchModeCustomBirth,
		CountryISO3:                   sc.CountryISO3,
		CityDefID:                     sc.CityDefID,
		StartingAge:                   sc.StartingAge,
		BirthEra:                      sc.BirthEra,
		StartingCashUSD:               sc.StartingCashUSD,
		StartingEducation:             sc.StartingEducation,
		FamilyWealthClass:             sc.WealthClass,
		BiologicalSex:                 sc.BioSex,
		GenderIdentity:                sc.Gender,
		RomanticOrientation:           sc.Orientation,
		FamilyStructure:               sc.FamilyStructure,
		MultipleBirthMode:             sc.MultipleBirth,
		SocialStratumOverride:         sc.SocialStratum,
		TraditionalLivelihoodOverride: sc.TradLivelihood,
		BirthRegisteredOverride:       sc.BirthRegistered,
		BankingTierOverride:           sc.BankingTier,
		DisabilityOverride:            sc.Disability,
		ReligionOverride:              sc.Religion,
		ReligiosityOverride:           sc.Religiosity,
		Ironman:                       sc.Ironman,
	}
}

// TestScenario200FullAndPartialMatrix runs empirical headless simulations across all 200
// Full (34) + Partial (166) scenarios in parallel, asserting hard invariants (launch, SFC conservation,
// no NaN/Inf, Age-0 catalog hygiene, EN+RU L10n zero leaks, v3.1.0 security/crossing/crime fixes)
// and collecting diagnostic telemetry. Set BIRTHSEED_SCENARIO_REPORT_PATH to dump a JSON report.
func TestScenario200FullAndPartialMatrix(t *testing.T) {
	bundle := loadScenario200Bundle(t)

	// Verify all declared ExpectedCareers exist in packs/modern-2026/careers.yaml.
	for _, sc := range scenario200Matrix {
		for _, cid := range sc.ExpectedCareers {
			if _, ok := bundle.Careers[cid]; !ok {
				t.Errorf("%s: expected career %q missing from packs/modern-2026/careers.yaml", sc.ID, cid)
			}
		}
	}

	reportPath := strings.TrimSpace(os.Getenv("BIRTHSEED_SCENARIO_REPORT_PATH"))
	var (
		mu      sync.Mutex
		records = make([]scenarioRunRecord, len(scenario200Matrix))
	)
	t.Cleanup(func() {
		mu.Lock()
		out := slices.Clone(records)
		mu.Unlock()
		opaqueCount := 0
		for _, rec := range out {
			for _, pr := range rec.Probes {
				if pr.OpaqueBlocked {
					opaqueCount++
				}
			}
		}
		if opaqueCount != 0 {
			t.Errorf("TestScenario200FullAndPartialMatrix: expected 0 opaque blocks across 200 scenarios, got %d", opaqueCount)
		}
		if reportPath != "" {
			raw, err := json.MarshalIndent(out, "", "  ")
			if err != nil {
				t.Errorf("marshal scenario report: %v", err)
				return
			}
			if err := os.WriteFile(reportPath, raw, 0o600); err != nil {
				t.Errorf("write scenario report %s: %v", reportPath, err)
			}
		}
	})

	adultSampleCmds := map[string]bool{
		sim.CmdBribeOfficial:         true,
		sim.CmdDeclareCandidacy:      true,
		sim.CmdTakeCompanyPublic:     true,
		sim.CmdEnterStreetRace:       true,
		sim.CmdManageSyndicateRacket: true,
		sim.CmdSetContraception:      true,
		sim.CmdApplyJob:              true,
		sim.CmdCommitOffense:         true,
		sim.CmdRegisterBirth:         true,
		sim.CmdDayLabor:              true,
		sim.CmdEnterShelter:          true,
		sim.CmdApplyWelfare:          true,
		sim.CmdBorrowMoneylender:     true,
		sim.CmdJoinSyndicate:         true,
	}

	for idx, sc := range scenario200Matrix {
		idx, sc := idx, sc
		t.Run(sc.ID, func(t *testing.T) {
			t.Parallel()
			start := time.Now()

			seed := uint64(310_000 + idx*17 + 7)
			opts := buildLaunchOptions(sc)
			eng, err := sim.NewPlayableEngineFromBundle(bundle.ShallowClone(), seed, kernel.CadenceMonthly, opts)
			if err != nil {
				t.Fatalf("%s launch failed: %v", sc.ID, err)
			}
			ws := eng.State
			actor := ws.Entities.Get(ws.ActiveActorID)
			if actor == nil || !actor.Alive {
				t.Fatalf("%s actor nil or dead immediately after launch", sc.ID)
			}
			pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			if !okPC {
				t.Fatalf("%s missing PersonComponent", sc.ID)
			}
			cEnt := ws.Entities.Get(pc.ResidenceCountryID)
			if cEnt == nil {
				t.Fatalf("%s missing ResidenceCountryID entity", sc.ID)
			}
			cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
			if !okCC {
				t.Fatalf("%s missing CountryComponent", sc.ID)
			}
			if sc.ScenarioID == "" && cc.ISO3 != sc.CountryISO3 {
				t.Fatalf("%s country ISO3 = %q, want %q", sc.ID, cc.ISO3, sc.CountryISO3)
			}
			if cc.Currency == "" {
				t.Fatalf("%s empty country currency for %s", sc.ID, cc.ISO3)
			}
			if err := ws.Ledger.VerifyConservation(); err != nil {
				t.Fatalf("%s post-launch Ledger.VerifyConservation failed: %v", sc.ID, err)
			}

			rec := scenarioRunRecord{
				ID:               sc.ID,
				Title:            sc.Title,
				Group:            sc.Group,
				MatrixVerdict:    sc.Verdict,
				CountryRequested: sc.CountryISO3,
				CountryActual:    cc.ISO3,
				ActorNameEN:      pc.FullNameEN,
				Currency:         string(cc.Currency),
				StartingAge:      pc.AgeYears,
				BirthEra:         sc.BirthEra,
				ScenarioID:       sc.ScenarioID,
				SFCConserved:     true,
				L10nCleanEN:      true,
				L10nCleanRU:      true,
			}
			if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
				rec.CityActual = eng.RenderTextRef("en", cityEnt.NameRef)
			}
			if rec.BirthEra == "" {
				rec.BirthEra = "2026"
			}

			// Diagnostic: Italian name-pool sanity check (PT-59).
			if cc.ISO3 == "ITA" && strings.Contains(strings.ToLower(pc.FullNameEN), "gomez") {
				rec.Diagnostics = append(rec.Diagnostics, fmt.Sprintf("off_locale_ita_name:%s", pc.FullNameEN))
			}

			// Diagnostic: Tropical/subtropical Jan & Jul weather check (PT-56).
			origTick := ws.Clock.Tick
			ws.Clock.Tick = 0
			wJan := eng.QuerySeasonalWeather("en")
			ws.Clock.Tick = 6
			wJul := eng.QuerySeasonalWeather("en")
			ws.Clock.Tick = origTick
			rec.JanTempC = wJan.TempC
			rec.JulTempC = wJul.TempC
			rec.Latitude = wJan.Latitude
			rec.JanSeason = wJan.SeasonKey
			if math.Abs(wJan.Latitude) < 26.0 && (wJan.TempC < 14 || wJul.TempC < 14) {
				rec.Diagnostics = append(rec.Diagnostics, fmt.Sprintf("subtropical_cold_weather:lat=%.1f,jan=%dC,jul=%dC", wJan.Latitude, wJan.TempC, wJul.TempC))
			}
			if math.Abs(wJan.Latitude) < 23.5 && wJan.SeasonKey == "winter" {
				rec.Diagnostics = append(rec.Diagnostics, fmt.Sprintf("tropical_winter_label:lat=%.1f,jan=%dC", wJan.Latitude, wJan.TempC))
			}

			// Diagnostic: Historical era nominal starting cash comparison (SC-203).
			if sc.CheckEraScaling && sc.BirthEra != "" && sc.BirthEra != "2026" {
				opts2026 := opts
				opts2026.BirthEra = "2026"
				eng26, err26 := sim.NewPlayableEngineFromBundle(bundle.ShallowClone(), seed, kernel.CadenceMonthly, opts2026)
				if err26 == nil {
					cashEra := ws.Ledger.Balance(actor.ID, cc.Currency)
					cash26 := eng26.State.Ledger.Balance(eng26.State.ActiveActorID, cc.Currency)
					if cashEra == cash26 {
						rec.Diagnostics = append(rec.Diagnostics, fmt.Sprintf("era_%s_unscaled_nominal_cash:%d_equals_2026", sc.BirthEra, cashEra))
					}
				}
			}

			// Hard invariant: Age-0 newborn catalog must expose ZERO age-18+ commands (PT-50).
			if pc.AgeYears == 0 {
				cat := eng.WireCommandCatalogLocalized("en")
				for _, c := range cat.Commands {
					if c.Available && (adultSampleCmds[c.Type] || c.MinAge >= 18) {
						rec.Age0CatalogAdultCnt++
						t.Errorf("%s (Age 0): adult command %q (min_age=%d) marked available=true in catalog", sc.ID, c.Type, c.MinAge)
					}
				}
				if sc.CheckCatalogEnums {
					wantEnums := map[string]string{
						sim.CmdCommitOffense:             "offense_id",
						sim.CmdApplyWelfare:              "program",
						sim.CmdStartCreativeProject:      "medium",
						sim.CmdStartPrototype:            "domain",
						sim.CmdTakeLifeVow:               "vow_id",
						sim.CmdJoinSyndicate:             "archetype",
						sim.CmdManageSyndicateRacket:     "racket_id",
						sim.CmdSwitchAlternativeDwelling: "mode",
					}
					byType := make(map[string]int, len(cat.Commands))
					for i, c := range cat.Commands {
						byType[c.Type] = i
					}
					for cmd, fld := range wantEnums {
						ci, ok := byType[cmd]
						if !ok {
							rec.Diagnostics = append(rec.Diagnostics, fmt.Sprintf("catalog_missing_cmd:%s", cmd))
							continue
						}
						foundEnum := false
						for _, f := range cat.Commands[ci].Fields {
							if f.Name == fld && len(f.Enum) > 0 {
								foundEnum = true
								break
							}
						}
						if !foundEnum {
							rec.Diagnostics = append(rec.Diagnostics, fmt.Sprintf("catalog_missing_enum:%s.%s", cmd, fld))
						}
					}
				}
			}

			// Special check for SC-076 early FIRE retirement (PT-57).
			if sc.CheckEarlyFIRE {
				pcFIRE, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
				pcFIRE.PensionContribMonthsByISO = map[string]int{cc.ISO3: 180}
				_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcFIRE)
			}

			// Advance 24 monthly ticks cleanly, auto-resolving any pending interrupts.
			for tick := 0; tick < 24; tick++ {
				if err := s200ResolvePendingInterrupts(eng); err != nil {
					t.Fatalf("%s tick %d interrupt resolution failed: %v", sc.ID, tick, err)
				}
				actor = ws.Entities.Get(ws.ActiveActorID)
				if actor == nil || !actor.Alive {
					rec.DiedEarly = true
					rec.DeathTick = int64(ws.Clock.Tick)
					if pcD, okD, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); okD {
						rec.DeathCause = pcD.DeathCauseKey
					}
					break
				}
				if _, err := eng.StepOneTick(); err != nil {
					t.Fatalf("%s StepOneTick at step %d failed: %v", sc.ID, tick, err)
				}
				rec.TicksSimulated++
				actor = ws.Entities.Get(ws.ActiveActorID)
				if actor == nil || !actor.Alive {
					rec.DiedEarly = true
					rec.DeathTick = int64(ws.Clock.Tick)
					if pcD, okD, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); okD {
						rec.DeathCause = pcD.DeathCauseKey
					}
					break
				}
			}
			if err := s200ResolvePendingInterrupts(eng); err != nil {
				t.Fatalf("%s post-tick interrupt resolution failed: %v", sc.ID, err)
			}

			// Verify post-tick conservation & finite vitals.
			if err := ws.Ledger.VerifyConservation(); err != nil {
				rec.SFCConserved = false
				t.Fatalf("%s post-24-tick Ledger.VerifyConservation failed: %v", sc.ID, err)
			}

			// Probe 2-4 scenario-specific core commands (if actor is still alive).
			actor = ws.Entities.Get(ws.ActiveActorID)
			if actor != nil && actor.Alive {
				for _, p := range sc.Probes {
					if err := s200ResolvePendingInterrupts(eng); err != nil {
						t.Fatalf("%s pre-probe interrupt resolve failed: %v", sc.ID, err)
					}
					actor = ws.Entities.Get(ws.ActiveActorID)
					if actor == nil || !actor.Alive {
						break
					}

					// For irregular crossing checks, explicitly test HousingParents transition (PT-54).
					if p.CheckCrossing {
						pcPre, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
						pcPre.HousingMode = modern.HousingParents
						_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcPre)
					}

					var payload json.RawMessage
					if p.BuildPayload != nil {
						payload = p.BuildPayload(eng)
					}
					env := kernel.CommandEnvelope{Type: p.CommandType, Payload: payload}
					prevEN := eng.Preview("en", env)
					prevRU := eng.Preview("ru", env)

					outcome := probeOutcomeRecord{
						Command:      p.Label,
						ValidPreview: prevEN.Valid,
					}

					if p.ExpectReject {
						if prevEN.Valid {
							t.Errorf("%s probe %s: expected rejection on innocent actor, got Valid=true!", sc.ID, p.Label)
						}
						if _, applyErr := eng.Apply(env); applyErr == nil {
							t.Errorf("%s probe %s: expected Apply error on innocent actor, got nil!", sc.ID, p.Label)
						}
						outcome.RejectedAsExp = !prevEN.Valid
						outcome.ErrorEN = prevEN.ErrorText
						outcome.ErrorRU = prevRU.ErrorText
					} else if prevEN.Valid {
						chronBefore := len(ws.Chronicle)
						if _, applyErr := eng.Apply(env); applyErr != nil {
							t.Errorf("%s probe %s: Preview was Valid=true but Apply failed: %v", sc.ID, p.Label, applyErr)
						} else {
							outcome.Executed = true
						}
						if err := ws.Ledger.VerifyConservation(); err != nil {
							rec.SFCConserved = false
							t.Errorf("%s probe %s violated Ledger.VerifyConservation: %v", sc.ID, p.Label, err)
						}
						if p.CheckCrossing {
							pcPost, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
							if pcPost.IrregularEntryISO3 != "" && pcPost.HousingMode == modern.HousingParents {
								t.Errorf("%s PT-54 regression: irregular crossing to %s retained housing_mode=parents", sc.ID, pcPost.IrregularEntryISO3)
							}
						}
						if p.CheckCrimeMutEx {
							var sawBotched, sawArrested bool
							for _, ce := range ws.Chronicle[chronBefore:] {
								if ce.Text.Key == "modern.chron.crime_botched" {
									sawBotched = true
								}
								if ce.Text.Key == "modern.chron.crime_arrested" {
									sawArrested = true
								}
							}
							if sawBotched && sawArrested {
								t.Errorf("%s PT-52 regression: commit_offense emitted both crime_botched and crime_arrested on same tick", sc.ID)
							}
						}
					} else {
						outcome.ErrorEN = prevEN.ErrorText
						outcome.ErrorRU = prevRU.ErrorText
						if strings.TrimSpace(prevEN.ErrorText) == "" {
							t.Errorf("%s probe %s: blocked preview returned empty EN ErrorText", sc.ID, p.Label)
						}
						if strings.TrimSpace(prevRU.ErrorText) == "" {
							t.Errorf("%s probe %s: blocked preview returned empty RU ErrorText", sc.ID, p.Label)
						}
						if leaked, marker := containsRawL10nLeak(prevEN.ErrorText); leaked {
							t.Errorf("%s probe %s: EN blocked error leaked %q: %q", sc.ID, p.Label, marker, prevEN.ErrorText)
						}
						if leaked, marker := containsRawL10nLeak(prevRU.ErrorText); leaked {
							t.Errorf("%s probe %s: RU blocked error leaked %q: %q", sc.ID, p.Label, marker, prevRU.ErrorText)
						}
						if prevEN.ErrorText == "Action currently unavailable." || prevRU.ErrorText == "Действие сейчас недоступно." {
							outcome.OpaqueBlocked = true
							rec.Diagnostics = append(rec.Diagnostics, fmt.Sprintf("opaque_unavailable:%s", p.Label))
							t.Errorf("%s probe %s: opaque unavailable fallback (EN=%q RU=%q)", sc.ID, p.Label, prevEN.ErrorText, prevRU.ErrorText)
						}
					}
					rec.Probes = append(rec.Probes, outcome)
				}
			}

			// Verify finite stats & net worth.
			hud := eng.QueryHUD("en", "test")
			if math.IsNaN(hud.Health) || math.IsInf(hud.Health, 0) ||
				math.IsNaN(hud.Stress) || math.IsInf(hud.Stress, 0) ||
				math.IsNaN(hud.Education) || math.IsInf(hud.Education, 0) ||
				math.IsNaN(hud.Reputation) || math.IsInf(hud.Reputation, 0) {
				t.Fatalf("%s non-finite vitals: health=%v stress=%v edu=%v rep=%v",
					sc.ID, hud.Health, hud.Stress, hud.Education, hud.Reputation)
			}
			rec.FinalAge = hud.AgeYears
			rec.FinalHealth = math.Round(hud.Health*10) / 10
			rec.FinalStress = math.Round(hud.Stress*10) / 10
			rec.FinalNetWorthUSD = int64(hud.NetWorthUSD)

			// Check early FIRE diagnostics if expected on SC-076.
			if sc.CheckEarlyFIRE {
				pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
				if !pcAfter.Retired {
					rec.Diagnostics = append(rec.Diagnostics, "early_fire_not_retired")
				}
			}

			// Render ALL Chronicle entries in BOTH EN and RU and assert ZERO template/missing leaks.
			rec.ChronicleCount = len(ws.Chronicle)
			for ci, ce := range ws.Chronicle {
				enTxt := eng.RenderTextRefAtTick("en", ce.Text, ce.Tick)
				ruTxt := eng.RenderTextRefAtTick("ru", ce.Text, ce.Tick)
				if leaked, marker := containsRawL10nLeak(enTxt); leaked {
					rec.L10nCleanEN = false
					t.Errorf("%s chronicle[%d] (key=%s) EN leaked %q: %q", sc.ID, ci, ce.Text.Key, marker, enTxt)
				}
				if leaked, marker := containsRawL10nLeak(ruTxt); leaked {
					rec.L10nCleanRU = false
					t.Errorf("%s chronicle[%d] (key=%s) RU leaked %q: %q", sc.ID, ci, ce.Text.Key, marker, ruTxt)
				}
				if ce.Cause != nil {
					enCause := eng.RenderTextRefAtTick("en", *ce.Cause, ce.Tick)
					ruCause := eng.RenderTextRefAtTick("ru", *ce.Cause, ce.Tick)
					if leaked, marker := containsRawL10nLeak(enCause); leaked {
						rec.L10nCleanEN = false
						t.Errorf("%s chronicle[%d].Cause EN leaked %q: %q", sc.ID, ci, marker, enCause)
					}
					if leaked, marker := containsRawL10nLeak(ruCause); leaked {
						rec.L10nCleanRU = false
						t.Errorf("%s chronicle[%d].Cause RU leaked %q: %q", sc.ID, ci, marker, ruCause)
					}
				}
			}

			rec.DurationMs = time.Since(start).Milliseconds()
			mu.Lock()
			records[idx] = rec
			mu.Unlock()
		})
	}
}

type scenario200DesktopSpec struct {
	ID          string                `json:"id"`
	Title       string                `json:"title"`
	Group       string                `json:"group"`
	Verdict     string                `json:"verdict"`
	CountryISO3 string                `json:"country_iso3"`
	StartingAge int                   `json:"starting_age"`
	Seed        string                `json:"seed"`
	Launch      wire.LaunchOptionsDTO `json:"launch"`
}

func buildScenario200DesktopSpecs() []scenario200DesktopSpec {
	out := make([]scenario200DesktopSpec, 0, len(scenario200Matrix))
	for idx, sc := range scenario200Matrix {
		mode := "custom_birth"
		if sc.ScenarioID != "" {
			mode = "scenario"
		}
		dto := wire.LaunchOptionsDTO{
			Mode:                          mode,
			StartingAge:                   sc.StartingAge,
			CountryISO3:                   sc.CountryISO3,
			CityDefID:                     sc.CityDefID,
			StartingEducation:             sc.StartingEducation,
			FamilyWealthClass:             sc.WealthClass,
			BiologicalSex:                 sc.BioSex,
			GenderIdentity:                sc.Gender,
			RomanticOrientation:           sc.Orientation,
			ReligionOverride:              sc.Religion,
			ReligiosityOverride:           sc.Religiosity,
			BirthEra:                      sc.BirthEra,
			ScenarioID:                    sc.ScenarioID,
			Ironman:                       sc.Ironman,
			FamilyStructure:               sc.FamilyStructure,
			MultipleBirthMode:             sc.MultipleBirth,
			SocialStratumOverride:         sc.SocialStratum,
			TraditionalLivelihoodOverride: sc.TradLivelihood,
			BirthRegisteredOverride:       sc.BirthRegistered,
			BankingTierOverride:           sc.BankingTier,
			DisabilityOverride:            sc.Disability,
		}
		if sc.StartingCashUSD >= 0 {
			dto.StartingCashMinor = fmt.Sprintf("%d", int64(sc.StartingCashUSD)*100)
		}
		out = append(out, scenario200DesktopSpec{
			ID:          sc.ID,
			Title:       sc.Title,
			Group:       sc.Group,
			Verdict:     sc.Verdict,
			CountryISO3: sc.CountryISO3,
			StartingAge: sc.StartingAge,
			Seed:        fmt.Sprintf("%d", 310_000+idx*17+7),
			Launch:      dto,
		})
	}
	return out
}

// TestScenario200DesktopSpecsFixtureSync ensures webui-tests/e2e/fixtures/scenario_200_desktop_specs.json
// stays 100% synchronized with scenario200Matrix (all 200 Full + Partial scenarios).
func TestScenario200DesktopSpecsFixtureSync(t *testing.T) {
	specs := buildScenario200DesktopSpecs()
	if len(specs) != 200 {
		t.Fatalf("expected 200 desktop specs, got %d", len(specs))
	}
	raw, err := json.MarshalIndent(specs, "", "  ")
	if err != nil {
		t.Fatalf("marshal desktop specs: %v", err)
	}
	raw = append(raw, '\n')

	fixturePath := filepath.Join("..", "..", "webui-tests", "e2e", "fixtures", "scenario_200_desktop_specs.json")
	if os.Getenv("BIRTHSEED_UPDATE_DESKTOP_SPECS") == "1" {
		if err := os.MkdirAll(filepath.Dir(fixturePath), 0o755); err != nil {
			t.Fatalf("mkdir fixtures: %v", err)
		}
		if err := os.WriteFile(fixturePath, raw, 0o644); err != nil {
			t.Fatalf("write %s: %v", fixturePath, err)
		}
		return
	}
	disk, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("read %s (run with BIRTHSEED_UPDATE_DESKTOP_SPECS=1 to generate): %v", fixturePath, err)
	}
	if string(disk) != string(raw) {
		t.Fatalf("%s is out of sync with scenario200Matrix; regenerate with BIRTHSEED_UPDATE_DESKTOP_SPECS=1", fixturePath)
	}
}
