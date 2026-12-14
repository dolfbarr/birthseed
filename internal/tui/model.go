package tui

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/storage"
	"birthseed/internal/tui/kit"
)

// Tab enumerates logical views (rendered as 3 simplified top-level tabs: Life, Career & Money, People & World).
type Tab int

const (
	TabDesk Tab = iota
	TabMarkets
	TabCareer
	TabBusiness
	TabSocial
	TabWorld
	TabItems
	TabCashflow
)

type topView int

const (
	viewLife topView = iota
	viewCareerMoney
	viewPeopleWorld
)

const (
	moneySubJobs     = 0
	moneySubBusiness = 1
	moneySubMarkets  = 2
	moneySubItems    = 3
	moneySubCashflow = 4

	worldSubPeople = 0
	worldSubWorld  = 1
)

// QueuedDecision represents a player-scheduled decision taking realistic months to implement.
type QueuedDecision struct {
	ID              uint64
	TitleEN         string
	TitleRU         string
	TotalMonths     int
	RemainingMonths int
	Cmd             kernel.CommandEnvelope
}

// ViewportTier classifies terminal geometry across responsive tiers:
// TierTooSmall (<80x24), TierCompact (80x24..99x29 single-column stacked), TierWide (>=100x30 2-col).
type ViewportTier int

const (
	TierTooSmall ViewportTier = iota
	TierCompact
	TierWide
)

const (
	MinWidth           = 80
	MinHeight          = 24
	CompactBreakpointW = 100
	CompactBreakpointH = 30
)

var speedIntervals = []time.Duration{
	900 * time.Millisecond, // 1x
	420 * time.Millisecond, // 2x
	160 * time.Millisecond, // 4x
}

var speedLabels = []string{"1x", "2x", "4x"}

// TimelineBranch stores lightweight branch metadata + compressed head snapshot
// for Sandbox timeline forking/switching/diffing (backed by bounded LRU + SQLite TimelineStore).
type TimelineBranch struct {
	ID               string
	Name             string
	ParentID         string
	ForkTick         kernel.Tick
	HeadTick         kernel.Tick
	HeadSeq          uint64
	HeadChronSeq     uint64
	LastKeyframeTick kernel.Tick
	SnapshotGZ       []byte
}

type cachedTimelineDiff struct {
	key string
	dto sim.TimelineDiffDTO
}

// MinimizedModalKind identifies which blocking decision modal was minimized into the Opportunities Dock.
type MinimizedModalKind int

const (
	MinimizedInterrupt MinimizedModalKind = iota
	MinimizedOpportunity
	MinimizedPreview
	MinimizedEducation
	MinimizedMortgage
	MinimizedHousing
	MinimizedCredit
	MinimizedJobSearch
	MinimizedCredentials
	MinimizedPlans
	MinimizedDating
	MinimizedFinance
	MinimizedDispute
	MinimizedContraception
	MinimizedSocialCircles
	MinimizedIdentity
	MinimizedFamilyPlan
	MinimizedEstateWills
	MinimizedMobility
	MinimizedRetirement
	MinimizedCrime
	MinimizedCivic
	MinimizedWedding
	MinimizedTravel
	MinimizedFamilyTree
	MinimizedBucketList
	MinimizedAutoInvest
	MinimizedLiquidation
	MinimizedLifestyle
	MinimizedStatusInspector
)

// MinimizedModal stores the exact UI state of a minimized decision dialog so reopening restores step & cursor.
type MinimizedModal struct {
	Kind                     MinimizedModalKind
	RefID                    string
	TitleEN                  string
	TitleRU                  string
	Cmd                      *kernel.CommandEnvelope
	InterruptCursor          int
	OppChoiceCursor          int
	EduStep                  int
	EduTargetISO             string
	EduTierCursor            int
	EduFacultyCursor         int
	EduSpecCursor            int
	EduMinorCursor           int
	EduUseLoan               bool
	MortPresetCursor         int
	MortIsPrimary            bool
	MortPropClass            string
	MortPropTier             string
	MortRateType             string
	MortTermMonths           int
	MortCityID               kernel.EntityID
	MortCityDefID            string
	MortCityCursor           int
	MortUseMode              string
	MortJointSpouse          bool
	MortDistressed           bool
	HousingCursor            int
	CreditCursor             int
	RetirementCursor         int
	CrimeCursor              int
	CrimeTab                 int
	CivicCursor              int
	CivicTab                 int
	CareerCursor             int
	CredCursor               int
	CredShowAll              bool
	PlansCursor              int
	DatingCursor             int
	FinanceCursor            int
	FinanceEditMode          string
	FinanceEditSupporterID   kernel.EntityID
	FinanceEditAllowancePct  int
	DisputeCursor            int
	ContraceptionCursor      int
	ContraceptionEditStance  string
	SocialCirclesCursor      int
	SocialCirclesEditPrio    string
	IdentityCursor           int
	IdentityRelIdx           int
	IdentityTransIdx         int
	IdentityGenderIdx        int
	FamilyPlanCursor         int
	FamilyPlanPrepIdx        int
	FamilyPlanIVFIdx         int
	FamilyPlanSurrIdx        int
	FamilyPlanAdoptIdx       int
	EstateCursor             int
	EstatePresetIdx          int
	EstateHeirIdx            int
	EstateGuardIdx           int
	EstateTermTierIdx        int
	EstateBizIdx             int
	EstateBizHeirIdx         int
	EstateChildTrustIdx      int
	EstateCharityCauseIdx    int
	EstateFoundationFocusIdx int
	MobilityTargetISO        string
	MobilitySection          int
	MobilityCursor           int
	WeddingTargetID          kernel.EntityID
	WeddingCursor            int
	WeddingTierIdx           int
	WeddingHoneymoon         bool
	WeddingPrenup            bool
	TravelCursor             int
	TravelStyleIdx           int
	TravelCompIdx            int
	FamilyTreeTab            int
	FamilyTreeCursor         int
	BucketListCursor         int
	EduUniCursor             int
	EduPayMode               string
	IdentityNameIdx          int
	CreditRefiRateType       string
	CreditRefiTermMonths     int
	CrimeLaunderMode         string
	CrimeConvCursor          int
	CrimeCrewRoleIdx         int
	CrimeBribeRoleIdx        int
	CivilRetainCounsel       bool
	DatingEditPlatform       string
	DatingEditIntent         string
	DatingEditMinAge         int
	DatingEditMaxAge         int
	DatingEditRadius         string
	DatingEditBio            string
	DatingFilterHobby        bool
	DatingFilterEdu          bool
	DatingFilterFamily       bool
	LiquidationMarketID      kernel.EntityID
	LifestyleCursor          int
	StatusModalTab           int
	StatusModalCursor        int
}

// Options configures TUI Model construction.
type Options struct {
	Lang                    string
	ASCII                   bool
	NerdFonts               bool
	ColorMode               string
	ColorPolarity           string
	DisableMouse            bool
	LogPath                 string
	RunLog                  *sim.RunLogger
	TimelineStore           *storage.TimelineStore
	ForceColorUnicode       bool
	Width                   int
	Height                  int
	StartOnFork             bool
	Seed                    uint64
	ConfigPath              string
	ConfigWarning           string
	DisplayCurrency         string
	MeasurementUnits        string
	StorytellerPreset       string
	DefaultBirthRegion      string
	ProMarketsMode          bool
	AutoInvestMode          int
	AutoInvestBasis         string
	AutoInvestPct           int
	AutoInvestReserveMonths int
	LogFileMode             string
	AutopilotDefault        bool
	AutopilotPreset         string
	AutopilotMilestoneMode  string
	AutopilotMilestones     config.AutopilotMilestones
	PronounPolicy           string
}

type previewDebounceMsg struct {
	seq uint64
}

type autoTickMsg struct {
	seq uint64
}

// Model is the Bubble Tea TUI model adhering to a clean Input Dispatch Stack
// with automatic time progression, mouse hit-boxes, multi-choice opportunity dialogs,
// visual life journal progress graph, and automatic end-of-life succession screen.
type Model struct {
	Engine            *sim.Engine
	Theme             Theme
	IconMode          IconMode
	Icons             IconSet
	ColorMode         ColorMode
	ColorPolarity     ColorPolarity
	MouseEnabled      bool
	LogPath           string
	RunLog            *sim.RunLogger
	ForceColorUnicode bool
	Lang              string
	Seed              uint64
	Width             int
	Height            int

	ShowLaunchFork     bool
	LaunchMode         string
	LaunchBirthRegion  string
	LaunchRegionCursor int
	LaunchSearchQuery  string
	LaunchCityCursor   int
	LaunchFamilyClass  string
	LaunchGender       string

	// Live simulation playback state.
	Playing          bool
	ResumeAfterModal bool
	SpeedIdx         int
	AutoTickSeq      uint64
	CompactShowNews  bool

	// Simplified 3-view navigation state (with sub-tabs for Career & Money and People & World).
	ActiveTab               Tab
	MoneySubTab             int
	WorldSubTab             int
	DeskCursor              int
	JournalScroll           int
	MarketCursor            int
	BondCursor              int
	PrivateDealCursor       int
	MarketsFocusBonds       bool
	BondTenorMonths         int
	CDTenorMonths           int
	ProMarketsMode          bool
	EasyMarketCursor        int
	AutoInvestMode          int
	AutoInvestBasis         string
	AutoInvestPct           int
	AutoInvestReserveMonths int
	MarketBuyPresetIdx      int
	MarketsSectorFilter     string
	MarketsSortMode         int
	CareerCursor            int
	BizCursor               int
	BizSectorCursor         int
	BizArchetypeCursor      int
	BizFocusLaunch          bool
	ItemOwnedCursor         int
	ItemCatalogCursor       int
	ItemsFocusCatalog       bool
	ItemAisleFilter         string
	SocialCursor            int
	CityCursor              int

	// Planned Decision Queue (all real-world decisions take realistic time to implement) & seen opportunities.
	DecisionQueue []QueuedDecision
	QueueSeq      uint64
	SeenOppIDs    map[string]bool

	// Persistent presentation & user config state (non-serialized, zero WorldState mutation).
	ConfigPath             string
	ConfigWarning          string
	DisplayCurrency        string
	MeasurementUnits       string
	StorytellerPreset      string
	DefaultBirthRegion     string
	LogFileMode            string
	AutopilotDefault       bool
	AutopilotPreset        string
	AutopilotMilestoneMode string
	AutopilotMilestones    config.AutopilotMilestones
	PronounPolicy          string

	// Modals & Overlays.
	ShowHelp                    bool
	ShowDrawer                  bool
	ShowActionsHub              bool
	HubQuery                    string
	HubSearchMode               bool
	HubCategoryIdx              int
	HubActionCursor             int
	HubScroll                   int
	HubNotice                   string
	ShowSettings                bool
	SettingsCursor              int
	SettingsScroll              int
	SettingsNotice              string
	SettingsDirty               bool
	ShowAutopilotModal          bool
	AutopilotCursor             int
	AutopilotNotice             string
	ShowMortgageModal           bool
	MortPresetCursor            int
	MortIsPrimary               bool
	MortPropClass               string
	MortPropTier                string
	MortRateType                string
	MortTermMonths              int
	MortCityID                  kernel.EntityID
	MortCityDefID               string
	MortCityCursor              int
	MortUseMode                 string
	MortJointSpouse             bool
	MortDistressed              bool
	MortNotice                  string
	ShowHousingModal            bool
	HousingCursor               int
	HousingNotice               string
	ShowCreditModal             bool
	CreditCursor                int
	CreditNotice                string
	CreditRefiRateType          string
	CreditRefiTermMonths        int
	ShowRetirementModal         bool
	RetirementCursor            int
	RetirementNotice            string
	ShowCrimeModal              bool
	CrimeCursor                 int
	CrimeTab                    int
	CrimeNotice                 string
	CrimeLaunderMode            string
	CrimeConvCursor             int
	CrimeCrewRoleIdx            int
	CrimeBribeRoleIdx           int
	CivilRetainCounsel          bool
	ShowCivicModal              bool
	CivicCursor                 int
	CivicTab                    int
	CivicNotice                 string
	ItemFinanceAuto             bool
	ShowJobSearchModal          bool
	JobModalNotice              string
	ShowCredentialsModal        bool
	CredCursor                  int
	CredShowAll                 bool
	CredModalNotice             string
	ShowPlansModal              bool
	PlansCursor                 int
	PlansModalNotice            string
	ShowDatingModal             bool
	DatingModalCursor           int
	DatingModalNotice           string
	DatingEditPlatform          string
	DatingEditIntent            string
	DatingEditMinAge            int
	DatingEditMaxAge            int
	DatingEditRadius            string
	DatingEditBio               string
	DatingFilterHobby           bool
	DatingFilterEdu             bool
	DatingFilterFamily          bool
	ShowFinanceModal            bool
	FinanceModalCursor          int
	FinanceModalNotice          string
	FinanceEditMode             string
	FinanceEditSupporterID      kernel.EntityID
	FinanceEditAllowancePct     int
	ShowDisputeModal            bool
	DisputeModalCursor          int
	DisputeModalNotice          string
	ShowContraceptionModal      bool
	ContraceptionModalCursor    int
	ContraceptionEditStance     string
	ContraceptionModalNotice    string
	ShowSocialCirclesModal      bool
	SocialCirclesCursor         int
	SocialCirclesEditPrio       string
	SocialCirclesNotice         string
	ShowIdentityModal           bool
	IdentityModalCursor         int
	IdentityModalRelIdx         int
	IdentityModalTransIdx       int
	IdentityModalGenderIdx      int
	IdentityModalNameIdx        int
	IdentityModalNotice         string
	ShowFamilyPlanModal         bool
	FamilyPlanModalCursor       int
	FamilyPlanPrepIdx           int
	FamilyPlanIVFIdx            int
	FamilyPlanSurrIdx           int
	FamilyPlanAdoptIdx          int
	FamilyPlanNotice            string
	ShowEstateModal             bool
	EstateModalCursor           int
	EstatePresetIdx             int
	EstateHeirIdx               int
	EstateGuardIdx              int
	EstateTermTierIdx           int
	EstateBizIdx                int
	EstateBizHeirIdx            int
	EstateChildTrustIdx         int
	EstateCharityCauseIdx       int
	EstateFoundationFocusIdx    int
	EstateNotice                string
	ShowMobilityModal           bool
	MobilityTargetISO           string
	MobilitySection             int
	MobilityCursor              int
	MobilityNotice              string
	ShowWeddingModal            bool
	WeddingTargetID             kernel.EntityID
	WeddingCursor               int
	WeddingTierIdx              int
	WeddingHoneymoon            bool
	WeddingPrenup               bool
	WeddingNotice               string
	ShowTravelModal             bool
	TravelCursor                int
	TravelStyleIdx              int
	TravelCompIdx               int
	TravelNotice                string
	ShowFamilyTreeModal         bool
	FamilyTreeTab               int
	FamilyTreeCursor            int
	FamilyTreeReturnToEnd       bool
	ShowBucketListModal         bool
	BucketListCursor            int
	BucketListReturnToEnd       bool
	ShowAutoInvestModal         bool
	AutoInvestCursor            int
	ShowLiquidationModal        bool
	LiquidationMarketID         kernel.EntityID
	LiquidationCursor           int
	ShowLifestyleModal          bool
	LifestyleCursor             int
	ShowStatusModal             bool
	StatusModalTab              int
	StatusModalCursor           int
	ChronicleCategory           string
	ChroniclePageOffset         int
	SocialSortMode              int
	SocialFilterMode            int
	JobSearchSortMode           int
	JobSearchEligOnly           bool
	GlobalSearchRegionFilter    string
	CreditPrepayPresetIdx       int
	RetirementWithdrawPresetIdx int
	EstateAmountTierIdx         int
	LaunchEthnicity             string
	LaunchReligion              string
	LaunchReligiosityIdx        int
	LaunchRomantic              string
	LaunchStartingCashIdx       int
	SocialShowPeers             bool
	ShowGlobalSearch            bool
	GlobalSearchQuery           string
	GlobalSearchCursor          int
	ShowInterrupt               bool
	InterruptCursor             int
	ActiveOppID                 string
	OppChoiceCursor             int
	ShowJournalGraph            bool
	GraphCursor                 int
	GraphEventScroll            int
	ShowEndScreen               bool
	EndHeirCursor               int
	ShowEducationModal          bool
	EduTargetISO                string
	EduStep                     int
	EduTierCursor               int
	EduFacultyCursor            int
	EduUniCursor                int
	EduSpecCursor               int
	EduMinorCursor              int
	EduUseLoan                  bool
	EduPayMode                  string
	ShowDiff                    bool
	DiffLatestHeads             bool
	DiffBranchA                 string
	DiffBranchB                 string
	ShowLifeReview              bool
	LifeReviewScroll            int
	ShowBookMode                bool
	BookChapterIdx              int
	ShowMemoirReader            bool
	MemoirScroll                int
	BookSaveDir                 string

	MinimizedModals []MinimizedModal

	PendingCmd    *kernel.CommandEnvelope
	ActivePreview *wire.ActionPreviewDTO
	PreviewSeq    uint64

	LastDelta          TurnDelta
	StatusMsg          string
	ActiveToast        Toast
	Quitting           bool
	QuitConfirmPending bool
	FocusedPaneIdx     int
	TimelineStore      *storage.TimelineStore
	Timelines          []TimelineBranch
	ActiveTimelineID   string
	snapCache          *snapshotCache
	cmdSeq             uint64
	pendingTurnCmds    []kernel.CommandEnvelope
	diffCache          *cachedTimelineDiff
	viewCache          *tuiViewCache

	PaneScroll     map[string]int
	paneMaxOffsets map[string]int
	paneRects      []PaneRect
	hits           []clickRegion
	modalStack     *kit.ModalStack
	minimizedDock  *kit.MinimizedDock
	scrollTracker  *kit.ScrollTracker
	hitRegistry    *kit.HitRegistry
}

// NewModel builds a TUI Model bound to an existing sim.Engine.
func NewModel(eng *sim.Engine, opts Options) *Model {
	lang := opts.Lang
	if lang != "ru" {
		lang = "en"
	}
	w, h := opts.Width, opts.Height
	if w <= 0 {
		w = 120
	}
	if h <= 0 {
		h = 36
	}
	seed := opts.Seed
	if seed == 0 && eng != nil {
		seed = eng.State.Seed
	}
	colorMode := kit.NormalizeColorMode(opts.ColorMode)
	polarity := kit.NormalizeColorPolarity(opts.ColorPolarity)
	theme := NewThemeWithOptions(ThemeOptions{
		ASCII:             opts.ASCII,
		ForceColorUnicode: opts.ForceColorUnicode,
		ColorMode:         colorMode,
		Polarity:          polarity,
	})
	iconMode := IconUnicode
	switch {
	case opts.ASCII:
		iconMode = IconASCII
	case opts.NerdFonts:
		iconMode = IconNerd
	case theme.ASCII:
		iconMode = IconASCII
	}
	dispCcy := sim.NormalizeDisplayCurrency(opts.DisplayCurrency)
	measUnits := i18n.NormalizeUnits(opts.MeasurementUnits)
	birthReg := sim.NormalizeBirthRegion(opts.DefaultBirthRegion)
	pacing := opts.StorytellerPreset
	if pacing == "" {
		pacing = config.Default().StorytellerPreset
	}
	logMode := opts.LogFileMode
	if logMode == "" {
		logMode = config.Default().LogFileMode
	}
	apCfg := config.Config{
		SchemaVersion:           config.CurrentSchemaVersion,
		AutoInvestBasis:         opts.AutoInvestBasis,
		AutoInvestPct:           opts.AutoInvestPct,
		AutoInvestReserveMonths: opts.AutoInvestReserveMonths,
		AutopilotDefault:        opts.AutopilotDefault,
		AutopilotPreset:         opts.AutopilotPreset,
		AutopilotMilestoneMode:  opts.AutopilotMilestoneMode,
		AutopilotMilestones:     opts.AutopilotMilestones,
		PronounPolicy:           opts.PronounPolicy,
	}.Normalized()

	m := &Model{
		Engine:                  eng,
		Theme:                   theme,
		IconMode:                iconMode,
		Icons:                   IconsFor(iconMode),
		ColorMode:               colorMode,
		ColorPolarity:           polarity,
		MouseEnabled:            !opts.DisableMouse,
		LogPath:                 opts.LogPath,
		RunLog:                  opts.RunLog,
		ForceColorUnicode:       opts.ForceColorUnicode,
		Lang:                    lang,
		Seed:                    seed,
		Width:                   w,
		Height:                  h,
		ConfigPath:              opts.ConfigPath,
		ConfigWarning:           opts.ConfigWarning,
		DisplayCurrency:         dispCcy,
		MeasurementUnits:        measUnits,
		StorytellerPreset:       pacing,
		DefaultBirthRegion:      birthReg,
		LogFileMode:             logMode,
		AutopilotDefault:        apCfg.AutopilotDefault,
		AutopilotPreset:         apCfg.AutopilotPreset,
		AutopilotMilestoneMode:  apCfg.AutopilotMilestoneMode,
		AutopilotMilestones:     apCfg.AutopilotMilestones,
		PronounPolicy:           apCfg.PronounPolicy,
		ProMarketsMode:          opts.ProMarketsMode,
		AutoInvestMode:          clampInt(opts.AutoInvestMode, 0, 4),
		AutoInvestBasis:         apCfg.AutoInvestBasis,
		AutoInvestPct:           apCfg.AutoInvestPct,
		AutoInvestReserveMonths: apCfg.AutoInvestReserveMonths,
		TravelStyleIdx:          1,
		ShowLaunchFork:          opts.StartOnFork || (eng != nil && eng.State.ActiveActorID == 0),
		LaunchMode:              modern.LaunchModeRandomBirth,
		LaunchBirthRegion:       birthReg,
		ActiveTab:               TabDesk,
		ActiveTimelineID:        "main",
		TimelineStore:           opts.TimelineStore,
		snapCache:               newSnapshotCache(defaultSnapshotCacheMaxBytes),
		viewCache:               newTuiViewCache(),
		SeenOppIDs:              make(map[string]bool),
		PaneScroll:              make(map[string]int),
		paneMaxOffsets:          make(map[string]int),
		StatusMsg:               opts.ConfigWarning,
	}
	m.initUIKit()
	m.syncModalStack()
	if opts.ConfigWarning != "" {
		m.ActiveToast = Toast{Text: opts.ConfigWarning, Level: ToastWarning}
	}
	if eng != nil {
		eng.SetDisplayCurrency(m.DisplayCurrency)
		eng.SetMeasurementUnits(m.MeasurementUnits)
		if eng.State != nil && eng.State.StorytellerPreset == "" {
			eng.State.StorytellerPreset = m.StorytellerPreset
		}
		if eng.State != nil && eng.State.ActiveActorID != 0 {
			if m.AutopilotDefault {
				m.applyAutopilotDefaultsToActor()
			}
			m.applyPronounPolicyToActor(m.PronounPolicy)
		}
		for _, o := range eng.State.Opportunities {
			m.SeenOppIDs[o.ID] = true
		}
		m.initRootTimelineBranch()
	}
	return m
}

