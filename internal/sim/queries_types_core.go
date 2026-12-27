package sim

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// HUDView is the top-bar projection consumed by TUI/Web/Godot clients.
type HUDView struct {
	FullName                   string
	Nationality                string
	LifeStage                  string
	LifeStageText              string
	Date                       string
	Tick                       kernel.Tick
	AgeYears                   int
	CityName                   string
	CountryISO3                string
	CountryName                string
	Cadence                    string
	FocusKey                   string
	FocusText                  string
	Health                     float64
	Stress                     float64
	Education                  float64
	Reputation                 float64
	BandwidthUsed              int
	BandwidthCap               int
	ChronicBurnout             bool
	Bankrupt                   bool
	EmergencyHousing           bool
	WelfareActive              bool
	WelfareProgramText         string
	Alive                      bool
	CashLocal                  kernel.Amount
	CashSymbol                 string
	CashCurrency               kernel.ResourceID
	NetWorthUSD                kernel.Amount
	MonthlyDebtUSD             kernel.Amount
	MonthlyIncomeLocal         kernel.Amount
	MonthlyPassiveIncomeLocal  kernel.Amount
	MonthlyTaxLocal            kernel.Amount
	MonthlyPensionContribLocal kernel.Amount
	StatePensionText           string
	RetirementBalanceText      string
	HasRetirementInfo          bool
	MonthlyRentLocal           kernel.Amount
	MonthlyLivingLocal         kernel.Amount
	HousingMode                string
	HousingModeText            string
	HousingTier                string
	HousingTierText            string
	OvercrowdedSlots           int
	PendingInterrupts          int
	ActiveTimelineName         string
	Mode                       string
	IronmanMode                bool
	ScenarioID                 string
	ScenarioTitle              string
	ScenarioStatus             string
	ScenarioMedal              string
	LegalStatus                string
	ComplianceRisk             float64
	OffshoreBalanceUSD         kernel.Amount
	IncarceratedUntilTick      kernel.Tick
	IllicitHeat                float64
	DirtyProceedsUSD           kernel.Amount
	UnderworldRep              float64
	ParoleMonthsLeft           int
	ActiveConvictions          int
	RacketActive               bool
	SyndicateRank              int
	SyndicateRankText          string
	InWitnessProtection        bool
	WiretapPct                 int
	CivicRung                  int
	CivicTitleText             string
	CivicApproval              float64
	CivicCampaignActive        bool
	CivicSalaryLocal           kernel.Amount
	BioAgeOffsetYears          float64
	AutopilotEnabled           bool
	AutopilotPreset            string
	AutopilotMilestones        modern.MilestoneGuardrails
	BirthRegistered            bool
	StatelessCohortID          string
	SocialStratum              string
	TraditionalLivelihoodID    string
	ActiveWarKind              string
	PM25AnnualUgM3             float64
	PowerOutageMonthlyAvg      float64
	WASHSafeWaterPct           float64
	AutopilotPausedReasonKey   string
	AutopilotPausedNote        string
	ActiveDisasterKind         string
	ActiveDisasterMonthsLeft   int
	ClimateTPSMonthsLeft       int
	ClimateTPSOriginISO3       string
	OwnSecretsCount            int
	LeverageCount              int
	ExposureRiskBand           string
	ActiveCovertOps            int
}

// OpportunityChoiceRow describes one selectable choice inside the multi-option Opportunity Dialog.
type OpportunityChoiceRow struct {
	ID         string
	Label      string
	Summary    string
	Affordable bool
}

// OpportunityRow is one rendered desk opportunity card with multi-option decision choices.
type OpportunityRow struct {
	ID            string
	Kind          string
	KindLabel     string
	Category      string
	CategoryLabel string
	Tier          string
	TierLabel     string
	Title         string
	Detail        string
	PriceText     string
	Pinned        bool
	ExpiresIn     kernel.Tick
	Locked        bool
	Choices       []OpportunityChoiceRow
}

