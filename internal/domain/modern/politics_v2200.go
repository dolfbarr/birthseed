package modern

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// v2.20.0 Wave K: Nomination pathways (J1).
const (
	NominationMajor       = "major"
	NominationMinor       = "minor"
	NominationIndependent = "independent"
)

// v2.20.0 Wave K: Party institutional tiers (J1).
const (
	PartyTierMajor      = "major"
	PartyTierMinor      = "minor"
	PartyTierRuling     = "ruling"
	PartyTierOpposition = "opposition"
	PartyTierPlayer     = "player"
)

// v2.20.0 Wave K: Expanded 8-role constitutional office ladder (J2).
const (
	OfficeRoleCouncilor   = "r1_councilor" // R1: Local / City Councilor
	OfficeRoleMayor       = "r2_mayor"     // R2: Mayor
	OfficeRoleGovernor    = "r3_exec"      // R3-Exec: Governor / Regional Premier
	OfficeRoleLegislator  = "r3_leg"       // R3-Leg: Member of Parliament (MP) / Senator
	OfficeRoleSpeakerLead = "r3_lead"      // R3-Lead: Parliamentary Speaker / Whip / Party Leader
	OfficeRoleCabinet     = "r4_cab"       // R4-Cab: Named Cabinet Minister
	OfficeRoleVP          = "r4_vp"        // R4-VP: Vice President / Deputy Prime Minister
	OfficeRoleHeadOfGov   = "r5_head"      // R5: President / Prime Minister
)

// v2.20.0 Wave K: Named Cabinet Portfolios for R4-Cab (J2).
const (
	CabinetFinance   = "finance"
	CabinetForeign   = "foreign_affairs"
	CabinetHealth    = "health"
	CabinetEducation = "education"
	CabinetDefense   = "defense"
	CabinetJustice   = "justice"
)

// v2.20.0 Wave K: Additional cabinet/governor policy & legislative bill IDs (J2/J3).
const (
	CivicPolicyRegionalZoning  = "regional_zoning"
	CivicPolicyRegionalInfra   = "regional_infra"
	CivicPolicyDisasterPrep    = "disaster_preparedness"
	CivicPolicyJudicialReform  = "judicial_reform"
	CivicPolicyDefenseAct      = "defense_readiness_act"
	CivicPolicyForeignTradeAct = "foreign_trade_accord"
	CivicPolicyLaborReform     = "labor_modernization_act"
	CivicPolicyCivicInfraBill  = "national_infra_bill"
)

// v2.20.0 Wave K: 3-stage legislative process stages & amendment tactics (J3).
const (
	BillStageCommitteeDraft = "committee_draft"
	BillStageFloorAmendment = "floor_amendment"
	BillStageExecutiveDesk  = "executive_desk"
	BillStagePassed         = "passed"
	BillStageVetoed         = "vetoed"
	BillStageOverridden     = "overridden"
	BillStageFailed         = "failed"

	AmendFiscalConcession     = "fiscal_concession"
	AmendUnionBacking         = "union_backing"
	AmendPartyWhip            = "party_whip"
	AmendBipartisanCompromise = "bipartisan_compromise"
	AmendCallFloorVote        = "call_floor_vote"

	VetoActionSign     = "sign"
	VetoActionVeto     = "veto"
	VetoActionOverride = "override_veto"
)

// v2.20.0 Wave K: Formal constitutional removal & parliamentary confidence interrupts (J3).
const (
	StoryletConstitutionalImpeachment = "constitutional_impeachment"
	StoryletVoterRecall               = "civic_voter_recall"
	StoryletVoteOfNoConfidence        = "civic_no_confidence"
)

// v2.20.0 Wave K: Post-presidency foundation & envoy mission kinds (J4).
const (
	FoundationFocusScholarships = "scholarships"
	FoundationFocusPublicHealth = "public_health"
	FoundationFocusDiplomacy    = "diplomacy"

	EnvoyMissionScarMediation = "scar_mediation"
	EnvoyMissionTradePact     = "trade_pact"
	EnvoyMissionGlobalSummit  = "global_summit"
)

// PartyState persists one structured national political party on CountryComponent (omitempty).
type PartyState struct {
	ID              string            `json:"id"`
	NameRef         kernel.TextRef    `json:"name_ref,omitempty"`
	DefID           string            `json:"def_id,omitempty"`
	CustomName      string            `json:"custom_name,omitempty"`
	EconAxis        float64           `json:"econ_axis"` // [-1, +1]: -1 state/redistribution, +1 free-market
	InstAxis        float64           `json:"inst_axis"` // [-1, +1]: -1 populist/illiberal, +1 liberal-institutional
	SeatShareBps    int               `json:"seat_share_bps"`
	VoteShareBps    int               `json:"vote_share_bps,omitempty"`
	ApprovalPct     float64           `json:"approval_pct"`
	TreasuryBalance kernel.Amount     `json:"treasury_balance,omitempty"`
	LeaderID        kernel.EntityID   `json:"leader_id,omitempty"`
	Tier            string            `json:"tier,omitempty"`
	InCoalition     bool              `json:"in_coalition,omitempty"`
	IsRuling        bool              `json:"is_ruling,omitempty"`
	Banned          bool              `json:"banned,omitempty"`
	FoundedByActor  bool              `json:"founded_by_actor,omitempty"`
	CandidateIDs    []kernel.EntityID `json:"candidate_ids,omitempty"`
}

// LegislativeBillState tracks an active 3-stage parliamentary bill on CountryComponent.
type LegislativeBillState struct {
	ID                string          `json:"id"`
	PolicyID          string          `json:"policy_id"`
	SponsorID         kernel.EntityID `json:"sponsor_id"`
	SponsorPartyID    string          `json:"sponsor_party_id,omitempty"`
	Stage             string          `json:"stage"`
	SupportBps        int             `json:"support_bps"`
	AmendmentsUsed    int             `json:"amendments_used,omitempty"`
	ConcessionKind    string          `json:"concession_kind,omitempty"`
	DraftedTick       kernel.Tick     `json:"drafted_tick"`
	LastActionTick    kernel.Tick     `json:"last_action_tick"`
	VetoedByExec      bool            `json:"vetoed_by_exec,omitempty"`
	OverrideAttempted bool            `json:"override_attempted,omitempty"`
}

// NationalBudgetState tracks annual executive/finance-minister fiscal allocations on CountryComponent.
type NationalBudgetState struct {
	TaxRatePct       float64         `json:"tax_rate_pct"`     // 0.00..0.50
	HealthcareShare  float64         `json:"healthcare_share"` // 0.05..0.35
	EducationShare   float64         `json:"education_share"`  // 0.05..0.30
	WelfareShare     float64         `json:"welfare_share"`    // 0.05..0.40
	DefenseShare     float64         `json:"defense_share"`    // 0.02..0.25
	InfraShare       float64         `json:"infra_share"`      // 0.05..0.25
	FiscalBalancePct float64         `json:"fiscal_balance_pct"`
	LastEnactedTick  kernel.Tick     `json:"last_enacted_tick,omitempty"`
	EnactedByActorID kernel.EntityID `json:"enacted_by_actor_id,omitempty"`
}