// formatMoney formats a monetary amount in minor units using the active global DisplayCurrency.
func (m *Model) formatMoney(minor kernel.Amount, sourceCcy kernel.ResourceID) string {
	if m.Engine != nil {
		return m.Engine.FormatDisplayMoney(minor, sourceCcy)
	}
	return sim.FormatHumanMoney(minor, "$")
}

// OpenLifeReview opens the styled native TUI Life Dossier modal.
func (m *Model) OpenLifeReview() {
	m.pauseForModal()
	m.ShowLifeReview = true
	m.LifeReviewScroll = 0
}

func (m *Model) pauseForModal() {
	if m.Playing {
		m.Playing = false
		m.ResumeAfterModal = true
	}
}

func (m *Model) removeMinimized(kind MinimizedModalKind, refID string) {
	kept := m.MinimizedModals[:0]
	for _, mm := range m.MinimizedModals {
		if mm.Kind == kind && (refID == "" || mm.RefID == refID) {
			continue
		}
		kept = append(kept, mm)
	}
	m.MinimizedModals = kept
}

func (m *Model) pushMinimized(mm MinimizedModal) {
	m.removeMinimized(mm.Kind, mm.RefID)
	m.MinimizedModals = append([]MinimizedModal{mm}, m.MinimizedModals...)
}

func minimizedModalID(kind MinimizedModalKind) string {
	switch kind {
	case MinimizedInterrupt:
		return "interrupt"
	case MinimizedOpportunity:
		return "opportunity"
	case MinimizedPreview:
		return "preview"
	case MinimizedEducation:
		return "education"
	case MinimizedMortgage:
		return "mortgage"
	case MinimizedHousing:
		return "housing"
	case MinimizedCredit:
		return "credit"
	case MinimizedRetirement:
		return "retirement"
	case MinimizedCrime:
		return "crime"
	case MinimizedCivic:
		return "civic"
	case MinimizedJobSearch:
		return "job_search"
	case MinimizedCredentials:
		return "credentials"
	case MinimizedPlans:
		return "plans"
	case MinimizedDating:
		return "dating"
	case MinimizedFinance:
		return "finance"
	case MinimizedDispute:
		return "dispute"
	case MinimizedContraception:
		return "contraception"
	case MinimizedSocialCircles:
		return "social_circles"
	case MinimizedIdentity:
		return "identity"
	case MinimizedFamilyPlan:
		return "family_plan"
	case MinimizedEstateWills:
		return "estate"
	case MinimizedMobility:
		return "mobility"
	case MinimizedWedding:
		return "wedding"
	case MinimizedTravel:
		return "travel"
	case MinimizedFamilyTree:
		return "family_tree"
	case MinimizedBucketList:
		return "bucket_list"
	case MinimizedAutoInvest:
		return "autoinvest"
	case MinimizedLiquidation:
		return "liquidation"
	case MinimizedLifestyle:
		return "lifestyle"
	case MinimizedStatusInspector:
		return "status_inspector"
	default:
		return ""
	}
}

// MinimizeActiveModal parks the topmost active blocking decision modal into the [1] Life Opportunities Dock
// while keeping simulation time strictly paused so the player can inspect any tab freely.
func (m *Model) MinimizeActiveModal() {
	if m.Playing {
		m.ResumeAfterModal = true
	}
	m.Playing = false
	ru := m.Lang == "ru"
	minID := ""

	switch {
	case m.ActivePreview != nil || m.PendingCmd != nil:
		minID = "preview"
		var cmdCopy *kernel.CommandEnvelope
		cmdType := ""
		if m.PendingCmd != nil {
			cp := *m.PendingCmd
			cmdCopy = &cp
			cmdType = cp.Type
		} else if m.ActivePreview != nil {
			cmdType = m.ActivePreview.CommandType
		}
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedPreview,
			RefID:   cmdType,
			TitleEN: "Action: " + humanCommandTitle(cmdType, false),
			TitleRU: "Действие: " + humanCommandTitle(cmdType, true),
			Cmd:     cmdCopy,
		})
		m.PendingCmd = nil
		m.ActivePreview = nil
	case m.ShowMortgageModal:
		minID = "mortgage"
		cls, tier, rt, term, useMode := m.mortgageConfig()
		cityNameEN, cityNameRU := "", ""
		if q := m.Engine.EstimatePropertyQuoteForCity("en", m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed); q != nil {
			cityNameEN = q.CityName
		}
		if q := m.Engine.EstimatePropertyQuoteForCity("ru", m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed); q != nil {
			cityNameRU = q.CityName
		}
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedMortgage,
			RefID:            "mortgage",
			TitleEN:          "Buy Property (" + cityNameEN + ")",
			TitleRU:          "Недвижимость (" + cityNameRU + ")",
			MortPresetCursor: m.MortPresetCursor,
			MortIsPrimary:    m.MortIsPrimary,
			MortPropClass:    m.MortPropClass,
			MortPropTier:     m.MortPropTier,
			MortRateType:     m.MortRateType,
			MortTermMonths:   m.MortTermMonths,
			MortCityID:       m.MortCityID,
			MortCityDefID:    m.MortCityDefID,
			MortCityCursor:   m.MortCityCursor,
			MortUseMode:      m.MortUseMode,
			MortJointSpouse:  m.MortJointSpouse,
			MortDistressed:   m.MortDistressed,
		})
		m.ShowMortgageModal = false
	case m.ShowHousingModal:
		minID = "housing"
		m.pushMinimized(MinimizedModal{
			Kind:          MinimizedHousing,
			RefID:         "housing",
			TitleEN:       "Housing & Lease",
			TitleRU:       "Жильё и аренда",
			HousingCursor: m.HousingCursor,
		})
		m.ShowHousingModal = false
	case m.ShowCreditModal:
		minID = "credit"
		m.pushMinimized(MinimizedModal{
			Kind:                 MinimizedCredit,
			RefID:                "credit",
			TitleEN:              "Credit & Loans",
			TitleRU:              "Кредиты и долг",
			CreditCursor:         m.CreditCursor,
			CreditRefiRateType:   m.CreditRefiRateType,
			CreditRefiTermMonths: m.CreditRefiTermMonths,
		})
		m.ShowCreditModal = false
	case m.ShowRetirementModal:
		minID = "retirement"
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedRetirement,
			RefID:            "retirement",
			TitleEN:          "Pension & Retirement",
			TitleRU:          "Пенсия и накопления",
			RetirementCursor: m.RetirementCursor,
		})
		m.ShowRetirementModal = false
	case m.ShowCrimeModal:
		minID = "crime"
		m.pushMinimized(MinimizedModal{
			Kind:               MinimizedCrime,
			RefID:              "crime",
			TitleEN:            "Justice & Operations",
			TitleRU:            "Правосудие и операции",
			CrimeCursor:        m.CrimeCursor,
			CrimeTab:           m.CrimeTab,
			CrimeLaunderMode:   m.CrimeLaunderMode,
			CrimeConvCursor:    m.CrimeConvCursor,
			CrimeCrewRoleIdx:   m.CrimeCrewRoleIdx,
			CrimeBribeRoleIdx:  m.CrimeBribeRoleIdx,
			CivilRetainCounsel: m.CivilRetainCounsel,
		})
		m.ShowCrimeModal = false
	case m.ShowCivicModal:
		minID = "civic"
		m.pushMinimized(MinimizedModal{
			Kind:        MinimizedCivic,
			RefID:       "civic",
			TitleEN:     "Civic Office & Elections",
			TitleRU:     "Выборы и госслужба",
			CivicCursor: m.CivicCursor,
			CivicTab:    m.CivicTab,
		})
		m.ShowCivicModal = false
	case m.ShowJobSearchModal:
		minID = "job_search"
		m.pushMinimized(MinimizedModal{
			Kind:         MinimizedJobSearch,
			RefID:        "job_search",
			TitleEN:      "Job Search & Vacancies",
			TitleRU:      "Поиск работы и вакансии",
			CareerCursor: m.CareerCursor,
		})
		m.ShowJobSearchModal = false
	case m.ShowCredentialsModal:
		minID = "credentials"
		m.pushMinimized(MinimizedModal{
			Kind:        MinimizedCredentials,
			RefID:       "credentials",
			TitleEN:     "Licenses & Certifications",
			TitleRU:     "Лицензии и сертификаты",
			CredCursor:  m.CredCursor,
			CredShowAll: m.CredShowAll,
		})
		m.ShowCredentialsModal = false
	case m.ShowPlansModal:
		minID = "plans"
		m.pushMinimized(MinimizedModal{
			Kind:        MinimizedPlans,
			RefID:       "plans",
			TitleEN:     "Plans & Insurance",
			TitleRU:     "Полисы и подписки",
			PlansCursor: m.PlansCursor,
		})
		m.ShowPlansModal = false
	case m.ShowDatingModal:
		minID = "dating"
		m.pushMinimized(MinimizedModal{
			Kind:               MinimizedDating,
			RefID:              "dating",
			TitleEN:            "Online Dating Profile",
			TitleRU:            "Анкета знакомств",
			DatingCursor:       m.DatingModalCursor,
			DatingEditPlatform: m.DatingEditPlatform,
			DatingEditIntent:   m.DatingEditIntent,
			DatingEditMinAge:   m.DatingEditMinAge,
			DatingEditMaxAge:   m.DatingEditMaxAge,
			DatingEditRadius:   m.DatingEditRadius,
			DatingEditBio:      m.DatingEditBio,
			DatingFilterHobby:  m.DatingFilterHobby,
			DatingFilterEdu:    m.DatingFilterEdu,
			DatingFilterFamily: m.DatingFilterFamily,
		})
		m.ShowDatingModal = false
	case m.ShowFinanceModal:
		minID = "finance"
		m.pushMinimized(MinimizedModal{
			Kind:                    MinimizedFinance,
			RefID:                   "household_finance",
			TitleEN:                 "Household Finances",
			TitleRU:                 "Семейный бюджет",
			FinanceCursor:           m.FinanceModalCursor,
			FinanceEditMode:         m.FinanceEditMode,
			FinanceEditSupporterID:  m.FinanceEditSupporterID,
			FinanceEditAllowancePct: m.FinanceEditAllowancePct,
		})
		m.ShowFinanceModal = false
	case m.ShowDisputeModal:
		minID = "dispute"
		m.pushMinimized(MinimizedModal{
			Kind:          MinimizedDispute,
			RefID:         "resolve_dispute",
			TitleEN:       "Active Dispute & Reconciliation",
			TitleRU:       "Конфликт и примирение",
			DisputeCursor: m.DisputeModalCursor,
		})
		m.ShowDisputeModal = false
	case m.ShowContraceptionModal:
		minID = "contraception"
		m.pushMinimized(MinimizedModal{
			Kind:                    MinimizedContraception,
			RefID:                   "contraception",
			TitleEN:                 "Contraception & Family Planning",
			TitleRU:                 "Контрацепция и планирование",
			ContraceptionCursor:     m.ContraceptionModalCursor,
			ContraceptionEditStance: m.ContraceptionEditStance,
		})
		m.ShowContraceptionModal = false
	case m.ShowSocialCirclesModal:
		minID = "social_circles"
		m.pushMinimized(MinimizedModal{
			Kind:                  MinimizedSocialCircles,
			RefID:                 "social_circles",
			TitleEN:               "Social Circles & Priorities",
			TitleRU:               "Круги общения и приоритеты",
			SocialCirclesCursor:   m.SocialCirclesCursor,
			SocialCirclesEditPrio: m.SocialCirclesEditPrio,
		})
		m.ShowSocialCirclesModal = false
	case m.ShowIdentityModal:
		minID = "identity"
		m.pushMinimized(MinimizedModal{
			Kind:              MinimizedIdentity,
			RefID:             "identity_beliefs",
			TitleEN:           "Identity & Beliefs",
			TitleRU:           "Идентичность и убеждения",
			IdentityCursor:    m.IdentityModalCursor,
			IdentityRelIdx:    m.IdentityModalRelIdx,
			IdentityTransIdx:  m.IdentityModalTransIdx,
			IdentityGenderIdx: m.IdentityModalGenderIdx,
			IdentityNameIdx:   m.IdentityModalNameIdx,
		})
		m.ShowIdentityModal = false
	case m.ShowFamilyPlanModal:
		minID = "family_plan"
		m.pushMinimized(MinimizedModal{
			Kind:               MinimizedFamilyPlan,
			RefID:              "family_planning",
			TitleEN:            "Family Planning & Reproduction",
			TitleRU:            "Планирование семьи и репродукция",
			FamilyPlanCursor:   m.FamilyPlanModalCursor,
			FamilyPlanPrepIdx:  m.FamilyPlanPrepIdx,
			FamilyPlanIVFIdx:   m.FamilyPlanIVFIdx,
			FamilyPlanSurrIdx:  m.FamilyPlanSurrIdx,
			FamilyPlanAdoptIdx: m.FamilyPlanAdoptIdx,
		})
		m.ShowFamilyPlanModal = false
	case m.ShowEstateModal:
		minID = "estate"
		m.pushMinimized(MinimizedModal{
			Kind:                     MinimizedEstateWills,
			RefID:                    "estate_wills",
			TitleEN:                  "Wills, Estate & Term Life",
			TitleRU:                  "Завещание, наследство и страховка",
			EstateCursor:             m.EstateModalCursor,
			EstatePresetIdx:          m.EstatePresetIdx,
			EstateHeirIdx:            m.EstateHeirIdx,
			EstateGuardIdx:           m.EstateGuardIdx,
			EstateTermTierIdx:        m.EstateTermTierIdx,
			EstateBizIdx:             m.EstateBizIdx,
			EstateBizHeirIdx:         m.EstateBizHeirIdx,
			EstateChildTrustIdx:      m.EstateChildTrustIdx,
			EstateCharityCauseIdx:    m.EstateCharityCauseIdx,
			EstateFoundationFocusIdx: m.EstateFoundationFocusIdx,
		})
		m.ShowEstateModal = false
	case m.ShowMobilityModal:
		minID = "mobility"
		m.pushMinimized(MinimizedModal{
			Kind:              MinimizedMobility,
			RefID:             "mobility_modal",
			TitleEN:           "Visas, Languages & Citizenship",
			TitleRU:           "Визы, языки и гражданство",
			MobilityTargetISO: m.MobilityTargetISO,
			MobilitySection:   m.MobilitySection,
			MobilityCursor:    m.MobilityCursor,
		})
		m.ShowMobilityModal = false
	case m.ShowWeddingModal:
		minID = "wedding"
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedWedding,
			RefID:            "wedding_modal",
			TitleEN:          "Wedding & Ceremony Planner",
			TitleRU:          "Планировщик свадьбы",
			WeddingTargetID:  m.WeddingTargetID,
			WeddingCursor:    m.WeddingCursor,
			WeddingTierIdx:   m.WeddingTierIdx,
			WeddingHoneymoon: m.WeddingHoneymoon,
			WeddingPrenup:    m.WeddingPrenup,
		})
		m.ShowWeddingModal = false
	case m.ShowTravelModal:
		minID = "travel"
		m.pushMinimized(MinimizedModal{
			Kind:           MinimizedTravel,
			RefID:          "travel_modal",
			TitleEN:        "Global Travel & Passport Planner",
			TitleRU:        "Туризм и штампы в паспорте",
			TravelCursor:   m.TravelCursor,
			TravelStyleIdx: m.TravelStyleIdx,
			TravelCompIdx:  m.TravelCompIdx,
		})
		m.ShowTravelModal = false
	case m.ShowFamilyTreeModal:
		minID = "family_tree"
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedFamilyTree,
			RefID:            "family_tree_modal",
			TitleEN:          "Family Tree & Dynasty Lineage",
			TitleRU:          "Семейное древо и династия",
			FamilyTreeTab:    m.FamilyTreeTab,
			FamilyTreeCursor: m.FamilyTreeCursor,
		})
		m.ShowFamilyTreeModal = false
	case m.ShowBucketListModal:
		minID = "bucket_list"
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedBucketList,
			RefID:            "bucket_list_modal",
			TitleEN:          "Lifetime Bucket List",
			TitleRU:          "Список целей жизни",
			BucketListCursor: m.BucketListCursor,
		})
		m.ShowBucketListModal = false
	case m.ShowAutoInvestModal:
		minID = "autoinvest"
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedAutoInvest,
			RefID:   "autoinvest_modal",
			TitleEN: "Auto-Invest Settings",
			TitleRU: "Настройка автоинвеста",
		})
		m.ShowAutoInvestModal = false
	case m.ShowLiquidationModal:
		minID = "liquidation"
		m.pushMinimized(MinimizedModal{
			Kind:                MinimizedLiquidation,
			RefID:               "liquidation_modal",
			TitleEN:             "Liquidate Shares",
			TitleRU:             "Продажа акций",
			LiquidationMarketID: m.LiquidationMarketID,
		})
		m.ShowLiquidationModal = false
	case m.ShowLifestyleModal:
		minID = "lifestyle"
		m.pushMinimized(MinimizedModal{
			Kind:            MinimizedLifestyle,
			RefID:           "lifestyle_modal",
			TitleEN:         "Lifestyle Tier",
			TitleRU:         "Уровень жизни",
			LifestyleCursor: m.LifestyleCursor,
		})
		m.ShowLifestyleModal = false
	case m.ShowStatusModal:
		minID = "status_inspector"
		m.pushMinimized(MinimizedModal{
			Kind:              MinimizedStatusInspector,
			RefID:             "status_inspector_modal",
			TitleEN:           "Vital & Status Inspector",
			TitleRU:           "Инспектор состояния",
			StatusModalTab:    m.StatusModalTab,
			StatusModalCursor: m.StatusModalCursor,
		})
		m.ShowStatusModal = false
	case m.ShowEducationModal:
		minID = "education"
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedEducation,
			RefID:            "education",
			TitleEN:          fmt.Sprintf("University Enrollment (Step %d/4)", m.EduStep+1),
			TitleRU:          fmt.Sprintf("Поступление в вуз (Шаг %d/4)", m.EduStep+1),
			EduStep:          m.EduStep,
			EduTargetISO:     m.EduTargetISO,
			EduTierCursor:    m.EduTierCursor,
			EduFacultyCursor: m.EduFacultyCursor,
			EduUniCursor:     m.EduUniCursor,
			EduSpecCursor:    m.EduSpecCursor,
			EduMinorCursor:   m.EduMinorCursor,
			EduUseLoan:       m.EduUseLoan,
			EduPayMode:       m.EduPayMode,
		})
		m.ShowEducationModal = false
	case m.ActiveOppID != "":
		minID = "opportunity"
		oppID := m.ActiveOppID
		titleEN, titleRU := "Opportunity", "Возможность"
		for _, o := range m.Engine.State.Opportunities {
			if o.ID == oppID {
				titleEN = m.Engine.RenderTextRef("en", o.Title)
				titleRU = m.Engine.RenderTextRef("ru", o.Title)
				break
			}
		}
		m.pushMinimized(MinimizedModal{
			Kind:            MinimizedOpportunity,
			RefID:           oppID,
			TitleEN:         titleEN,
			TitleRU:         titleRU,
			OppChoiceCursor: m.OppChoiceCursor,
		})
		m.ActiveOppID = ""
	case m.ShowInterrupt && len(m.Engine.State.PendingInterrupts) > 0:
		minID = "interrupt"
		intr := m.Engine.State.PendingInterrupts[0]
		m.pushMinimized(MinimizedModal{
			Kind:            MinimizedInterrupt,
			RefID:           intr.ID,
			TitleEN:         m.Engine.RenderTextRef("en", intr.Title),
			TitleRU:         m.Engine.RenderTextRef("ru", intr.Title),
			InterruptCursor: m.InterruptCursor,
		})
		m.ShowInterrupt = false
	default:
		return
	}
	if minID != "" {
		if mod := m.modalAdapter(minID); mod != nil {
			m.ensureDock().Park(mod)
		}
		m.ensureStack().PopByID(minID)
	}
	m.resetModalPaneScrolls()
	m.clearHits()
	m.SetToast(pickLang(ru,
		"Decision paused — inspect any tab, then resume from [1] Life Dock or HUD.",
		"Решение свернуто — можно осмотреть вкладки, затем вернуться из [1] Жизнь или HUD."), ToastInfo)
}