// ChronicleRow is one localized chronicle feed line with unified classification metadata (UP-56).
type ChronicleRow struct {
	Tick       kernel.Tick
	Date       string
	Category   string
	Tone       string
	Text       string
	Cause      string
	Scope      string          `json:"scope,omitempty"`
	Sentiment  string          `json:"sentiment,omitempty"`
	Importance string          `json:"importance,omitempty"`
	Domain     string          `json:"domain,omitempty"`
	WorldNews  bool            `json:"world_news,omitempty"`
	CountryID  kernel.EntityID `json:"country_id,omitempty"`
}

// PetRow projects one active companion animal for Desk & Drawer views.
type PetRow struct {
	ID               string
	Species          string
	SpeciesText      string
	Name             string
	Origin           string
	OriginText       string
	AgeMonths        int
	Health           float64
	ShortfallMonths  int
	TrainingSkill    float64
	TherapyCertified bool
	ShowAwards       int
}

// TravelDestinationRow projects one global tourism destination and current visa/passport status.
type TravelDestinationRow struct {
	ISO3          string
	CountryName   string
	Currency      kernel.ResourceID
	VisaRequired  bool
	IsDomestic    bool
	Visited       bool
	BaseCostLocal kernel.Amount
	BaseCostText  string
}

// HabitRow projects one active or recovering habit/substance track.
type HabitRow struct {
	Kind        string
	KindText    string
	Stage       string
	StageText   string
	MonthsSober int
	Withdrawal  int
	MedAssisted bool
	RehabBoost  bool
}

// YouthConductView projects secondary truancy and peer-influence metrics.
type YouthConductView struct {
	TruancyScore        float64
	BadCompanyLevel     int
	DelinquencyCount    int
	DisciplinaryStrikes int
}

// HealthSummaryView projects active health, biological age, leave, sabbatical, habits, and pet telemetry.
type HealthSummaryView struct {
	HealthcareRegimeText    string
	PaidSickTierText        string
	EffectiveBioAge         float64
	HasAcute                bool
	AcuteText               string
	AcuteMonthsLeft         int
	HasInjury               bool
	InjuryText              string
	InjuryMonthsLeft        int
	ChronicsText            []string
	TherapyActive           bool
	TherapyStreakMonths     int
	PsychMedActive          bool
	PsychMedStreakMonths    int
	SocialIsolationMonths   int
	MentalHealthHints       []string
	ScreeningDamperMonths   int
	OnSabbatical            bool
	SabbaticalMonthsLeft    int
	OnMedicalLeave          bool
	MedicalLeaveMonthsLeft  int
	MedicalLeavePayPct      int
	OnParentalLeave         bool
	ParentalLeaveMonthsLeft int
	ParentalLeavePayPct     int
	AcquiredMobilityLimit   bool
	ParentCareMode          string
	ParentCareText          string
	VisitedISO3s            []string
	TripsTaken              int
	Pets                    []PetRow
	Habits                  []HabitRow
	YouthConduct            YouthConductView
	InRehab                 bool
	RehabMonthsLeft         int
}

// HobbySummaryRow projects a single active or archived hobby record for TUI Desk/Drawer panels.
type HobbySummaryRow struct {
	Discipline     string
	DisciplineText string
	Domain         string
	DomainText     string
	Tier           string
	TierText       string
	Skill          float64
	Active         bool
	BandwidthCost  int
	MonthsActive   int
	AwardsCount    int
	InjuryPaused   bool
}

// HobbiesSummaryView aggregates active/archived hobbies, published works, medals, scholarships, and creative royalties.
type HobbiesSummaryView struct {
	Active                      []HobbySummaryRow
	Archived                    []HobbySummaryRow
	PublishedWorks              int
	CompetitionMedals           int
	ScholarshipPct              int
	ProAthletePeakRung          int
	MonthlyCreativeRoyaltyLocal kernel.Amount
	MonthlyCreativeRoyaltyText  string
}