// PostOfficeState tracks J4 post-presidency & elder-statesperson pension, memoir, foundation & envoy missions.
type PostOfficeState struct {
	Eligible               bool          `json:"eligible,omitempty"`
	PeakOfficeRole         string        `json:"peak_office_role,omitempty"`
	PensionActive          bool          `json:"pension_active,omitempty"`
	MonthlyPensionLocal    kernel.Amount `json:"monthly_pension_local,omitempty"`
	SecurityDetailActive   bool          `json:"security_detail_active,omitempty"`
	MemoirPublished        bool          `json:"memoir_published,omitempty"`
	MemoirTitle            string        `json:"memoir_title,omitempty"`
	MemoirAdvanceLocal     kernel.Amount `json:"memoir_advance_local,omitempty"`
	MemoirMonthlyRoyalty   kernel.Amount `json:"memoir_monthly_royalty,omitempty"`
	MemoirRemainingMonths  int           `json:"memoir_remaining_months,omitempty"`
	FoundationEstablished  bool          `json:"foundation_established,omitempty"`
	FoundationFocus        string        `json:"foundation_focus,omitempty"`
	FoundationEndowment    kernel.Amount `json:"foundation_endowment,omitempty"`
	EnvoyMissionsCompleted int           `json:"envoy_missions_completed,omitempty"`
	LastEnvoyTick          kernel.Tick   `json:"last_envoy_tick,omitempty"`
}

// VoterBloc models one of the 7 live socio-economic voter blocs in 2D spatial voting (Downs / Enelow-Hinich).
type VoterBloc struct {
	ID       string
	Weight   float64
	EconAxis float64 // [-1, +1]
	InstAxis float64 // [-1, +1]
}

// SpatialElectionResult captures vote shares, seat shares, MWCC coalition, diameter, and canonical coalition tag.
type SpatialElectionResult struct {
	VoteSharesBps     map[string]int
	SeatSharesBps     map[string]int
	CoalitionIDs      []string
	LeadPartyID       string
	CoalitionDiameter float64
	CanonicalTag      string
}

// AllCabinetPortfolios returns the 6 named ministerial portfolios in deterministic order.
func AllCabinetPortfolios() []string {
	return []string{
		CabinetFinance,
		CabinetForeign,
		CabinetHealth,
		CabinetEducation,
		CabinetDefense,
		CabinetJustice,
	}
}

// IsValidCabinetPortfolio reports whether portfolio is one of the 6 named cabinet portfolios.
func IsValidCabinetPortfolio(portfolio string) bool {
	return slices.Contains(AllCabinetPortfolios(), strings.ToLower(strings.TrimSpace(portfolio)))
}

// AllConstitutionalRoles returns the 8 expanded office ladder roles in ascending constitutional order.
func AllConstitutionalRoles() []string {
	return []string{
		OfficeRoleCouncilor,
		OfficeRoleMayor,
		OfficeRoleGovernor,
		OfficeRoleLegislator,
		OfficeRoleSpeakerLead,
		OfficeRoleCabinet,
		OfficeRoleVP,
		OfficeRoleHeadOfGov,
	}
}

// RoleToRung maps any canonical OfficeRole to its numeric rung (1..5), defaulting safely for legacy rungs.
func RoleToRung(role string, fallbackRung int) int {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case OfficeRoleCouncilor:
		return 1
	case OfficeRoleMayor:
		return 2
	case OfficeRoleGovernor, OfficeRoleLegislator, OfficeRoleSpeakerLead:
		return 3
	case OfficeRoleCabinet, OfficeRoleVP:
		return 4
	case OfficeRoleHeadOfGov:
		return 5
	default:
		return fallbackRung
	}
}

// DefaultRoleForRung maps a numeric rung (1..5) and civic track to its canonical OfficeRole.
func DefaultRoleForRung(civicTrack string, rung int) string {
	switch rung {
	case 1:
		return OfficeRoleCouncilor
	case 2:
		return OfficeRoleMayor
	case 3:
		if civicTrack == CivicTrackOPB {
			return OfficeRoleGovernor
		}
		return OfficeRoleLegislator
	case 4:
		if civicTrack == CivicTrackOPB || civicTrack == CivicTrackMDP || civicTrack == CivicTrackMJA {
			return OfficeRoleCabinet
		}
		return OfficeRoleHeadOfGov // preserves legacy v0.17.2 Rung 4 == President/PM semantics when role unspecified
	case 5:
		return OfficeRoleHeadOfGov
	default:
		return ""
	}
}

// IsHeadOfGovernment reports whether co represents the national executive (R5 or legacy R4 President/PM).
func IsHeadOfGovernment(co *CivicOfficeState, civicTrack string) bool {
	if co == nil || co.Rung < 4 {
		return false
	}
	if co.OfficeRole == OfficeRoleHeadOfGov || co.Rung >= 5 {
		return true
	}
	if co.OfficeRole == "" && co.Rung == 4 && (civicTrack == "" || civicTrack == CivicTrackCPRES || civicTrack == CivicTrackCPARM) {
		return true
	}
	return false
}

// IsSeniorStatespersonRole reports whether an office role qualifies for the J4 Post-Presidency loop.
func IsSeniorStatespersonRole(role string, rung int, civicTrack string) bool {
	if rung >= 5 {
		return true
	}
	switch role {
	case OfficeRoleHeadOfGov, OfficeRoleVP, OfficeRoleCabinet, OfficeRoleGovernor:
		return true
	}
	return role == "" && rung >= 4 && (civicTrack == "" || civicTrack == CivicTrackCPRES || civicTrack == CivicTrackCPARM || civicTrack == CivicTrackOPB || civicTrack == CivicTrackMDP || civicTrack == CivicTrackMJA)
}

// CivicRoleMinAge returns the statutory minimum age for a given OfficeRole / rung.
func CivicRoleMinAge(role string, rung int) int {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case OfficeRoleCouncilor:
		return 21
	case OfficeRoleMayor, OfficeRoleLegislator:
		return 25
	case OfficeRoleGovernor, OfficeRoleSpeakerLead:
		return 28
	case OfficeRoleCabinet:
		return 30
	case OfficeRoleVP:
		return 32
	case OfficeRoleHeadOfGov:
		return 35
	default:
		if rung >= 5 {
			return 35
		}
		return CivicRungMinAge(rung)
	}
}

// CivicRoleSalaryMult returns monthly formal wage multiple for expanded constitutional roles.
func CivicRoleSalaryMult(role string, rung int) float64 {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case OfficeRoleCouncilor:
		return 0.90
	case OfficeRoleMayor:
		return 2.20
	case OfficeRoleLegislator:
		return 3.00
	case OfficeRoleGovernor:
		return 3.40
	case OfficeRoleSpeakerLead:
		return 3.60
	case OfficeRoleCabinet:
		return 4.30
	case OfficeRoleVP:
		return 4.60
	case OfficeRoleHeadOfGov:
		return 5.40
	default:
		if rung >= 5 {
			return 5.40
		}
		return CivicSalaryWageMult(rung)
	}
}

// CivicTitleKeyForRole resolves canonical i18n title key across all 8 roles, 6 cabinet portfolios, and 5 regime families.
func CivicTitleKeyForRole(civicTrack string, semiConst bool, rung int, role, portfolio string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case OfficeRoleCouncilor:
		return CivicTitleKey(civicTrack, semiConst, 1)
	case OfficeRoleMayor:
		return CivicTitleKey(civicTrack, semiConst, 2)
	case OfficeRoleGovernor:
		if civicTrack == CivicTrackOPB {
			return "modern.civic.title.provincial_governor"
		}
		return "modern.civic.title.governor"
	case OfficeRoleLegislator:
		if civicTrack == CivicTrackCPRES {
			return "modern.civic.title.senator"
		}
		if civicTrack == CivicTrackMDP {
			return "modern.civic.title.regional_deputy"
		}
		return "modern.civic.title.mp"
	case OfficeRoleSpeakerLead:
		return "modern.civic.title.speaker_leader"
	case OfficeRoleCabinet:
		p := strings.ToLower(strings.TrimSpace(portfolio))
		if IsValidCabinetPortfolio(p) {
			return "modern.civic.title.cabinet_" + p
		}
		return "modern.civic.title.cabinet_minister"
	case OfficeRoleVP:
		if civicTrack == CivicTrackCPRES {
			return "modern.civic.title.vice_president"
		}
		return "modern.civic.title.deputy_pm"
	case OfficeRoleHeadOfGov:
		if civicTrack == CivicTrackCPRES {
			return "modern.civic.title.president"
		}
		if civicTrack == CivicTrackCPARM {
			return "modern.civic.title.prime_minister"
		}
		return "modern.civic.title.head_of_government"
	default:
		if rung >= 5 {
			if civicTrack == CivicTrackCPRES {
				return "modern.civic.title.president"
			}
			return "modern.civic.title.prime_minister"
		}
		return CivicTitleKey(civicTrack, semiConst, rung)
	}
}

