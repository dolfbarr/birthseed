package tui

import (
	"time"

	"birthseed/internal/config"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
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
	80 * time.Millisecond,  // 8x
	40 * time.Millisecond,  // 16x
}

var speedLabels = []string{"1x", "2x", "4x", "8x", "16x"}

func speedIdxForMultiplier(mult int) int {
	switch mult {
	case 2:
		return 1
	case 4:
		return 2
	case 8:
		return 3
	case 16:
		return 4
	default:
		return 0
	}
}

func speedMultiplierForIdx(idx int) int {
	opts := config.PlaySpeedOptions()
	if idx >= 0 && idx < len(opts) {
		return opts[idx]
	}
	return 1
}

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
	MinimizedParenting
	MinimizedElderCare
	MinimizedFamilyOffice
	MinimizedRemittance
	MinimizedSecrets
	MinimizedVisaMatrix
	MinimizedCityCompare
	MinimizedTaxFIRESim
	MinimizedBusinessLevers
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
	BizLeversBizID           kernel.EntityID
	BizLeversCursor          int
	BizLeversHeadcount       int
	BizLeversHasGM           bool
	BizLeversPricing         float64
	BizLeversMarketing       float64
	BizLeversReinvest        float64
	BizCapitalPresetIdx      int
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
	TimelineStore           *sim.TimelineArchive
	ForceColorUnicode       bool
	Width                   int
	Height                  int
	StartOnFork             bool
	Seed                    uint64
	ConfigPath              string
	ConfigWarning           string
	DisplayCurrency         string
	DisplayPriceBasis       string
	MeasurementUnits        string
	ContentFilter           string
	LeaveOutFrightening     bool
	PauseAndReflect         bool
	DefaultPlaySpeed        int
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
	DefaultIronman          bool
	DefaultQuickStart       string
	InitialScenarioID       string
	PackDirs                []string
	EnabledPackIDs          []string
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
	Client            sim.SimClient
	Engine            *sim.Engine
	worldGen          uint64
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

	// Seen opportunities & Notification Log (UP-44) & UI visibility seen-panels state (UP-46).
	SeenOppIDs            map[string]bool
	NotificationLog       []NotificationEntry
	NotifFilterIdx        int
	seenPanels            map[string]bool
	seenPanelsTimelineID  string
	seenPanelsActorID     kernel.EntityID
	seenPanelsInitialized bool

	// Active Processes modal state (UP-68).
	ActiveProcCursor int
	ActiveProcNotice string

	// Business Staffing, Levers & Capital Injection modal state (P0-2 / Stage 1).
	BizLeversBizID      kernel.EntityID
	BizLeversCursor     int
	BizLeversHeadcount  int
	BizLeversHasGM      bool
	BizLeversPricing    float64
	BizLeversMarketing  float64
	BizLeversReinvest   float64
	BizCapitalPresetIdx int
	BizLeversNotice     string

	// Wave N Agency, Wishes/Fears/Goals, Vows, 40-Block Rhythm & Rituals modal state (UP-65).
	AgencyTab             int
	AgencyCursor          int
	AgencyNotice          string
	AgencyGoalBuilder     bool
	AgencyGoalMetricIdx   int
	AgencyGoalTarget      int64
	AgencyGoalDeadlineIdx int
	AgencyDraftBlocks     [6]uint8

	// Wave N Passion Projects, Collections & Home Sanctuary/Homestead modal state (UP-65).
	SanctuaryTab     int
	SanctuaryCursor  int
	SanctuaryPropIdx int
	SanctuaryNotice  string

	// Credentials 3-bucket tab (UP-14): 0=Earned, 1=Eligible Now, 2=Browse All.
	CredTab int

	// Persistent presentation & user config state (non-serialized, zero WorldState mutation).
	ConfigPath             string
	ConfigWarning          string
	DisplayCurrency        string
	DisplayPriceBasis      string
	MeasurementUnits       string
	ContentFilter          string
	LeaveOutFrightening    bool
	PauseAndReflect        bool
	StorytellerPreset      string
	DefaultBirthRegion     string
	LogFileMode            string
	AutopilotDefault       bool
	AutopilotPreset        string
	AutopilotMilestoneMode string
	AutopilotMilestones    config.AutopilotMilestones
	PronounPolicy          string

	// Modals & Overlays (active visibility lives solely in modalStack; ShowDrawer/ShowBookMode are inline layout toggles).
	ShowDrawer                  bool
	HubQuery                    string
	HubSearchMode               bool
	HubCategoryIdx              int
	HubActionCursor             int
	HubScroll                   int
	HubNotice                   string
	SettingsCursor              int
	SettingsScroll              int
	SettingsNotice              string
	SettingsDirty               bool
	AutopilotCursor             int
	AutopilotNotice             string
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
	HousingCursor               int
	HousingNotice               string
	CreditCursor                int
	CreditNotice                string
	CreditRefiRateType          string
	CreditRefiTermMonths        int
	RetirementCursor            int
	RetirementNotice            string
	CrimeCursor                 int
	CrimeTab                    int
	CrimeNotice                 string
	CrimeLaunderMode            string
	CrimeConvCursor             int
	CrimeCrewRoleIdx            int
	CrimeBribeRoleIdx           int
	CivilRetainCounsel          bool
	CivicCursor                 int
	CivicTab                    int
	CivicNotice                 string
	ItemFinanceAuto             bool
	JobModalNotice              string
	CredCursor                  int
	CredShowAll                 bool
	CredModalNotice             string
	PlansCursor                 int
	PlansModalNotice            string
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
	FinanceModalCursor          int
	FinanceModalNotice          string
	FinanceEditMode             string
	FinanceEditSupporterID      kernel.EntityID
	FinanceEditAllowancePct     int
	DisputeModalCursor          int
	DisputeModalNotice          string
	ContraceptionModalCursor    int
	ContraceptionEditStance     string
	ContraceptionModalNotice    string
	SocialCirclesCursor         int
	SocialCirclesEditPrio       string
	SocialCirclesNotice         string
	IdentityModalCursor         int
	IdentityModalRelIdx         int
	IdentityModalTransIdx       int
	IdentityModalGenderIdx      int
	IdentityModalNameIdx        int
	IdentityModalNotice         string
	FamilyPlanModalCursor       int
	FamilyPlanPrepIdx           int
	FamilyPlanIVFIdx            int
	FamilyPlanSurrIdx           int
	FamilyPlanAdoptIdx          int
	FamilyPlanNotice            string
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
	MobilityTargetISO           string
	MobilitySection             int
	MobilityCursor              int
	MobilityNotice              string
	WeddingTargetID             kernel.EntityID
	WeddingCursor               int
	WeddingTierIdx              int
	WeddingHoneymoon            bool
	WeddingPrenup               bool
	WeddingNotice               string
	TravelCursor                int
	TravelStyleIdx              int
	TravelCompIdx               int
	TravelNotice                string
	FamilyTreeTab               int
	FamilyTreeCursor            int
	FamilyTreeReturnToEnd       bool
	BucketListCursor            int
	BucketListReturnToEnd       bool
	AutoInvestCursor            int
	LiquidationMarketID         kernel.EntityID
	LiquidationCursor           int
	LifestyleCursor             int
	StatusModalTab              int
	StatusModalCursor           int
	ParentingCursor             int
	ParentingExtraCursor        int
	ParentingMentorIdx          int
	ElderCareTab                int
	ElderCareParentCursor       int
	ElderCareModeIdx            int
	SecretsTab                  int
	SecretsCursor               int
	SecretsShowSandbox          bool
	MemoirVoice                 string
	MemoirScope                 string
	MemoirExportFormat          string
	EndPetCustodyIdx            int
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
	LaunchQuickStart            string
	LaunchScenarioID            string
	LaunchBirthMonth            int
	LaunchFamilyStructure       string
	LaunchMultipleBirthMode     string
	LaunchBankingTier           string
	LaunchDisability            string
	CashflowPeriodMode          string // ""/"monthly" | "annual" | "ytd"
	LaunchCustomGivenEN         string
	LaunchCustomGivenRU         string
	LaunchCustomSurname1EN      string
	LaunchCustomSurname1RU      string
	LaunchStudioRollSeq         uint64
	LaunchScenarioCursor        int
	LaunchIronman               bool
	LaunchEvolved2070           bool
	LaunchBirthEra              string
	LaunchStudioMode            string
	LaunchInnateIntellect       int
	LaunchInnatePhysique        int
	LaunchInnateCharisma        int
	LaunchInnateWillpower       int
	LaunchInnateLuck            int
	LaunchInnateAttrCursor      int
	LaunchChallengeCode         string
	LaunchChallengeInputActive  bool
	LaunchPresets               []config.CharacterBuildPreset
	LaunchPresetIdx             int
	VisaMatrixModeIdx           int
	VisaMatrixSortIdx           int
	VisaMatrixCursor            int
	VisaMatrixSearch            string
	VisaMatrixSearchActive      bool
	TimelineManagerCursor       int
	TimelineManagerEntries      []sim.TimelineMeta
	DismissedOnboardingStage    string
	PackDirs                    []string
	EnabledPackIDs              []string
	PackManagerItems            []sim.PackInfo
	PackManagerPending          map[string]bool
	PackManagerCursor           int
	PackManagerNotice           string
	PackManagerError            string
	CityCompareSlots            []string
	TaxFIRESWRPct               float64
	TaxFIRERealReturn           float64
	TaxFIREStratIdx             int
	TaxFIREExcludePension       bool
	TaxFIREAssumeExpat          bool
	TaxFIRESpendUSD             kernel.Amount
	HOFFilterIdx                int
	HOFSortIdx                  int
	HOFCursor                   int
	HOFEntries                  []sim.HallOfFameRecord
	HOFTab                      int
	HOFTrophyScroll             int
	HOFCompareIdxA              int
	HOFCompareIdxB              int
	ChronicleCursor             int
	NotePromptActive            bool
	NotePromptInput             string
	NotePromptTargetSeq         uint64
	SocialShowPeers             bool
	GlobalSearchQuery           string
	GlobalSearchCursor          int
	InterruptCursor             int
	ActiveOppID                 string
	OppChoiceCursor             int
	GraphCursor                 int
	GraphEventScroll            int
	EndHeirCursor               int
	EduTargetISO                string
	EduStep                     int
	EduTierCursor               int
	EduFacultyCursor            int
	EduUniCursor                int
	EduSpecCursor               int
	EduMinorCursor              int
	EduUseLoan                  bool
	EduPayMode                  string
	DiffLatestHeads             bool
	DiffBranchA                 string
	DiffBranchB                 string
	LifeReviewScroll            int
	ShowBookMode                bool
	BookChapterIdx              int
	MemoirScroll                int
	BookSaveDir                 string
	RemittanceCursor            int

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
	TimelineStore      *sim.TimelineArchive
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