// DeskView projects View 1 (Life): Opportunities, personal Life Story, and separate World News.
type DeskView struct {
	Opportunities []OpportunityRow
	Chronicle     []ChronicleRow
	WorldNews     []ChronicleRow
	LockedByIntr  bool
	Health        HealthSummaryView
	Hobbies       HobbiesSummaryView
}

// EquityRow projects one sector equity with 24-tick price history for sparklines.
type EquityRow struct {
	MarketID                kernel.EntityID
	Name                    string
	SectorID                string
	CountryISO3             string
	Currency                kernel.ResourceID
	Symbol                  string
	Price                   kernel.Amount
	PrevPrice               kernel.Amount
	DeltaPct                float64
	History                 []kernel.Amount
	OwnedMillis             int64
	QuarterlyDividend       kernel.Amount
	Beta                    float64
	Volatility              float64
	DividendYieldPct        float64
	PE                      float64
	RateSensitivity         float64
	MarketDepthUSD          kernel.Amount
	IsCompanyListing        bool
	Ticker                  string
	AssetClass              string
	AssetClassText          string
	FounderLockupLeft       int
	LastEarningsSurpriseBps int64
	CostBasisLocal          kernel.Amount
	UnrealizedPnLLocal      kernel.Amount
	UnrealizedPnLPct        float64
	FrozenByCountryID       kernel.EntityID
}

// DepositRow projects one owned fixed-term certificate of deposit (CD).
type DepositRow struct {
	DepositID       kernel.EntityID
	CountryID       kernel.EntityID
	CountryName     string
	ISO3            string
	Currency        kernel.ResourceID
	Symbol          string
	Principal       kernel.Amount
	AccruedInterest kernel.Amount
	AnnualRate      float64
	TenorMonths     int
	MaturityTick    kernel.Tick
	EarlyPenaltyBps int64
}

// CDQuoteRow projects live annualized APY and early-break penalty for a CD tenor.
type CDQuoteRow struct {
	TenorMonths     int
	AnnualRate      float64
	EarlyPenaltyPct float64
}

// BondRow projects one sovereign bond issuer and current actor holding.
type BondRow struct {
	CountryID           kernel.EntityID
	CountryName         string
	ISO3                string
	Currency            kernel.ResourceID
	Symbol              string
	PolicyRate          float64
	LiveYield1Y         float64
	LiveYield5Y         float64
	LiveYield10Y        float64
	OwnedPrincipal      kernel.Amount
	OwnedMarketValue    kernel.Amount
	CouponRate          float64
	TenorMonths         int
	MaturityTick        kernel.Tick
	MoratoriumUntilTick kernel.Tick
	HaircutCount        int
	BondEntityID        kernel.EntityID
}

// DebtRow projects one active recurring debt outflow contract.
type DebtRow struct {
	ContractID   kernel.ContractID
	Kind         string
	KindLabel    string
	MonthlyAmt   kernel.Amount
	Arrears      kernel.Amount
	Currency     kernel.ResourceID
	Symbol       string
	MissedStreak int
}

// AngelOfferDTO projects one quarterly rotating startup angel investment offer.
type AngelOfferDTO struct {
	Slot           int
	DealName       string
	SectorID       string
	SectorText     string
	MaturityMonths int
	MinTicketLocal kernel.Amount
	MinTicketText  string
	MaxTicketLocal kernel.Amount
	MaxTicketText  string
	MinTicketUSD   kernel.Amount
	MaxTicketUSD   kernel.Amount
	TechWaveBonus  float64
	InvestorEdge   float64
}

// LPFundOfferDTO projects one semi-annual institutional VC growth or PE buyout fund offering.
type LPFundOfferDTO struct {
	Slot           int
	FundName       string
	Strategy       string
	StrategyText   string
	SectorID       string
	SectorText     string
	LockupMonths   int
	MinCommitLocal kernel.Amount
	MinCommitText  string
	MaxCommitLocal kernel.Amount
	MaxCommitText  string
	MinCommitUSD   kernel.Amount
	MaxCommitUSD   kernel.Amount
	InitialCallPct int
	TechWaveBonus  float64
}