// CivicRoleIsElectoral reports whether targetRole/targetRung is filled via electoral ballot in civicTrack.
func CivicRoleIsElectoral(track string, semiConst bool, role string, rung int) bool {
	if role == OfficeRoleCabinet {
		return false // Cabinet Ministers are appointed via coalition/executive selection, not direct ballot
	}
	if track == CivicTrackCPARM && role == OfficeRoleVP {
		return false // V32-SIM-06: Parliamentary Deputy PM is appointed via coalition deal, not direct ballot
	}
	effRung := RoleToRung(role, rung)
	switch track {
	case CivicTrackCPARM, CivicTrackCPRES:
		return effRung >= 1 && effRung <= 5
	case CivicTrackMJA:
		return semiConst && (role == OfficeRoleLegislator || role == OfficeRoleMayor || effRung == 2 || effRung == 3)
	default:
		return false
	}
}

// CivicRoleSupportsAppointment reports whether targetRole/targetRung can be entered via appointment/coalition deal.
func CivicRoleSupportsAppointment(track string, role string, rung int) bool {
	if role == OfficeRoleCabinet {
		return true // All 5 regime families appoint named Cabinet Ministers
	}
	if role == OfficeRoleVP && track == CivicTrackCPARM {
		return true // Deputy PM appointed in coalition governments
	}
	effRung := RoleToRung(role, rung)
	switch track {
	case CivicTrackOPB, CivicTrackMJA, CivicTrackMDP:
		return effRung >= 1 && effRung <= 5
	default:
		return false
	}
}

// SeedCountryParties generates 3..6 calibrated persistent political parties for any country & regime family (J1).
func SeedCountryParties(iso3, civicTrack string, semiConst bool, seed uint64) []PartyState {
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	if iso == "" {
		iso = "USA"
	}
	rng := kernel.SplitRNG(seed, "seed_parties_v2200:"+iso, 0, 0)
	jitter := func() float64 {
		return clampApt(rng.NormFloat64()*0.04, -0.08, 0.08)
	}
	prefix := strings.ToLower(iso) + "_"

	switch civicTrack {
	case CivicTrackCPRES:
		return []PartyState{
			{
				ID: prefix + "dem_center_left", DefID: "party_social_dem",
				NameRef:  kernel.NewTextRef("modern.party.democratic_union", nil),
				EconAxis: clampApt(-0.40+jitter(), -0.95, 0.95), InstAxis: clampApt(0.55+jitter(), -0.95, 0.95),
				SeatShareBps: 4500, VoteShareBps: 4400, ApprovalPct: 45, Tier: PartyTierMajor, InCoalition: true, IsRuling: true,
			},
			{
				ID: prefix + "con_center_right", DefID: "party_market_right",
				NameRef:  kernel.NewTextRef("modern.party.national_conservative", nil),
				EconAxis: clampApt(0.55+jitter(), -0.95, 0.95), InstAxis: clampApt(0.40+jitter(), -0.95, 0.95),
				SeatShareBps: 4400, VoteShareBps: 4300, ApprovalPct: 44, Tier: PartyTierMajor,
			},
			{
				ID: prefix + "populist_front", DefID: "party_populist",
				NameRef:  kernel.NewTextRef("modern.party.peoples_reform", nil),
				EconAxis: clampApt(-0.20+jitter(), -0.95, 0.95), InstAxis: clampApt(-0.50+jitter(), -0.95, 0.95),
				SeatShareBps: 700, VoteShareBps: 800, ApprovalPct: 24, Tier: PartyTierMinor,
			},
			{
				ID: prefix + "civic_libertarian", DefID: "party_libertarian",
				NameRef:  kernel.NewTextRef("modern.party.civic_liberty", nil),
				EconAxis: clampApt(0.70+jitter(), -0.95, 0.95), InstAxis: clampApt(0.45+jitter(), -0.95, 0.95),
				SeatShareBps: 400, VoteShareBps: 500, ApprovalPct: 20, Tier: PartyTierMinor,
			},
		}

	case CivicTrackMDP:
		return []PartyState{
			{
				ID: prefix + "ruling_bloc", DefID: "party_ruling_dominant",
				NameRef:  kernel.NewTextRef("modern.party.united_state_bloc", nil),
				EconAxis: clampApt(0.10+jitter(), -0.95, 0.95), InstAxis: clampApt(-0.35+jitter(), -0.95, 0.95),
				SeatShareBps: 6800, VoteShareBps: 6200, ApprovalPct: 54, Tier: PartyTierRuling, InCoalition: true, IsRuling: true,
			},
			{
				ID: prefix + "loyal_labor", DefID: "party_loyal_left",
				NameRef:  kernel.NewTextRef("modern.party.social_solidarity", nil),
				EconAxis: clampApt(-0.35+jitter(), -0.95, 0.95), InstAxis: clampApt(-0.20+jitter(), -0.95, 0.95),
				SeatShareBps: 1500, VoteShareBps: 1600, ApprovalPct: 28, Tier: PartyTierMinor,
			},
			{
				ID: prefix + "national_patriot", DefID: "party_nationalist",
				NameRef:  kernel.NewTextRef("modern.party.national_sovereignty", nil),
				EconAxis: clampApt(-0.20+jitter(), -0.95, 0.95), InstAxis: clampApt(-0.60+jitter(), -0.95, 0.95),
				SeatShareBps: 1100, VoteShareBps: 1300, ApprovalPct: 25, Tier: PartyTierMinor,
			},
			{
				ID: prefix + "civic_opposition", DefID: "party_civic_opp",
				NameRef:  kernel.NewTextRef("modern.party.civic_reform_opp", nil),
				EconAxis: clampApt(0.30+jitter(), -0.95, 0.95), InstAxis: clampApt(0.75+jitter(), -0.95, 0.95),
				SeatShareBps: 600, VoteShareBps: 900, ApprovalPct: 22, Tier: PartyTierOpposition,
			},
		}

	case CivicTrackOPB:
		return []PartyState{
			{
				ID: prefix + "vanguard_party", DefID: "party_vanguard",
				NameRef:  kernel.NewTextRef("modern.party.state_vanguard", nil),
				EconAxis: clampApt(-0.35+jitter(), -0.95, 0.95), InstAxis: clampApt(-0.55+jitter(), -0.95, 0.95),
				SeatShareBps: 8800, VoteShareBps: 8800, ApprovalPct: 62, Tier: PartyTierRuling, InCoalition: true, IsRuling: true,
			},
			{
				ID: prefix + "consultative_front", DefID: "party_consultative",
				NameRef:  kernel.NewTextRef("modern.party.consultative_alliance", nil),
				EconAxis: clampApt(0.15+jitter(), -0.95, 0.95), InstAxis: clampApt(-0.25+jitter(), -0.95, 0.95),
				SeatShareBps: 1200, VoteShareBps: 1200, ApprovalPct: 35, Tier: PartyTierMinor, InCoalition: true,
			},
			{
				ID: prefix + "dissident_civic", DefID: "party_dissident",
				NameRef:  kernel.NewTextRef("modern.party.underground_reform", nil),
				EconAxis: clampApt(0.35+jitter(), -0.95, 0.95), InstAxis: clampApt(0.80+jitter(), -0.95, 0.95),
				SeatShareBps: 0, VoteShareBps: 0, ApprovalPct: 12, Tier: PartyTierOpposition, Banned: true,
			},
		}

	case CivicTrackMJA:
		oppBanned := !semiConst
		oppSeats := 1800
		rulingSeats := 6400
		if oppBanned {
			oppSeats = 0
			rulingSeats = 8200
		}
		return []PartyState{
			{
				ID: prefix + "royal_council_bloc", DefID: "party_royal_council",
				NameRef:  kernel.NewTextRef("modern.party.royal_governing_council", nil),
				EconAxis: clampApt(0.25+jitter(), -0.95, 0.95), InstAxis: clampApt(-0.30+jitter(), -0.95, 0.95),
				SeatShareBps: rulingSeats, VoteShareBps: rulingSeats, ApprovalPct: 58, Tier: PartyTierRuling, InCoalition: true, IsRuling: true,
			},
			{
				ID: prefix + "traditional_assembly", DefID: "party_traditionalist",
				NameRef:  kernel.NewTextRef("modern.party.traditional_assembly", nil),
				EconAxis: clampApt(0.05+jitter(), -0.95, 0.95), InstAxis: clampApt(-0.45+jitter(), -0.95, 0.95),
				SeatShareBps: 1800, VoteShareBps: 1800, ApprovalPct: 36, Tier: PartyTierMinor, InCoalition: true,
			},
			{
				ID: prefix + "constitutional_reform", DefID: "party_const_reform",
				NameRef:  kernel.NewTextRef("modern.party.constitutional_reform", nil),
				EconAxis: clampApt(0.30+jitter(), -0.95, 0.95), InstAxis: clampApt(0.65+jitter(), -0.95, 0.95),
				SeatShareBps: oppSeats, VoteShareBps: oppSeats, ApprovalPct: 26, Tier: PartyTierOpposition, Banned: oppBanned,
			},
		}

	default: // CPARM: 5-party proportional parliamentary system
		return []PartyState{
			{
				ID: prefix + "social_dem", DefID: "party_social_dem",
				NameRef:  kernel.NewTextRef("modern.party.social_democratic", nil),
				EconAxis: clampApt(-0.45+jitter(), -0.95, 0.95), InstAxis: clampApt(0.55+jitter(), -0.95, 0.95),
				SeatShareBps: 2900, VoteShareBps: 2800, ApprovalPct: 36, Tier: PartyTierMajor, InCoalition: true, IsRuling: true,
			},
			{
				ID: prefix + "liberal_center", DefID: "party_liberal_center",
				NameRef:  kernel.NewTextRef("modern.party.liberal_reform", nil),
				EconAxis: clampApt(0.20+jitter(), -0.95, 0.95), InstAxis: clampApt(0.75+jitter(), -0.95, 0.95),
				SeatShareBps: 2400, VoteShareBps: 2300, ApprovalPct: 34, Tier: PartyTierMajor, InCoalition: true,
			},
			{
				ID: prefix + "center_right", DefID: "party_market_right",
				NameRef:  kernel.NewTextRef("modern.party.christian_market", nil),
				EconAxis: clampApt(0.55+jitter(), -0.95, 0.95), InstAxis: clampApt(0.50+jitter(), -0.95, 0.95),
				SeatShareBps: 2500, VoteShareBps: 2400, ApprovalPct: 35, Tier: PartyTierMajor,
			},
			{
				ID: prefix + "green_prog", DefID: "party_green_prog",
				NameRef:  kernel.NewTextRef("modern.party.green_progressive", nil),
				EconAxis: clampApt(-0.60+jitter(), -0.95, 0.95), InstAxis: clampApt(0.65+jitter(), -0.95, 0.95),
				SeatShareBps: 1100, VoteShareBps: 1200, ApprovalPct: 22, Tier: PartyTierMinor,
			},
			{
				ID: prefix + "nat_populist", DefID: "party_populist",
				NameRef:  kernel.NewTextRef("modern.party.national_populist", nil),
				EconAxis: clampApt(-0.15+jitter(), -0.95, 0.95), InstAxis: clampApt(-0.65+jitter(), -0.95, 0.95),
				SeatShareBps: 1100, VoteShareBps: 1300, ApprovalPct: 21, Tier: PartyTierMinor,
			},
		}
	}
}