// ReopenMinimizedModal restores the minimized decision modal at index idx with exact prior step/cursor.
func (m *Model) ReopenMinimizedModal(idx int) {
	if len(m.MinimizedModals) == 0 {
		return
	}
	idx = clampInt(idx, 0, len(m.MinimizedModals)-1)
	mm := m.MinimizedModals[idx]
	m.MinimizedModals = append(m.MinimizedModals[:idx], m.MinimizedModals[idx+1:]...)
	if modID := minimizedModalID(mm.Kind); modID != "" {
		m.ensureDock().TakeByID(modID)
	}
	m.Playing = false
	m.ClearToast()
	m.resetModalPaneScrolls()
	m.clearHits()

	switch mm.Kind {
	case MinimizedInterrupt:
		if len(m.Engine.State.PendingInterrupts) > 0 {
			m.ShowInterrupt = true
			m.InterruptCursor = clampInt(mm.InterruptCursor, 0, maxInt(len(m.Engine.State.PendingInterrupts[0].Choices)-1, 0))
		}
	case MinimizedOpportunity:
		exists := false
		for _, o := range m.Engine.State.Opportunities {
			if o.ID == mm.RefID {
				exists = true
				break
			}
		}
		if exists {
			m.ActiveOppID = mm.RefID
			m.OppChoiceCursor = mm.OppChoiceCursor
		}
	case MinimizedPreview:
		if mm.Cmd != nil {
			cp := *mm.Cmd
			m.PendingCmd = &cp
			prev := m.Engine.Preview(m.Lang, cp)
			m.ActivePreview = &prev
		}
	case MinimizedEducation:
		m.ShowEducationModal = true
		m.EduStep = mm.EduStep
		m.EduTargetISO = mm.EduTargetISO
		m.EduTierCursor = mm.EduTierCursor
		m.EduFacultyCursor = mm.EduFacultyCursor
		m.EduUniCursor = mm.EduUniCursor
		m.EduSpecCursor = mm.EduSpecCursor
		m.EduMinorCursor = mm.EduMinorCursor
		m.EduUseLoan = mm.EduUseLoan
		m.EduPayMode = mm.EduPayMode
	case MinimizedMortgage:
		m.ShowMortgageModal = true
		m.MortPresetCursor = mm.MortPresetCursor
		m.MortIsPrimary = mm.MortIsPrimary
		m.MortPropClass = mm.MortPropClass
		m.MortPropTier = mm.MortPropTier
		m.MortRateType = mm.MortRateType
		m.MortTermMonths = mm.MortTermMonths
		m.MortCityID = mm.MortCityID
		m.MortCityDefID = mm.MortCityDefID
		m.MortCityCursor = mm.MortCityCursor
		m.MortUseMode = mm.MortUseMode
		m.MortJointSpouse = mm.MortJointSpouse
		m.MortDistressed = mm.MortDistressed
		m.MortNotice = ""
	case MinimizedHousing:
		m.ShowHousingModal = true
		m.HousingCursor = mm.HousingCursor
		m.HousingNotice = ""
	case MinimizedCredit:
		m.ShowCreditModal = true
		m.CreditCursor = mm.CreditCursor
		m.CreditRefiRateType = mm.CreditRefiRateType
		m.CreditRefiTermMonths = mm.CreditRefiTermMonths
		m.CreditNotice = ""
	case MinimizedRetirement:
		m.ShowRetirementModal = true
		m.RetirementCursor = mm.RetirementCursor
		m.RetirementNotice = ""
	case MinimizedCrime:
		m.ShowCrimeModal = true
		m.CrimeCursor = mm.CrimeCursor
		m.CrimeTab = mm.CrimeTab
		m.CrimeLaunderMode = mm.CrimeLaunderMode
		m.CrimeConvCursor = mm.CrimeConvCursor
		m.CrimeCrewRoleIdx = mm.CrimeCrewRoleIdx
		m.CrimeBribeRoleIdx = mm.CrimeBribeRoleIdx
		m.CivilRetainCounsel = mm.CivilRetainCounsel
		m.CrimeNotice = ""
	case MinimizedCivic:
		m.ShowCivicModal = true
		m.CivicCursor = mm.CivicCursor
		m.CivicTab = mm.CivicTab
		m.CivicNotice = ""
	case MinimizedJobSearch:
		m.ShowJobSearchModal = true
		m.CareerCursor = mm.CareerCursor
		m.JobModalNotice = ""
	case MinimizedCredentials:
		m.ShowCredentialsModal = true
		m.CredCursor = mm.CredCursor
		m.CredShowAll = mm.CredShowAll
		m.CredModalNotice = ""
	case MinimizedPlans:
		m.ShowPlansModal = true
		m.PlansCursor = mm.PlansCursor
		m.PlansModalNotice = ""
	case MinimizedDating:
		m.ShowDatingModal = true
		m.DatingModalCursor = mm.DatingCursor
		m.DatingEditPlatform = mm.DatingEditPlatform
		m.DatingEditIntent = mm.DatingEditIntent
		m.DatingEditMinAge = mm.DatingEditMinAge
		m.DatingEditMaxAge = mm.DatingEditMaxAge
		m.DatingEditRadius = mm.DatingEditRadius
		m.DatingEditBio = mm.DatingEditBio
		m.DatingFilterHobby = mm.DatingFilterHobby
		m.DatingFilterEdu = mm.DatingFilterEdu
		m.DatingFilterFamily = mm.DatingFilterFamily
		m.DatingModalNotice = ""
	case MinimizedFinance:
		m.ShowFinanceModal = true
		m.FinanceModalCursor = mm.FinanceCursor
		m.FinanceEditMode = mm.FinanceEditMode
		m.FinanceEditSupporterID = mm.FinanceEditSupporterID
		m.FinanceEditAllowancePct = mm.FinanceEditAllowancePct
		m.FinanceModalNotice = ""
	case MinimizedDispute:
		m.ShowDisputeModal = true
		m.DisputeModalCursor = mm.DisputeCursor
		m.DisputeModalNotice = ""
	case MinimizedContraception:
		m.ShowContraceptionModal = true
		m.ContraceptionModalCursor = mm.ContraceptionCursor
		m.ContraceptionEditStance = mm.ContraceptionEditStance
		m.ContraceptionModalNotice = ""
	case MinimizedSocialCircles:
		m.ShowSocialCirclesModal = true
		m.SocialCirclesCursor = mm.SocialCirclesCursor
		m.SocialCirclesEditPrio = mm.SocialCirclesEditPrio
		m.SocialCirclesNotice = ""
	case MinimizedIdentity:
		m.ShowIdentityModal = true
		m.IdentityModalCursor = mm.IdentityCursor
		m.IdentityModalRelIdx = mm.IdentityRelIdx
		m.IdentityModalTransIdx = mm.IdentityTransIdx
		m.IdentityModalGenderIdx = mm.IdentityGenderIdx
		m.IdentityModalNameIdx = mm.IdentityNameIdx
		m.IdentityModalNotice = ""
	case MinimizedFamilyPlan:
		m.ShowFamilyPlanModal = true
		m.FamilyPlanModalCursor = mm.FamilyPlanCursor
		m.FamilyPlanPrepIdx = mm.FamilyPlanPrepIdx
		m.FamilyPlanIVFIdx = mm.FamilyPlanIVFIdx
		m.FamilyPlanSurrIdx = mm.FamilyPlanSurrIdx
		m.FamilyPlanAdoptIdx = mm.FamilyPlanAdoptIdx
		m.FamilyPlanNotice = ""
	case MinimizedEstateWills:
		m.ShowEstateModal = true
		m.EstateModalCursor = mm.EstateCursor
		m.EstatePresetIdx = mm.EstatePresetIdx
		m.EstateHeirIdx = mm.EstateHeirIdx
		m.EstateGuardIdx = mm.EstateGuardIdx
		m.EstateTermTierIdx = mm.EstateTermTierIdx
		m.EstateBizIdx = mm.EstateBizIdx
		m.EstateBizHeirIdx = mm.EstateBizHeirIdx
		m.EstateChildTrustIdx = mm.EstateChildTrustIdx
		m.EstateCharityCauseIdx = mm.EstateCharityCauseIdx
		m.EstateFoundationFocusIdx = mm.EstateFoundationFocusIdx
		m.EstateNotice = ""
	case MinimizedMobility:
		m.ShowMobilityModal = true
		m.MobilityTargetISO = mm.MobilityTargetISO
		m.MobilitySection = mm.MobilitySection
		m.MobilityCursor = mm.MobilityCursor
		m.MobilityNotice = ""
	case MinimizedWedding:
		m.ShowWeddingModal = true
		m.WeddingTargetID = mm.WeddingTargetID
		m.WeddingCursor = mm.WeddingCursor
		m.WeddingTierIdx = mm.WeddingTierIdx
		m.WeddingHoneymoon = mm.WeddingHoneymoon
		m.WeddingPrenup = mm.WeddingPrenup
		m.WeddingNotice = ""
	case MinimizedTravel:
		m.ShowTravelModal = true
		m.TravelCursor = mm.TravelCursor
		m.TravelStyleIdx = mm.TravelStyleIdx
		m.TravelCompIdx = mm.TravelCompIdx
		m.TravelNotice = ""
	case MinimizedFamilyTree:
		m.ShowFamilyTreeModal = true
		m.FamilyTreeTab = mm.FamilyTreeTab
		m.FamilyTreeCursor = mm.FamilyTreeCursor
		m.FamilyTreeReturnToEnd = false
	case MinimizedBucketList:
		m.ShowBucketListModal = true
		m.BucketListCursor = mm.BucketListCursor
		m.BucketListReturnToEnd = false
	case MinimizedAutoInvest:
		m.ShowAutoInvestModal = true
	case MinimizedLiquidation:
		m.ShowLiquidationModal = true
		m.LiquidationMarketID = mm.LiquidationMarketID
		m.LiquidationCursor = 0
	case MinimizedLifestyle:
		m.ShowLifestyleModal = true
		m.LifestyleCursor = mm.LifestyleCursor
	case MinimizedStatusInspector:
		m.ShowStatusModal = true
		m.StatusModalTab = mm.StatusModalTab
		m.StatusModalCursor = mm.StatusModalCursor
	}
	m.syncModalStack()
}

func (m *Model) Init() tea.Cmd {
	if m.Playing {
		return m.scheduleAutoTick()
	}
	return nil
}

// Update processes resize, live auto-tick playback, debounced previews, mouse clicks/scrolls, and keyboard input.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil
	case autoTickMsg:
		if msg.seq != m.AutoTickSeq || !m.Playing {
			return m, nil
		}
		if m.isModalBlockingClock() {
			if !m.isActorDeceased() {
				m.ResumeAfterModal = true
			}
			m.Playing = false
			return m, nil
		}
		m.AdvanceTurn()
		if !m.Playing || m.isModalBlockingClock() {
			m.Playing = false
			return m, nil
		}
		return m, m.scheduleAutoTick()
	case previewDebounceMsg:
		if msg.seq == m.PreviewSeq && m.PendingCmd != nil {
			prev := m.Engine.Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
		return m, nil
	case tea.MouseMsg:
		return m.handleMouse(msg)
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			m.Quitting = true
			return m, tea.Quit
		}
		if msg.Type == tea.KeyCtrlL {
			m.ToggleLang()
			if m.PendingCmd != nil && m.Engine != nil {
				prev := m.Engine.Preview(m.Lang, *m.PendingCmd)
				m.ActivePreview = &prev
			}
			return m, nil
		}
		if top := m.topModal(); top != nil {
			act := top.HandleKey(msg, m.newModalContext())
			m.syncModalStack()
			switch act.Kind {
			case kit.ModalQuit:
				m.Quitting = true
				return m, tea.Quit
			case kit.ModalMinimize:
				m.MinimizeActiveModal()
				return m, act.Cmd
			case kit.ModalClose:
				resumeCmd := m.closeModal(top.ID())
				if act.Cmd != nil {
					return m, tea.Batch(act.Cmd, resumeCmd)
				}
				return m, resumeCmd
			default:
				return m, act.Cmd
			}
		}
		return m.handleKey(NormalizeKey(msg))
	}
	return m, nil
}

func (m *Model) isModalBlockingClock() bool {
	m.syncModalStack()
	if m.ensureStack().HasBlockingClock() || len(m.MinimizedModals) > 0 {
		return true
	}
	if m.Engine != nil && m.Engine.State != nil {
		if len(m.Engine.State.PendingInterrupts) > 0 && !m.isAutopilotRunningUnpaused() {
			return true
		}
		if actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID); actor != nil && !actor.Alive {
			return true
		}
	}
	return false
}

func (m *Model) scheduleAutoTick() tea.Cmd {
	m.AutoTickSeq++
	seq := m.AutoTickSeq
	idx := clampInt(m.SpeedIdx, 0, len(speedIntervals)-1)
	return tea.Tick(speedIntervals[idx], func(_ time.Time) tea.Msg {
		return autoTickMsg{seq: seq}
	})
}

// maybeResumeAutoPlay automatically resumes live time progression after a decision modal closes
// whenever playback was running prior to the interruption.
func (m *Model) maybeResumeAutoPlay() tea.Cmd {
	if !m.ResumeAfterModal || m.isModalBlockingClock() || m.isActorDeceased() {
		return nil
	}
	m.ResumeAfterModal = false
	m.Playing = true
	return m.scheduleAutoTick()
}

func (m *Model) isAutopilotRunningUnpaused() bool {
	if !m.activeActorExists() {
		return false
	}
	hud := m.cachedHUD()
	return hud.AutopilotEnabled && hud.AutopilotPausedReasonKey == ""
}

func (m *Model) applyPronounPolicyToActor(policy string) {
	norm := config.Config{PronounPolicy: policy}.Normalized().PronounPolicy
	m.PronounPolicy = norm
	if !m.activeActorExists() {
		return
	}
	ov := m.Engine.QueryIdentityOverview(m.Lang)
	if ov.PronounPolicy == norm {
		return
	}
	if raw, err := sim.MarshalPayload(sim.SetPronounPolicyPayload{Policy: norm}); err == nil {
		_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdSetPronounPolicy, Payload: raw})
	}
}

func (m *Model) applyAutopilotDefaultsToActor() {
	if !m.activeActorExists() {
		return
	}
	if m.AutopilotDefault {
		on := true
		m.applyAutopilotToActor(&on, m.AutopilotPreset, m.AutopilotMilestones, false)
	} else if m.AutopilotPreset != "" || m.AutopilotMilestoneMode != "" {
		m.applyAutopilotToActor(nil, m.AutopilotPreset, m.AutopilotMilestones, false)
	}
}

// ToggleAutopilot arms/disarms Whole-Character Autopilot or resumes from a milestone pause.
func (m *Model) ToggleAutopilot() tea.Cmd {
	if !m.activeActorExists() {
		m.AutopilotDefault = !m.AutopilotDefault
		return nil
	}
	hud := m.cachedHUD()
	if hud.AutopilotEnabled && hud.AutopilotPausedReasonKey != "" {
		if len(m.Engine.State.PendingInterrupts) > 0 {
			m.Playing = false
			m.ShowInterrupt = true
			m.InterruptCursor = 0
			return nil
		}
		return m.ResumeAutopilotFromPause()
	}
	next := !hud.AutopilotEnabled
	m.applyAutopilotToActor(&next, m.AutopilotPreset, m.AutopilotMilestones, next)
	ru := m.Lang == "ru"
	if next {
		m.StatusMsg = pickLang(ru, "Autopilot enabled", "Автопилот включён")
		if !m.isActorDeceased() && !m.isModalBlockingClock() {
			m.Playing = true
			return m.scheduleAutoTick()
		}
	} else {
		m.StatusMsg = pickLang(ru, "Autopilot disabled", "Автопилот выключен")
	}
	return nil
}

// ResumeAutopilotFromPause resumes Whole-Character Autopilot after reviewing a paused milestone.
func (m *Model) ResumeAutopilotFromPause() tea.Cmd {
	if !m.activeActorExists() {
		return nil
	}
	on := true
	m.applyAutopilotToActor(&on, m.AutopilotPreset, m.AutopilotMilestones, true)
	m.StatusMsg = ""
	if !m.isActorDeceased() && !m.isModalBlockingClock() {
		m.Playing = true
		return m.scheduleAutoTick()
	}
	return nil
}

// TogglePlay pauses or resumes live automatic time progression.
func (m *Model) TogglePlay() tea.Cmd {
	if len(m.MinimizedModals) > 0 {
		m.Playing = false
		m.ReopenMinimizedModal(0)
		return nil
	}
	m.ResumeAfterModal = false
	if m.Engine != nil && m.Engine.State != nil {
		hud := m.cachedHUD()
		if hud.AutopilotEnabled && hud.AutopilotPausedReasonKey != "" && len(m.Engine.State.PendingInterrupts) == 0 {
			return m.ResumeAutopilotFromPause()
		}
		if len(m.Engine.State.PendingInterrupts) > 0 && (!hud.AutopilotEnabled || hud.AutopilotPausedReasonKey != "") {
			m.Playing = false
			m.ShowInterrupt = true
			m.InterruptCursor = 0
			return nil
		}
	}
	if actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID); actor != nil && !actor.Alive {
		m.Playing = false
		m.ShowEndScreen = true
		return nil
	}
	m.Playing = !m.Playing
	if m.Playing {
		return m.scheduleAutoTick()
	}
	m.AutoTickSeq++
	return nil
}

// SetSpeed changes playback speed (0=1x, 1=2x, 2=4x) and reschedules timer if playing.
func (m *Model) SetSpeed(idx int) tea.Cmd {
	m.SpeedIdx = clampInt(idx, 0, len(speedIntervals)-1)
	if m.Playing {
		return m.scheduleAutoTick()
	}
	return nil
}

// ViewportTier returns the responsive layout tier for the current Width x Height.
func (m *Model) ViewportTier() ViewportTier {
	if m.Width < MinWidth || m.Height < MinHeight {
		return TierTooSmall
	}
	if m.Width < CompactBreakpointW || m.Height < CompactBreakpointH {
		return TierCompact
	}
	return TierWide
}

func (m *Model) normalizedView() topView {
	switch m.ActiveTab {
	case TabDesk:
		return viewLife
	case TabCareer:
		m.MoneySubTab = moneySubJobs
		return viewCareerMoney
	case TabBusiness:
		m.MoneySubTab = moneySubBusiness
		return viewCareerMoney
	case TabMarkets:
		m.MoneySubTab = moneySubMarkets
		return viewCareerMoney
	case TabItems:
		m.MoneySubTab = moneySubItems
		return viewCareerMoney
	case TabCashflow:
		m.MoneySubTab = moneySubCashflow
		return viewCareerMoney
	case TabSocial:
		m.WorldSubTab = worldSubPeople
		return viewPeopleWorld
	case TabWorld:
		m.WorldSubTab = worldSubWorld
		return viewPeopleWorld
	default:
		return viewLife
	}
}

func (m *Model) switchTopView(v topView) {
	m.FocusedPaneIdx = 0
	m.clearHits()
	switch v {
	case viewLife:
		m.ActiveTab = TabDesk
	case viewCareerMoney:
		switch m.MoneySubTab {
		case moneySubBusiness:
			m.ActiveTab = TabBusiness
		case moneySubMarkets:
			m.ActiveTab = TabMarkets
		case moneySubItems:
			m.ActiveTab = TabItems
		case moneySubCashflow:
			m.ActiveTab = TabCashflow
		default:
			m.ActiveTab = TabCareer
		}
	case viewPeopleWorld:
		if m.WorldSubTab == worldSubWorld {
			m.ActiveTab = TabWorld
		} else {
			m.ActiveTab = TabSocial
		}
	}
}

// IsSandboxMode returns true only when the active character was started in Sandbox (Custom Birth) mode.
func (m *Model) IsSandboxMode() bool {
	if m.Engine == nil || m.Engine.State == nil {
		return false
	}
	actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID)
	if actor == nil {
		return m.LaunchMode == modern.LaunchModeCustomBirth
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson)
	return ok && pc.Mode == modern.LaunchModeCustomBirth
}

// handleKey implements the Input Dispatch Stack.
func (m *Model) handleKey(key string) (tea.Model, tea.Cmd) {
	if key == "ctrl+c" {
		m.Quitting = true
		return m, tea.Quit
	}
	if m.resetQuitConfirm(key) {
		return m, nil
	}

	if top := m.topModal(); top != nil {
		// Safety fallback when handleKey is invoked directly in unit tests.
		if top.ID() == "too_small" {
			if key == "q" {
				m.Quitting = true
				return m, tea.Quit
			}
			return m, nil
		}
	}

	// Global shortcuts.
	switch key {
	case "q":
		return m.handleQuitConfirm()
	case "?", "f1":
		m.openModal("help")
		return m, nil
	case "ctrl+l":
		m.ToggleLang()
		return m, nil
	case "f2":
		m.OpenSettingsModal()
		return m, nil
	case "ctrl+a", "alt+a":
		return m, m.ToggleAutopilot()
	case "/", "ctrl+p", "ctrl+k":
		m.OpenActionsHub()
		return m, nil
	case "ctrl+g":
		m.OpenGlobalSearch()
		return m, nil
	case "j":
		m.OpenJournalGraph()
		return m, nil
	case "e":
		m.OpenLifeReview()
		return m, nil
	case "i":
		m.ShowDrawer = !m.ShowDrawer
		m.clearHits()
		return m, nil
	case "w":
		m.OpenStatusModal(0)
		return m, nil
	case "pgup":
		m.scrollActiveTabPane(-6)
		return m, nil
	case "pgdown":
		m.scrollActiveTabPane(6)
		return m, nil
	case "home":
		m.scrollActiveTabPane(-9999)
		return m, nil
	case "end":
		m.scrollActiveTabPane(9999)
		return m, nil
	case "esc":
		if m.ShowDrawer {
			m.ShowDrawer = false
			m.clearHits()
			return m, nil
		}
	case "l":
		if m.normalizedView() == viewCareerMoney && m.ActiveTab == TabCareer && m.activeActorExists() && m.cachedHUD().AgeYears >= 18 {
			m.OpenCredentialsModal()
			return m, nil
		}
		m.ToggleLang()
		return m, nil
	case "v":
		if m.normalizedView() == viewPeopleWorld && m.ActiveTab == TabSocial {
			return m.handleSocialKey("v")
		}
		if m.ActiveTab == TabWorld {
			return m.handleWorldKey("v")
		}
		m.CycleIconMode()
		return m, nil
	case "!":
		if len(m.MinimizedModals) > 0 {
			m.ReopenMinimizedModal(0)
			return m, nil
		}
		if len(m.Engine.State.PendingInterrupts) > 0 {
			m.Playing = false
			m.ShowInterrupt = true
			m.InterruptCursor = 0
			m.clearHits()
		}
		return m, nil
	case "+", "=":
		return m, m.SetSpeed(m.SpeedIdx + 1)
	case "-", "_":
		return m, m.SetSpeed(m.SpeedIdx - 1)
	case ".":
		if len(m.MinimizedModals) > 0 {
			m.Playing = false
			m.ReopenMinimizedModal(0)
			return m, nil
		}
		m.Playing = false
		m.ResumeAfterModal = false
		m.AdvanceTurn()
		return m, nil
	}

	// Space: Play/Pause live clock (or open PendingInterrupt modal if blocked).
	hasIntr := len(m.Engine.State.PendingInterrupts) > 0
	if key == "space" {
		return m, m.TogglePlay()
	}

	// Top-level 3-view navigation (plus 4/5/6 compatibility shortcuts).
	switch key {
	case "1":
		m.ActiveTab = TabDesk
		m.FocusedPaneIdx = 0
		m.clearHits()
		return m, nil
	case "2":
		m.switchTopView(viewCareerMoney)
		return m, nil
	case "3":
		m.switchTopView(viewPeopleWorld)
		return m, nil
	case "4":
		m.ActiveTab = TabBusiness
		m.FocusedPaneIdx = 0
		m.clearHits()
		return m, nil
	case "5":
		m.ActiveTab = TabSocial
		m.FocusedPaneIdx = 0
		m.clearHits()
		return m, nil
	case "6":
		m.ActiveTab = TabWorld
		m.FocusedPaneIdx = 0
		m.clearHits()
		return m, nil
	case "c":
		if m.ActiveTab == TabCashflow || m.ActiveTab == TabItems {
			return m.handlePaneKey(key, hasIntr)
		}
		m.cycleCadence()
		return m, nil
	case "f":
		if m.ActiveTab == TabItems {
			return m.handlePaneKey(key, hasIntr)
		}
		m.cycleFocus()
		return m, nil
	}

	// Layer 5: Focused Pane actions.
	return m.handlePaneKey(key, hasIntr)
}

// CycleIconMode switches live between Unicode, Nerd Fonts, and ASCII visual modes.
func (m *Model) CycleIconMode() {
	switch m.IconMode {
	case IconUnicode:
		m.IconMode = IconNerd
	case IconNerd:
		m.IconMode = IconASCII
	default:
		m.IconMode = IconUnicode
	}
	m.Icons = IconsFor(m.IconMode)
	m.Theme = NewThemeWithOptions(ThemeOptions{
		ASCII:             m.IconMode == IconASCII,
		ForceColorUnicode: m.ForceColorUnicode,
		ColorMode:         m.ColorMode,
		Polarity:          m.ColorPolarity,
	})
	lbl := IconModeLabel(m.IconMode, m.Lang == "ru")
	if m.Lang == "ru" {
		m.SetToast("Стиль иконок: "+lbl, ToastInfo)
	} else {
		m.SetToast("Icon style: "+lbl, ToastInfo)
	}
}