// AngelHoldingDTO projects an active or settled angel startup position.
type AngelHoldingDTO struct {
	ID            string
	DealName      string
	SectorID      string
	SectorText    string
	Currency      kernel.ResourceID
	InvestedLocal kernel.Amount
	InvestedText  string
	PayoutText    string
	Status        string
	StatusText    string
	MonthsLeft    int
	ExitMultiple  float64
}

// LPFundHoldingDTO projects an active or matured VC/PE LP commitment.
type LPFundHoldingDTO struct {
	ID                 string
	FundName           string
	Strategy           string
	StrategyText       string
	SectorID           string
	Currency           kernel.ResourceID
	CommittedText      string
	CalledText         string
	NAVText            string
	DistributedText    string
	Status             string
	StatusText         string
	MonthsLeft         int
	RemainingCalls     int
	DilutionPenaltyPct float64
}

// MarketsView projects Tab 2 (Markets & Assets/Debt).
type MarketsView struct {
	Equities                    []EquityRow
	Bonds                       []BondRow
	Debts                       []DebtRow
	Deposits                    []DepositRow
	CDQuotes                    []CDQuoteRow
	OffshoreBalanceUSD          kernel.Amount
	OffshoreAnnualRate          float64
	OffshorePrivateBankEligible bool
	AngelOffers                 []AngelOfferDTO
	LPOffers                    []LPFundOfferDTO
	ActiveAngels                []AngelHoldingDTO
	ActiveLPs                   []LPFundHoldingDTO
	AngelAccredited             bool
	LPQualified                 bool
	InvestorContactCount        int
	YTDRealizedPnLLocal         kernel.Amount
	YTDRealizedGainLocal        kernel.Amount
	YTDRealizedLossLocal        kernel.Amount
	TaxYear                     int
	WashSaleLocksCount          int
	LossCarryforwardLocal       kernel.Amount
	FamilyOfficeID              kernel.EntityID
}

// CareerOptionRow projects a pack career role for the Career tab with human-readable grade, branch, salary, and gating.
type CareerOptionRow struct {
	DefID              string
	Name               string
	SectorID           string
	SectorText         string
	TrackID            string
	TrackText          string
	Branch             string
	GradeKey           string
	GradeBadge         string
	Rung               int
	RequiredDegree     string
	RequiredDegreeText string
	MinEducation       float64
	WageMult           float64
	EstSalaryText      string
	BandwidthCost      int
	WorkloadText       string
	RemoteTier         string
	RemoteText         string
	MobilityBlocked    bool
	DegreeBlocked      bool
	MajorBlocked       bool
	LicenseBlocked     bool
	CivicOfficeBlocked bool
	GateReason         string
	MatchBadge         string
	ExpOddsDelta       float64
}

// ResumeTrackRow projects one career-track work history entry for the Career tab, Drawer, and Dossier.
type ResumeTrackRow struct {
	TrackID        string
	TrackText      string
	TotalMonths    int
	DurationText   string
	PeakRung       int
	EffectiveRung  int
	PeakBranch     string
	PeakGradeBadge string
	PeakGradeText  string
	PeakRoleName   string
	GapMonths      int
	IsStale        bool
}

// OwnedItemRow projects an owned durable item instance or active subscription.
type OwnedItemRow struct {
	EntityID             kernel.EntityID
	DefID                string
	Name                 string
	Category             string
	CategoryText         string
	Surface              string
	StoreAisle           string
	Slot                 string
	PriceText            string
	ResaleLocal          kernel.Amount
	ResaleText           string
	DepreciationPct      float64
	AppreciationPerMonth float64
	AppreciationPct      float64
	UpkeepText           string
	BonusesText          string
	UpkeepLapsed         bool
	SubscribedMonths     int
	CountryISO3          string
	IsHeirloom           bool
	HeirloomOriginName   string
	HeirloomGenCount     int
}