// ComputeVoterBlocs derives the 7 live socio-economic voter blocs (Working, Middle, Affluent, Rural, Urban, Youth, Retiree)
// with endogenous weights and 2D ideal points driven by demographics, Gini, inflation, unemployment, GDP growth, and stability.
func ComputeVoterBlocs(cc CountryComponent, gdp, inflation, unemp, stability float64) []VoterBloc {
	gdpCap := cc.GDPPerCapitaUSD
	if gdpCap <= 0 {
		gdpCap = 25000
	}
	gini := cc.IncomeGini
	if gini <= 0 {
		gini = 0.36
	}
	le := cc.LifeExpectancy
	if le <= 0 {
		le = 76
	}

	// Urbanization proxy from GDP/capita; demographic youth/retiree split from life expectancy.
	urbanShare := clampApt(0.28+0.16*math.Log10(math.Max(gdpCap, 1000)/1000.0), 0.25, 0.85)
	retireeShare := clampApt((le-60.0)/115.0, 0.06, 0.24)
	youthShare := clampApt(0.26-retireeShare*0.55, 0.09, 0.24)
	affluentShare := clampApt(0.08+(gini-0.30)*0.22, 0.06, 0.16)
	workingShare := clampApt(0.24+(gini-0.32)*0.30+math.Max(0, unemp-0.05)*0.40, 0.16, 0.34)
	middleShare := clampApt(0.24-(gini-0.32)*0.25, 0.12, 0.30)
	ruralShare := clampApt((1.0-urbanShare)*0.36, 0.05, 0.24)
	urbanBlocShare := clampApt(urbanShare*0.26, 0.08, 0.24)

	// Macro stress shifts voter ideal points: stagflation pulls voters populist/statist; growth + stability favors market/institutional.
	macroStress := clampApt(inflation*3.5+unemp*2.6-gdp*3.8, -0.60, 0.95)
	stabNorm := clampApt((stability-55.0)/50.0, -0.80, 0.80)
	lobbyShift := clampApt(cc.LobbyInfluence*0.42, -0.45, 0.45)
	boomMarketPull := clampApt(gdp*5.0-inflation*1.5-unemp*1.5+lobbyShift, -0.55, 0.85)

	blocs := []VoterBloc{
		{
			ID: "working", Weight: workingShare,
			EconAxis: clampApt(-0.45-0.35*macroStress+0.35*boomMarketPull, -0.95, 0.95),
			InstAxis: clampApt(0.15-0.65*macroStress+0.25*stabNorm, -0.95, 0.95),
		},
		{
			ID: "middle", Weight: middleShare,
			EconAxis: clampApt(0.08-0.25*macroStress+0.45*boomMarketPull, -0.95, 0.95),
			InstAxis: clampApt(0.45-0.55*macroStress+0.30*stabNorm, -0.95, 0.95),
		},
		{
			ID: "affluent", Weight: affluentShare,
			EconAxis: clampApt(0.65-0.12*macroStress+0.30*boomMarketPull, -0.95, 0.95),
			InstAxis: clampApt(0.55-0.25*macroStress+0.20*stabNorm, -0.95, 0.95),
		},
		{
			ID: "rural", Weight: ruralShare,
			EconAxis: clampApt(0.12-0.30*macroStress+0.25*boomMarketPull, -0.95, 0.95),
			InstAxis: clampApt(-0.15-0.55*macroStress+0.20*stabNorm, -0.95, 0.95),
		},
		{
			ID: "urban", Weight: urbanBlocShare,
			EconAxis: clampApt(0.05-0.22*macroStress+0.40*boomMarketPull, -0.95, 0.95),
			InstAxis: clampApt(0.60-0.45*macroStress+0.25*stabNorm, -0.95, 0.95),
		},
		{
			ID: "youth", Weight: youthShare,
			EconAxis: clampApt(-0.30-0.30*macroStress+0.35*boomMarketPull, -0.95, 0.95),
			InstAxis: clampApt(0.40-0.50*macroStress+0.20*stabNorm, -0.95, 0.95),
		},
		{
			ID: "retiree", Weight: retireeShare,
			EconAxis: clampApt(-0.20-0.35*macroStress+0.25*boomMarketPull, -0.95, 0.95),
			InstAxis: clampApt(0.25-0.55*macroStress+0.25*stabNorm, -0.95, 0.95),
		},
	}

	var wSum float64
	for _, b := range blocs {
		wSum += b.Weight
	}
	if wSum > 0 {
		for i := range blocs {
			blocs[i].Weight /= wSum
		}
	}
	return blocs
}