func colorPolarityLabel(pol ColorPolarity, ru bool) string {
	switch pol {
	case PolarityDark:
		return pickLang(ru, "Dark", "Тёмн.")
	case PolarityLight:
		return pickLang(ru, "Light", "Светл.")
	default:
		return pickLang(ru, "Auto", "Авто")
	}
}

// CycleColorPolarity cycles terminal polarity Auto -> Dark -> Light -> Auto and rebuilds the Theme.
func (m *Model) CycleColorPolarity() {
	switch m.ColorPolarity {
	case PolarityAuto:
		m.ColorPolarity = PolarityDark
	case PolarityDark:
		m.ColorPolarity = PolarityLight
	default:
		m.ColorPolarity = PolarityAuto
	}
	m.Theme = NewThemeWithOptions(ThemeOptions{
		ASCII:             m.IconMode == IconASCII,
		ForceColorUnicode: m.ForceColorUnicode,
		ColorMode:         m.ColorMode,
		Polarity:          m.ColorPolarity,
	})
	lbl := colorPolarityLabel(m.ColorPolarity, m.Lang == "ru")
	if m.Lang == "ru" {
		m.SetToast("Тема: "+lbl, ToastInfo)
	} else {
		m.SetToast("Theme: "+lbl, ToastInfo)
	}
}

func (m *Model) isActorDeceased() bool {
	if m.Engine == nil || m.Engine.State == nil || m.Engine.State.ActiveActorID == 0 {
		return false
	}
	actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID)
	return actor != nil && !actor.Alive
}

// OpenOpportunityModal opens the multi-choice Opportunity decision dialog for oppID,
// focusing the first affordable choice by default.
func (m *Model) OpenOpportunityModal(oppID string) {
	if m.Playing {
		m.ResumeAfterModal = true
	}
	m.Playing = false
	m.ActiveOppID = oppID
	m.OppChoiceCursor = 0
	desk := m.cachedDesk(4)
	for _, o := range desk.Opportunities {
		if o.ID == oppID {
			for i, ch := range o.Choices {
				if ch.Affordable {
					m.OppChoiceCursor = i
					break
				}
			}
			break
		}
	}
}

func (m *Model) handleOppModalKey(key string) (tea.Model, tea.Cmd) {
	desk := m.cachedDesk(4)
	var active *sim.OpportunityRow
	for i := range desk.Opportunities {
		if desk.Opportunities[i].ID == m.ActiveOppID {
			active = &desk.Opportunities[i]
			break
		}
	}
	if active == nil {
		m.ActiveOppID = ""
		return m, m.maybeResumeAutoPlay()
	}
	n := len(active.Choices)
	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.OppChoiceCursor = 0
		return m, m.closeModal("opportunity")
	case "up":
		if m.OppChoiceCursor > 0 {
			m.OppChoiceCursor--
		}
	case "down":
		if m.OppChoiceCursor+1 < n {
			m.OppChoiceCursor++
		}
	case "1":
		m.OppChoiceCursor = 0
		return m, m.executeOppChoice(active)
	case "2":
		if n > 1 {
			m.OppChoiceCursor = 1
			return m, m.executeOppChoice(active)
		}
	case "3":
		if n > 2 {
			m.OppChoiceCursor = 2
			return m, m.executeOppChoice(active)
		}
	case "enter":
		return m, m.executeOppChoice(active)
	case "p":
		raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: active.ID})
		if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdPinOpportunity, Payload: raw}); err != nil {
			m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
		} else {
			m.StatusMsg = pickLang(m.Lang == "ru", "Opportunity pinned.", "Возможность закреплена.")
		}
	case "l":
		m.ToggleLang()
	case "v":
		m.CycleIconMode()
	}
	return m, nil
}

func (m *Model) executeOppChoice(active *sim.OpportunityRow) tea.Cmd {
	if active == nil || len(active.Choices) == 0 {
		m.ActiveOppID = ""
		return m.maybeResumeAutoPlay()
	}
	idx := clampInt(m.OppChoiceCursor, 0, len(active.Choices)-1)
	choice := active.Choices[idx]
	if !choice.Affordable {
		m.StatusMsg = pickLang(m.Lang == "ru", "Not enough cash for this option.", "Недостаточно средств для этого варианта.")
		return nil
	}
	raw, _ := sim.MarshalPayload(sim.OpportunityPayload{
		OpportunityID: active.ID,
		ChoiceID:      choice.ID,
	})
	if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: raw}); err != nil {
		m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
		return nil
	}
	m.ActiveOppID = ""
	m.OppChoiceCursor = 0
	m.StatusMsg = choice.Label
	m.syncActiveTimelineHead()
	return m.maybeResumeAutoPlay()
}

func (m *Model) activeTabPanes() []string {
	switch m.ActiveTab {
	case TabDesk:
		if m.ViewportTier() == TierCompact || m.Width < CompactBreakpointW {
			return []string{"desk_story", "desk_char"}
		}
		return []string{"desk_story", "desk_char", "desk_news"}
	case TabCareer:
		return []string{"career_profile"}
	case TabBusiness:
		if m.BizFocusLaunch || len(m.cachedBusinesses()) == 0 {
			return []string{"biz_launch"}
		}
		return []string{"biz_owned"}
	case TabMarkets:
		if !m.ProMarketsMode {
			return []string{"easy_portfolio"}
		}
		if m.MarketsFocusBonds {
			return []string{"markets_bonds"}
		}
		return []string{"markets_equities"}
	case TabItems:
		items := m.cachedItems()
		if m.ItemsFocusCatalog || len(items.OwnedItems)+len(items.OwnedProperties) == 0 {
			return []string{"items_catalog"}
		}
		return []string{"items_owned"}
	case TabCashflow:
		return []string{"cashflow_in", "cashflow_out"}
	case TabSocial:
		return []string{"social_contacts"}
	case TabWorld:
		return []string{"world_cities", "world_macro"}
	default:
		return nil
	}
}

func (m *Model) cycleTabPaneFocus(delta int) {
	panes := m.activeTabPanes()
	if len(panes) <= 1 {
		return
	}
	idx := (m.FocusedPaneIdx + delta) % len(panes)
	if idx < 0 {
		idx += len(panes)
	}
	m.FocusedPaneIdx = idx
	paneID := panes[idx]
	ru := m.Lang == "ru"
	label := paneID
	switch paneID {
	case "desk_story":
		label = pickLang(ru, "Life Story", "История жизни")
	case "desk_char":
		label = pickLang(ru, "About You", "О вас")
	case "desk_news":
		label = pickLang(ru, "World News", "Новости мира")
	case "cashflow_in":
		label = pickLang(ru, "Monthly Inflows", "Доходы в месяц")
	case "cashflow_out":
		label = pickLang(ru, "Monthly Outflows", "Расходы в месяц")
	case "world_cities":
		label = pickLang(ru, "Cities", "Города")
	case "world_macro":
		label = pickLang(ru, "Macro News", "Макроэкономика")
	}
	m.SetToast(pickLang(ru, "Focused: ", "Фокус: ")+label, ToastInfo)
}

func (m *Model) scrollActiveTabPane(delta int) {
	if m.ShowDrawer {
		id := "inspect_drawer"
		m.scrollPane(id, delta, m.maxOffsetForPane(id))
		return
	}
	panes := m.activeTabPanes()
	if len(panes) == 0 {
		return
	}
	id := panes[clampInt(m.FocusedPaneIdx, 0, len(panes)-1)]
	if id == "desk_story" {
		next := m.scrollPane(id, delta, m.maxOffsetForPane(id))
		m.JournalScroll = next
		return
	}
	m.scrollPane(id, delta, m.maxOffsetForPane(id))
}

func (m *Model) handlePreviewModalKey(key string) (tea.Model, tea.Cmd) {
	if m.handlePreviewOptionKey(key) {
		return m, nil
	}
	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		return m, m.closeModal("preview")
	case "enter":
		return m, m.confirmPendingPreview()
	case "up", "k":
		m.scrollPane("preview_body", -1, m.maxOffsetForPane("preview_body"))
	case "down", "j":
		m.scrollPane("preview_body", 1, m.maxOffsetForPane("preview_body"))
	case "pgup":
		m.scrollPane("preview_body", -6, m.maxOffsetForPane("preview_body"))
	case "pgdown":
		m.scrollPane("preview_body", 6, m.maxOffsetForPane("preview_body"))
	case "home":
		m.setPaneOffset("preview_body", 0)
	case "end":
		m.setPaneOffset("preview_body", m.maxOffsetForPane("preview_body"))
	case "f":
		m.togglePreviewFamily()
	case "l":
		m.ToggleLang()
	case "v":
		m.CycleIconMode()
		if m.PendingCmd != nil {
			prev := m.Engine.Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
	}
	return m, nil
}

// canTogglePreviewFamily reports whether the active Preview modal represents a cross-border
// visa, study abroad, or relocation command for an actor with an eligible spouse/minor children.
func (m *Model) canTogglePreviewFamily() (eligible bool, accompany bool) {
	if m.Engine == nil || m.PendingCmd == nil || m.ActivePreview == nil || !m.Engine.HasAccompanyingEligibleFamily() {
		return false, false
	}
	homeISO := strings.ToUpper(strings.TrimSpace(m.Engine.QueryEducationCatalog(m.Lang).CountryISO3))
	switch m.PendingCmd.Type {
	case sim.CmdApplyVisa:
		var p sim.ApplyVisaPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && p.TargetISO3 != "" && !strings.EqualFold(p.TargetISO3, homeISO) {
			return true, p.AccompanyFamily
		}
	case sim.CmdEnrollEducation:
		var p sim.EnrollEducationPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && p.TargetCountryISO3 != "" && !strings.EqualFold(p.TargetCountryISO3, homeISO) {
			return true, p.AccompanyFamily
		}
	case sim.CmdRelocate:
		var p sim.RelocatePayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && p.TargetCityID != 0 {
			for _, ci := range m.cachedWorld().Cities {
				if ci.CityID == p.TargetCityID && ci.CountryISO3 != "" && !strings.EqualFold(ci.CountryISO3, homeISO) {
					return true, p.AccompanyFamily
				}
			}
		}
	case sim.CmdPromoteAndRelocate:
		var p sim.PromoteAndRelocatePayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && p.GlobalCityID != "" {
			for _, ci := range m.Engine.SearchGlobalCities(m.Lang, "", 2000) {
				if ci.CityID == p.GlobalCityID && ci.CountryISO3 != "" && !strings.EqualFold(ci.CountryISO3, homeISO) {
					return true, p.AccompanyFamily
				}
			}
		}
	case sim.CmdRequestICT:
		var p sim.RequestICTPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && (p.TargetCityID != 0 || p.GlobalCityID != "") {
			return true, p.AccompanyFamily
		}
	}
	return false, false
}

// togglePreviewFamily flips AccompanyFamily on cross-border preview payloads and refreshes ActionPreview.
func (m *Model) togglePreviewFamily() {
	eligible, cur := m.canTogglePreviewFamily()
	if !eligible || m.PendingCmd == nil || m.Engine == nil {
		return
	}
	next := !cur
	var (
		raw []byte
		err error
	)
	switch m.PendingCmd.Type {
	case sim.CmdApplyVisa:
		var p sim.ApplyVisaPayload
		if err = json.Unmarshal(m.PendingCmd.Payload, &p); err == nil {
			p.AccompanyFamily = next
			raw, err = sim.MarshalPayload(p)
		}
	case sim.CmdEnrollEducation:
		var p sim.EnrollEducationPayload
		if err = json.Unmarshal(m.PendingCmd.Payload, &p); err == nil {
			p.AccompanyFamily = next
			raw, err = sim.MarshalPayload(p)
		}
	case sim.CmdRelocate:
		var p sim.RelocatePayload
		if err = json.Unmarshal(m.PendingCmd.Payload, &p); err == nil {
			p.AccompanyFamily = next
			raw, err = sim.MarshalPayload(p)
		}
	case sim.CmdPromoteAndRelocate:
		var p sim.PromoteAndRelocatePayload
		if err = json.Unmarshal(m.PendingCmd.Payload, &p); err == nil {
			p.AccompanyFamily = next
			raw, err = sim.MarshalPayload(p)
		}
	case sim.CmdRequestICT:
		var p sim.RequestICTPayload
		if err = json.Unmarshal(m.PendingCmd.Payload, &p); err == nil {
			p.AccompanyFamily = next
			raw, err = sim.MarshalPayload(p)
		}
	default:
		return
	}
	if err != nil || len(raw) == 0 {
		return
	}
	m.PendingCmd.Payload = raw
	prev := m.Engine.Preview(m.Lang, *m.PendingCmd)
	m.ActivePreview = &prev
}

// RemoveQueuedDecision cancels a scheduled decision from the Planned Queue by ID.
func (m *Model) RemoveQueuedDecision(id uint64) {
	for i, q := range m.DecisionQueue {
		if q.ID == id {
			m.DecisionQueue = append(m.DecisionQueue[:i], m.DecisionQueue[i+1:]...)
			m.StatusMsg = pickLang(m.Lang == "ru", "Canceled planned action.", "Запланированное действие отменено.")
			return
		}
	}
}

func (m *Model) confirmPendingPreview() tea.Cmd {
	if m.PendingCmd != nil {
		if m.ActivePreview == nil {
			prev := m.Engine.Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
		if m.ActivePreview.Valid {
			cmdCopy := *m.PendingCmd
			cmdType := cmdCopy.Type
			dur := m.Engine.CommandDurationMonths(cmdCopy)
			if dur > 0 {
				m.QueueSeq++
				m.DecisionQueue = append(m.DecisionQueue, QueuedDecision{
					ID:              m.QueueSeq,
					TitleEN:         humanCommandTitle(cmdType, false),
					TitleRU:         humanCommandTitle(cmdType, true),
					TotalMonths:     dur,
					RemainingMonths: dur,
					Cmd:             cmdCopy,
				})
				m.StatusMsg = fmt.Sprintf("%s: %s (%s)",
					pickLang(m.Lang == "ru", "Scheduled", "В плане"),
					humanCommandTitle(cmdType, m.Lang == "ru"),
					sim.FormatHumanDuration(dur, m.Lang))
			} else if _, err := m.Engine.Apply(cmdCopy); err != nil {
				m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
			} else {
				m.StatusMsg = humanCommandTitle(cmdType, m.Lang == "ru")
				if cmdType == sim.CmdSetPronounPolicy {
					m.PronounPolicy = m.Engine.QueryIdentityOverview(m.Lang).PronounPolicy
				}
				m.syncActiveTimelineHead()
			}
		}
	}
	m.PendingCmd = nil
	m.ActivePreview = nil
	return m.maybeResumeAutoPlay()
}

func (m *Model) handleInterruptModalKey(key string) (tea.Model, tea.Cmd) {
	intr := m.Engine.State.PendingInterrupts[0]
	n := len(intr.Choices)
	switch key {
	case "tab", "esc":
		m.MinimizeActiveModal()
		return m, nil
	case "up":
		if m.InterruptCursor > 0 {
			m.InterruptCursor--
		}
	case "down":
		if m.InterruptCursor+1 < n {
			m.InterruptCursor++
		}
	case "1":
		if n > 0 {
			m.InterruptCursor = 0
			return m, m.resolveActiveInterrupt(intr)
		}
	case "2":
		if n > 1 {
			m.InterruptCursor = 1
			return m, m.resolveActiveInterrupt(intr)
		}
	case "3":
		if n > 2 {
			m.InterruptCursor = 2
			return m, m.resolveActiveInterrupt(intr)
		}
	case "enter":
		return m, m.resolveActiveInterrupt(intr)
	case "l":
		m.ToggleLang()
	case "v":
		m.CycleIconMode()
	}
	return m, nil
}

func (m *Model) resolveActiveInterrupt(intr kernel.PendingInterrupt) tea.Cmd {
	n := len(intr.Choices)
	choiceID := ""
	if n > 0 && m.InterruptCursor < n {
		choiceID = intr.Choices[m.InterruptCursor].ID
	}
	if choiceID != "" && !m.Engine.CanAffordInterruptChoice(intr.StoryletID, choiceID) {
		m.StatusMsg = pickLang(m.Lang == "ru", "Not enough cash for this choice.", "Недостаточно средств для этого варианта.")
		return nil
	}
	if choiceID != "" && m.Engine.IsInterruptChoiceBlocked(intr.StoryletID, choiceID) {
		m.StatusMsg = pickLang(m.Lang == "ru", "Unavailable for character condition.", "Недоступно для текущего состояния.")
		return nil
	}
	raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
	if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
		m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
		return nil
	}
	m.StatusMsg = m.Engine.ConsumeNotice(m.Lang)
	m.removeMinimized(MinimizedInterrupt, intr.ID)
	m.ShowInterrupt = len(m.Engine.State.PendingInterrupts) > 0
	m.InterruptCursor = 0
	if !m.ShowInterrupt {
		m.flushReadyDecision()
	}
	m.syncActiveTimelineHead()
	return m.maybeResumeAutoPlay()
}

func (m *Model) selectLaunchBirthRegion(idx int) {
	order := sim.BirthRegionOrder()
	if len(order) == 0 {
		return
	}
	m.LaunchRegionCursor = clampInt(idx, 0, len(order)-1)
	m.LaunchBirthRegion = order[m.LaunchRegionCursor]
}

func (m *Model) cycleLaunchBirthRegion(delta int) {
	order := sim.BirthRegionOrder()
	if len(order) == 0 {
		return
	}
	next := (m.LaunchRegionCursor + delta) % len(order)
	if next < 0 {
		next += len(order)
	}
	m.LaunchRegionCursor = next
	m.LaunchBirthRegion = order[next]
}

func (m *Model) handleLaunchForkKey(key string) (tea.Model, tea.Cmd) {
	if m.resetQuitConfirm(key) {
		return m, nil
	}
	switch key {
	case "q":
		return m.handleQuitConfirm()
	case "f2":
		m.OpenSettingsModal()
		return m, nil
	case "l":
		m.ToggleLang()
	case "t":
		m.CycleColorPolarity()
	case "v":
		m.CycleIconMode()
	case "tab", "shift+tab":
		m.LaunchMode = modern.LaunchModeCustomBirth
		m.LaunchCityCursor = 0
		m.ClearToast()
		m.clearHits()
	case "up", "left":
		m.cycleLaunchBirthRegion(-1)
	case "down", "right", "g":
		m.cycleLaunchBirthRegion(1)
	case "r":
		m.rerollLaunchSeed()
	case "enter":
		return m, m.launchCharacterFromFork()
	}
	return m, nil
}

// handleLaunchSandboxKey traps raw Unicode/Cyrillic runes on the Launch Screen when Sandbox Mode
// is selected so typing immediately filters all 186 countries / 1,116 cities in EN or RU.
func (m *Model) handleLaunchSandboxKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.Quitting = true
		return m, tea.Quit
	case tea.KeyF2:
		m.OpenSettingsModal()
		return m, nil
	case tea.KeyCtrlT:
		m.CycleColorPolarity()
		return m, nil
	case tea.KeyTab, tea.KeyShiftTab:
		m.LaunchMode = modern.LaunchModeRandomBirth
		m.ClearToast()
		m.clearHits()
		return m, nil
	case tea.KeyEsc:
		if m.LaunchSearchQuery != "" {
			m.LaunchSearchQuery = ""
			m.LaunchCityCursor = 0
			m.ClearToast()
			return m, nil
		}
		m.LaunchMode = modern.LaunchModeRandomBirth
		m.ClearToast()
		m.clearHits()
		return m, nil
	case tea.KeyUp, tea.KeyCtrlP:
		if m.LaunchCityCursor > 0 {
			m.LaunchCityCursor--
		}
		return m, nil
	case tea.KeyDown, tea.KeyCtrlN:
		matches := m.Engine.QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
		if m.LaunchCityCursor+1 < len(matches) {
			m.LaunchCityCursor++
		}
		return m, nil
	case tea.KeyBackspace, tea.KeyCtrlH:
		runes := []rune(m.LaunchSearchQuery)
		if len(runes) > 0 {
			m.LaunchSearchQuery = string(runes[:len(runes)-1])
			m.LaunchCityCursor = 0
			m.ClearToast()
		}
		return m, nil
	case tea.KeySpace:
		m.LaunchSearchQuery += " "
		m.LaunchCityCursor = 0
		m.ClearToast()
		return m, nil
	case tea.KeyCtrlR:
		m.rerollLaunchSeed()
		return m, nil
	case tea.KeyCtrlL:
		m.ToggleLang()
		return m, nil
	case tea.KeyCtrlB:
		m.cycleLaunchFamilyClass()
		return m, nil
	case tea.KeyCtrlG:
		m.cycleLaunchGender()
		return m, nil
	case tea.KeyCtrlE:
		matches := m.Engine.QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
		m.cycleLaunchEthnicity(matches)
		return m, nil
	case tea.KeyCtrlY:
		m.cycleLaunchReligion()
		return m, nil
	case tea.KeyCtrlU:
		m.cycleLaunchReligiosity()
		return m, nil
	case tea.KeyCtrlO:
		m.cycleLaunchRomantic()
		return m, nil
	case tea.KeyCtrlK:
		m.cycleLaunchStartingCash()
		return m, nil
	case tea.KeyEnter:
		return m, m.launchCharacterFromFork()
	case tea.KeyRunes:
		if msg.Alt || isMouseEscapeFragment(msg.Runes, msg.Paste) {
			return m, nil
		}
		if len(msg.Runes) == 1 && msg.Runes[0] == ' ' {
			m.LaunchSearchQuery += " "
			m.LaunchCityCursor = 0
			m.ClearToast()
			return m, nil
		}
		if len(msg.Runes) > 0 {
			m.LaunchSearchQuery += string(msg.Runes)
			m.LaunchCityCursor = 0
			m.ClearToast()
		}
		return m, nil
	default:
		return m, nil
	}
}

func nextEntropySeed(cur uint64) uint64 {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err == nil {
		v := binary.LittleEndian.Uint64(buf[:])
		if v != 0 && v != cur {
			return v
		}
	}
	// Deterministic splitmix64 fallback if crypto/rand ever returns cur or 0.
	z := cur + 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	z = z ^ (z >> 31)
	if z == 0 || z == cur {
		return cur + 1
	}
	return z
}

func (m *Model) rerollLaunchSeed() {
	m.Seed = nextEntropySeed(m.Seed)
	if nextEng, err := sim.NewModernEngine(m.Seed, m.Engine.State.Clock.Cadence); err == nil {
		nextEng.SetDisplayCurrency(m.DisplayCurrency)
		nextEng.SetMeasurementUnits(m.MeasurementUnits)
		if m.RunLog != nil {
			nextEng.SetRunLogger(m.RunLog)
			m.RunLog.Logf("REROLL", "new_seed=%d", m.Seed)
		}
		m.Engine = nextEng
		m.initRootTimelineBranch()
	}
}