// PropertyRow projects an owned residential, vacation, multifamily, land, or commercial property.
type PropertyRow struct {
	EntityID               kernel.EntityID
	Name                   string
	CityName               string
	CountryISO3            string
	CountryName            string
	IsForeign              bool
	ValueText              string
	FloorAreaText          string
	IsPrimary              bool
	UseMode                string
	UseModeText            string
	ManagedByAgency        bool
	PropertyClass          string
	PropertyClassText      string
	PropertyTier           string
	PropertyTierText       string
	IsCommercial           bool
	Condition              float64
	RenovationLevel        int
	PendingRenovationLevel int
	RenovationMonthsLeft   int
	RentAskMult            float64
	VacantMonths           int
	TenantEvictionActive   bool
	DistressedPurchase     bool
	RezonedBonusPct        int
	CoOwnerID              kernel.EntityID
	CoOwnerName            string
	CoOwnerSharePct        float64
	JointMortgage          bool
	TotalUnits             int
	OccupiedUnits          int
	GoldenVisaAsset        bool
	OccupiedByBusinessID   kernel.EntityID
	OccupiedByBizName      string
	LoanEntityID           kernel.EntityID
	LoanRemainingLocal     kernel.Amount
	LoanRemainingText      string
	CapacityHeadcount      int
	Currency               kernel.ResourceID
}

// LoanRow projects an active KindLoan obligation or reusable credit line.
type LoanRow struct {
	LoanID              kernel.EntityID
	ContractID          kernel.ContractID
	LoanKind            string
	LoanKindText        string
	RateType            string
	RateTypeText        string
	CollateralEntityID  kernel.EntityID
	CollateralName      string
	Currency            kernel.ResourceID
	OriginalPrincipal   kernel.Amount
	RemainingPrincipal  kernel.Amount
	RemainingText       string
	CreditLimit         kernel.Amount
	CreditLimitText     string
	MonthlyPaymentLocal kernel.Amount
	MonthlyPaymentText  string
	AnnualRate          float64
	PMISpread           float64
	RemainingMonths     int
	CanRefinance        bool
	RefiBlockReason     string
	MarginCallCount     int
}

// HousingTierOption describes one selectable residential rental tier for HousingModal.
type HousingTierOption struct {
	Tier             string
	TierText         string
	MonthlyRentLocal kernel.Amount
	MonthlyRentText  string
	DepositLocal     kernel.Amount
	DepositText      string
	AdultCap         int
	ChildCap         int
	AreaSqm          int
}

// HousingSummaryView projects current housing status, lease lock, credit limit context, and switch tiers.
type HousingSummaryView struct {
	Mode                   string
	ModeText               string
	Tier                   string
	TierText               string
	HasLivingLocalParent   bool
	HasOwnedLocalHome      bool
	ActiveLease            bool
	LeaseLockMonthsLeft    int
	EarlyBreakFeeText      string
	DepositHeldText        string
	CurrentRentText        string
	OvercrowdedSlots       int
	EmergencyHousingMonths int
	WelfareTierText        string
	WelfareProgramText     string
	WelfareMonthsLeft      int
	CanApplyBasicAid       bool
	CanFamilyShelter       bool
	Currency               kernel.ResourceID
	Options                []HousingTierOption
}

// MortgagePresetRow projects one on-demand residential mortgage down-payment tier (20%/30%/50%).
type MortgagePresetRow struct {
	DownPct             int
	DownPaymentLocal    kernel.Amount
	MonthlyPaymentLocal kernel.Amount
	DownPaymentText     string
	MonthlyPaymentText  string
	Preview             wire.ActionPreviewDTO
}