// RunSpatialElection evaluates 2D Downs/Enelow-Hinich spatial voting over 7 voter blocs,
// allocates seats via exact D'Hondt PR (CPARM) or empirical Cube Law v^2.6 (CPRES/FPTP),
// and forms the Laver-Sergenti Minimal-Winning-Connected Coalition (MWCC) minimizing D(C).
func RunSpatialElection(
	rng *kernel.RNG,
	cc CountryComponent,
	parties []PartyState,
	gdp, inflation, unemp, stability float64,
) SpatialElectionResult {
	res := SpatialElectionResult{
		VoteSharesBps: make(map[string]int, len(parties)),
		SeatSharesBps: make(map[string]int, len(parties)),
		CanonicalTag:  CoalitionCentrist,
	}
	activeIdx := make([]int, 0, len(parties))
	for i := range parties {
		if !parties[i].Banned {
			activeIdx = append(activeIdx, i)
		}
	}
	if len(activeIdx) == 0 {
		return res
	}

	blocs := ComputeVoterBlocs(cc, gdp, inflation, unemp, stability)
	const beta = 1.65 // spatial proximity sensitivity
	macroValence := clampApt(gdp*5.0-inflation*3.5-unemp*2.5, -0.85, 0.85)
	scandalDrag := clampApt(float64(cc.RecentScandalCount)*0.12, 0, 0.60)
	prof := EffectiveCountryCivic(cc)

	// Per-party valence + small deterministic campaign noise.
	valences := make([]float64, len(activeIdx))
	for k, idx := range activeIdx {
		p := parties[idx]
		v := (p.ApprovalPct - 35.0) * 0.008
		v += cc.LobbyInfluence * p.EconAxis * 0.85
		if p.IsRuling {
			v += 0.14 + prof.IncumbentBonus*0.55 + macroValence - scandalDrag
		} else if p.InCoalition {
			v += 0.05 + macroValence*0.5 - scandalDrag*0.5
		}
		if p.FoundedByActor {
			// Player-founded party gets candidate-recruitment scale lift.
			v += clampApt(float64(len(p.CandidateIDs))*0.09, 0, 0.45)
		}
		if rng != nil {
			v += clampApt(rng.NormFloat64()*0.07, -0.18, 0.18)
		}
		valences[k] = v
	}

	// Aggregate softmax vote shares across all 7 socio-economic blocs.
	rawVotes := make([]float64, len(activeIdx))
	for _, b := range blocs {
		utils := make([]float64, len(activeIdx))
		maxU := -1e9
		for k, idx := range activeIdx {
			p := parties[idx]
			de := b.EconAxis - p.EconAxis
			di := b.InstAxis - p.InstAxis
			u := -beta*(de*de+di*di) + valences[k]
			utils[k] = u
			if u > maxU {
				maxU = u
			}
		}
		var sumExp float64
		for k := range utils {
			utils[k] = math.Exp(utils[k] - maxU)
			sumExp += utils[k]
		}
		if sumExp > 0 {
			for k := range utils {
				rawVotes[k] += b.Weight * (utils[k] / sumExp)
			}
		}
	}

	// Convert to exact 10,000 bps vote shares.
	voteBps := normalizeToBps(rawVotes)
	for k, idx := range activeIdx {
		res.VoteSharesBps[parties[idx].ID] = voteBps[k]
	}

	// Allocate seats: exact D'Hondt PR (CPARM / semi-const MJA) vs Cube Law v^2.6 (CPRES / FPTP).
	var seatBps []int
	if cc.CivicTrack == CivicTrackCPRES {
		seatBps = AllocateSeatsCubeLaw(rawVotes, 2.6)
	} else {
		thresholdBps := 400 // 4% statutory PR threshold (3-5% empirical OECD band)
		switch cc.ISO3 {
		case "DEU", "POL", "CZE", "TUR":
			thresholdBps = 500
		case "ESP", "GRC", "ITA", "KOR":
			thresholdBps = 300
		}
		seatBps = AllocateSeatsDHondt(voteBps, 100, thresholdBps)
	}
	for k, idx := range activeIdx {
		res.SeatSharesBps[parties[idx].ID] = seatBps[k]
	}

	// Form Laver-Sergenti Minimal-Winning-Connected Coalition (MWCC) minimizing ideological diameter D(C).
	working := make([]PartyState, len(activeIdx))
	for k, idx := range activeIdx {
		cp := parties[idx]
		cp.VoteShareBps = voteBps[k]
		cp.SeatShareBps = seatBps[k]
		working[k] = cp
	}
	coalIDs, leadID, diam := FormMWCCCoalition(working)
	res.CoalitionIDs = coalIDs
	res.LeadPartyID = leadID
	res.CoalitionDiameter = diam
	res.CanonicalTag = CanonicalCoalitionFromParties(working, coalIDs)
	return res
}

// AllocateSeatsDHondt runs exact Jefferson / D'Hondt highest-averages PR allocation over totalSeats with thresholdBps.
// Returns seat shares in basis points (sum == 10,000).
func AllocateSeatsDHondt(voteBps []int, totalSeats, thresholdBps int) []int {
	n := len(voteBps)
	out := make([]int, n)
	if n == 0 || totalSeats <= 0 {
		return out
	}
	eligible := make([]bool, n)
	anyElig := false
	for i, v := range voteBps {
		if v >= thresholdBps && v > 0 {
			eligible[i] = true
			anyElig = true
		}
	}
	if !anyElig {
		// Fallback: allow all positive-vote parties if threshold excluded everyone.
		for i, v := range voteBps {
			if v > 0 {
				eligible[i] = true
			}
		}
	}
	seats := make([]int, n)
	for s := 0; s < totalSeats; s++ {
		best := -1
		bestNum := -1
		bestDen := 1
		for i := 0; i < n; i++ {
			if !eligible[i] {
				continue
			}
			// Compare voteBps[i]/(seats[i]+1) > bestNum/bestDen via exact integer cross-multiplication.
			num := voteBps[i]
			den := seats[i] + 1
			if best < 0 || num*bestDen > bestNum*den || (num*bestDen == bestNum*den && voteBps[i] > voteBps[best]) {
				best = i
				bestNum = num
				bestDen = den
			}
		}
		if best >= 0 {
			seats[best]++
		}
	}
	for i, st := range seats {
		out[i] = (st * 10000) / totalSeats
	}
	// Distribute any integer rounding remainder deterministically to largest seat holder.
	rem := 10000
	for _, b := range out {
		rem -= b
	}
	if rem > 0 {
		best := 0
		for i := 1; i < n; i++ {
			if seats[i] > seats[best] {
				best = i
			}
		}
		out[best] += rem
	}
	return out
}