func (m *Model) cycleLaunchFamilyClass() {
	order := []string{
		"",
		modern.FamilyClassExtremePoverty,
		modern.FamilyClassWorkingClass,
		modern.FamilyClassMiddleClass,
		modern.FamilyClassAffluent,
		modern.FamilyClassUltraWealthy,
	}
	nextIdx := 0
	for i, k := range order {
		if k == m.LaunchFamilyClass {
			nextIdx = (i + 1) % len(order)
			break
		}
	}
	m.LaunchFamilyClass = order[nextIdx]
}

func (m *Model) cycleLaunchGender() {
	order := []string{
		"",
		modern.GenderWoman,
		modern.GenderMan,
		modern.GenderNonBinary,
	}
	nextIdx := 0
	for i, g := range order {
		if g == m.LaunchGender {
			nextIdx = (i + 1) % len(order)
			break
		}
	}
	m.LaunchGender = order[nextIdx]
}

type customBirthChipHit struct {
	x, relY, w int
	cb         func(*Model) tea.Cmd
}

var customBirthCashTiersUSD = []kernel.Amount{
	-1,
	0,
	100_000,
	1_000_000,
	25_000_000,
	500_000_000,
}

func (m *Model) customBirthSelectedCity(matches []sim.GlobalCityRow) (iso3, cityDefID string) {
	if len(matches) == 0 {
		return "USA", "modern:city:nyc"
	}
	ci := matches[clampInt(m.LaunchCityCursor, 0, len(matches)-1)]
	return ci.CountryISO3, ci.CityID
}

func (m *Model) cycleLaunchEthnicity(matches []sim.GlobalCityRow) {
	iso3, cityDefID := m.customBirthSelectedCity(matches)
	opts := sim.QueryCountryEthnicities(m.Lang, iso3, cityDefID)
	if len(opts) == 0 {
		m.LaunchEthnicity = ""
		return
	}
	if m.LaunchEthnicity == "" {
		m.LaunchEthnicity = opts[0].EthnicityID
		return
	}
	for i, o := range opts {
		if o.EthnicityID == m.LaunchEthnicity {
			if i+1 < len(opts) {
				m.LaunchEthnicity = opts[i+1].EthnicityID
			} else {
				m.LaunchEthnicity = ""
			}
			return
		}
	}
	m.LaunchEthnicity = opts[0].EthnicityID
}

func (m *Model) cycleLaunchReligion() {
	rels := modern.AllCanonicalReligions()
	order := make([]string, 0, len(rels)+2)
	order = append(order, "")
	for _, r := range rels {
		order = append(order, string(r))
	}
	order = append(order, string(modern.ReligionUnaffiliated))
	m.LaunchReligion = cycleOptionIndex(order, m.LaunchReligion, 1)
}

func (m *Model) launchReligiosityValue() string {
	order := []string{
		"",
		string(modern.ReligiositySecular),
		string(modern.ReligiosityCultural),
		string(modern.ReligiosityObservant),
		string(modern.ReligiosityDevout),
	}
	return order[clampInt(m.LaunchReligiosityIdx, 0, len(order)-1)]
}

func (m *Model) cycleLaunchReligiosity() {
	m.LaunchReligiosityIdx = (m.LaunchReligiosityIdx + 1) % 5
}

func (m *Model) cycleLaunchRomantic() {
	order := []string{
		"",
		modern.OrientHetero,
		modern.OrientHomo,
		modern.OrientBi,
		modern.OrientAro,
	}
	m.LaunchRomantic = cycleOptionIndex(order, m.LaunchRomantic, 1)
}

func (m *Model) cycleLaunchStartingCash() {
	m.LaunchStartingCashIdx = (m.LaunchStartingCashIdx + 1) % len(customBirthCashTiersUSD)
}

func (m *Model) customBirthOverrideLabels(matches []sim.GlobalCityRow, ru bool) (ethLbl, relLbl, obsLbl, oriLbl, cashLbl string) {
	autoTxt := pickLang(ru, "Auto", "Авто")
	ethLbl = pickLang(ru, "Origin: ", "Происх.: ") + autoTxt
	if m.LaunchEthnicity != "" {
		iso3, cityDefID := m.customBirthSelectedCity(matches)
		for _, o := range sim.QueryCountryEthnicities(m.Lang, iso3, cityDefID) {
			if o.EthnicityID == m.LaunchEthnicity {
				ethLbl = o.Label
				break
			}
		}
	}
	relLbl = pickLang(ru, "Faith: ", "Вера: ") + autoTxt
	if m.LaunchReligion != "" {
		relLbl = m.tr("modern.religion." + m.LaunchReligion)
	}
	obsLbl = pickLang(ru, "Lvl: ", "Степ.: ") + autoTxt
	if obs := m.launchReligiosityValue(); obs != "" {
		obsLbl = m.tr("modern.religiosity." + obs)
	}
	oriVal := autoTxt
	if m.LaunchRomantic != "" {
		oriVal = m.tr("modern.orient." + m.LaunchRomantic)
	}
	cashVal := autoTxt
	if idx := clampInt(m.LaunchStartingCashIdx, 0, len(customBirthCashTiersUSD)-1); idx > 0 {
		cashVal = m.formatMoney(customBirthCashTiersUSD[idx], kernel.ReserveCurrency)
	}
	oriLbl = pickLang(ru, "Orient: ", "Ориент.: ") + oriVal
	cashLbl = pickLang(ru, "Cash: ", "Капитал: ") + cashVal
	return ethLbl, relLbl, obsLbl, oriLbl, cashLbl
}

func (m *Model) buildCustomBirthHitRects(baseX, baseY, colW int) []customBirthChipHit {
	matches := m.Engine.QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
	ethLbl, relLbl, obsLbl, oriLbl, cashLbl := m.customBirthOverrideLabels(matches, m.Lang == "ru")
	var out []customBirthChipHit
	appendRowHits := func(relY int, segs []struct {
		lbl string
		cb  func(*Model) tea.Cmd
	},
	) {
		x := 0
		for i, seg := range segs {
			if i > 0 {
				x += 3
			}
			bw := ansi.StringWidth(seg.lbl)
			if x < colW {
				out = append(out, customBirthChipHit{
					x:    baseX + x,
					relY: relY,
					w:    minInt(bw, colW-x),
					cb:   seg.cb,
				})
			}
			x += bw
		}
	}
	appendRowHits(baseY, []struct {
		lbl string
		cb  func(*Model) tea.Cmd
	}{
		{
			lbl: "[^E] " + ethLbl,
			cb: func(mod *Model) tea.Cmd {
				mod.LaunchMode = modern.LaunchModeCustomBirth
				ms := mod.Engine.QueryLaunchSandboxCities(mod.Lang, mod.LaunchSearchQuery, 40)
				mod.cycleLaunchEthnicity(ms)
				return nil
			},
		},
		{
			lbl: "[^Y] " + relLbl,
			cb: func(mod *Model) tea.Cmd {
				mod.LaunchMode = modern.LaunchModeCustomBirth
				mod.cycleLaunchReligion()
				return nil
			},
		},
		{
			lbl: "[^U] " + obsLbl,
			cb: func(mod *Model) tea.Cmd {
				mod.LaunchMode = modern.LaunchModeCustomBirth
				mod.cycleLaunchReligiosity()
				return nil
			},
		},
	})
	appendRowHits(baseY+1, []struct {
		lbl string
		cb  func(*Model) tea.Cmd
	}{
		{
			lbl: "[^O] " + oriLbl,
			cb: func(mod *Model) tea.Cmd {
				mod.LaunchMode = modern.LaunchModeCustomBirth
				mod.cycleLaunchRomantic()
				return nil
			},
		},
		{
			lbl: "[^K] " + cashLbl,
			cb: func(mod *Model) tea.Cmd {
				mod.LaunchMode = modern.LaunchModeCustomBirth
				mod.cycleLaunchStartingCash()
				return nil
			},
		},
	})
	return out
}

func (m *Model) launchCharacterFromFork() tea.Cmd {
	opts := sim.DefaultLaunchOptions()
	opts.Mode = m.LaunchMode
	opts.BirthRegion = sim.NormalizeBirthRegion(m.LaunchBirthRegion)
	opts.StorytellerPreset = m.StorytellerPreset
	if m.LaunchMode == modern.LaunchModeCustomBirth {
		matches := m.Engine.QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
		if len(matches) == 0 {
			m.StatusMsg = m.tr("ui.launch.search_empty")
			return nil
		}
		idx := clampInt(m.LaunchCityCursor, 0, len(matches)-1)
		ci := matches[idx]
		opts.CityDefID = ci.CityID
		opts.CountryISO3 = ci.CountryISO3
		opts.FamilyWealthClass = m.LaunchFamilyClass
		switch m.LaunchGender {
		case modern.GenderWoman:
			opts.BiologicalSex = modern.BioSexFemale
			opts.GenderIdentity = modern.GenderWoman
		case modern.GenderMan:
			opts.BiologicalSex = modern.BioSexMale
			opts.GenderIdentity = modern.GenderMan
		case modern.GenderNonBinary:
			opts.GenderIdentity = modern.GenderNonBinary
		}
		if m.LaunchEthnicity != "" {
			for _, eo := range sim.QueryCountryEthnicities(m.Lang, ci.CountryISO3, ci.CityID) {
				if eo.EthnicityID == m.LaunchEthnicity {
					opts.EthnicityOverride = m.LaunchEthnicity
					break
				}
			}
		}
		if m.LaunchReligion != "" {
			opts.ReligionOverride = m.LaunchReligion
		}
		if obs := m.launchReligiosityValue(); obs != "" {
			opts.ReligiosityOverride = obs
		}
		if m.LaunchRomantic != "" {
			opts.RomanticOrientation = m.LaunchRomantic
		}
		if cashIdx := clampInt(m.LaunchStartingCashIdx, 0, len(customBirthCashTiersUSD)-1); cashIdx > 0 {
			opts.StartingCashUSD = customBirthCashTiersUSD[cashIdx]
		}
	}
	if _, err := m.Engine.SpawnCharacter(opts); err != nil {
		m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
		return nil
	}
	m.ShowLaunchFork = false
	m.LaunchSearchQuery = ""
	m.ActiveTab = TabDesk
	m.JournalScroll = 0
	m.DecisionQueue = nil
	m.MinimizedModals = nil
	m.SeenOppIDs = make(map[string]bool)
	m.StatusMsg = ""
	m.applyAutopilotDefaultsToActor()
	m.applyPronounPolicyToActor(m.PronounPolicy)
	m.initRootTimelineBranch()
	// Start live time progression automatically on new life!
	m.Playing = true
	return m.scheduleAutoTick()
}

func (m *Model) handlePaneKey(key string, hasIntr bool) (tea.Model, tea.Cmd) {
	switch m.normalizedView() {
	case viewLife:
		// Unified dock entries: MinimizedModals first, followed by non-duplicate active Opportunities.
		minOppIDs := make(map[string]bool, len(m.MinimizedModals))
		for _, mm := range m.MinimizedModals {
			if mm.Kind == MinimizedOpportunity && mm.RefID != "" {
				minOppIDs[mm.RefID] = true
			}
		}
		var opps []kernel.Opportunity
		for _, o := range m.Engine.State.Opportunities {
			if !minOppIDs[o.ID] {
				opps = append(opps, o)
			}
		}
		totalDock := len(m.MinimizedModals) + len(opps)
		switch key {
		case "up":
			if m.DeskCursor > 0 {
				m.DeskCursor--
			}
		case "down":
			if m.DeskCursor+1 < totalDock {
				m.DeskCursor++
			}
		case "enter":
			if len(m.MinimizedModals) > 0 && m.DeskCursor < len(m.MinimizedModals) {
				m.ReopenMinimizedModal(m.DeskCursor)
				return m, nil
			}
			if hasIntr {
				m.Playing = false
				m.ShowInterrupt = true
				m.InterruptCursor = 0
				return m, nil
			}
			oppIdx := m.DeskCursor - len(m.MinimizedModals)
			if oppIdx >= 0 && oppIdx < len(opps) {
				m.OpenOpportunityModal(opps[oppIdx].ID)
			}
		case "p":
			oppIdx := m.DeskCursor - len(m.MinimizedModals)
			if !hasIntr && oppIdx >= 0 && oppIdx < len(opps) {
				raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: opps[oppIdx].ID})
				if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdPinOpportunity, Payload: raw}); err != nil {
					m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
				}
			}
		case "b":
			m.ToggleBookMode()
			return m, nil
		case "left":
			if m.ShowBookMode && m.Engine != nil {
				if n := len(m.cachedLifeBook().Chapters); n > 0 {
					if m.BookChapterIdx > 0 {
						m.BookChapterIdx--
					} else {
						m.BookChapterIdx = n - 1
					}
					m.JournalScroll = 0
					m.setPaneOffset("desk_story", 0)
				}
				return m, nil
			}
			if m.Engine != nil && (m.ViewportTier() != TierCompact || !m.CompactShowNews) {
				if m.ChroniclePageOffset > 0 {
					m.ChroniclePageOffset = maxInt(m.ChroniclePageOffset-25, 0)
					m.JournalScroll = 0
					m.setPaneOffset("desk_story", 0)
				}
				return m, nil
			}
		case "right":
			if m.ShowBookMode && m.Engine != nil {
				if n := len(m.cachedLifeBook().Chapters); n > 0 {
					m.BookChapterIdx = (m.BookChapterIdx + 1) % n
					m.JournalScroll = 0
					m.setPaneOffset("desk_story", 0)
				}
				return m, nil
			}
			if m.Engine != nil && (m.ViewportTier() != TierCompact || !m.CompactShowNews) {
				page := m.Engine.QueryChroniclePage(m.Lang, m.ChronicleCategory, m.ChroniclePageOffset, 25)
				if m.ChroniclePageOffset+25 < page.TotalCount {
					m.ChroniclePageOffset += 25
					m.JournalScroll = 0
					m.setPaneOffset("desk_story", 0)
				}
				return m, nil
			}
		case "h":
			if !m.ShowBookMode && (m.ViewportTier() != TierCompact || !m.CompactShowNews) {
				cats := []string{"", "career", "finance", "family", "health", "world"}
				m.ChronicleCategory = cycleOptionIndex(cats, m.ChronicleCategory, 1)
				m.ChroniclePageOffset = 0
				m.JournalScroll = 0
				m.setPaneOffset("desk_story", 0)
				return m, nil
			}
		case "tab":
			if m.ShowBookMode {
				m.OpenMemoirReader()
				return m, nil
			}
		case "k":
			if !hasIntr {
				m.OpenCrimeModal()
				return m, nil
			}
		case "g":
			if !hasIntr {
				m.OpenBucketListModal(false)
				return m, nil
			}
		case "s":
			if !hasIntr && m.cachedHUD().AgeYears >= 16 {
				m.OpenLifestyleModal()
				return m, nil
			}
		case "x", "backspace":
			if len(m.DecisionQueue) > 0 {
				m.RemoveQueuedDecision(m.DecisionQueue[0].ID)
				return m, nil
			}
		case "n":
			if m.ViewportTier() == TierCompact || m.Width < CompactBreakpointW {
				m.CompactShowNews = !m.CompactShowNews
				m.JournalScroll = 0
				m.setPaneOffset("desk_story", 0)
				m.clearHits()
				return m, nil
			}
		case "[":
			m.cycleTabPaneFocus(-1)
			return m, nil
		case "]":
			m.cycleTabPaneFocus(1)
			return m, nil
		}

	case viewCareerMoney:
		if key == "tab" {
			switch m.ActiveTab {
			case TabCareer:
				m.ActiveTab = TabBusiness
			case TabBusiness:
				m.ActiveTab = TabMarkets
			case TabMarkets:
				m.ActiveTab = TabItems
			case TabItems:
				m.ActiveTab = TabCashflow
			default:
				m.ActiveTab = TabCareer
			}
			m.FocusedPaneIdx = 0
			m.clearHits()
			return m, nil
		}
		if key == "shift+tab" {
			switch m.ActiveTab {
			case TabCareer:
				m.ActiveTab = TabCashflow
			case TabCashflow:
				m.ActiveTab = TabItems
			case TabItems:
				m.ActiveTab = TabMarkets
			case TabMarkets:
				m.ActiveTab = TabBusiness
			default:
				m.ActiveTab = TabCareer
			}
			m.FocusedPaneIdx = 0
			m.clearHits()
			return m, nil
		}
		if m.activeActorExists() && m.cachedHUD().AgeYears < 18 {
			m.SetToast(pickLang(m.Lang == "ru",
				"Career & Money unlocks at age 18.",
				"Карьера и финансы открываются с 18 лет."), ToastWarning)
			return m, nil
		}
		switch m.ActiveTab {
		case TabBusiness:
			return m.handleBusinessKey(key)
		case TabMarkets:
			return m.handleMarketsKey(key)
		case TabItems:
			if key == "g" {
				m.OpenGlobalSearch()
				return m, nil
			}
			return m.handleItemsKey(key)
		case TabCashflow:
			if key == "g" {
				m.OpenGlobalSearch()
				return m, nil
			}
			if key == "[" {
				m.cycleTabPaneFocus(-1)
				return m, nil
			}
			if key == "]" {
				m.cycleTabPaneFocus(1)
				return m, nil
			}
			return m.handleCashflowKey(key)
		default:
			return m.handleJobsKey(key)
		}

	case viewPeopleWorld:
		if key == "tab" {
			if m.ActiveTab == TabSocial {
				m.ActiveTab = TabWorld
			} else {
				m.ActiveTab = TabSocial
			}
			m.FocusedPaneIdx = 0
			m.clearHits()
			return m, nil
		}
		if m.ActiveTab == TabWorld {
			return m.handleWorldKey(key)
		}
		return m.handleSocialKey(key)
	}
	return m, nil
}

func isBloodRelativeRelation(rel string) bool {
	return modern.IsBloodRelativeKind(rel) || rel == kernel.RelInLaw
}

func (m *Model) handleJobsKey(key string) (tea.Model, tea.Cmd) {
	ch := m.cachedCharacter()
	switch key {
	case "up":
		if m.CareerCursor > 0 {
			m.CareerCursor--
		}
	case "down":
		if m.CareerCursor+1 < len(ch.Careers) {
			m.CareerCursor++
		}
	case "enter":
		if m.CareerCursor < len(ch.Careers) {
			role := ch.Careers[m.CareerCursor]
			if role.MobilityBlocked {
				m.StatusMsg = pickLang(m.Lang == "ru", "This physical role is incompatible with your mobility condition.", "Эта физическая работа несовместима с ограничением подвижности.")
				return m, nil
			}
			if role.DegreeBlocked {
				m.StatusMsg = pickLang(m.Lang == "ru",
					fmt.Sprintf("Requires %s.", role.RequiredDegreeText),
					fmt.Sprintf("Требуется диплом: %s.", role.RequiredDegreeText))
				return m, nil
			}
			if role.MajorBlocked {
				m.StatusMsg = pickLang(m.Lang == "ru",
					"Requires a degree in the matching regulated faculty.",
					"Требуется диплом профильного факультета.")
				return m, nil
			}
			if role.LicenseBlocked {
				m.StatusMsg = pickLang(m.Lang == "ru",
					"Requires an active local professional license (press [L] for Licenses & Certs).",
					"Требуется действующая местная лицензия (нажмите [L] — Лицензии и серт.).")
				return m, nil
			}
			raw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: role.DefID, RemoteTier: role.RemoteTier})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: raw})
		}
	case "s":
		m.OpenLifestyleModal()
		return m, nil
	case "u":
		if ch.SchoolStatus == modern.SchoolStatusNotEnrolled {
			raw, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "night_school"})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: raw})
		}
		if ch.EnrolledDegree != "" {
			m.StatusMsg = pickLang(m.Lang == "ru", "Already enrolled in an active degree program.", "Вы уже учитесь на дипломной программе.")
			return m, nil
		}
		m.OpenEducationModal()
		return m, nil
	case "h":
		// Open dedicated on-demand Job Search Modal (RTM #44). If search is off & board empty, activate search immediately so vacancies appear.
		if !ch.JobSearchActive && len(ch.Careers) == 0 {
			notSeek := false
			raw, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{
				Active:        true,
				NotSeekingJob: &notSeek,
				TargetTrack:   ch.JobSearchTargetTrack,
				TargetBranch:  ch.JobSearchTargetBranch,
			})
			_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: raw})
		}
		m.OpenJobSearchModal()
		return m, nil
	case "l":
		m.OpenCredentialsModal()
		return m, nil
	case "b":
		m.OpenJobSearchModal()
		return m, nil
	case "t", "k":
		m.OpenJobSearchModal()
		return m.handleJobSearchModalKey(key)
	case "r":
		if !ch.Employed {
			m.StatusMsg = pickLang(m.Lang == "ru", "You are not currently employed.", "Вы сейчас не трудоустроены.")
			return m, nil
		}
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdResignJob})
	case "n":
		raw, _ := sim.MarshalPayload(sim.NegotiateCOLARaisePayload{})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdNegotiateCOLARaise, Payload: raw})
	case "g":
		raw, _ := sim.MarshalPayload(sim.ManageUnionPayload{Join: !ch.UnionActive})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdManageUnion, Payload: raw})
	case "x":
		if ch.AgeYears < 55 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Retirement is available from age 55.", "Выход на пенсию доступен с 55 лет.")
			return m, nil
		}
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRetire})
	case "p":
		m.OpenRetirementModal()
		return m, nil
	case "y":
		raw, _ := sim.MarshalPayload(sim.PublishPaperPayload{})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdPublishPaper, Payload: raw})
	case "o":
		m.OpenActionsHubCategory(sim.ActionCatWellness)
		return m, nil
	}
	return m, nil
}

func (m *Model) selectedBondTenor() int {
	return modern.NormalizeBondTenor(m.BondTenorMonths)
}

func formatBondTenorLabel(tenor int, ru bool) string {
	switch modern.NormalizeBondTenor(tenor) {
	case 12:
		if ru {
			return "1г"
		}
		return "1Y"
	case 120:
		if ru {
			return "10л"
		}
		return "10Y"
	default:
		if ru {
			return "5л"
		}
		return "5Y"
	}
}

func (m *Model) selectedCDTenor() int {
	switch m.CDTenorMonths {
	case 3, 12, 36:
		return m.CDTenorMonths
	default:
		return 12
	}
}

func formatCDTenorLabel(tenor int, ru bool) string {
	switch tenor {
	case 3:
		if ru {
			return "3м"
		}
		return "3m"
	case 36:
		if ru {
			return "36м"
		}
		return "36m"
	default:
		if ru {
			return "12м"
		}
		return "12m"
	}
}