// HomeMortgageQuoteView projects deterministic on-demand market home, foreign, multifamily, land, or CRE purchase terms.
type HomeMortgageQuoteView struct {
	CityID               kernel.EntityID
	TargetCityDefID      string
	CityName             string
	TargetISO3           string
	CountryName          string
	Currency             kernel.ResourceID
	PurchasePriceLocal   kernel.Amount
	PurchasePriceText    string
	EstMonthlyRentLocal  kernel.Amount
	EstMonthlyRentText   string
	FloorAreaSqm         float64
	FloorAreaText        string
	UnitsCount           int
	AnnualRate           float64
	TermMonths           int
	DefaultIsPrimary     bool
	UseMode              string
	UseModeText          string
	CreditScore          float64
	PropertyClass        string
	PropertyTier         string
	RateType             string
	PMISpread            float64
	CashPurchaseText     string
	IsForeignBuyer       bool
	StampDutyBps         int64
	StampDutyLocal       kernel.Amount
	StampDutyText        string
	NonResidentMaxLTVPct int
	GoldenVisaREEligible bool
	GoldenVisaMinText    string
	JointWithSpouse      bool
	SpouseEligible       bool
	Distressed           bool
	DistressedAllowed    bool
	Presets              []MortgagePresetRow
}

// RealEstateCityOption represents one domestic or global target city available in MortgageModal.
type RealEstateCityOption struct {
	CityID        kernel.EntityID
	CityDefID     string
	CityName      string
	CountryISO3   string
	CountryName   string
	Currency      kernel.ResourceID
	IsLocal       bool
	IsForeign     bool
	StampDutyPct  float64
	MaxLTVPct     int
	GoldenVisaRE  bool
	PropertyIndex float64
}

// CatalogItemRow projects one purchasable shop item, credential exam, or subscription policy.
type CatalogItemRow struct {
	DefID                string
	Name                 string
	Category             string
	CategoryText         string
	Surface              string
	StoreAisle           string
	Slot                 string
	PriceLocal           kernel.Amount
	UpkeepLocal          kernel.Amount
	PriceText            string
	UpkeepText           string
	BonusesText          string
	DepreciationPerMonth float64
	AppreciationPerMonth float64
	AlreadyOwned         bool
	MinAge               int
	EligibilityBlocked   bool
	EligibilityReason    string
	ExamOdds             float64
	CooldownMonths       int
	NeedsRecert          bool
	RecertFeePct         int
	RecertFeeText        string
	ValidInCurrentISO    bool
	Relevant             bool
	NonResellable        bool
	SubscriptionActive   bool
	CanAutoFinance       bool
}

// ItemsView projects Surface 1 (Consumer Store & Owned Gear) plus Real Estate and active Plans summary.
type ItemsView struct {
	CashLocal               kernel.Amount
	CashSymbol              string
	CashCurrency            kernel.ResourceID
	HomeQuote               *HomeMortgageQuoteView
	OwnedItems              []OwnedItemRow
	OwnedProperties         []PropertyRow
	Catalog                 []CatalogItemRow
	ActivePlansCount        int
	ActivePlansMonthlyLocal kernel.Amount
	ActivePlansMonthlyText  string
}

// CredentialsView projects Surface 2 (Statutory Board Licenses & Industry Certifications).
type CredentialsView struct {
	CashLocal        kernel.Amount
	CashSymbol       string
	CashCurrency     kernel.ResourceID
	CountryISO3      string
	ShowAll          bool
	HiddenCount      int
	OwnedCredentials []OwnedItemRow
	Licenses         []CatalogItemRow
	Certifications   []CatalogItemRow
}

// SubscriptionsView projects Surface 3 (Recurring Plans & Insurance Policies).
type SubscriptionsView struct {
	CashLocal            kernel.Amount
	CashSymbol           string
	CashCurrency         kernel.ResourceID
	CountryISO3          string
	HealthcareRegime     string
	HealthcareRegimeText string
	ActivePlans          []OwnedItemRow
	Catalog              []CatalogItemRow
	TotalMonthlyLocal    kernel.Amount
	TotalMonthlyText     string
}

// CharacterView projects the Character Profile Frame, Budget, Career, Journal History, and Items.