// AllocateSeatsCubeLaw applies empirical FPTP seat amplification s_p ∝ v_p^exponent (default 2.6) normalized to 10,000 bps.
func AllocateSeatsCubeLaw(voteShares []float64, exponent float64) []int {
	if exponent <= 0 {
		exponent = 2.6
	}
	powered := make([]float64, len(voteShares))
	for i, v := range voteShares {
		if v > 0 {
			powered[i] = math.Pow(v, exponent)
		}
	}
	return normalizeToBps(powered)
}

func normalizeToBps(weights []float64) []int {
	n := len(weights)
	out := make([]int, n)
	if n == 0 {
		return out
	}
	var sum float64
	for _, w := range weights {
		if w > 0 {
			sum += w
		}
	}
	if sum <= 0 {
		out[0] = 10000
		return out
	}
	type remItem struct {
		idx int
		rem float64
	}
	rems := make([]remItem, n)
	used := 0
	for i, w := range weights {
		exact := (math.Max(w, 0) / sum) * 10000.0
		fl := int(math.Floor(exact))
		out[i] = fl
		used += fl
		rems[i] = remItem{idx: i, rem: exact - float64(fl)}
	}
	slices.SortFunc(rems, func(a, b remItem) int {
		if c := cmp.Compare(b.rem, a.rem); c != 0 {
			return c
		}
		return cmp.Compare(a.idx, b.idx)
	})
	leftover := 10000 - used
	for i := 0; i < leftover && i < len(rems); i++ {
		out[rems[i].idx]++
	}
	return out
}