func (m *Model) visibleMarketEquities(mkts sim.MarketsView) []sim.EquityRow {
	filter := strings.TrimSpace(m.MarketsSectorFilter)
	sortMode := m.MarketsSortMode
	if filter == "" && sortMode == 0 {
		return mkts.Equities
	}
	out := make([]sim.EquityRow, 0, len(mkts.Equities))
	for _, eq := range mkts.Equities {
		if filter != "" && eq.SectorID != filter {
			continue
		}
		out = append(out, eq)
	}
	switch sortMode {
	case 1:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].DividendYieldPct != out[j].DividendYieldPct {
				return out[i].DividendYieldPct > out[j].DividendYieldPct
			}
			return out[i].MarketID < out[j].MarketID
		})
	case 2:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].Volatility != out[j].Volatility {
				return out[i].Volatility < out[j].Volatility
			}
			return out[i].MarketID < out[j].MarketID
		})
	case 3:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].OwnedMillis != out[j].OwnedMillis {
				return out[i].OwnedMillis > out[j].OwnedMillis
			}
			return out[i].MarketID < out[j].MarketID
		})
	}
	return out
}

func (m *Model) cycleMarketSectorFilter(mkts sim.MarketsView) {
	seen := make(map[string]bool)
	sectors := []string{""}
	for _, eq := range mkts.Equities {
		if eq.SectorID != "" && !seen[eq.SectorID] {
			seen[eq.SectorID] = true
			sectors = append(sectors, eq.SectorID)
		}
	}
	if len(sectors) > 1 {
		sort.Strings(sectors[1:])
	}
	m.MarketsSectorFilter = cycleOptionIndex(sectors, m.MarketsSectorFilter, 1)
	m.MarketCursor = 0
}

func (m *Model) marketSectorFilterLabel(ru bool) string {
	if m.MarketsSectorFilter == "" {
		return pickLang(ru, "All Sectors", "Все сектора")
	}
	if m.Engine != nil && m.Engine.Bundle != nil {
		if sec, ok := m.Engine.Bundle.Sectors[m.MarketsSectorFilter]; ok {
			if lbl := m.tr(sec.NameKey); lbl != "" {
				return lbl
			}
		}
	}
	return m.MarketsSectorFilter
}

func (m *Model) marketSortLabel(ru bool) string {
	switch m.MarketsSortMode {
	case 1:
		return pickLang(ru, "Yield", "Дивид.")
	case 2:
		return pickLang(ru, "Low Vol", "Низк. вол.")
	case 3:
		return pickLang(ru, "Owned", "В портф.")
	default:
		return pickLang(ru, "Default", "По умолч.")
	}
}

func (m *Model) handleMarketsKey(key string) (tea.Model, tea.Cmd) {
	mkts := m.cachedMarkets()
	visEq := m.visibleMarketEquities(mkts)
	switch key {
	case "m":
		m.ProMarketsMode = !m.ProMarketsMode
		return m, nil
	case "h":
		if m.ProMarketsMode {
			m.cycleMarketSectorFilter(mkts)
		}
		return m, nil
	case "y":
		if m.ProMarketsMode {
			m.MarketsSortMode = (m.MarketsSortMode + 1) % 4
			m.MarketCursor = 0
		}
		return m, nil
	case "a":
		m.OpenAutoInvestModal()
		return m, nil
	case "z":
		if m.ProMarketsMode {
			m.MarketBuyPresetIdx = (m.MarketBuyPresetIdx + 1) % 5
			m.SetToast(pickLang(m.Lang == "ru", "Buy Size: ", "Размер покупки: ")+m.marketBuyPresetLabel(m.Lang == "ru"), ToastInfo)
		}
		return m, nil
	case "left":
		if m.ProMarketsMode {
			m.MarketsFocusBonds = false
		}
		return m, nil
	case "right":
		if m.ProMarketsMode && len(mkts.Bonds) > 0 {
			m.MarketsFocusBonds = true
		}
		return m, nil
	case "[":
		if m.BondCursor > 0 {
			m.BondCursor--
		}
		return m, nil
	case "]":
		if m.BondCursor+1 < len(mkts.Bonds) {
			m.BondCursor++
		}
		return m, nil
	case "up":
		if !m.ProMarketsMode {
			if m.EasyMarketCursor > 0 {
				m.EasyMarketCursor--
			}
		} else if m.MarketsFocusBonds {
			if m.BondCursor > 0 {
				m.BondCursor--
			}
		} else if m.MarketCursor > 0 {
			m.MarketCursor--
		}
	case "down":
		if !m.ProMarketsMode {
			if m.EasyMarketCursor < 2 {
				m.EasyMarketCursor++
			}
		} else if m.MarketsFocusBonds {
			if m.BondCursor+1 < len(mkts.Bonds) {
				m.BondCursor++
			}
		} else if m.MarketCursor+1 < len(visEq) {
			m.MarketCursor++
		}
	case "enter":
		if !m.ProMarketsMode {
			return m, m.triggerEasyInvest(m.EasyMarketCursor, mkts)
		}
		if m.MarketsFocusBonds && m.BondCursor < len(mkts.Bonds) {
			return m.handleMarketsKey("o")
		}
		if m.MarketCursor < len(visEq) {
			eq := visEq[m.MarketCursor]
			qty := m.marketBuyQty(eq, m.cachedHUD())
			raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eq.MarketID, Qty: qty})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw})
		}
	case "b":
		if m.MarketCursor < len(visEq) {
			eq := visEq[m.MarketCursor]
			qty := m.marketBuyQty(eq, m.cachedHUD())
			raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eq.MarketID, Qty: qty})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw})
		}
	case "s":
		var firstHeld kernel.EntityID
		for _, eq := range visEq {
			if eq.OwnedMillis > 0 {
				firstHeld = eq.MarketID
				break
			}
		}
		if firstHeld == 0 {
			for _, eq := range mkts.Equities {
				if eq.OwnedMillis > 0 {
					firstHeld = eq.MarketID
					break
				}
			}
		}
		if firstHeld == 0 {
			m.StatusMsg = pickLang(m.Lang == "ru", "You do not hold any shares to sell.", "У вас пока нет акций для продажи.")
			return m, nil
		}
		targetID := firstHeld
		if m.ProMarketsMode && m.MarketCursor < len(visEq) && visEq[m.MarketCursor].OwnedMillis > 0 {
			targetID = visEq[m.MarketCursor].MarketID
		}
		m.OpenLiquidationModal(targetID)
		return m, nil
	case "k":
		next := 36
		switch m.selectedCDTenor() {
		case 36:
			next = 3
		case 3:
			next = 12
		}
		m.CDTenorMonths = next
		m.StatusMsg = fmt.Sprintf(pickLang(m.Lang == "ru", "Term deposit tenor: %s", "Срок вклада: %s"), formatCDTenorLabel(next, m.Lang == "ru"))
		return m, nil
	case "d":
		hud := m.cachedHUD()
		var countryID kernel.EntityID
		ccy := hud.CashCurrency
		if m.ProMarketsMode && m.BondCursor < len(mkts.Bonds) {
			countryID = mkts.Bonds[m.BondCursor].CountryID
			ccy = mkts.Bonds[m.BondCursor].Currency
		}
		if ccy == "" {
			ccy = kernel.ReserveCurrency
		}
		principal := modern.ConvertCurrencyFX(m.Engine.State, 100_000, kernel.ReserveCurrency, ccy)
		if principal < 10_000 {
			principal = 10_000
		}
		raw, _ := sim.MarshalPayload(sim.OpenCDPayload{
			CountryID:   countryID,
			Principal:   principal,
			TenorMonths: m.selectedCDTenor(),
		})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdOpenCD, Payload: raw})
	case "r":
		if len(mkts.Deposits) == 0 {
			m.StatusMsg = pickLang(m.Lang == "ru", "You hold no active term deposits.", "У вас нет активных срочных вкладов.")
			return m, nil
		}
		raw, _ := sim.MarshalPayload(sim.RedeemCDPayload{DepositID: mkts.Deposits[0].DepositID})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRedeemCD, Payload: raw})
	case "t":
		next := 120
		switch m.selectedBondTenor() {
		case 120:
			next = 12
		case 12:
			next = 60
		}
		m.BondTenorMonths = next
		m.StatusMsg = fmt.Sprintf(pickLang(m.Lang == "ru", "Bond tenor: %s", "Срок облигаций: %s"), formatBondTenorLabel(next, m.Lang == "ru"))
		return m, nil
	case "o":
		if m.BondCursor < len(mkts.Bonds) {
			bondCcy := mkts.Bonds[m.BondCursor].Currency
			principal := modern.ConvertCurrencyFX(m.Engine.State, 100_000, kernel.ReserveCurrency, bondCcy)
			if principal < 10_000 {
				principal = 10_000
			}
			raw, _ := sim.MarshalPayload(sim.BuyBondPayload{
				CountryID:   mkts.Bonds[m.BondCursor].CountryID,
				Principal:   principal,
				TenorMonths: m.selectedBondTenor(),
			})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw})
		}
	case "x":
		var bondID kernel.EntityID
		if m.BondCursor < len(mkts.Bonds) && mkts.Bonds[m.BondCursor].BondEntityID != 0 {
			bondID = mkts.Bonds[m.BondCursor].BondEntityID
		} else {
			for _, b := range mkts.Bonds {
				if b.BondEntityID != 0 {
					bondID = b.BondEntityID
					break
				}
			}
		}
		if bondID == 0 {
			m.StatusMsg = pickLang(m.Lang == "ru", "You hold no sovereign bonds to sell.", "У вас нет государственных облигаций для продажи.")
			return m, nil
		}
		raw, _ := sim.MarshalPayload(sim.SellBondPayload{BondID: bondID})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSellBond, Payload: raw})
	case "p":
		m.OpenRetirementModal()
		return m, nil
	case "n":
		total := maxInt(len(mkts.AngelOffers), len(mkts.LPOffers))
		if total <= 0 {
			m.StatusMsg = pickLang(m.Lang == "ru", "No open private deals available.", "Открытых частных сделок пока нет.")
			return m, nil
		}
		m.PrivateDealCursor = (m.PrivateDealCursor + 1) % total
		var parts []string
		if len(mkts.AngelOffers) > 0 {
			a := mkts.AngelOffers[clampInt(m.PrivateDealCursor, 0, len(mkts.AngelOffers)-1)]
			parts = append(parts, fmt.Sprintf("%s: %s (%s)", pickLang(m.Lang == "ru", "Angel", "Ангел"), a.DealName, m.formatMoney(a.MinTicketUSD, kernel.ReserveCurrency)))
		}
		if len(mkts.LPOffers) > 0 {
			lp := mkts.LPOffers[clampInt(m.PrivateDealCursor, 0, len(mkts.LPOffers)-1)]
			parts = append(parts, fmt.Sprintf("%s: %s (%s)", pickLang(m.Lang == "ru", "Fund", "Фонд"), lp.FundName, m.formatMoney(lp.MinCommitUSD, kernel.ReserveCurrency)))
		}
		m.StatusMsg = strings.Join(parts, " · ")
		return m, nil
	case "u":
		if len(mkts.AngelOffers) == 0 {
			m.StatusMsg = pickLang(m.Lang == "ru", "No open angel startup rounds.", "Нет доступных ангельских раундов.")
			return m, nil
		}
		off := mkts.AngelOffers[clampInt(m.PrivateDealCursor, 0, len(mkts.AngelOffers)-1)]
		raw, _ := sim.MarshalPayload(sim.InvestAngelPayload{OfferSlot: off.Slot, TicketUSD: off.MinTicketUSD})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdInvestAngel, Payload: raw})
	case "g":
		if len(mkts.LPOffers) == 0 {
			m.StatusMsg = pickLang(m.Lang == "ru", "No open venture/PE funds.", "Нет открытых венчурных фондов.")
			return m, nil
		}
		lp := mkts.LPOffers[clampInt(m.PrivateDealCursor, 0, len(mkts.LPOffers)-1)]
		raw, _ := sim.MarshalPayload(sim.CommitLPFundPayload{OfferSlot: lp.Slot, CommitmentUSD: lp.MinCommitUSD})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdCommitLPFund, Payload: raw})
	}
	return m, nil
}

func (m *Model) handleItemsKey(key string) (tea.Model, tea.Cmd) {
	items := m.cachedItems()
	catalog := m.filteredStoreCatalog(items)
	totalOwned := len(items.OwnedItems) + len(items.OwnedProperties)
	if totalOwned == 0 {
		m.ItemsFocusCatalog = true
	}
	switch key {
	case "left":
		if totalOwned > 0 {
			m.ItemsFocusCatalog = false
		}
	case "right":
		m.ItemsFocusCatalog = true
	case "a":
		m.cycleStoreAisleFilter()
		return m, nil
	case "p":
		m.OpenPlansModal()
		return m, nil
	case "up":
		if m.ItemsFocusCatalog {
			if m.ItemCatalogCursor > 0 {
				m.ItemCatalogCursor--
			}
		} else if m.ItemOwnedCursor > 0 {
			m.ItemOwnedCursor--
		}
	case "down":
		if m.ItemsFocusCatalog {
			if m.ItemCatalogCursor+1 < len(catalog) {
				m.ItemCatalogCursor++
			}
		} else if m.ItemOwnedCursor+1 < totalOwned {
			m.ItemOwnedCursor++
		}
	case "h":
		m.OpenHousingModal()
		return m, nil
	case "c":
		m.OpenCreditModal()
		return m, nil
	case "f":
		m.ItemFinanceAuto = !m.ItemFinanceAuto
		return m, nil
	case "enter":
		if !m.ItemsFocusCatalog && totalOwned > 0 {
			if m.ItemOwnedCursor >= len(items.OwnedItems) {
				return m.handleItemsKey("r")
			}
			return m.handleItemsKey("s")
		}
		fallthrough
	case "b":
		m.ItemCatalogCursor = clampInt(m.ItemCatalogCursor, 0, maxInt(len(catalog)-1, 0))
		if m.ItemCatalogCursor < len(catalog) {
			sel := catalog[m.ItemCatalogCursor]
			if sel.AlreadyOwned {
				m.StatusMsg = pickLang(m.Lang == "ru", "Already owned: "+sel.Name, "Уже куплено: "+sel.Name)
				return m, nil
			}
			if sel.EligibilityBlocked {
				if sel.EligibilityReason != "" {
					m.StatusMsg = sel.EligibilityReason
				} else {
					m.StatusMsg = pickLang(m.Lang == "ru", "Prerequisites not met.", "Требования не выполнены.")
				}
				return m, nil
			}
			financeLoan := sel.CanAutoFinance && m.ItemFinanceAuto
			reqCash := sel.PriceLocal
			if financeLoan {
				reqCash, _ = kernel.MulDiv(sel.PriceLocal, 20, 100)
			}
			if items.CashLocal < reqCash {
				reqTxt := m.formatMoney(reqCash, items.CashCurrency)
				if m.Lang == "ru" {
					m.StatusMsg = fmt.Sprintf("Недостаточно средств для «%s» (нужно %s).", sel.Name, reqTxt)
				} else {
					m.StatusMsg = fmt.Sprintf("Not enough cash for %s (need %s).", sel.Name, reqTxt)
				}
				return m, nil
			}
			pl := sim.BuyItemPayload{ItemDefID: sel.DefID}
			if financeLoan {
				pl.FinanceAutoLoan = true
				pl.DownPaymentPct = 0.20
				pl.TermMonths = 48
			}
			raw, _ := sim.MarshalPayload(pl)
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: raw})
		}
	case "m":
		m.OpenMortgageModal()
		return m, nil
	case "d":
		if !m.ItemsFocusCatalog && m.ItemOwnedCursor >= 0 && m.ItemOwnedCursor < len(items.OwnedItems) {
			raw, _ := sim.MarshalPayload(sim.DesignateHeirloomPayload{ItemEntityID: items.OwnedItems[m.ItemOwnedCursor].EntityID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdDesignateHeirloom, Payload: raw})
		}
		if len(items.OwnedItems) > 0 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Select an owned store item on the left first.", "Сначала выберите купленную вещь в списке слева.")
		} else {
			m.StatusMsg = pickLang(m.Lang == "ru", "Buy a durable store item first.", "Сначала купите долговечную вещь в магазине.")
		}
		return m, nil
	case "s":
		if !m.ItemsFocusCatalog && m.ItemOwnedCursor >= len(items.OwnedItems) {
			propIdx := m.ItemOwnedCursor - len(items.OwnedItems)
			if propIdx >= 0 && propIdx < len(items.OwnedProperties) {
				raw, _ := sim.MarshalPayload(sim.SellPropertyPayload{PropertyID: items.OwnedProperties[propIdx].EntityID})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSellProperty, Payload: raw})
			}
		} else if m.ItemOwnedCursor < len(items.OwnedItems) {
			raw, _ := sim.MarshalPayload(sim.SellItemPayload{ItemID: items.OwnedItems[m.ItemOwnedCursor].EntityID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSellItem, Payload: raw})
		}
	case "x":
		propIdx := m.ItemOwnedCursor - len(items.OwnedItems)
		if propIdx < 0 {
			propIdx = 0
		}
		if propIdx < len(items.OwnedProperties) {
			raw, _ := sim.MarshalPayload(sim.RepairPropertyPayload{PropertyID: items.OwnedProperties[propIdx].EntityID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRepairProperty, Payload: raw})
		}
	case "u":
		propIdx := m.ItemOwnedCursor - len(items.OwnedItems)
		if propIdx < 0 {
			propIdx = 0
		}
		if propIdx < len(items.OwnedProperties) {
			prop := items.OwnedProperties[propIdx]
			raw, _ := sim.MarshalPayload(sim.RenovatePropertyPayload{PropertyID: prop.EntityID, TargetLevel: minInt(prop.RenovationLevel+1, 2)})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRenovateProperty, Payload: raw})
		}
	case "k":
		propIdx := m.ItemOwnedCursor - len(items.OwnedItems)
		if propIdx < 0 {
			propIdx = 0
		}
		if propIdx < len(items.OwnedProperties) {
			prop := items.OwnedProperties[propIdx]
			var nextMult float64
			switch {
			case prop.RentAskMult < 0.95:
				nextMult = 1.00
			case prop.RentAskMult < 1.10:
				nextMult = 1.15
			default:
				nextMult = 0.85
			}
			raw, _ := sim.MarshalPayload(sim.SetPropertyRentPayload{PropertyID: prop.EntityID, RentAskMult: nextMult})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetPropertyRent, Payload: raw})
		}
	case "r":
		propIdx := m.ItemOwnedCursor - len(items.OwnedItems)
		if propIdx < 0 {
			propIdx = 0
		}
		if propIdx < len(items.OwnedProperties) {
			prop := items.OwnedProperties[propIdx]
			var pay sim.TogglePropertyRentalPayload
			if modern.IsIncomeOnlyPropertyClass(prop.PropertyClass) {
				pay = sim.TogglePropertyRentalPayload{
					PropertyID:      prop.EntityID,
					IsPrimary:       false,
					UseMode:         prop.UseMode,
					ManagedByAgency: !prop.ManagedByAgency,
				}
			} else {
				inResCity := items.HomeQuote != nil && prop.CityName == items.HomeQuote.CityName
				nextUse := modern.PropUseVacation
				nextAgency := false
				switch prop.UseMode {
				case modern.PropUsePrimary:
					nextUse = modern.PropUseRental
					nextAgency = true
				case modern.PropUseRental:
					nextUse = modern.PropUseVacation
					nextAgency = false
				case modern.PropUseVacation:
					if !prop.ManagedByAgency {
						nextUse = modern.PropUseVacation
						nextAgency = true
					} else if inResCity {
						nextUse = modern.PropUsePrimary
						nextAgency = false
					} else {
						nextUse = modern.PropUseRental
						nextAgency = true
					}
				default:
					if prop.IsPrimary {
						nextUse = modern.PropUseRental
						nextAgency = true
					}
				}
				pay = sim.TogglePropertyRentalPayload{
					PropertyID:      prop.EntityID,
					IsPrimary:       nextUse == modern.PropUsePrimary,
					UseMode:         nextUse,
					ManagedByAgency: nextAgency,
				}
			}
			raw, _ := sim.MarshalPayload(pay)
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdTogglePropertyRental, Payload: raw})
		}
	}
	return m, nil
}