func (m *Model) client() sim.SimClient {
	if m == nil {
		return nil
	}
	if m.Client == nil && m.Engine != nil {
		m.Client = sim.NewInProcessClient(m.Engine)
	} else if ic, ok := m.Client.(*sim.InProcessClient); ok && m.Engine != nil && ic.UnderlyingEngine() != m.Engine {
		m.Client = sim.NewInProcessClient(m.Engine)
	}
	return m.Client
}

func (m *Model) stateSummary() wire.ClientStateSummary {
	if c := m.client(); c != nil {
		return c.StateSummary()
	}
	return wire.ClientStateSummary{}
}

func (m *Model) syncUnderlyingEngine() {
	if m == nil {
		return
	}
	if ic, ok := m.Client.(*sim.InProcessClient); ok {
		m.Engine = ic.UnderlyingEngine()
	}
}

// NewModel builds a TUI Model bound to an existing in-process *sim.Engine.
func NewModel(eng *sim.Engine, opts Options) *Model {
	var c sim.SimClient
	if eng != nil {
		c = sim.NewInProcessClient(eng)
	}
	m := NewModelWithClient(c, opts)
	m.Engine = eng
	return m
}

// NewModelWithClient builds a TUI Model communicating strictly over the SimClient interface.
func NewModelWithClient(c sim.SimClient, opts Options) *Model {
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
	var initState wire.ClientStateSummary
	if c != nil {
		initState = c.StateSummary()
	}
	seed := opts.Seed
	if seed == 0 && initState.HasState {
		seed = initState.Seed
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
	birthReg := normalizeTUIBirthRegion(opts.DefaultBirthRegion)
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
		Client:                  c,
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
		AutoInvestMode:          kit.ClampInt(opts.AutoInvestMode, 0, 4),
		AutoInvestBasis:         apCfg.AutoInvestBasis,
		AutoInvestPct:           apCfg.AutoInvestPct,
		AutoInvestReserveMonths: apCfg.AutoInvestReserveMonths,
		TravelStyleIdx:          1,
		LaunchMode:              sim.LaunchModeRandomBirth,
		LaunchBirthRegion:       birthReg,
		LaunchBirthEra:          sim.BirthEra2026,
		LaunchPresetIdx:         -1,
		LaunchIronman:           opts.DefaultIronman,
		LaunchQuickStart:        opts.DefaultQuickStart,
		LaunchScenarioID:        opts.InitialScenarioID,
		PackDirs:                opts.PackDirs,
		EnabledPackIDs:          opts.EnabledPackIDs,
		ActiveTab:               TabDesk,
		ActiveTimelineID:        "main",
		TimelineStore:           opts.TimelineStore,
		snapCache:               newSnapshotCache(defaultSnapshotCacheMaxBytes),
		viewCache:               newTuiViewCache(),
		SeenOppIDs:              make(map[string]bool),
		CredTab:                 1,
		PaneScroll:              make(map[string]int),
		paneMaxOffsets:          make(map[string]int),
		StatusMsg:               opts.ConfigWarning,
	}
	m.syncUnderlyingEngine()
	m.initUIKit()
	if opts.ConfigPath != "" {
		if loadedCfg, _, err := config.Load(opts.ConfigPath); err == nil && len(loadedCfg.CharacterPresets) > 0 {
			m.LaunchPresets = loadedCfg.CharacterPresets
		}
	}
	if opts.StartOnFork || (c != nil && initState.ActiveActorID == 0) {
		m.openModal("launch_fork")
	}
	if opts.ConfigWarning != "" {
		m.ActiveToast = Toast{Text: opts.ConfigWarning, Level: ToastWarning}
	}
	if c != nil {
		c.SetDisplayCurrency(m.DisplayCurrency)
		c.SetMeasurementUnits(m.MeasurementUnits)
		if initState.HasState && initState.StorytellerPreset == "" {
			c.SetStorytellerPreset(m.StorytellerPreset)
		}
		if initState.HasState && initState.ActiveActorID != 0 {
			if m.AutopilotDefault {
				m.applyAutopilotDefaultsToActor()
			}
			m.applyPronounPolicyToActor(m.PronounPolicy)
		}
		for _, o := range initState.Opportunities {
			m.SeenOppIDs[o.ID] = true
		}
		m.initRootTimelineBranch()
	}
	return m
}

// formatMoney formats a monetary amount in minor units using the active global DisplayCurrency.
func (m *Model) formatMoney(minor kernel.Amount, sourceCcy kernel.ResourceID) string {
	if m.client() != nil {
		return m.client().FormatDisplayMoney(minor, sourceCcy)
	}
	return sim.FormatHumanMoney(minor, "$")
}

// OpenLifeReview opens the styled native TUI Life Dossier modal.
func (m *Model) OpenLifeReview() {
	m.LifeReviewScroll = 0
	m.openModal("life_review")
}

func (m *Model) pauseForModal() {
	if m.Playing {
		m.Playing = false
		m.ResumeAfterModal = true
	}
}