// FormMWCCCoalition computes the Laver-Sergenti Minimal-Winning-Connected Coalition (MWCC) minimizing 2D ideological diameter D(C).
// Returns sorted coalition party IDs, lead (largest-seat) party ID, and ideological diameter D(C).
func FormMWCCCoalition(parties []PartyState) (coalitionIDs []string, leadPartyID string, diameter float64) {
	seated := make([]PartyState, 0, len(parties))
	for _, p := range parties {
		if !p.Banned && p.SeatShareBps > 0 {
			seated = append(seated, p)
		}
	}
	if len(seated) == 0 {
		return nil, "", 0
	}
	// Sort left-to-right along EconAxis (deterministic tie-break on ID) for connected coalition windows.
	slices.SortFunc(seated, func(a, b PartyState) int {
		if c := cmp.Compare(a.EconAxis, b.EconAxis); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	// Check single-party outright majority first (diameter = 0).
	for _, p := range seated {
		if p.SeatShareBps > 5000 {
			return []string{p.ID}, p.ID, 0
		}
	}

	bestDiam := math.MaxFloat64
	bestSeats := 0
	var bestSlice []PartyState

	// Enumerate all connected contiguous windows [i..j] along EconAxis.
	for i := 0; i < len(seated); i++ {
		sumSeats := 0
		for j := i; j < len(seated); j++ {
			sumSeats += seated[j].SeatShareBps
			if sumSeats <= 5000 {
				continue
			}
			// Minimal-winning check: dropping either endpoint would drop below >5000.
			if j > i && (sumSeats-seated[i].SeatShareBps > 5000 || sumSeats-seated[j].SeatShareBps > 5000) {
				continue
			}
			window := seated[i : j+1]
			diam := CoalitionIdeologicalDiameter(window)
			if diam < bestDiam-1e-9 || (math.Abs(diam-bestDiam) <= 1e-9 && sumSeats > bestSeats) {
				bestDiam = diam
				bestSeats = sumSeats
				bestSlice = window
			}
		}
	}

	// Fallback if exact tie at 5000/5000: take largest-seat plurality + closest neighbor.
	if len(bestSlice) == 0 {
		slices.SortFunc(seated, func(a, b PartyState) int {
			if c := cmp.Compare(b.SeatShareBps, a.SeatShareBps); c != 0 {
				return c
			}
			return cmp.Compare(a.ID, b.ID)
		})
		if len(seated) >= 2 {
			bestSlice = seated[:2]
		} else {
			bestSlice = seated[:1]
		}
		bestDiam = CoalitionIdeologicalDiameter(bestSlice)
	}

	lead := bestSlice[0]
	ids := make([]string, 0, len(bestSlice))
	for _, p := range bestSlice {
		ids = append(ids, p.ID)
		if p.SeatShareBps > lead.SeatShareBps || (p.SeatShareBps == lead.SeatShareBps && p.ID < lead.ID) {
			lead = p
		}
	}
	slices.Sort(ids)
	return ids, lead.ID, math.Round(bestDiam*1000) / 1000
}

// CoalitionIdeologicalDiameter returns max pairwise Euclidean distance D(C) in 2D (EconAxis, InstAxis) space.
func CoalitionIdeologicalDiameter(coalition []PartyState) float64 {
	if len(coalition) <= 1 {
		return 0
	}
	maxD := 0.0
	for i := 0; i < len(coalition); i++ {
		for j := i + 1; j < len(coalition); j++ {
			de := coalition[i].EconAxis - coalition[j].EconAxis
			di := coalition[i].InstAxis - coalition[j].InstAxis
			d := math.Hypot(de, di)
			if d > maxD {
				maxD = d
			}
		}
	}
	return maxD
}

// MonthlyNoConfidenceHazard scales quadratically with Laver-Sergenti coalition ideological diameter D(C)^2.
func MonthlyNoConfidenceHazard(diameter, stability float64) float64 {
	if diameter <= 0 {
		if stability < 35 {
			return 0.004
		}
		return 0
	}
	stabStress := math.Max(0, (55.0-stability)/100.0)
	h := 0.001 + 0.018*diameter*diameter + 0.012*stabStress
	return clampApt(h, 0, 0.06)
}

// CanonicalCoalitionFromParties projects a ruling coalition's seat-weighted 2D center onto canonical Coalition* tags.
func CanonicalCoalitionFromParties(parties []PartyState, coalitionIDs []string) string {
	var wSum, econSum, instSum float64
	for _, p := range parties {
		if !slices.Contains(coalitionIDs, p.ID) {
			continue
		}
		w := math.Max(float64(p.SeatShareBps), 1.0)
		wSum += w
		econSum += w * p.EconAxis
		instSum += w * p.InstAxis
	}
	if wSum <= 0 {
		return CoalitionCentrist
	}
	econ := econSum / wSum
	inst := instSum / wSum
	switch {
	case inst <= -0.25 && econ <= 0.15:
		if econ <= -0.25 {
			return CoalitionStateCap
		}
		return CoalitionPopulist
	case econ >= 0.25:
		return CoalitionProMarket
	case econ <= -0.35 && inst < 0.20:
		return CoalitionPopulist
	default:
		return CoalitionCentrist
	}
}

// UpdateEndogenousGovernance updates CountryComponent.RuleOfLaw & CorruptionIndex quarterly from coalition
// institutional axis, exposed scandals, prosecution resilience, and Debt/GDP stress with historical anchor mean reversion.
func UpdateEndogenousGovernance(cc *CountryComponent, stability float64) (rolDelta, cpiDelta float64) {
	if cc == nil {
		return 0, 0
	}
	HydrateCountryGovernance(cc)
	stabProxy := clampApt(stability/100.0, 0.20, 0.95)
	if stability <= 0 {
		stabProxy = clampApt(0.75-cc.SanctionRisk*0.50, 0.25, 0.90)
	}
	anchor := DeriveCountryGovernance(cc.ISO3, cc.Region, cc.RegimeType, cc.GDPPerCapitaUSD, stabProxy)

	// Seat-weighted coalition institutional axis in [-1, +1].
	var wSum, instSum float64
	for _, p := range cc.Parties {
		if p.InCoalition || p.IsRuling {
			w := math.Max(float64(p.SeatShareBps), 100.0)
			wSum += w
			instSum += w * p.InstAxis
		}
	}
	coalInst := 0.0
	if wSum > 0 {
		coalInst = instSum / wSum
	}

	// Prosecution resilience: high RuleOfLaw absorbs scandals better than weak-institution states.
	prosecutionResil := clampApt(0.45+0.006*cc.RuleOfLaw, 0.45, 1.05)
	scandalDrag := float64(cc.RecentScandalCount) * (1.35 - 0.55*prosecutionResil)
	debtThreshold := 0.75
	if IsReserveCurrencyISO(cc.ISO3) {
		debtThreshold = 1.25
	}
	debtStress := math.Max(0, cc.DebtToGDP-debtThreshold) * 0.65

	// Quarterly drift + gentle 6% mean reversion toward empirical baseline prevents runaway drift over 80y MC runs.
	dRoL := 0.35*coalInst - 0.45*scandalDrag - 0.35*debtStress + 0.06*(anchor.RuleOfLaw-cc.RuleOfLaw)
	dCPI := 0.32*coalInst - 0.75*scandalDrag - 0.28*debtStress + 0.06*(anchor.CorruptionIndex-cc.CorruptionIndex)
	dRoL = clampApt(dRoL, -2.5, 2.0)
	dCPI = clampApt(dCPI, -3.0, 2.0)

	oldRoL, oldCPI := cc.RuleOfLaw, cc.CorruptionIndex
	cc.RuleOfLaw = math.Round(clampApt(cc.RuleOfLaw+dRoL, 10.0, 96.0)*10) / 10
	cc.CorruptionIndex = math.Round(clampApt(cc.CorruptionIndex+dCPI, 10.0, 96.0)*10) / 10
	if cc.RecentScandalCount > 0 {
		cc.RecentScandalCount--
	}
	return cc.RuleOfLaw - oldRoL, cc.CorruptionIndex - oldCPI
}

// GovernanceTaxLeakageDrag computes primary fiscal deficit drag (+0..+1.5% GDP) from corruption/weak RuleOfLaw
// for internal/systems/macro without creating sibling imports.
func GovernanceTaxLeakageDrag(corruptionIndex, ruleOfLaw float64) float64 {
	if corruptionIndex <= 0 && ruleOfLaw <= 0 {
		return 0
	}
	eff := 0.60*corruptionIndex + 0.40*ruleOfLaw
	if eff >= 65 {
		return -clampApt((eff-65.0)*0.00012, 0, 0.003) // clean-governance compliance dividend
	}
	return clampApt((65.0-eff)*0.00028, 0, 0.015)
}

// SovereignGovernanceSpread returns additional annualized sovereign bond spread from weak RuleOfLaw / corruption
// (0 bps for RuleOfLaw >= 65 so reserve/high-RoL issuers remain unperturbed).
func SovereignGovernanceSpread(ruleOfLaw, corruptionIndex float64) float64 {
	if ruleOfLaw <= 0 && corruptionIndex <= 0 {
		return 0
	}
	eff := 0.55*ruleOfLaw + 0.45*corruptionIndex
	if eff >= 65 {
		return 0
	}
	return clampApt((65.0-eff)*0.00032, 0, 0.018)
}

// BusinessPermittingFrictionMult returns a gentle [0.96, 1.03] permitting/regulatory productivity multiplier
// from endogenous RuleOfLaw and CorruptionIndex for internal/systems/business.
func BusinessPermittingFrictionMult(ruleOfLaw, corruptionIndex float64) float64 {
	if ruleOfLaw <= 0 && corruptionIndex <= 0 {
		return 1.0
	}
	eff := 0.50*ruleOfLaw + 0.50*corruptionIndex
	return clampApt(0.96+0.07*(eff/100.0), 0.96, 1.03)
}

// DefaultNationalBudget builds a balanced baseline annual national budget from CountryComponent.
func DefaultNationalBudget(cc CountryComponent) NationalBudgetState {
	tax := cc.IncomeTaxRate
	if tax < 0 {
		tax = 0
	}
	b := NationalBudgetState{
		TaxRatePct:      clampApt(tax, 0.00, 0.50),
		HealthcareShare: 0.22,
		EducationShare:  0.18,
		WelfareShare:    0.28,
		DefenseShare:    0.14,
		InfraShare:      0.18,
	}
	b.FiscalBalancePct = ComputeNationalBudgetFiscalBalance(b, cc)
	return b
}

// ComputeNationalBudgetFiscalBalance returns projected annual primary balance (+surplus / -deficit as fraction of GDP).
func ComputeNationalBudgetFiscalBalance(b NationalBudgetState, cc CountryComponent) float64 {
	baseTax := cc.IncomeTaxRate
	if baseTax <= 0 {
		baseTax = 0.22
	}
	// Revenue lift from tax rate vs neutral baseline; high welfare/health/infra/defense total spending pressure.
	revDelta := (b.TaxRatePct - baseTax) * 0.45
	spendTotal := b.HealthcareShare + b.EducationShare + b.WelfareShare + b.DefenseShare + b.InfraShare
	spendDelta := (spendTotal - 1.0) * 0.35
	// Higher defense & welfare slightly raise structural fiscal load; infrastructure has partial growth offset.
	structLoad := (b.WelfareShare-0.28)*0.06 + (b.DefenseShare-0.14)*0.05 + (b.HealthcareShare-0.22)*0.04 - (b.InfraShare-0.18)*0.02
	bal := revDelta - spendDelta - structLoad - 0.010
	return clampApt(bal, -0.09, 0.06)
}

// ComputePrimaryContestOdds calculates internal party primary/endorsement contest probability (J1).
func ComputePrimaryContestOdds(charisma, reputation, approval float64, hasPolicyDeg bool, nominationPath string, rivalCount int) LogOddsResult {
	base := 0.48
	if nominationPath == NominationMinor {
		base = 0.62 // lower primary bar for minor/third-party nominations
	}
	var factors []LogOddsFactor
	if d := 0.08 * (charisma - 10.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: clampApt(d, -0.45, 0.75)})
	}
	if d := 0.016 * (reputation - 40.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.reputation", LogOddsDelta: clampApt(d, -0.50, 0.80)})
	}
	if approval > 0 {
		if d := 0.012 * (approval - 50.0); math.Abs(d) >= 0.02 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_approval", LogOddsDelta: clampApt(d, -0.45, 0.55)})
		}
	}
	if hasPolicyDeg {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_policy_degree", LogOddsDelta: 0.25})
	}
	if rivalCount > 1 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_rival_field", LogOddsDelta: -clampApt(0.14*float64(rivalCount-1), 0, 0.42)})
	}
	return ComputeLogOdds(base, factors, 0.08, 0.92)
}

// BuildConstitutionalImpeachmentInterrupt builds the formal legislative impeachment/censure interrupt (J3),
// decoupled from criminal embezzlement prosecutions.
func BuildConstitutionalImpeachmentInterrupt(now kernel.Tick, surviveOdds float64, titleKey string) kernel.PendingInterrupt {
	pct := int(math.Round(clampApt(surviveOdds, 0.08, 0.92) * 100))
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletConstitutionalImpeachment, now),
		StoryletID: StoryletConstitutionalImpeachment,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseWorldMacro),
		Title:      kernel.NewTextRef("modern.story.v2200_impeachment.title", nil),
		Body: kernel.NewTextRef("modern.story.v2200_impeachment.body", map[string]kernel.ParamValue{
			"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
			"Odds":  kernel.IntParam(int64(pct)),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "defend_floor_vote", Label: kernel.NewTextRef("modern.story.v2200_impeachment.choice_defend", map[string]kernel.ParamValue{"Odds": kernel.IntParam(int64(pct))})},
			{ID: "accept_censure", Label: kernel.NewTextRef("modern.story.v2200_impeachment.choice_censure", nil)},
			{ID: "resign_gracefully", Label: kernel.NewTextRef("modern.story.v2200_impeachment.choice_resign", nil)},
		},
	}
}