func (m *Model) handleBusinessKey(key string) (tea.Model, tea.Cmd) {
	bizList := m.cachedBusinesses()
	sectors := m.Engine.Bundle.SectorList()
	if len(bizList) == 0 {
		m.BizFocusLaunch = true
	}
	switch key {
	case "left":
		if len(bizList) > 0 {
			m.BizFocusLaunch = false
		}
	case "right":
		m.BizFocusLaunch = true
	case "up":
		if m.BizFocusLaunch {
			if m.BizSectorCursor > 0 {
				m.BizSectorCursor--
			}
		} else if m.BizCursor > 0 {
			m.BizCursor--
		}
	case "down":
		if m.BizFocusLaunch {
			if m.BizSectorCursor+1 < len(sectors) {
				m.BizSectorCursor++
			}
		} else if m.BizCursor+1 < len(bizList) {
			m.BizCursor++
		}
	case "enter", "n":
		if m.BizSectorCursor < len(sectors) {
			hud := m.cachedHUD()
			seedCap := m.defaultSeedCapital()
			if hud.CashLocal < seedCap {
				req := m.formatMoney(seedCap, hud.CashCurrency)
				m.StatusMsg = pickLang(m.Lang == "ru",
					"Not enough cash for startup capital ("+req+" needed).",
					"Недостаточно средств для старта бизнеса (нужно "+req+").")
				return m, nil
			}
			selfManaged := 0
			for _, bz := range bizList {
				if !bz.HasGM {
					selfManaged++
				}
			}
			if selfManaged >= 2 {
				m.StatusMsg = pickLang(m.Lang == "ru",
					"Already self-managing 2 businesses — hire a Manager [G] or press [M] to launch with a Manager.",
					"Вы уже управляете 2 бизнесами — наймите директора [G] или нажмите [M] для запуска с директором.")
				return m, nil
			}
			return m, m.previewStartBusiness(sectors[m.BizSectorCursor].ID)
		}
	case "a":
		archs := modern.CanonicalBusinessArchetypes()
		if len(archs) > 0 {
			m.BizArchetypeCursor = (m.BizArchetypeCursor + 1) % len(archs)
			m.BizFocusLaunch = true
			m.snapSectorForArchetype(m.selectedBusinessArchetype())
		}
	case "r":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.LaunchFranchiseNetworkPayload{BusinessID: bz.BusinessID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLaunchFranchiseNetwork, Payload: raw})
		}
	case "k":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			cands := m.Engine.QueryEligibleCofounders(m.Lang, bz.BusinessID)
			var pid kernel.EntityID
			if len(cands) > 0 {
				pid = cands[0].PersonID
			}
			raw, _ := sim.MarshalPayload(sim.RecruitCofounderPayload{BusinessID: bz.BusinessID, PersonID: pid, EquityBps: 2500})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRecruitCofounder, Payload: raw})
		}
	case "u":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			secPct := 0
			if bz.NextRoundStage == modern.FundingStageSeriesA || bz.NextRoundStage == modern.FundingStageSeriesB {
				secPct = 10
			}
			raw, _ := sim.MarshalPayload(sim.RaiseFundingRoundPayload{BusinessID: bz.BusinessID, SecondaryPct: secPct})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRaiseFundingRound, Payload: raw})
		}
	case "b":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			targets := m.Engine.QueryAcquirableFirms(m.Lang, bz.BusinessID)
			var tgtID kernel.EntityID
			if len(targets) > 0 {
				tgtID = targets[0].FirmID
			}
			raw, _ := sim.MarshalPayload(sim.AcquireFirmPayload{BuyerBusinessID: bz.BusinessID, TargetFirmID: tgtID, LeveragePct: 50})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdAcquireFirm, Payload: raw})
		}
	case "o":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.TakeCompanyPublicPayload{BusinessID: bz.BusinessID, SecondarySellPct: 10})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdTakeCompanyPublic, Payload: raw})
		}
	case "m":
		if m.BizSectorCursor < len(sectors) {
			hud := m.cachedHUD()
			seedCap := m.defaultSeedCapital()
			if hud.CashLocal < seedCap {
				req := m.formatMoney(seedCap, hud.CashCurrency)
				m.StatusMsg = pickLang(m.Lang == "ru",
					"Not enough cash for startup capital ("+req+" needed).",
					"Недостаточно средств для старта бизнеса (нужно "+req+").")
				return m, nil
			}
			raw, _ := sim.MarshalPayload(m.startBusinessPayloadForCursor(sectors[m.BizSectorCursor].ID, true))
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: raw})
		}
	case "g":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{
				BusinessID:     bz.BusinessID,
				Headcount:      bz.Headcount,
				PricingLever:   bz.PricingLever,
				MarketingLever: bz.MarketingLever,
				ReinvestLever:  bz.ReinvestLever,
				HasGM:          !bz.HasGM,
			})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: raw})
		}
	case "t":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.TakeBusinessDebtPayload{BusinessID: bz.BusinessID, Amount: m.scaledUSDToLocal(500_000)})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdTakeBusinessDebt, Payload: raw})
		}
	case "y":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			world := m.cachedWorld()
			var tgtCity sim.CityRow
			curISO := ""
			for _, ci := range world.Cities {
				if ci.IsCurrent {
					curISO = ci.CountryISO3
					break
				}
			}
			for _, ci := range world.Cities {
				if !ci.IsCurrent && !strings.EqualFold(ci.CountryISO3, curISO) {
					tgtCity = ci
					break
				}
			}
			if tgtCity.CityID == 0 {
				for _, ci := range world.Cities {
					if !ci.IsCurrent {
						tgtCity = ci
						break
					}
				}
			}
			raw, _ := sim.MarshalPayload(sim.OpenForeignSubsidiaryPayload{
				BusinessID:   bz.BusinessID,
				TargetCityID: tgtCity.CityID,
				TargetISO3:   tgtCity.CountryISO3,
			})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdOpenForeignSubsidiary, Payload: raw})
		}
	case "p":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			items := m.cachedItems()
			var cands []kernel.EntityID
			for _, pr := range items.OwnedProperties {
				if pr.IsCommercial && pr.CityName == bz.CityName && modern.IsBusinessCompatibleWithCRE(bz.SectorID, bz.Archetype, pr.PropertyClass) {
					if pr.OccupiedByBusinessID == 0 || pr.OccupiedByBusinessID == bz.BusinessID {
						cands = append(cands, pr.EntityID)
					}
				}
			}
			nextPropID := kernel.EntityID(0)
			if bz.PremisesPropertyID == 0 {
				if len(cands) > 0 {
					nextPropID = cands[0]
				}
			} else {
				for idx, cid := range cands {
					if cid == bz.PremisesPropertyID && idx+1 < len(cands) {
						nextPropID = cands[idx+1]
						break
					}
				}
			}
			raw, _ := sim.MarshalPayload(sim.AssignBusinessPremisesPayload{BusinessID: bz.BusinessID, PropertyID: nextPropID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdAssignBusinessPremises, Payload: raw})
		}
	case "x":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.ExitBusinessPayload{BusinessID: bz.BusinessID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdExitBusiness, Payload: raw})
		}
	}
	return m, nil
}

func (m *Model) selectedBusinessArchetype() string {
	archs := modern.CanonicalBusinessArchetypes()
	if len(archs) == 0 {
		return modern.BizArchetypeStandard
	}
	idx := clampInt(m.BizArchetypeCursor, 0, len(archs)-1)
	return archs[idx].ID
}

func (m *Model) activeActorLicenseForSector(sectorID string) string {
	if m.Engine == nil || m.Engine.State == nil || m.Engine.Bundle == nil {
		return ""
	}
	ws := m.Engine.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return ""
	}
	iso3 := ""
	if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson); okP {
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, m.Engine.Components, modern.CompCountry); okC {
				iso3 = cc.ISO3
			}
		}
	}
	tags := modern.ActiveCredTags(ws, m.Engine.Components, m.Engine.Bundle, actor, iso3)
	if lic, ok := modern.MatchActivePrivatePracticeLicense(tags, "", sectorID); ok {
		return lic.Tag
	}
	return ""
}

func (m *Model) snapSectorForArchetype(archID string) {
	if m.Engine == nil || m.Engine.Bundle == nil {
		return
	}
	sectors := m.Engine.Bundle.SectorList()
	if len(sectors) == 0 {
		return
	}
	curSector := ""
	if m.BizSectorCursor >= 0 && m.BizSectorCursor < len(sectors) {
		curSector = sectors[m.BizSectorCursor].ID
	}
	targetSector := ""
	if archID == modern.BizArchetypePrivatePractice {
		if m.Engine.State != nil {
			if actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID); actor != nil {
				iso3 := ""
				if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson); okP {
					if cEnt := m.Engine.State.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
						if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, m.Engine.Components, modern.CompCountry); okC {
							iso3 = cc.ISO3
						}
					}
				}
				tags := modern.ActiveCredTags(m.Engine.State, m.Engine.Components, m.Engine.Bundle, actor, iso3)
				if curSector != "" {
					if _, ok := modern.MatchActivePrivatePracticeLicense(tags, "", curSector); ok {
						return
					}
				}
				if lic, ok := modern.FirstActivePrivatePracticeLicense(tags); ok {
					targetSector = lic.SectorID
				}
			}
		}
		if targetSector == "" {
			if modern.ArchetypeSupportsSector(archID, curSector) {
				return
			}
			targetSector = modern.DefaultSectorForArchetype(archID)
		}
	} else {
		if modern.ArchetypeSupportsSector(archID, curSector) {
			return
		}
		targetSector = modern.DefaultSectorForArchetype(archID)
	}
	for i, s := range sectors {
		if s.ID == targetSector {
			m.BizSectorCursor = i
			return
		}
	}
}

func (m *Model) defaultSeedCapital() kernel.Amount {
	seedCap := kernel.Amount(1_000_000)
	if m.Engine == nil || m.Engine.State == nil {
		return seedCap
	}
	if actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson); ok {
			if cityEnt := m.Engine.State.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
				if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, m.Engine.Components, modern.CompCity); hasCi && ci.MedianFormalWage > 0 {
					cpi, redenom := 1.0, 1.0
					if cEnt := m.Engine.State.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
						if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, m.Engine.Components, modern.CompCountry); hasCC {
							cpi = cc.CPIIndex
							redenom = m.Engine.State.RedenomFactor[cc.Currency]
						}
					}
					scaledWage := modern.ScaledNominalAmount(ci.MedianFormalWage, cpi, redenom)
					multBps := int64(20_000)
					if spec, okArch := modern.LookupBusinessArchetype(m.selectedBusinessArchetype()); okArch && spec.MinSeedMult > 0 {
						multBps = int64(spec.MinSeedMult*10_000 + 0.5)
					}
					if v, err := kernel.MulDiv(scaledWage, multBps, 10_000); err == nil && v > 0 {
						seedCap = v
					}
				}
			}
		}
	}
	return seedCap
}

func (m *Model) startBusinessPayloadForCursor(sectorID string, hireManager bool) sim.StartBusinessPayload {
	arch := m.selectedBusinessArchetype()
	p := sim.StartBusinessPayload{
		SectorID:    sectorID,
		SeedCapital: m.defaultSeedCapital(),
		HireManager: hireManager,
	}
	if arch != modern.BizArchetypeStandard {
		p.Archetype = arch
		if arch == modern.BizArchetypePrivatePractice {
			p.LicenseTag = m.activeActorLicenseForSector(sectorID)
		}
	}
	return p
}

func (m *Model) previewStartBusiness(sectorID string) tea.Cmd {
	raw, _ := sim.MarshalPayload(m.startBusinessPayloadForCursor(sectorID, false))
	return m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: raw})
}

func sortSocialRows(rows []sim.SocialContactRow, sortMode int) []sim.SocialContactRow {
	if sortMode == 0 || len(rows) <= 1 {
		return rows
	}
	out := append([]sim.SocialContactRow(nil), rows...)
	switch sortMode {
	case 1:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].Strength != out[j].Strength {
				return out[i].Strength > out[j].Strength
			}
			return out[i].PersonID < out[j].PersonID
		})
	case 2:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].AgeYears != out[j].AgeYears {
				return out[i].AgeYears > out[j].AgeYears
			}
			return out[i].PersonID < out[j].PersonID
		})
	}
	return out
}

func (m *Model) visibleSocialGroups(soc sim.SocialView) (contacts, peers, memorial []sim.SocialContactRow) {
	if m.SocialFilterMode == 0 && m.SocialSortMode == 0 {
		return soc.Contacts, soc.Peers, soc.Memorial
	}
	switch m.SocialFilterMode {
	case 4:
		memorial = sortSocialRows(soc.Memorial, m.SocialSortMode)
		return nil, nil, memorial
	case 1, 2, 3:
		for _, c := range soc.Contacts {
			switch m.SocialFilterMode {
			case 1:
				if socialContactBucket(c) == 0 {
					contacts = append(contacts, c)
				}
			case 2:
				if socialContactBucket(c) == 1 {
					contacts = append(contacts, c)
				}
			case 3:
				if b := socialContactBucket(c); b >= 2 {
					contacts = append(contacts, c)
				}
			}
		}
		contacts = sortSocialRows(contacts, m.SocialSortMode)
		return contacts, nil, nil
	default:
		contacts = sortSocialRows(soc.Contacts, m.SocialSortMode)
		peers = sortSocialRows(soc.Peers, m.SocialSortMode)
		memorial = sortSocialRows(soc.Memorial, m.SocialSortMode)
		return contacts, peers, memorial
	}
}

func (m *Model) visibleSocialContacts(soc sim.SocialView) []sim.SocialContactRow {
	contacts, peers, memorial := m.visibleSocialGroups(soc)
	all := make([]sim.SocialContactRow, 0, len(contacts)+len(peers)+len(memorial))
	all = append(all, contacts...)
	all = append(all, peers...)
	all = append(all, memorial...)
	return all
}

func (m *Model) socialFilterLabel(ru bool) string {
	switch m.SocialFilterMode {
	case 1:
		return pickLang(ru, "Family", "Семья")
	case 2:
		return pickLang(ru, "Partner", "Пара")
	case 3:
		return pickLang(ru, "Network", "Связи")
	case 4:
		return pickLang(ru, "Memorial", "Память")
	default:
		return pickLang(ru, "All", "Все")
	}
}

func (m *Model) socialSortLabel(ru bool) string {
	switch m.SocialSortMode {
	case 1:
		return pickLang(ru, "Trust", "Дов.")
	case 2:
		return pickLang(ru, "Age", "Возраст")
	default:
		return pickLang(ru, "Default", "Умолч.")
	}
}

func (m *Model) handleSocialKey(key string) (tea.Model, tea.Cmd) {
	soc := m.cachedSocial()
	all := m.visibleSocialContacts(soc)
	switch key {
	case "z":
		m.SocialFilterMode = (m.SocialFilterMode + 1) % 5
		m.SocialCursor = 0
		m.setPaneOffset("social_contacts", 0)
		return m, nil
	case "s":
		m.SocialSortMode = (m.SocialSortMode + 1) % 3
		m.SocialCursor = 0
		m.setPaneOffset("social_contacts", 0)
		return m, nil
	case "up":
		if m.SocialCursor > 0 {
			m.SocialCursor--
		}
	case "down":
		if m.SocialCursor+1 < len(all) {
			m.SocialCursor++
		}
	case "g", "enter":
		if m.SocialCursor < len(all) {
			if !all[m.SocialCursor].Alive {
				m.StatusMsg = pickLang(m.Lang == "ru", "You cannot interact with someone who has passed away.", "Нельзя взаимодействовать с умершим человеком.")
				return m, nil
			}
			raw, _ := sim.MarshalPayload(sim.SocialActionPayload{TargetID: all[m.SocialCursor].PersonID, Kind: "deepen_bond"})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: raw})
		}
	case "v":
		if m.SocialCursor < len(all) {
			if !all[m.SocialCursor].Alive {
				m.StatusMsg = pickLang(m.Lang == "ru", "You cannot interact with someone who has passed away.", "Нельзя взаимодействовать с умершим человеком.")
				return m, nil
			}
		}
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Available from age 18.", "Доступно с 18 лет.")
			return m, nil
		}
		if !soc.CanAffordGift {
			if m.Lang == "ru" {
				m.StatusMsg = fmt.Sprintf("Недостаточно средств для подарка (нужно %s).", soc.GiftCostText)
			} else {
				m.StatusMsg = fmt.Sprintf("Not enough cash to send a gift (need %s).", soc.GiftCostText)
			}
			return m, nil
		}
		if m.SocialCursor < len(all) {
			raw, _ := sim.MarshalPayload(sim.SocialActionPayload{TargetID: all[m.SocialCursor].PersonID, Kind: "gift_support"})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: raw})
		}
	case "d":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Online dating requires age 18+.", "Знакомства онлайн доступны с 18 лет.")
			return m, nil
		}
		m.OpenDatingModal()
		return m, nil
	case "u":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Household finances require age 18+.", "Семейный бюджет доступен с 18 лет.")
			return m, nil
		}
		m.OpenFinanceModal()
		return m, nil
	case "r":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Conflict resolution requires age 18+.", "Урегулирование конфликтов доступно с 18 лет.")
			return m, nil
		}
		m.OpenDisputeModal()
		return m, nil
	case "k":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Contraception & family planning require age 18+.", "Контрацепция и планирование доступны с 18 лет.")
			return m, nil
		}
		m.OpenContraceptionModal()
		return m, nil
	case "o":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Social circles require age 18+.", "Круги общения доступны с 18 лет.")
			return m, nil
		}
		m.OpenSocialCirclesModal()
		return m, nil
	case "n":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "VIP pins require age 18+.", "Закрепление VIP доступно с 18 лет.")
			return m, nil
		}
		if m.SocialCursor < len(all) {
			target := all[m.SocialCursor]
			if !target.Alive || target.IsPeer {
				m.StatusMsg = pickLang(m.Lang == "ru", "Select a living contact to pin.", "Выберите живого контакта для приоритета.")
				return m, nil
			}
			nextPin := "pin_high"
			switch target.PinLevel {
			case "pin_high":
				nextPin = "pin_low"
			case "pin_low":
				nextPin = "pin_normal"
			}
			raw, _ := sim.MarshalPayload(sim.SetContactPinPayload{TargetID: target.PersonID, Pin: nextPin})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetContactPin, Payload: raw})
		}
	case "t":
		m.SocialShowPeers = !m.SocialShowPeers
		return m, nil
	case "y":
		m.OpenFamilyTreeModal(false)
		return m, nil
	case "a":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Romance actions require age 18+.", "Романтика доступна с 18 лет.")
			return m, nil
		}
		if m.SocialCursor < len(all) {
			target := all[m.SocialCursor]
			if !target.Alive || target.IsPeer {
				m.StatusMsg = pickLang(m.Lang == "ru", "Select a living contact to take a romance or dating action.", "Выберите живого контакта для действия.")
				return m, nil
			}
			if hint := selectPrimarySocialAction(target.AvailableActions); hint != nil {
				return m, m.queuePreview(kernel.CommandEnvelope{Type: hint.CommandType, Payload: hint.Payload})
			}
			m.StatusMsg = pickLang(m.Lang == "ru", "No dating or courtship action available for this contact right now.", "Для этого контакта сейчас нет романтических действий.")
			return m, nil
		}
	case "x":
		if m.SocialCursor < len(all) {
			target := all[m.SocialCursor]
			for _, h := range target.AvailableActions {
				if h.Kind == "unmatch" || h.Kind == "break_up" {
					return m, m.queuePreview(kernel.CommandEnvelope{Type: h.CommandType, Payload: h.Payload})
				}
			}
			m.StatusMsg = pickLang(m.Lang == "ru", "No active match or relationship to end for this contact.", "Нет активного матча или романа с этим контактом.")
			return m, nil
		}
	case "m":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Marriage requires age 18+.", "Брак доступен с 18 лет.")
			return m, nil
		}
		for _, c := range soc.Contacts {
			if c.Alive && c.Relation == "spouse" && c.Stage != modern.StageDivorced && c.Stage != modern.StageWidowed {
				m.StatusMsg = pickLang(m.Lang == "ru", "Character is already married.", "Персонаж уже состоит в браке.")
				return m, nil
			}
		}
		if m.SocialCursor < len(all) {
			target := all[m.SocialCursor]
			if !target.Alive {
				m.StatusMsg = pickLang(m.Lang == "ru", "You cannot marry someone who has passed away.", "Нельзя вступить в брак с умершим человеком.")
				return m, nil
			}
			if isBloodRelativeRelation(target.Relation) {
				m.StatusMsg = pickLang(m.Lang == "ru", "Cannot marry a close family member.", "Нельзя вступить в брак с близким родственником.")
				return m, nil
			}
			if target.AgeYears < 18 {
				m.StatusMsg = pickLang(m.Lang == "ru", "Select a living adult contact for marriage.", "Выберите взрослого живого контакта для брака.")
				return m, nil
			}
			if !target.CanMarryDirect {
				m.StatusMsg = pickLang(m.Lang == "ru", "Build courtship to Engaged (or long-term Trust 75+) before marriage.", "Сначала постройте отношения до помолвки (или долгосрочного доверия 75+).")
				return m, nil
			}
			m.OpenWeddingModal(target.PersonID)
			return m, nil
		}
	case "h":
		age := m.cachedHUD().AgeYears
		if age < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Family planning opens at age 18+.", "Планирование семьи доступно с 18 лет.")
			return m, nil
		}
		m.OpenFamilyPlanModal()
		return m, nil
	case "b":
		age := m.cachedHUD().AgeYears
		if age < 18 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Wills & estate planning require age 18+.", "Завещание и страхование жизни доступны с 18 лет.")
			return m, nil
		}
		m.OpenEstateModal()
		return m, nil
	case "alt+w":
		if !m.IsSandboxMode() {
			m.StatusMsg = pickLang(m.Lang == "ru", "Switching characters is available in Sandbox mode only.", "Переключение персонажа доступно только в режиме Песочницы.")
			return m, nil
		}
		if m.SocialCursor < len(all) {
			target := all[m.SocialCursor]
			if !target.Alive || target.AgeYears < 18 {
				m.StatusMsg = pickLang(m.Lang == "ru", "Target character must be alive and at least age 18.", "Персонаж для переключения должен быть жив и старше 18 лет.")
				return m, nil
			}
			raw, _ := sim.MarshalPayload(sim.SwitchActorPayload{TargetPersonID: target.PersonID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSwitchActor, Payload: raw})
		}
	case "p":
		hud := m.cachedHUD()
		if hud.Alive && hud.AgeYears < 55 {
			m.StatusMsg = pickLang(m.Lang == "ru", "Succession requires retirement (age 55+) or end of life.", "Передача наследства доступна с 55 лет или в конце жизни.")
			return m, nil
		}
		if m.SocialCursor < len(all) {
			raw, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: all[m.SocialCursor].PersonID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: raw})
		}
	}
	return m, nil
}

func (m *Model) handleWorldKey(key string) (tea.Model, tea.Cmd) {
	world := m.cachedWorld()
	switch key {
	case "up":
		if m.CityCursor > 0 {
			m.CityCursor--
		}
	case "down":
		if m.CityCursor+1 < len(world.Cities) {
			m.CityCursor++
		}
	case "r", "enter":
		if m.CityCursor < len(world.Cities) {
			if world.Cities[m.CityCursor].IsCurrent {
				m.StatusMsg = pickLang(m.Lang == "ru", "You already live in this city.", "Вы уже живёте в этом городе.")
				return m, nil
			}
			raw, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: world.Cities[m.CityCursor].CityID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: raw})
		}
	case "g":
		m.OpenGlobalSearch()
	case "[":
		m.cycleTabPaneFocus(-1)
	case "]":
		m.cycleTabPaneFocus(1)
	case "v":
		targetISO := ""
		if m.CityCursor >= 0 && m.CityCursor < len(world.Cities) {
			targetISO = world.Cities[m.CityCursor].CountryISO3
		}
		m.OpenMobilityModal(targetISO)
	case "t":
		if m.CityCursor >= 0 && m.CityCursor < len(world.Cities) {
			if world.Cities[m.CityCursor].IsCurrent {
				m.StatusMsg = pickLang(m.Lang == "ru", "You already live in this city.", "Вы уже живёте в этом городе.")
				return m, nil
			}
			raw, _ := sim.MarshalPayload(sim.RequestICTPayload{TargetCityID: world.Cities[m.CityCursor].CityID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: raw})
		}
	case "k":
		m.ForkTimeline()
	case "o":
		m.OpenCivicModal()
	case "y":
		raw, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: raw})
	case "b":
		m.SwitchNextTimeline()
	case "d":
		m.OpenTimelineDiff()
	case "m":
		var cityID kernel.EntityID
		cityDefID := ""
		if m.CityCursor >= 0 && m.CityCursor < len(world.Cities) {
			cityID = world.Cities[m.CityCursor].CityID
			cityDefID = world.Cities[m.CityCursor].DefID
		}
		m.OpenMortgageModalForCity(cityID, cityDefID, "")
	case "e":
		m.OpenLifeReview()
	}
	return m, nil
}

// OpenPreviewImmediate opens the 3-part Action Preview modal immediately (used in headless tests & screenshots).
func (m *Model) OpenPreviewImmediate(env kernel.CommandEnvelope) {
	m.pauseForModal()
	m.setPaneOffset("preview_body", 0)
	cp := env
	m.PendingCmd = &cp
	prev := m.Engine.Preview(m.Lang, cp)
	m.ActivePreview = &prev
}

func (m *Model) queuePreview(env kernel.CommandEnvelope) tea.Cmd {
	if m.Playing {
		m.ResumeAfterModal = true
	}
	m.Playing = false
	m.setPaneOffset("preview_body", 0)
	cp := env
	m.PendingCmd = &cp
	prev := m.Engine.Preview(m.Lang, cp)
	m.ActivePreview = &prev
	m.PreviewSeq++
	seq := m.PreviewSeq
	return tea.Tick(60*time.Millisecond, func(_ time.Time) tea.Msg {
		return previewDebounceMsg{seq: seq}
	})
}