// BuildVoterRecallInterrupt builds a voter recall election interrupt for low-approval elected officials (J3).
func BuildVoterRecallInterrupt(now kernel.Tick, retainOdds float64, titleKey string) kernel.PendingInterrupt {
	pct := int(math.Round(clampApt(retainOdds, 0.10, 0.90) * 100))
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletVoterRecall, now),
		StoryletID: StoryletVoterRecall,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseWorldMacro),
		Title:      kernel.NewTextRef("modern.story.v2200_recall.title", nil),
		Body: kernel.NewTextRef("modern.story.v2200_recall.body", map[string]kernel.ParamValue{
			"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
			"Odds":  kernel.IntParam(int64(pct)),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "campaign_retain", Label: kernel.NewTextRef("modern.story.v2200_recall.choice_retain", map[string]kernel.ParamValue{"Odds": kernel.IntParam(int64(pct))})},
			{ID: "resign_office", Label: kernel.NewTextRef("modern.story.v2200_recall.choice_resign", nil)},
		},
	}
}

// BuildVoteOfNoConfidenceInterrupt builds a parliamentary vote-of-no-confidence interrupt in CPARM systems (J3).
func BuildVoteOfNoConfidenceInterrupt(now kernel.Tick, surviveOdds float64, diameter float64) kernel.PendingInterrupt {
	pct := int(math.Round(clampApt(surviveOdds, 0.10, 0.90) * 100))
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletVoteOfNoConfidence, now),
		StoryletID: StoryletVoteOfNoConfidence,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseWorldMacro),
		Title:      kernel.NewTextRef("modern.story.v2200_no_confidence.title", nil),
		Body: kernel.NewTextRef("modern.story.v2200_no_confidence.body", map[string]kernel.ParamValue{
			"Odds":     kernel.IntParam(int64(pct)),
			"Diameter": kernel.StrParam(fmt.Sprintf("%.2f", diameter)),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "whip_coalition", Label: kernel.NewTextRef("modern.story.v2200_no_confidence.choice_whip", map[string]kernel.ParamValue{"Odds": kernel.IntParam(int64(pct))})},
			{ID: "call_snap_election", Label: kernel.NewTextRef("modern.story.v2200_no_confidence.choice_snap", nil)},
			{ID: "step_down", Label: kernel.NewTextRef("modern.story.v2200_no_confidence.choice_resign", nil)},
		},
	}
}

// ApplyCivicPolicyEffects applies statutory macro/city effects of an enacted civic policy or signed bill.
// Shared between direct sim commands and NPC executive bill resolution in internal/systems/politics (V32-SIM-01).
func ApplyCivicPolicyEffects(ws *kernel.WorldState, countryID kernel.EntityID, actor *kernel.Entity, pc *PersonComponent, cc *CountryComponent, city *CityComponent, policyID string, rung int) {
	if ws == nil || cc == nil {
		return
	}
	taxStep := 0.01
	ctrlStep := 0.02
	eduStep := 0.05
	if rung >= 4 {
		taxStep = 0.02
		ctrlStep = 0.04
		eduStep = 0.08
	}
	switch policyID {
	case CivicPolicyLocalPolicing:
		if city != nil {
			city.LocalPolicingBonusUntil = ws.Clock.Tick + 12
		}
	case CivicPolicyLocalCostRelief:
		if city != nil {
			city.CostOfLivingMult = kernel.Clamp(city.CostOfLivingMult-0.03, 0.25, 2.00)
		}
	case CivicPolicyRegionalZoning:
		if city != nil {
			city.RentIndex = kernel.Clamp(city.RentIndex*0.97, 0.40, 4.00)
			city.CostOfLivingMult = kernel.Clamp(city.CostOfLivingMult-0.02, 0.25, 2.00)
		}
	case CivicPolicyRegionalInfra:
		if city != nil {
			city.PropertyIndex = kernel.Clamp(city.PropertyIndex*1.02, 0.40, 5.00)
		}
	case CivicPolicyDisasterPrep:
		if city != nil {
			city.BuildingCodeResilience = kernel.Clamp(city.BuildingCodeResilience+0.06, 0.10, 1.00)
		}
	case CivicPolicyTaxCut:
		cc.IncomeTaxRate = kernel.Clamp(cc.IncomeTaxRate-taxStep, 0.00, 0.50)
	case CivicPolicyTaxHike:
		cc.IncomeTaxRate = kernel.Clamp(cc.IncomeTaxRate+taxStep, 0.00, 0.50)
	case CivicPolicyEaseControls:
		cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate-ctrlStep, 0.00, 0.25)
	case CivicPolicyEduFunding:
		if cc.EducationFundingMult <= 0 {
			cc.EducationFundingMult = 1.0
		}
		cc.EducationFundingMult = kernel.Clamp(cc.EducationFundingMult+eduStep, 0.75, 1.30)
	case CivicPolicyHealthSubsidy:
		if cc.HealthcareOOPShare <= 0 {
			cc.HealthcareOOPShare = HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy).OOPShare
		}
		cc.HealthcareOOPShare = kernel.Clamp(cc.HealthcareOOPShare-0.03, 0.05, 0.75)
	case CivicPolicyAntiCorruption:
		cc.AntiCorruptionUntilTick = ws.Clock.Tick + 12
		cc.RuleOfLaw = kernel.Clamp(cc.RuleOfLaw+2.0, 10, 96)
		cc.CorruptionIndex = kernel.Clamp(cc.CorruptionIndex+2.0, 10, 96)
	case CivicPolicyJudicialReform:
		cc.RuleOfLaw = kernel.Clamp(cc.RuleOfLaw+3.0, 10, 96)
		cc.CorruptionIndex = kernel.Clamp(cc.CorruptionIndex+2.5, 10, 96)
	case CivicPolicyDefenseAct:
		cc.FiscalDeficitPct += 0.006
		cID := countryID
		if cID == 0 && pc != nil {
			cID = pc.ResidenceCountryID
		}
		if cEnt := ws.Entities.Get(cID); cEnt != nil {
			cEnt.BaseStats["modern:stat:stability"] = kernel.Clamp(cEnt.BaseStats["modern:stat:stability"]+2.5, 0, 100)
		}
	case CivicPolicyForeignTradeAct:
		cc.SanctionRisk = kernel.Clamp(cc.SanctionRisk-0.06, 0, 1.0)
		cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate-0.02, 0, 0.25)
	case CivicPolicyLaborReform:
		cc.LayoffEPLMult = kernel.Clamp(cc.LayoffEPLMult+0.05, 0.40, 2.00)
	case CivicPolicyCivicInfraBill:
		cc.FiscalDeficitPct += 0.005
		if city != nil {
			city.PropertyIndex = kernel.Clamp(city.PropertyIndex*1.015, 0.40, 5.00)
		}
	}
	if pc != nil && pc.CivicOffice != nil {
		pc.CivicOffice.ApprovalRating = kernel.Clamp(pc.CivicOffice.ApprovalRating+2.5, 5, 95)
	}
	if actor != nil {
		actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+2.0, 0, 100)
	}
}