// ToggleLang switches live display language between English ("en") and Russian ("ru") without touching sim state.
func (m *Model) ToggleLang() {
	if m.Lang == "en" {
		m.Lang = "ru"
	} else {
		m.Lang = "en"
	}
	m.StatusMsg = ""
}

// StepOneMonth advances the simulation by 1 atomic month and triggers automatic pauses on Life Events, Age 18, or Death.
func (m *Model) flushReadyDecision() {
	ws := m.Engine.State
	if len(m.DecisionQueue) == 0 || m.isActorDeceased() || len(ws.PendingInterrupts) > 0 {
		return
	}
	if m.DecisionQueue[0].RemainingMonths > 0 {
		return
	}
	done := m.DecisionQueue[0]
	m.DecisionQueue = m.DecisionQueue[1:]
	if _, applyErr := m.Engine.Apply(done.Cmd); applyErr != nil {
		m.StatusMsg = fmt.Sprintf("%s: %s", pickLang(m.Lang == "ru", "Plan skipped", "План пропущен"), m.Engine.FormatCommandError(m.Lang, applyErr))
	} else {
		lbl := done.TitleEN
		if m.Lang == "ru" && done.TitleRU != "" {
			lbl = done.TitleRU
		}
		m.StatusMsg = fmt.Sprintf("%s: %s", pickLang(m.Lang == "ru", "Completed", "Выполнено"), lbl)
	}
}

func (m *Model) StepOneMonth() {
	m.advanceTicks(1)
}

// AdvanceTurn steps the simulation by active cadence and triggers automatic pauses on Life Events, Age 18, or Death.
func (m *Model) AdvanceTurn() {
	m.advanceTicks(int64(m.Engine.State.Clock.Cadence))
}

func (m *Model) advanceTicks(n int64) {
	ws := m.Engine.State
	if n <= 0 {
		n = 1
	}
	prevNW := m.Engine.NetWorthUSD(ws.ActiveActorID)
	var prevHP, prevStress float64
	prevAge := -1
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		prevHP = actor.BaseStats["core:stat:health"]
		prevStress = actor.BaseStats["core:stat:stress"]
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson); ok {
			prevAge = pc.AgeYears
		}
	}

	prevTick := ws.Clock.Tick
	wasPlaying := m.Playing
	res, err := m.Engine.Advance(n)
	if err != nil {
		m.Playing = false
		if len(ws.PendingInterrupts) > 0 {
			m.StatusMsg = ""
			if wasPlaying {
				m.ResumeAfterModal = true
			}
			m.ShowInterrupt = true
			m.InterruptCursor = 0
		} else {
			m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
		}
		return
	}
	if res.TicksExecuted > 0 && m.TimelineStore != nil {
		m.cmdSeq++
		advPayload, _ := json.Marshal(struct {
			TicksExecuted int64 `json:"ticks_executed"`
		}{TicksExecuted: res.TicksExecuted})
		m.pendingTurnCmds = append(m.pendingTurnCmds, kernel.CommandEnvelope{
			SeqNo:   m.cmdSeq,
			Tick:    prevTick,
			Type:    "advance",
			Payload: advPayload,
		})
	}

	// Implement scheduled decisions from Planned Queue as realistic months elapse.
	if res.TicksExecuted > 0 && len(m.DecisionQueue) > 0 && !m.isActorDeceased() {
		step := int(res.TicksExecuted)
		m.DecisionQueue[0].RemainingMonths -= step
		m.flushReadyDecision()
	}
	if res.TicksExecuted > 0 && !m.isActorDeceased() && len(ws.PendingInterrupts) == 0 {
		m.runMonthlyAutoInvest()
	}

	nextNW := m.Engine.NetWorthUSD(ws.ActiveActorID)
	var nextHP, nextStress float64
	nextAge := prevAge
	alive := true
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		alive = actor.Alive
		nextHP = actor.BaseStats["core:stat:health"]
		nextStress = actor.BaseStats["core:stat:stress"]
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson); ok {
			nextAge = pc.AgeYears
		}
	}
	m.LastDelta = TurnDelta{
		HasData:      true,
		TicksStepped: res.TicksExecuted,
		NetWorthDiff: nextNW - prevNW,
		HealthDiff:   nextHP - prevHP,
		StressDiff:   nextStress - prevStress,
		NewEvents:    len(res.NewChronicle),
	}
	m.syncActiveTimelineHead()

	if !alive || res.PausedReason == "death" {
		m.Playing = false
		m.ResumeAfterModal = false
		m.MinimizedModals = nil
		m.ShowEndScreen = true
		m.EndHeirCursor = 0
		return
	}
	hud := m.cachedHUD()
	if res.PausedByMilestone {
		m.Playing = false
		m.ResumeAfterModal = false
		if hud.AutopilotPausedNote != "" {
			m.StatusMsg = hud.AutopilotPausedNote
		} else if res.AutopilotPausedReasonKey != "" {
			if note := m.Engine.RenderAutopilotPausedNote(m.Lang, res.AutopilotPausedReasonKey); note != "" {
				m.StatusMsg = note
			} else {
				m.StatusMsg = res.AutopilotPausedNote
			}
		} else if res.AutopilotPausedNote != "" {
			m.StatusMsg = res.AutopilotPausedNote
		}
		if len(ws.PendingInterrupts) > 0 {
			m.ShowInterrupt = true
			m.InterruptCursor = 0
		}
		return
	}
	if res.PausedReason == "coming_of_age" || (prevAge >= 0 && prevAge < 18 && nextAge >= 18 && !hud.AutopilotEnabled) {
		m.Playing = false
		m.StatusMsg = pickLang(m.Lang == "ru", "Turned 18 — Career & Money unlocked!", "Исполнилось 18 лет — открыты Карьера и финансы!")
	}
	if (res.PausedByInterrupt || res.PausedReason == "interrupt") && len(ws.PendingInterrupts) > 0 {
		if wasPlaying {
			m.ResumeAfterModal = true
		}
		m.Playing = false
		m.ShowInterrupt = true
		m.InterruptCursor = 0
		return
	}
	// Present brand-new Opportunities automatically as decision modals (just like Life Events).
	if (res.PausedReason == "opportunity" || nextAge >= 18) && len(ws.Opportunities) > 0 && m.ActiveOppID == "" && !m.ShowEndScreen && !hud.AutopilotEnabled {
		if m.SeenOppIDs == nil {
			m.SeenOppIDs = make(map[string]bool)
		}
		for _, o := range ws.Opportunities {
			if !m.SeenOppIDs[o.ID] {
				m.SeenOppIDs[o.ID] = true
				m.OpenOpportunityModal(o.ID)
				if wasPlaying {
					m.ResumeAfterModal = true
				}
				break
			}
		}
	}
}

func (m *Model) initRootTimelineBranch() {
	if m.Engine == nil || m.Engine.State == nil {
		return
	}
	if m.snapCache == nil {
		m.snapCache = newSnapshotCache(defaultSnapshotCacheMaxBytes)
	}
	m.snapCache.Clear()
	m.pendingTurnCmds = nil
	m.diffCache = nil
	m.cmdSeq = 0

	rootID := "main"
	curTick := m.Engine.State.Clock.Tick
	raw, err := m.Engine.EncodeSnapshot()
	var gz []byte
	if err == nil && len(raw) > 0 {
		gz, _ = storage.CompressGzip(raw)
	}
	if m.TimelineStore != nil && m.Engine.State.ActiveActorID != 0 {
		ctx := context.Background()
		if _, gErr := m.TimelineStore.GetTimeline(ctx, rootID); gErr == nil {
			rootID = fmt.Sprintf("main-%d-%d", m.Seed, time.Now().UTC().UnixNano())
		}
		var packsOrder []string
		var simHash string
		if m.Engine.Bundle != nil {
			packsOrder = m.Engine.Bundle.Order
			simHash = m.Engine.Bundle.SimPackHash()
		}
		if err := m.TimelineStore.CreateTimeline(ctx, storage.TimelineMeta{
			ID:           rootID,
			Name:         "main",
			HeadTick:     curTick,
			HeadChronSeq: m.Engine.State.ChronSeqCounter,
			Seed:         m.Seed,
			PackSimHash:  simHash,
			Packs:        packsOrder,
		}, raw); err == nil {
			m.Engine.AttachTimelineStore(m.TimelineStore, rootID)
		}
	}
	m.Timelines = []TimelineBranch{{
		ID:               rootID,
		Name:             "main",
		HeadTick:         curTick,
		HeadChronSeq:     m.Engine.State.ChronSeqCounter,
		LastKeyframeTick: curTick,
		SnapshotGZ:       gz,
	}}
	m.ActiveTimelineID = rootID
	if len(gz) > 0 {
		m.snapCache.Put(rootID, curTick, gz)
	}
}

// ForkTimeline creates an O(1) snapshot branch at the current tick (strictly restricted to Sandbox mode!).
func (m *Model) ForkTimeline() {
	if !m.IsSandboxMode() {
		m.StatusMsg = m.tr("ui.sandbox_only")
		return
	}
	m.syncActiveTimelineHead()
	var parent *TimelineBranch
	for i := range m.Timelines {
		if m.Timelines[i].ID == m.ActiveTimelineID {
			parent = &m.Timelines[i]
			break
		}
	}
	if parent == nil || len(parent.SnapshotGZ) == 0 {
		return
	}
	curTick := m.Engine.State.Clock.Tick
	nextNum := len(m.Timelines)
	id := fmt.Sprintf("fork-%d", nextNum)
	name := id
	if m.TimelineStore != nil {
		ctx := context.Background()
		if _, gErr := m.TimelineStore.GetTimeline(ctx, id); gErr == nil {
			id = fmt.Sprintf("%s-%s-%d", parent.ID, name, time.Now().UTC().UnixNano())
		}
		rawFork, err := storage.DecompressGzip(parent.SnapshotGZ)
		if err != nil {
			m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
			return
		}
		if _, err := m.TimelineStore.ForkTimeline(ctx, parent.ID, id, name, curTick, parent.HeadSeq, parent.HeadChronSeq, rawFork); err != nil {
			m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
			return
		}
		m.Engine.AttachTimelineStore(m.TimelineStore, id)
	}
	m.Timelines = append(m.Timelines, TimelineBranch{
		ID:               id,
		Name:             name,
		ParentID:         parent.ID,
		ForkTick:         curTick,
		HeadTick:         curTick,
		HeadSeq:          parent.HeadSeq,
		HeadChronSeq:     parent.HeadChronSeq,
		LastKeyframeTick: curTick,
		SnapshotGZ:       parent.SnapshotGZ,
	})
	if m.snapCache != nil {
		m.snapCache.Put(id, curTick, parent.SnapshotGZ)
	}
	m.diffCache = nil
	m.ActiveTimelineID = id
	m.StatusMsg = pickLang(m.Lang == "ru", "Forked timeline: "+name, "Создана ветка: "+name)
}

// SwitchNextTimeline cycles to the next Sandbox timeline branch and loads its snapshot cleanly.
func (m *Model) SwitchNextTimeline() {
	if !m.IsSandboxMode() {
		m.StatusMsg = m.tr("ui.sandbox_only")
		return
	}
	if len(m.Timelines) <= 1 {
		return
	}
	m.syncActiveTimelineHead()
	idx := 0
	for i, tl := range m.Timelines {
		if tl.ID == m.ActiveTimelineID {
			idx = (i + 1) % len(m.Timelines)
			break
		}
	}
	target := m.Timelines[idx]
	raw, err := storage.DecompressGzip(target.SnapshotGZ)
	if err != nil {
		m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
		return
	}
	if _, err := m.Engine.LoadSnapshot(raw); err != nil {
		m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
		return
	}
	if m.TimelineStore != nil {
		m.Engine.AttachTimelineStore(m.TimelineStore, target.ID)
	}
	m.diffCache = nil
	m.ActiveTimelineID = target.ID
	m.MinimizedModals = nil
	m.StatusMsg = pickLang(m.Lang == "ru", "Switched timeline: "+target.Name, "Активная ветка: "+target.Name)
}

func (m *Model) syncActiveTimelineHead() {
	if m.Engine == nil || m.Engine.State == nil {
		return
	}
	raw, err := m.Engine.EncodeSnapshot()
	if err != nil {
		return
	}
	gz, err := storage.CompressGzip(raw)
	if err != nil {
		return
	}
	curTick := m.Engine.State.Clock.Tick
	for i := range m.Timelines {
		if m.Timelines[i].ID == m.ActiveTimelineID {
			tl := &m.Timelines[i]
			prevHeadTick := tl.HeadTick
			prevChronSeq := tl.HeadChronSeq
			tl.HeadTick = curTick
			tl.HeadSeq = m.cmdSeq
			tl.HeadChronSeq = m.Engine.State.ChronSeqCounter
			tl.SnapshotGZ = gz
			if m.snapCache == nil {
				m.snapCache = newSnapshotCache(defaultSnapshotCacheMaxBytes)
			}
			m.snapCache.Put(tl.ID, curTick, gz)
			m.diffCache = nil

			if m.TimelineStore != nil {
				var newChron []kernel.ChronicleEntry
				for _, ce := range m.Engine.State.Chronicle {
					if ce.Seq > prevChronSeq {
						newChron = append(newChron, ce)
					}
				}
				var telemetry []storage.TelemetryPoint
				if curTick > prevHeadTick && m.Engine.State.ActiveActorID != 0 {
					nw := m.Engine.NetWorthUSD(m.Engine.State.ActiveActorID)
					telemetry = append(telemetry, storage.TelemetryPoint{
						Tick:     curTick,
						EntityID: m.Engine.State.ActiveActorID,
						Metric:   "net_worth_usd",
						Value:    float64(nw),
					})
				}
				cmds := m.pendingTurnCmds
				m.pendingTurnCmds = nil
				ctx := context.Background()
				if err := m.TimelineStore.RecordTurn(ctx, tl.ID, storage.TurnBatch{
					HeadTick:     curTick,
					HeadSeq:      tl.HeadSeq,
					HeadChronSeq: tl.HeadChronSeq,
					Commands:     cmds,
					NewChronicle: newChron,
					Telemetry:    telemetry,
				}); err == nil && m.Engine.State.MaxChronicle == 0 {
					m.Engine.State.PruneArchivedPersonalChronicle(200)
				}
				if curTick-tl.LastKeyframeTick >= 60 {
					tl.LastKeyframeTick = curTick
					m.TimelineStore.SaveKeyframeAsync(tl.ID, curTick, tl.HeadSeq, raw)
				}
			}
			return
		}
	}
}

func (m *Model) cycleCadence() {
	var next string
	switch m.Engine.State.Clock.Cadence {
	case kernel.CadenceMonthly:
		next = "3m"
	case kernel.CadenceQuarterly:
		next = "12m"
	default:
		next = "1m"
	}
	raw, _ := sim.MarshalPayload(sim.SetCadencePayload{Cadence: next})
	if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCadence, Payload: raw}); err == nil {
		switch next {
		case "1m":
			m.StatusMsg = pickLang(m.Lang == "ru", "Turn cadence: 1m (Monthly)", "Темп хода: 1м (Ежемесячно)")
		case "3m":
			m.StatusMsg = pickLang(m.Lang == "ru", "Turn cadence: 3m (Quarterly)", "Темп хода: 3м (Поквартально)")
		case "12m":
			m.StatusMsg = pickLang(m.Lang == "ru", "Turn cadence: 12m (Annual)", "Темп хода: 12м (Ежегодно)")
		}
	}
}

func (m *Model) setFocusDirect(f kernel.FocusMode) {
	raw, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: f})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: raw})
}

func (m *Model) cycleFocus() {
	order := []kernel.FocusMode{
		kernel.FocusRecover,
		kernel.FocusUpskill,
		kernel.FocusNetwork,
		kernel.FocusGrindCareer,
		kernel.FocusScoutDeals,
	}
	next := order[0]
	for i, f := range order {
		if f == m.Engine.State.Focus {
			next = order[(i+1)%len(order)]
			break
		}
	}
	m.setFocusDirect(next)
}

func (m *Model) marketBuyPresetLabel(ru bool) string {
	switch m.MarketBuyPresetIdx {
	case 1:
		return "5"
	case 2:
		return "10"
	case 3:
		return pickLang(ru, "25% Cash", "25% нал.")
	case 4:
		return pickLang(ru, "50% Cash", "50% нал.")
	default:
		return "1"
	}
}

func (m *Model) marketBuyQty(eq sim.EquityRow, hud sim.HUDView) int64 {
	switch m.MarketBuyPresetIdx {
	case 1:
		return 5
	case 2:
		return 10
	case 3, 4:
		if eq.Price <= 0 || hud.CashLocal <= 0 {
			return 1
		}
		pct := kernel.Amount(25)
		if m.MarketBuyPresetIdx == 4 {
			pct = 50
		}
		budgetLocal := (hud.CashLocal * pct) / 100
		budgetAsset := convertLocalMinorAmount(budgetLocal, hud.CashCurrency, eq.Currency, m.fxRatesMap())
		qty := int64(budgetAsset / eq.Price)
		if qty < 1 {
			return 1
		}
		return qty
	default:
		return 1
	}
}

func nextLifestyle(cur string) string {
	switch cur {
	case modern.LifestyleFrugal:
		return modern.LifestyleModest
	case modern.LifestyleModest:
		return modern.LifestyleComfortable
	case modern.LifestyleComfortable:
		return modern.LifestyleLuxury
	case modern.LifestyleLuxury:
		return modern.LifestyleUltra
	default:
		return modern.LifestyleFrugal
	}
}

// View renders the complete viewport strictly clamped to Width x Height cells.
func (m *Model) View() string {
	if m.Quitting {
		return ""
	}
	return m.RenderFrame()
}

// RenderFrame renders the active TUI screen deterministically for live terminals, layout tests, and tuishot PNG captures.
func (m *Model) RenderFrame() string {
	w, h := m.Width, m.Height
	finish := func(frame string) string {
		if m.Theme.ASCII {
			frame = kit.SanitizeASCIIFrame(frame)
		}
		return m.Theme.ClampFrame(frame, w, h)
	}
	if top := m.topModal(); top != nil {
		return finish(top.Render(w, h, &kit.RenderContext{
			Width:  w,
			Height: h,
			Lang:   m.Lang,
			Theme:  m.Theme,
			Icons:  m.Icons,
			Panes:  m.ensureTracker(),
			Toast:  m.effectiveToast(),
		}))
	}

	m.clearHits()
	tier := m.ViewportTier()
	compact := tier == TierCompact
	hud := m.cachedHUD()
	hudStr := m.RenderHUD(hud, w) // 3 lines (Y=0..2)
	bodyH := h - 4                // 3 HUD lines + 1 footer line
	if bodyH < 10 {
		bodyH = 10
	}

	mainW := w
	drawerW := 0
	if m.ShowDrawer && !compact {
		drawerW = 33
		if w < 116 {
			drawerW = 28
		}
		mainW = w - drawerW - 1
	}
	bodyCompact := compact || mainW < CompactBreakpointW
	deskCompact := compact || mainW < 80

	var body string
	switch m.normalizedView() {
	case viewLife:
		body = m.RenderLifeView(hud, mainW, bodyH, deskCompact)
	case viewCareerMoney:
		body = m.RenderCareerMoneyView(hud, mainW, bodyH, bodyCompact)
	case viewPeopleWorld:
		body = m.RenderPeopleWorldView(hud, mainW, bodyH, bodyCompact)
	}

	if drawerW > 0 {
		drawer := m.RenderInspectDrawerDocked(drawerW, bodyH)
		dInnerH := maxInt(bodyH-2, 6)
		dPaneH := maxInt(dInnerH-4, 2)
		m.registerPaneRect("inspect_drawer", mainW+3, 7, w-3, 6+dPaneH, m.maxOffsetForPane("inspect_drawer"))
		body = lipgloss.JoinHorizontal(lipgloss.Top, body, " ", drawer)
	}

	footerKey := "ui.footer.hints"
	if compact || m.Width < 112 {
		footerKey = "ui.footer.hints_compact"
	}
	footerHintsRaw := m.tr(footerKey)
	verRaw := "v" + sim.SimVersion
	verTag := m.Theme.Muted.Render(verRaw)
	footerRight := verTag
	availHintsW := maxInt(w-ansi.StringWidth(verRaw)-2, 0)

	if toast := m.effectiveToast(); !toast.IsEmpty() {
		maxToastW := maxInt(w/2-2, 24)
		if maxToastW > maxInt(w-ansi.StringWidth(verRaw)-4, 10) {
			maxToastW = maxInt(w-ansi.StringWidth(verRaw)-4, 10)
		}
		renderedToast := toast.Render(maxToastW, m.Theme)
		footerRight = renderedToast + "  " + verTag
		availHintsW = maxInt(w-ansi.StringWidth(footerRight)-2, 0)
	}
	if footerKey == "ui.footer.hints" && ansi.StringWidth(footerHintsRaw) > availHintsW {
		footerHintsRaw = m.tr("ui.footer.hints_compact")
	}
	if ansi.StringWidth(footerHintsRaw) > availHintsW {
		ultraHints := "[Space] · [.] · [/] · [F2] · [?]"
		if ansi.StringWidth(ultraHints) > availHintsW {
			ultraHints = "[.] [/] [F2] [?]"
		}
		footerHintsRaw = ultraHints
	}

	trimmedHints := TruncateTail(footerHintsRaw, availHintsW, m.Theme.ASCII)
	footerLeft := m.Theme.Footer.Render(trimmedHints)
	hintSegEnd := func(idx int, fallbackW int) int {
		if sep := strings.Index(footerHintsRaw[idx:], " ·"); sep > 0 {
			return ansi.StringWidth(footerHintsRaw[:idx+sep]) - 1
		}
		fx1 := ansi.StringWidth(footerHintsRaw[:idx])
		return minInt(fx1+fallbackW, w-1)
	}
	if actIdx := strings.Index(footerHintsRaw, "[/]"); actIdx >= 0 {
		fx1 := ansi.StringWidth(footerHintsRaw[:actIdx])
		fx2 := minInt(hintSegEnd(actIdx, 12), availHintsW-1)
		if fx1 < availHintsW && fx2 >= fx1 {
			m.addHit(fx1, h-1, fx2, h-1, func(mod *Model) tea.Cmd {
				mod.OpenActionsHub()
				return nil
			})
		}
	}
	if f2Idx := strings.Index(footerHintsRaw, "[F2]"); f2Idx >= 0 {
		fx1 := ansi.StringWidth(footerHintsRaw[:f2Idx])
		fx2 := minInt(hintSegEnd(f2Idx, 14), availHintsW-1)
		if fx1 < availHintsW && fx2 >= fx1 {
			m.addHit(fx1, h-1, fx2, h-1, func(mod *Model) tea.Cmd {
				mod.OpenSettingsModal()
				return nil
			})
		}
	}
	footer := m.Theme.PaintChromeLine(m.Theme.JoinLeftRight(footerLeft, footerRight, w), w)

	return finish(strings.Join([]string{hudStr, body, footer}, "\n"))
}
