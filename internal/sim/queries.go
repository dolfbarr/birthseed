package sim

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"worldline/internal/domain/modern"
	"worldline/internal/i18n"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
	"worldline/internal/statsdb"
	"worldline/internal/systems/household"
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
	AutopilotPausedReasonKey   string
	AutopilotPausedNote        string
	ActiveDisasterKind         string
	ActiveDisasterMonthsLeft   int
	ClimateTPSMonthsLeft       int
	ClimateTPSOriginISO3       string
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

// ChronicleRow is one localized chronicle feed line with sentiment Tone ("good", "bad", or "").
type ChronicleRow struct {
	Tick     kernel.Tick
	Date     string
	Category string
	Tone     string
	Text     string
	Cause    string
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

// HealthSummaryView projects active WHO health, biological age, leave, sabbatical, habits, and pet telemetry.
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
}

// CareerOptionRow projects a pack career role for the Career tab with human-readable grade, branch, salary, and gating.
type CareerOptionRow struct {
	DefID              string
	Name               string
	SectorID           string
	SectorText         string
	TrackID            string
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
	EligibilityBlocked   bool
	EligibilityReason    string
	ExamOdds             float64
	CooldownMonths       int
	NeedsRecert          bool
	RecertFeePct         int
	RecertFeeText        string
	ValidInCurrentISO    bool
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
type CharacterView struct {
	FullName                   string
	Nationality                string
	BioSexLabel                string
	GenderLabel                string
	OrientationLabel           string
	TransitionLabel            string
	HeritageInline             string
	HeritageFull               string
	ReligionLabel              string
	ReligiosityLabel           string
	UpbringingReligionLabel    string
	BeliefSummary              string
	CongregationSummary        string
	ChurchTaxActive            bool
	ChurchTaxNotice            string
	BirthCityName              string
	BirthOriginText            string
	ResidenceCityName          string
	ResidenceCountryName       string
	BackgroundText             string
	FamilyWealthClass          string
	FamilyWealthClassText      string
	TrustFundLockedUSD         kernel.Amount
	TrustFundUnlockAge         int
	TrustFundRevealed          bool
	ActiveSideHustle           string
	ActiveSideHustleText       string
	SideHustleMonths           int
	CanIncorporateSideHustle   bool
	ChildCareTier              string
	ChildCareTierText          string
	ParentCareMode             string
	ParentCareText             string
	VisitedISO3s               []string
	TripsTaken                 int
	DynastyGeneration          int
	DynastySurname             string
	HeirloomCount              int
	AncestorsCount             int
	TaxRetainerActive          bool
	ActiveCivilCasesCount      int
	BucketCompletedCount       int
	BucketTotalCount           int
	LifeStage                  string
	LifeStageText              string
	AgeYears                   int
	TraitsText                 []string
	EarnedTraits               []string
	EarnedTraitsText           []string
	RevealedCongenitalText     []string
	EduSoftCap                 float64
	AboveEduSoftCap            bool
	SocialSoftCap              float64
	AboveSocialSoftCap         bool
	Innate                     modern.InnateAttributes
	IsSandbox                  bool
	SchoolStatus               string
	SchoolStatusText           string
	SecondaryTrackText         string
	EnrolledDegree             string
	EnrolledDegreeText         string
	EnrolledMajorText          string
	EnrolledSpecText           string
	EnrolledMinorText          string
	DegreeMonthsLeft           int
	PublicationsCount          int
	PatentsCount               int
	UnlaunchedPatentID         string
	MonthlyRoyaltyLocal        kernel.Amount
	MonthlyRoyaltyText         string
	HasScholarshipVoucher      bool
	Degrees                    []string
	DegreesText                []string
	ResidenceCountryISO3       string
	CurrentRung                int
	RoleBranch                 string
	RoleBranchText             string
	RoleGradeText              string
	RoleBadge                  string
	JobSearchActive            bool
	NotSeekingJob              bool
	JobSearchTargetTrack       string
	JobSearchTargetTrackText   string
	JobSearchTargetBranch      string
	JobSearchFilterHint        string
	CandidateTracks            []string
	ActiveInterviewStage       string
	ActiveInterviewRole        string
	SeveranceMonthsLeft        int
	SeveranceMonthlyText       string
	OwnedBusinessCount         int
	Resume                     []ResumeTrackRow
	TotalWorkMonths            int
	Education                  float64
	Reputation                 float64
	CreditScore                float64
	LifestyleTier              string
	LifestyleText              string
	ResidencyMonths            int
	ResidencyText              string
	TaxResidencyCountry        string
	BankruptUntilTick          kernel.Tick
	BankruptMonthsLeft         int
	BankruptcyCount            int
	CanFileBankruptcy          bool
	EmergencyHousingMonths     int
	WelfareTierText            string
	WelfareProgramText         string
	WelfareMonthsLeft          int
	WelfareMonthlyText         string
	CanApplyUI                 bool
	CanApplyBasicAid           bool
	CanDayLabor                bool
	CanFamilyShelter           bool
	LegalStatus                string
	LegalStatusText            string
	ComplianceRisk             float64
	OffshoreBalanceUSD         kernel.Amount
	OffshoreJurisdiction       string
	LegalDefenseTier           int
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
	ConscriptionStatus         string
	ConscriptionStatusText     string
	ConscriptionBadge          string
	ConscriptionMonthsLeft     int
	VeteranBadge               string
	CashLocal                  kernel.Amount
	CashSymbol                 string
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
	LeaseLockMonths            int
	OvercrowdedSlots           int
	CreditLineLimitLocal       kernel.Amount
	CreditLineUsedLocal        kernel.Amount
	CreditLineLimitText        string
	CreditLineUsedText         string
	SBLOCLoanID                kernel.EntityID
	SBLOCCollateralLocal       kernel.Amount
	SBLOCCollateralText        string
	SBLOCLimitLocal            kernel.Amount
	SBLOCLimitText             string
	SBLOCUsedLocal             kernel.Amount
	SBLOCUsedText              string
	SBLOCLTVPct                float64
	SBLOCAnnualRate            float64
	SBLOCMarginCallCount       int
	FoundationActive           bool
	FoundationFocus            string
	FoundationFocusLabel       string
	FoundationCorpusLocal      kernel.Amount
	FoundationCorpusText       string
	FoundationGrantsPaidText   string
	TotalCharityDonatedText    string
	ActiveAngelCount           int
	ActiveLPCount              int
	HasPhilanthropistTrait     bool
	ActiveLoans                []LoanRow
	Employed                   bool
	Retired                    bool
	Incarcerated               bool
	FinanciallyIndependent     bool
	FinancialHardship          bool
	CampaignCooldownMonths     int
	EmployerName               string
	RoleName                   string
	RemoteTierText             string
	SalaryText                 string
	TenureMonths               int
	TenureText                 string
	UnionActive                bool
	UnionSectorID              string
	UnionSectorLabel           string
	UnionDuesLocal             kernel.Amount
	UnionDuesText              string
	COLAGapPct                 float64
	COLACooldownMonths         int
	COLAAvailable              bool
	Careers                    []CareerOptionRow
	OwnedItems                 []OwnedItemRow
	JournalHistory             []modern.JournalPoint
	Health                     HealthSummaryView
	Hobbies                    HobbiesSummaryView
}

// CountryRow projects one macro economy row for Tab 6 (World).
type CountryRow struct {
	CountryID          kernel.EntityID
	ISO3               string
	Name               string
	Currency           kernel.ResourceID
	Symbol             string
	GDPGrowth          float64
	Inflation          float64
	PolicyRate         float64
	Unemployment       float64
	FXRate             float64
	Epoch              int
	RulingCoalition    string
	CoalitionText      string
	CivicTrack         string
	CivicTrackText     string
	NextElectionTick   kernel.Tick
	CapitalControlRate float64
	IncomeTaxRate      float64
	CapGainsTaxRate    float64
}

// CityRow projects one city row for relocation on Tab 6 (World).
type CityRow struct {
	CityID                   kernel.EntityID
	DefID                    string
	Name                     string
	CountryISO3              string
	Currency                 kernel.ResourceID
	Symbol                   string
	Population               int64
	MedianWage               kernel.Amount
	COLMult                  float64
	COLDeltaPct              float64
	PropertyIndex            float64
	RentIndex                float64
	IsCurrent                bool
	DistanceKm               float64
	DistanceText             string
	MoveCostLocal            kernel.Amount
	MoveCostText             string
	VisaFeeLocal             kernel.Amount
	VisaFeeText              string
	EstExitTaxLocal          kernel.Amount
	EstExitTaxCcy            kernel.ResourceID
	EstExitTaxText           string
	TotalUpfrontLocal        kernel.Amount
	TotalUpfrontText         string
	VisaStatus               string
	VisaStatusText           string
	BlocName                 string
	BestVisaKind             string
	BestVisaText             string
	HostLangID               string
	HostLangName             string
	HostLangFluency          float64
	HostLangCEFR             string
	CanAffordUpfront         bool
	EligibleNow              bool
	BlockReason              string
	IsMNCHub                 bool
	CanRequestICT            bool
	ICTBlockReason           string
	ForeignStampDutyPct      float64
	NonResidentMaxLTVPct     int
	GoldenVisaREEligible     bool
	SeismicAnnualProb        float64
	CycloneAnnualProb        float64
	FloodAnnualProb          float64
	DroughtHeatAnnualProb    float64
	CoastalTsunamiRisk       bool
	BuildingCodeResilience   float64
	ActiveDisasterKind       string
	ActiveDisasterMonthsLeft int
}

// ActiveShockRow projects one live macro shock regime on Tab 6 (World).
type ActiveShockRow struct {
	Kind            string
	Title           string
	RemainingMonths int
	Severity        float64
	Global          bool
	CountryISO3     string
}

// WorldView projects Global Economies, Cities, and Global Macro Chronicle.
type WorldView struct {
	Countries       []CountryRow
	Cities          []CityRow
	WorldChronicle  []ChronicleRow
	ActiveShocks    []ActiveShockRow
	CreditSpreadAdd float64
}

// CompatFactorView projects one itemized compatibility contribution.
type CompatFactorView struct {
	Key       string
	Label     string
	Delta     float64
	DeltaText string
}

// ContactActionHint projects one upfront-evaluated social, dating, or courtship action for a contact.
type ContactActionHint struct {
	Kind           string
	CommandType    string
	Title          string
	BadgeText      string
	Enabled        bool
	DurationMonths int
	Payload        json.RawMessage
}

// DatingProfileView projects the active actor's online dating configuration and status.
type DatingProfileView struct {
	Active             bool
	PausedForExclusive bool
	PlatformStyle      string
	PlatformText       string
	Intent             string
	IntentText         string
	MinAge             int
	MaxAge             int
	SearchRadius       string
	SearchRadiusText   string
	BioPresentation    string
	BioText            string
	BoostActive        bool
	BoostFeeLocal      kernel.Amount
	BoostCurrency      kernel.ResourceID
	BoostFeeText       string
	FilterSharedHobby  bool
	FilterEducation    bool
	FilterFamilyPlans  bool
	ActiveMatchCount   int
	MaxMatchCount      int
	BandwidthCost      int
	Eligible           bool
	BlockReason        string
}

// SocialContactRow projects a family member, social contact, romantic partner, or cohort peer for the Social tab.
type SocialContactRow struct {
	PersonID            kernel.EntityID
	Name                string
	Nationality         string
	Relation            string
	RelationText        string
	Category            string
	CategoryText        string
	Stage               string
	StageText           string
	Origin              string
	OriginText          string
	Gender              string
	GenderText          string
	Orientation         string
	OrientationText     string
	AgeYears            int
	CityName            string
	Strength            float64
	Romance             float64
	Strain              float64
	Compatibility       float64
	CompatUncertainty   float64
	CompatTier          string
	CompatTierText      string
	CompatFactors       []CompatFactorView
	IsRomanticEligible  bool
	IsSameCity          bool
	IsLDR               bool
	VerifiedVideo       bool
	ValuesChecked       bool
	StatedIntent        string
	StatedIntentText    string
	MonthsInStage       int
	MonthsInRomance     int
	CanMarryDirect      bool
	HasPrenup           bool
	InCounseling        bool
	LDRTravelActive     bool
	HasActiveDispute    bool
	DisputeTopic        string
	DisputeTopicText    string
	DisputeSeverity     int
	AlimonyActive       bool
	RelMode             string
	RelModeText         string
	IsSecretAffair      bool
	IsPregnant          bool
	PregnancyMonthsLeft int
	AvailableActions    []ContactActionHint
	NetWorthUSD         kernel.Amount
	IsPeer              bool
	Alive               bool
	Traits              []string
	TraitsText          []string
	SchoolStatusText    string
	ChildSchoolPlan     string
	ChildSchoolPlanText string
	OccupationText      string
	Circle              string
	PinLevel            string
	PinLevelText        string
	ReachTierKey        string
	ReachTierText       string
	Influence           float64
	FavorBalance        float64
	RivalryScore        float64
	FinancesText        string
	ExactFinancesKnown  bool
	HeritageInline      string
	BeliefSummary       string
	DiscreetActive      bool
	IsCivilUnion        bool
	HostLawChip         string
	CoParentName        string
	DeathCauseKey       string
	DeathCauseText      string
	DeathYear           int
}

// SocialView projects living contacts, living cohort peers, online dating status, and deceased Memorial records.
type SocialView struct {
	Contacts                  []SocialContactRow
	Peers                     []SocialContactRow
	Memorial                  []SocialContactRow
	GiftCostLocal             kernel.Amount
	GiftCurrency              kernel.ResourceID
	GiftCostText              string
	CanAffordGift             bool
	DatingProfile             DatingProfileView
	HouseholdFinanceMode      string
	HouseholdFinanceModeText  string
	FinanceSupporterID        kernel.EntityID
	DependentAllowanceFrac    float64
	ActiveDisputes            []modern.DisputeState
	MaritalPropText           string
	DivorceAccess             string
	DivorceAccessText         string
	ContraceptionStance       string
	ContraceptionText         string
	ActorPregnancyMonths      int
	ActorPregnancyFetuses     int
	ActorTryingToConceive     bool
	ActorPrenatalPrepTier     string
	ActiveIVFMonthsLeft       int
	ActiveSurrogacyMonthsLeft int
	ActiveAdoptionMonthsLeft  int
	ParentalLeaveMonthsLeft   int
	ParentalLeavePayPct       int
	HasActiveAffair           bool
	CommittedPartnerCount     int
	CirclePriorities          map[string]string
	CircleBW                  int
	VIPPinBW                  int
	VIPPinCount               int
	CityHubTier               int
	CityHubText               string
	ActiveLetters             []modern.RecommendationLetter
	ActiveInvestorOffer       *modern.InvestorTermVoucher
	Apprenticeship            *modern.ApprenticeshipState
}

// CapTableRowDTO projects one CapTable equity stake for Inspect Drawer & TUI views.
type CapTableRowDTO struct {
	HolderID   kernel.EntityID
	HolderName string
	Role       string
	RoleText   string
	EquityBps  int64
	VestedBps  int64
	BoardSeat  bool
	Active     bool
}

// BusinessRow projects an owned player business for the Businesses tab and Inspect Drawer.
type BusinessRow struct {
	BusinessID             kernel.EntityID
	Name                   string
	SectorID               string
	Archetype              string
	ArchetypeText          string
	LicenseTag             string
	LicenseText            string
	FranchiseRoyaltyBps    int64
	FranchiseNetworkActive bool
	FranchiseNetworkUnits  int
	PricingLocked          bool
	Franchisable           bool
	CanLaunchFranchise     bool
	EstimatedEquityValue   kernel.Amount
	EstimatedOwnerEquity   kernel.Amount
	CityName               string
	Currency               kernel.ResourceID
	Symbol                 string
	Headcount              int
	HasGM                  bool
	PricingLever           float64
	MarketingLever         float64
	ReinvestLever          float64
	Productivity           float64
	MarketShare            float64
	MonthlyRevenue         kernel.Amount
	MonthlyPayroll         kernel.Amount
	DebtPrincipal          kernel.Amount
	RivalReaction          string
	RivalReactionText      string
	RivalReactionUntil     kernel.Tick
	HeirGMID               kernel.EntityID
	HeirGMName             string
	MonthlyPremisesCost    kernel.Amount
	PremisesPropertyID     kernel.EntityID
	PremisesName           string
	UsingOwnCRE            bool
	FounderEquityBps       int64
	FundingStage           string
	FundingStageText       string
	CofounderCount         int
	CofounderNames         []string
	BoardPressure          float64
	HasBoardSeat           bool
	CanRaiseRound          bool
	NextRoundStage         string
	NextRoundText          string
	CanAcquireRival        bool
	CanIPO                 bool
	IPOBlockReason         string
	PositiveEBITDAStreak   int
	Ticker                 string
	CapTable               []CapTableRowDTO
}

// SuccessionHeirRow projects a potential heir or successor for the End-of-Life & Succession screen.
type SuccessionHeirRow struct {
	PersonID     kernel.EntityID
	Name         string
	Nationality  string
	RelationText string
	AgeYears     int
	CityName     string
	NetWorthUSD  kernel.Amount
	Eligible     bool
	IsMinorTrust bool
}

// LifeSummaryView projects the End-of-Life biography, trajectory, and eligible heirs for succession.
type LifeSummaryView struct {
	FullName          string
	Nationality       string
	BirthCityName     string
	FinalCityName     string
	FinalCountryName  string
	AgeYears          int
	Alive             bool
	Retired           bool
	MemorialSubtitle  string
	DeathCauseKey     string
	DeathCauseText    string
	FinalNetWorthUSD  kernel.Amount
	PeakCashUSD       kernel.Amount
	Education         float64
	Reputation        float64
	InheritanceTax    float64
	Heirs             []SuccessionHeirRow
	Milestones        []ChronicleRow
	JournalHistory    []modern.JournalPoint
	DynastyGeneration int
	DynastySurname    string
	HeirloomCount     int
	AncestorsCount    int
	BucketCompleted   int
	BucketTotal       int
	BucketRating      string
	BucketRatingText  string
}

// QueryLifeSummary builds the End-of-Life / Succession biography and ordered list of eligible heirs.
func (e *Engine) QueryLifeSummary(lang string) LifeSummaryView {
	ws := e.State
	v := LifeSummaryView{}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	v.FullName = e.RenderTextRef(lang, actor.NameRef)
	v.Alive = actor.Alive
	v.FinalNetWorthUSD = e.NetWorthUSD(actor.ID)
	v.Education = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	v.Reputation = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)

	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		v.AgeYears = pc.AgeYears
		v.Retired = pc.Retired
		v.DynastyGeneration = modern.EffectiveDynastyGeneration(pc)
		if lang == "ru" {
			v.DynastySurname = pc.DynastySurnameRU
		} else {
			v.DynastySurname = pc.DynastySurnameEN
		}
		v.AncestorsCount = len(pc.DynastyLineage)
		if !actor.Alive {
			causeKey := pc.DeathCauseKey
			if causeKey == "" {
				causeKey = "unknown"
			}
			v.DeathCauseKey = causeKey
			v.DeathCauseText = e.RenderTextRef(lang, kernel.NewTextRef("modern.death_cause."+causeKey, nil))
		}
		v.BucketCompleted, v.BucketTotal = modern.CountBucketProgress(pc.BucketList)
		v.BucketRating = modern.BucketFulfillmentRating(v.BucketCompleted, v.BucketTotal)
		v.BucketRatingText = e.RenderTextRef(lang, kernel.NewTextRef("modern.bucket.rating."+v.BucketRating, nil))
		v.Nationality = e.resolveDisplayNationality(lang, ws, pc)
		if bEnt := ws.Entities.Get(pc.BirthCityID); bEnt != nil {
			v.BirthCityName = e.RenderTextRef(lang, bEnt.NameRef)
		}
		if v.FullName != "" {
			v.MemorialSubtitle = e.formatMemorialSubtitle(lang, actor, pc, v.FullName, v.AgeYears, actor.Alive)
		}
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			v.FinalCityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			v.FinalCountryName = e.RenderTextRef(lang, ctEnt.NameRef)
		}
		if txEnt := ws.Entities.Get(pc.TaxResidencyCountryID); txEnt != nil {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](txEnt, e.Components, modern.CompCountry); hasCC {
				v.InheritanceTax = cc.InheritanceTaxRate
			}
		}
		v.JournalHistory = slices.Clone(pc.JournalHistory)
		for _, pt := range pc.JournalHistory {
			if pt.CashUSD > v.PeakCashUSD {
				v.PeakCashUSD = pt.CashUSD
			}
		}
	}

	// Gather heirs in family priority order: Children -> Spouse -> Peers -> Friends.
	seen := map[kernel.EntityID]bool{actor.ID: true}
	var eligible, ineligible []SuccessionHeirRow
	addHeirs := func(kind string) {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
			otherID := edge.OtherEnd(actor.ID)
			if seen[otherID] {
				continue
			}
			ent := ws.Entities.Get(otherID)
			if ent == nil || ent.Kind != kernel.KindPerson {
				continue
			}
			seen[otherID] = true
			hpc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
			cityName := ""
			if cEnt := ws.Entities.Get(hpc.ResidenceCityID); cEnt != nil {
				cityName = e.RenderTextRef(lang, cEnt.NameRef)
			}
			nat := e.resolveDisplayNationality(lang, ws, hpc)
			relKey := kind
			if hpc.IsPeer && kind == kernel.RelPeer {
				relKey = "peer"
			}
			isMinorChild := !actor.Alive && ent.Alive && hpc.AgeYears < 18 &&
				(kind == kernel.RelChild || kind == kernel.RelGrandchild || kind == kernel.RelNieceNephew)
			row := SuccessionHeirRow{
				PersonID:     otherID,
				Name:         e.RenderTextRef(lang, ent.NameRef),
				Nationality:  nat,
				RelationText: e.RenderTextRef(lang, kernel.NewTextRef("modern.rel."+relKey, nil)),
				AgeYears:     hpc.AgeYears,
				CityName:     cityName,
				NetWorthUSD:  e.NetWorthUSD(otherID),
				Eligible:     ent.Alive && (hpc.AgeYears >= 18 || isMinorChild),
				IsMinorTrust: isMinorChild,
			}
			if row.Eligible {
				eligible = append(eligible, row)
			} else {
				ineligible = append(ineligible, row)
			}
		}
	}
	for _, k := range []string{kernel.RelChild, kernel.RelGrandchild, kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelSibling, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelPeer, kernel.RelFriend} {
		addHeirs(k)
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if itEnt := ws.Entities.Get(edge.To); itEnt != nil && itEnt.Alive && itEnt.Kind == kernel.KindItem {
			if ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, e.Components, modern.CompItem); okIC && ic.IsHeirloom {
				v.HeirloomCount++
			}
		}
	}
	v.Heirs = append(eligible, ineligible...)

	// Gather up to 8 personal biography milestones (newest first), strictly excluding global World News.
	for i := len(ws.Chronicle) - 1; i >= 0 && len(v.Milestones) < 8; i-- {
		entry := ws.Chronicle[i]
		if isWorldNewsEntry(entry) {
			continue
		}
		v.Milestones = append(v.Milestones, ChronicleRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.FormatLang(entry.Tick, lang),
			Category: entry.Category,
			Text:     e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
		})
	}
	return v
}

// StatProvenanceRow projects one active modifier contributor returned by ModifierStack.InspectStat.
type StatProvenanceRow struct {
	SourceText string
	Op         kernel.ModOp
	Value      float64
	ExpiresAt  kernel.Tick
}

// StatInspectionDTO holds base value, effective modified value, and localized modifier breakdown.
type StatInspectionDTO struct {
	StatID    kernel.StatID
	Base      float64
	Effective float64
	Modifiers []StatProvenanceRow
}

// InspectActorStat returns the active actor's stat value and ModifierStack provenance across Global->Country->City->Actor scopes.
func (e *Engine) InspectActorStat(lang string, statID kernel.StatID) StatInspectionDTO {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return StatInspectionDTO{StatID: statID}
	}
	base := actor.BaseStats[statID]
	scopes := []kernel.EntityID{0}
	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		if pc.ResidenceCountryID != 0 {
			scopes = append(scopes, pc.ResidenceCountryID)
		}
		if pc.ResidenceCityID != 0 {
			scopes = append(scopes, pc.ResidenceCityID)
		}
	}
	scopes = append(scopes, actor.ID)

	var minVal, maxVal float64
	hasBounds := false
	if sd, ok := e.Bundle.Stats[statID]; ok && sd.HasBounds {
		minVal = sd.Min
		maxVal = sd.Max
		hasBounds = true
	}
	eff, items := ws.Modifiers.InspectStat(scopes, statID, base, minVal, maxVal, hasBounds)
	rows := make([]StatProvenanceRow, 0, len(items))
	for _, it := range items {
		rows = append(rows, StatProvenanceRow{
			SourceText: e.RenderTextRef(lang, it.Source),
			Op:         it.Op,
			Value:      it.Value,
			ExpiresAt:  it.ExpiresAt,
		})
	}
	return StatInspectionDTO{
		StatID:    statID,
		Base:      base,
		Effective: eff,
		Modifiers: rows,
	}
}

// QuerySocial returns the active actor's categorized social graph, compatibility details, dating state, and 3 cohort peers.
func (e *Engine) QuerySocial(lang string) SocialView {
	ws := e.State
	v := SocialView{}
	if ws.ActiveActorID == 0 {
		return v
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	var actorPC modern.PersonComponent
	var actorCar modern.CareerComponent
	var actorHob modern.HobbiesComponent
	var socProf modern.SocialProfileComponent
	if actor != nil {
		actorPC, _, _ = kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
		modern.EnsurePersonIdentity(ws.Seed, actor.ID, &actorPC)
		actorCar, _, _ = kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		actorHob, _, _ = kernel.GetComponent[modern.HobbiesComponent](actor, e.Components, modern.CompHobbies)
		socProf, _, _ = kernel.GetComponent[modern.SocialProfileComponent](actor, e.Components, modern.CompSocial)
	}
	modern.NormalizeDatingProfile(&socProf.DatingProfile, actorPC.AgeYears)

	seen := make(map[kernel.EntityID]bool)
	appMatchCount := 0
	alimonyTargets := make(map[kernel.EntityID]bool)
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == ws.ActiveActorID && c.Kind == "alimony" {
			alimonyTargets[c.Payee] = true
		}
	}
	addRel := func(rel *kernel.Relation, isPeer bool) {
		otherID := rel.OtherEnd(ws.ActiveActorID)
		if seen[otherID] {
			return
		}
		ent := ws.Entities.Get(otherID)
		if ent == nil || ent.Kind != kernel.KindPerson {
			return
		}
		seen[otherID] = true
		if rel.Kind == kernel.RelAppMatch && ent.Alive {
			appMatchCount++
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
		modern.EnsurePersonIdentity(ws.Seed, otherID, &pc)
		cityName := ""
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			cityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		nat := e.resolveDisplayNationality(lang, ws, pc)
		traitsText := make([]string, 0, len(pc.Traits))
		for _, tr := range pc.Traits {
			traitsText = append(traitsText, e.RenderTextRef(lang, kernel.NewTextRef("modern.trait."+tr, nil)))
		}
		relKind := rel.Kind
		if pc.IsPeer || isPeer {
			relKind = "peer"
		} else if rel.Kind == kernel.RelParent {
			if slices.Contains(rel.Tags, "mother") {
				relKind = "mother"
			} else if slices.Contains(rel.Tags, "father") {
				relKind = "father"
			}
		}
		schoolKey := pc.SchoolStatus
		if schoolKey == "" {
			if pc.AgeYears < 6 {
				schoolKey = modern.SchoolStatusNotYet
			} else if pc.AgeYears < 18 {
				schoolKey = modern.SchoolStatusEnrolled
			} else {
				schoolKey = modern.SchoolStatusCompleted
			}
		}
		childPlan := pc.ChildSchoolPlan
		if childPlan == "" {
			childPlan = modern.ChildSchoolPublic
		}
		tCar, _, _ := kernel.GetComponent[modern.CareerComponent](ent, e.Components, modern.CompCareer)
		tHob, _, _ := kernel.GetComponent[modern.HobbiesComponent](ent, e.Components, modern.CompHobbies)
		occupationText := ""
		if pc.Retired {
			if lang == "ru" {
				occupationText = "На пенсии"
			} else {
				occupationText = "Retired"
			}
		} else if tCar.EmployerID != 0 && tCar.CareerDefID != "" {
			occupationText = e.resolveCareerRoleLabel(lang, tCar.CareerDefID, tCar.SectorID)
		} else {
			switch rel.Kind {
			case kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor, kernel.RelBoss, kernel.RelMentor, kernel.RelProtege, kernel.RelInvestor, kernel.RelClient, kernel.RelServicePro, kernel.RelFixer, kernel.RelSyndicateContact, kernel.RelCorruptOfficial:
				occupationText = e.RenderTextRef(lang, kernel.NewTextRef("modern.rel."+rel.Kind, nil))
			}
		}
		nwUSD := e.NetWorthUSD(otherID)
		exactFin := modern.IsBloodRelativeKind(rel.Kind) || rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner ||
			(rel.Kind == kernel.RelPartner && (modern.RelationStage(rel) == modern.StageCohabiting || modern.RelationStage(rel) == modern.StageCohabitingCommon || modern.RelationStage(rel) == modern.StageEngaged)) ||
			rel.Strength >= 75
		finText := ""
		if exactFin {
			finText = e.FormatDisplayMoney(nwUSD, kernel.ReserveCurrency)
		} else {
			tierKey := "ui.wealth_tier.modest"
			switch {
			case nwUSD >= 200_000_000:
				tierKey = "ui.wealth_tier.wealthy"
			case nwUSD >= 35_000_000:
				tierKey = "ui.wealth_tier.affluent"
			case nwUSD >= 5_000_000:
				tierKey = "ui.wealth_tier.comfortable"
			}
			finText = e.RenderTextRef(lang, kernel.NewTextRef(tierKey, nil))
		}
		pin := modern.PinNormal
		if socProf.ContactPins != nil {
			pin = modern.NormalizePinLevel(socProf.ContactPins[otherID])
		}
		inf := 0.45
		if rel.Meta != nil && rel.Meta[modern.MetaInfluence] > 0 {
			inf = rel.Meta[modern.MetaInfluence]
		}
		reachKey := modern.ReachTierKeyForInfluence(inf)
		favor := 0.0
		rivScore := 0.0
		if rel.Meta != nil {
			favor = rel.Meta[modern.MetaFavor]
			rivScore = rel.Meta[modern.MetaRivalry]
		}

		cat := modern.ClassifyContactCategory(rel, ent.Alive)
		stage := modern.RelationStage(rel)
		stageText := ""
		if stage != "" {
			stageText = e.RenderTextRef(lang, kernel.NewTextRef("modern."+strings.ReplaceAll(stage, ":", "."), nil))
		}
		origin := modern.RelationOrigin(rel)
		originText := ""
		if origin != "" {
			originText = e.RenderTextRef(lang, kernel.NewTextRef("modern.origin."+origin, nil))
		}
		intent := modern.RelationIntent(rel)
		intentText := ""
		if intent != "" {
			intentText = e.RenderTextRef(lang, kernel.NewTextRef("modern.dating.intent."+intent, nil))
		}
		genderText := ""
		if pc.GenderIdentity != "" {
			genderText = e.RenderTextRef(lang, kernel.NewTextRef("modern.gender."+pc.GenderIdentity, nil))
		}
		orientText := ""
		if pc.RomanticOrientation != "" {
			orientText = e.RenderTextRef(lang, kernel.NewTextRef("modern.orient."+pc.RomanticOrientation, nil))
		}

		compRes := modern.ComputeCompatibility(modern.CompatibilityInput{
			Seed: ws.Seed, ActorID: ws.ActiveActorID, TargetID: otherID,
			Actor: actorPC, Target: pc,
			ActorCareer: actorCar, TargetCareer: tCar,
			ActorHobbies: actorHob, TargetHobbies: tHob,
			ActorIntent: socProf.DatingProfile.Intent, TargetIntent: intent,
			CurrentTick: ws.Clock.Tick,
		})
		compatScore := compRes.Score
		if rel.Meta[modern.MetaCompatibility] > 0 && rel.Kind == kernel.RelAppMatch {
			compatScore = rel.Meta[modern.MetaCompatibility]
		}
		compatTier := modern.CompatTierForScore(compatScore)
		var factorViews []CompatFactorView
		for _, f := range compRes.Factors {
			sign := "+"
			if f.Delta < 0 {
				sign = ""
			}
			factorViews = append(factorViews, CompatFactorView{
				Key:       f.Key,
				Label:     e.RenderTextRef(lang, kernel.NewTextRef("modern.compat_factor."+f.Key, nil)),
				Delta:     f.Delta,
				DeltaText: fmt.Sprintf("%s%.0f", sign, f.Delta),
			})
		}
		isSameCity := actorPC.ResidenceCityID != 0 && pc.ResidenceCityID == actorPC.ResidenceCityID
		isLDR := !isSameCity && pc.ResidenceCityID != 0 && actorPC.ResidenceCityID != 0 &&
			(rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner || rel.Kind == kernel.RelPartner) &&
			stage != modern.StageDivorced && stage != modern.StageWidowed && stage != modern.StageBrokenUp

		monthsStage := 0
		if ws.Clock.Tick > kernel.Tick(rel.Meta[modern.MetaStageSince]) {
			monthsStage = int(ws.Clock.Tick - kernel.Tick(rel.Meta[modern.MetaStageSince]))
		}
		monthsRom := monthsStage
		if rel.Meta[modern.MetaRomanceSince] > 0 && ws.Clock.Tick > kernel.Tick(rel.Meta[modern.MetaRomanceSince]) {
			monthsRom = int(ws.Clock.Tick - kernel.Tick(rel.Meta[modern.MetaRomanceSince]))
		}
		hasMar, _ := modern.HasActiveLegalMarriage(ws, ws.ActiveActorID)
		canMarryDirect := !hasMar && ent.Alive && pc.AgeYears >= 18 && actorPC.AgeYears >= 18 &&
			rel.Kind == kernel.RelPartner &&
			(stage == modern.StageEngaged || ((stage == modern.StageCohabiting || stage == modern.StageCohabitingCommon || stage == modern.StageExclusive) && rel.Strength >= 75))
		relMode := modern.RelationMode(rel)
		relModeText := e.RenderTextRef(lang, kernel.NewTextRef("modern.rel.mode."+relMode, nil))
		disp, hasDisp := modern.GetDisputeForPartner(socProf.ActiveDisputes, otherID)
		dispTopicText := ""
		if hasDisp && disp.Topic != "" {
			dispTopicText = e.RenderTextRef(lang, kernel.NewTextRef("modern.dispute.topic."+disp.Topic, nil))
		}

		cResISO := e.countryISO3For(ws, actorPC.ResidenceCountryID, actorPC.CitizenshipCountryID)
		cCityDefID := ""
		if cEnt := ws.Entities.Get(actorPC.ResidenceCityID); cEnt != nil {
			cCityDefID = cEnt.DefID
		}
		herInline, _ := e.formatHeritageSummary(lang, pc.Heritage)
		_, _, beliefSum := e.formatBeliefSummary(lang, pc.ReligionID, pc.Religiosity)
		lawChip := partnerHostLawChip(e, lang, ws, actor, rel, actorPC, pc, cResISO, cCityDefID)
		coParentName := ""
		if rel.Kind == kernel.RelChild {
			var cpID kernel.EntityID
			if rel.Meta != nil && rel.Meta["coparent_id"] > 0 {
				cpID = kernel.EntityID(rel.Meta["coparent_id"])
			}
			if cpID == 0 {
				for _, pe := range ws.Graph.Outgoing(otherID, kernel.RelParent) {
					if pe.To != 0 && pe.To != actor.ID {
						cpID = pe.To
						break
					}
				}
			}
			if cpID != 0 {
				if cpEnt := ws.Entities.Get(cpID); cpEnt != nil {
					coParentName = e.RenderTextRef(lang, cpEnt.NameRef)
				}
			}
		}

		var deathCauseKey, deathCauseText string
		var deathYear int
		if !ent.Alive {
			deathCauseKey = pc.DeathCauseKey
			if deathCauseKey == "" {
				deathCauseKey = modern.DeathCauseUnknown
			}
			deathCauseText = e.RenderTextRef(lang, kernel.NewTextRef("modern.death_cause."+deathCauseKey, nil))
			if pc.DeathTick > 0 {
				deathYear = ws.Clock.Year(pc.DeathTick)
			}
		}

		row := SocialContactRow{
			PersonID:            otherID,
			Name:                e.RenderTextRef(lang, ent.NameRef),
			Nationality:         nat,
			Relation:            rel.Kind,
			RelationText:        e.RenderTextRef(lang, kernel.NewTextRef("modern.rel."+relKind, nil)),
			Category:            cat,
			CategoryText:        e.RenderTextRef(lang, kernel.NewTextRef("modern.contact_cat."+cat, nil)),
			Stage:               stage,
			StageText:           stageText,
			Origin:              origin,
			OriginText:          originText,
			Gender:              pc.GenderIdentity,
			GenderText:          genderText,
			Orientation:         pc.RomanticOrientation,
			OrientationText:     orientText,
			AgeYears:            pc.AgeYears,
			CityName:            cityName,
			Strength:            rel.Strength,
			Romance:             rel.Meta[modern.MetaRomance],
			Strain:              rel.Meta[modern.MetaStrain],
			Compatibility:       compatScore,
			CompatUncertainty:   rel.Meta[modern.MetaCompatUncertainty],
			CompatTier:          compatTier,
			CompatTierText:      e.RenderTextRef(lang, kernel.NewTextRef("modern.compat_tier."+compatTier, nil)),
			CompatFactors:       factorViews,
			IsRomanticEligible:  ent.Alive && pc.AgeYears >= 18 && !modern.HasForbiddenRomanticEdge(ws.Graph, ws.ActiveActorID, otherID) && compRes.Eligible,
			IsSameCity:          isSameCity,
			IsLDR:               isLDR,
			VerifiedVideo:       modern.HasRelationTag(rel, "verified_video"),
			ValuesChecked:       modern.HasRelationTag(rel, "values_checked"),
			StatedIntent:        intent,
			StatedIntentText:    intentText,
			MonthsInStage:       monthsStage,
			MonthsInRomance:     monthsRom,
			CanMarryDirect:      canMarryDirect,
			HasPrenup:           modern.HasRelationTag(rel, "prenup"),
			InCounseling:        kernel.Tick(rel.Meta[modern.MetaCounselingUntil]) > ws.Clock.Tick,
			LDRTravelActive:     rel.Meta[modern.MetaLDRTravelActive] > 0,
			HasActiveDispute:    hasDisp,
			DisputeTopic:        disp.Topic,
			DisputeTopicText:    dispTopicText,
			DisputeSeverity:     disp.Severity,
			AlimonyActive:       alimonyTargets[otherID],
			RelMode:             relMode,
			RelModeText:         relModeText,
			IsSecretAffair:      relMode == modern.RelModeAffairSecret,
			IsPregnant:          pc.PregnancyMonthsLeft > 0,
			PregnancyMonthsLeft: pc.PregnancyMonthsLeft,
			NetWorthUSD:         nwUSD,
			IsPeer:              pc.IsPeer || isPeer,
			Alive:               ent.Alive,
			Traits:              slices.Clone(pc.Traits),
			TraitsText:          traitsText,
			SchoolStatusText:    e.RenderTextRef(lang, kernel.NewTextRef("modern.school."+schoolKey, nil)),
			ChildSchoolPlan:     childPlan,
			ChildSchoolPlanText: e.RenderTextRef(lang, kernel.NewTextRef("modern.child_school."+childPlan, nil)),
			OccupationText:      occupationText,
			Circle:              modern.CircleForRelation(rel),
			PinLevel:            pin,
			PinLevelText:        e.RenderTextRef(lang, kernel.NewTextRef("modern.pin."+pin, nil)),
			ReachTierKey:        reachKey,
			ReachTierText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.reach."+reachKey, nil)),
			Influence:           inf,
			FavorBalance:        favor,
			RivalryScore:        rivScore,
			FinancesText:        finText,
			ExactFinancesKnown:  exactFin,
			HeritageInline:      herInline,
			BeliefSummary:       beliefSum,
			DiscreetActive:      slices.Contains(rel.Tags, "discreet_mode"),
			IsCivilUnion:        rel.Kind == kernel.RelCivilPartner,
			HostLawChip:         lawChip,
			CoParentName:        coParentName,
			DeathCauseKey:       deathCauseKey,
			DeathCauseText:      deathCauseText,
			DeathYear:           deathYear,
		}
		if ent.Alive && !row.IsPeer {
			row.AvailableActions = e.buildContactActionHints(lang, rel, actorPC, row)
		}
		if !row.Alive {
			v.Memorial = append(v.Memorial, row)
		} else if row.IsPeer {
			v.Peers = append(v.Peers, row)
		} else {
			v.Contacts = append(v.Contacts, row)
		}
	}
	for _, kind := range []string{
		kernel.RelParent, kernel.RelSibling, kernel.RelGrandparent, kernel.RelGrandchild,
		kernel.RelAuntUncle, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelInLaw,
		kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFling, kernel.RelAppMatch, kernel.RelExSpouse, kernel.RelExPartner,
		kernel.RelChild, kernel.RelFriend, kernel.RelAcquaintance,
		kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor,
		kernel.RelBoss, kernel.RelColleague, kernel.RelMentor, kernel.RelProtege,
		kernel.RelInvestor, kernel.RelClient, kernel.RelServicePro,
		kernel.RelFixer, kernel.RelSyndicateContact, kernel.RelCorruptOfficial,
		kernel.RelGuardian, kernel.RelRival,
	} {
		for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kind) {
			addRel(edge, false)
		}
	}
	for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kernel.RelPeer) {
		addRel(edge, true)
	}
	// Preserve canonical categorized order (Family [Mother, Father first!], Partner & Dating, Friends, Work & Boss, Useful & Hobby).
	catOrder := func(r SocialContactRow) int {
		switch r.Category {
		case modern.ContactCatFamily:
			if r.Relation == kernel.RelParent {
				return 0
			}
			return 1
		case modern.ContactCatPartnerDating:
			return 2
		case modern.ContactCatFriends:
			return 3
		case modern.ContactCatWorkBoss:
			return 4
		case modern.ContactCatUsefulHobby:
			return 5
		default:
			return 6
		}
	}
	slices.SortStableFunc(v.Contacts, func(a, b SocialContactRow) int {
		return cmp.Compare(catOrder(a), catOrder(b))
	})

	if actor, pc, city, cc, err := e.activeActorContext(ws); err == nil {
		gift := e.giftSupportCost(ws, city, cc)
		v.GiftCostLocal = gift
		v.GiftCurrency = cc.Currency
		v.GiftCostText = e.FormatDisplayMoney(gift, cc.Currency)
		v.CanAffordGift = pc.AgeYears >= 18 && canAffordWithAutoFX(ws, actor.ID, cc.Currency, cc.Currency, gift)

		boostFee := datingBoostMonthlyFee(ws, city, cc)
		v.DatingProfile = DatingProfileView{
			Active:             socProf.DatingProfile.Active,
			PausedForExclusive: socProf.DatingProfile.PausedForExclusive,
			PlatformStyle:      socProf.DatingProfile.PlatformStyle,
			PlatformText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.dating.platform."+socProf.DatingProfile.PlatformStyle, nil)),
			Intent:             socProf.DatingProfile.Intent,
			IntentText:         e.RenderTextRef(lang, kernel.NewTextRef("modern.dating.intent."+socProf.DatingProfile.Intent, nil)),
			MinAge:             socProf.DatingProfile.MinAge,
			MaxAge:             socProf.DatingProfile.MaxAge,
			SearchRadius:       socProf.DatingProfile.SearchRadius,
			SearchRadiusText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.dating.radius."+socProf.DatingProfile.SearchRadius, nil)),
			BioPresentation:    socProf.DatingProfile.BioPresentation,
			BioText:            e.RenderTextRef(lang, kernel.NewTextRef("modern.dating.bio."+socProf.DatingProfile.BioPresentation, nil)),
			BoostActive:        socProf.DatingProfile.BoostActive,
			BoostFeeLocal:      boostFee,
			BoostCurrency:      cc.Currency,
			BoostFeeText:       e.FormatDisplayMoney(boostFee, cc.Currency),
			FilterSharedHobby:  socProf.DatingProfile.FilterSharedHobby,
			FilterEducation:    socProf.DatingProfile.FilterEducation,
			FilterFamilyPlans:  socProf.DatingProfile.FilterFamilyPlans,
			ActiveMatchCount:   appMatchCount,
			MaxMatchCount:      modern.MaxDatingQueue,
			BandwidthCost:      modern.DatingProfileBWCost,
		}
		togRaw, _ := MarshalPayload(ManageDatingProfilePayload{Action: "toggle"})
		prevTog := e.Preview(lang, kernel.CommandEnvelope{Type: CmdManageDatingProfile, Payload: togRaw})
		v.DatingProfile.Eligible = prevTog.Valid || socProf.DatingProfile.Active
		if !v.DatingProfile.Eligible {
			v.DatingProfile.BlockReason = prevTog.ErrorText
		}
		finMode := modern.NormalizeFinanceMode(socProf.HouseholdFinanceMode)
		v.HouseholdFinanceMode = finMode
		v.HouseholdFinanceModeText = e.RenderTextRef(lang, kernel.NewTextRef("modern.finance_mode."+finMode, nil))
		v.FinanceSupporterID = socProf.FinanceSupporterID
		v.DependentAllowanceFrac = socProf.DependentAllowanceFrac
		v.ActiveDisputes = slices.Clone(socProf.ActiveDisputes)
		law := modern.MaritalLawProfileForISO(cc.ISO3)
		v.MaritalPropText = e.RenderTextRef(lang, kernel.NewTextRef("modern.marital_prop."+law.MaritalProp, nil))
		v.DivorceAccess = law.DivorceAccess
		v.DivorceAccessText = e.RenderTextRef(lang, kernel.NewTextRef("modern.divorce_access."+law.DivorceAccess, nil))
		stance := modern.NormalizeContraceptionStance(pc.ContraceptionStance)
		v.ContraceptionStance = stance
		v.ContraceptionText = e.RenderTextRef(lang, kernel.NewTextRef("modern.contraception."+stance, nil))
		v.ActorPregnancyMonths = pc.PregnancyMonthsLeft
		v.ActorPregnancyFetuses = pc.PregnancyFetusCount
		v.ActorTryingToConceive = pc.TryingToConceive
		v.ActorPrenatalPrepTier = modern.NormalizePrenatalPrepTier(pc.PrenatalPrepTier)
		if pc.ParentalLeaveUntilTick > ws.Clock.Tick {
			v.ParentalLeaveMonthsLeft = int(pc.ParentalLeaveUntilTick - ws.Clock.Tick)
			v.ParentalLeavePayPct = int(math.Round(pc.ParentalLeavePayRatio * 100))
		}
		if socProf.ActiveIVF != nil {
			v.ActiveIVFMonthsLeft = socProf.ActiveIVF.MonthsLeft
		}
		if socProf.ActiveSurrogacy != nil {
			v.ActiveSurrogacyMonthsLeft = socProf.ActiveSurrogacy.MonthsLeft
		}
		if socProf.ActiveAdoption != nil {
			v.ActiveAdoptionMonthsLeft = socProf.ActiveAdoption.MonthsLeft
		}
		v.HasActiveAffair = modern.HasActiveAffairEdge(ws, actor.ID)
		v.CommittedPartnerCount = modern.CountCommittedPartners(ws, actor.ID)
		hasPartner := hasLivingPartnerInState(ws, actor.ID)
		v.CirclePriorities = modern.NormalizeCirclePriorities(socProf.CirclePriorities, hasPartner)
		v.CircleBW, v.VIPPinBW, v.VIPPinCount = modern.ComputeSocialCirclesBW(socProf, pc.AgeYears, hasPartner)
		fxRate := ws.Ledger.FXRates[cc.Currency]
		if fxRate <= 0 {
			fxRate = 1.0
		}
		_, hubTier := modern.ComputeCityHubScore(city, fxRate, false)
		v.CityHubTier = hubTier
		v.CityHubText = e.RenderTextRef(lang, kernel.NewTextRef(fmt.Sprintf("modern.city_hub.tier%d", hubTier), nil))
		v.ActiveLetters = slices.Clone(socProf.ActiveLetters)
		v.ActiveInvestorOffer = socProf.ActiveInvestorOffer
		v.Apprenticeship = socProf.Apprenticeship
	}
	return v
}

func (e *Engine) buildContactActionHints(lang string, rel *kernel.Relation, actorPC modern.PersonComponent, row SocialContactRow) []ContactActionHint {
	if actorPC.AgeYears < 18 || row.AgeYears < 18 {
		return nil
	}
	var hints []ContactActionHint
	addHint := func(kind, cmdType, title string, payload any) {
		raw, _ := MarshalPayload(payload)
		prev := e.Preview(lang, kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		hints = append(hints, ContactActionHint{
			Kind:           kind,
			CommandType:    cmdType,
			Title:          title,
			BadgeText:      prev.BadgeText,
			Enabled:        prev.Valid,
			DurationMonths: prev.DurationMonths,
			Payload:        raw,
		})
	}

	switch rel.Kind {
	case kernel.RelAppMatch:
		addHint("casual_chat", CmdDatingMessage, e.RenderTextRef(lang, kernel.NewTextRef("modern.dating_msg.casual_chat", nil)), DatingMessagePayload{TargetID: row.PersonID, Kind: "casual_chat"})
		addHint("values_check", CmdDatingMessage, e.RenderTextRef(lang, kernel.NewTextRef("modern.dating_msg.values_check", nil)), DatingMessagePayload{TargetID: row.PersonID, Kind: "values_check"})
		if !row.VerifiedVideo {
			addHint("verify_video", CmdDatingMessage, e.RenderTextRef(lang, kernel.NewTextRef("modern.dating_msg.verify_video", nil)), DatingMessagePayload{TargetID: row.PersonID, Kind: "verify_video"})
		}
		addHint("ask_out", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.ask_out", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "ask_out"})
		addHint("unmatch", CmdDatingMessage, e.RenderTextRef(lang, kernel.NewTextRef("modern.dating_msg.unmatch", nil)), DatingMessagePayload{TargetID: row.PersonID, Kind: "unmatch"})
	case kernel.RelFling:
		addHint("fling_encounter", CmdFlingEncounter, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.fling_encounter", nil)), FlingEncounterPayload{TargetID: row.PersonID})
		addHint("ask_out", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.ask_out", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "ask_out"})
		if row.IsRomanticEligible {
			if primRel, primMode := v0122ActivePrimaryEdge(e.State, e.State.ActiveActorID); primRel != nil && primMode == modern.RelModeMonogamous && !modern.HasActiveAffairEdge(e.State, e.State.ActiveActorID) {
				addHint("start_affair", CmdStartAffair, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.start_affair", nil)), StartAffairPayload{TargetID: row.PersonID})
			} else if primRel != nil && (primMode == modern.RelModeOpen || primMode == modern.RelModePolyPrimary) && modern.CountCommittedPartners(e.State, e.State.ActiveActorID) < 3 {
				addHint("add_poly_partner", CmdAddPolyPartner, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.add_poly_partner", nil)), AddPolyPartnerPayload{TargetID: row.PersonID})
			}
		}
		addHint("break_up", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.break_up", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "break_up"})
	case kernel.RelPartner:
		addHint("date_night", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.date_night", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "date_night"})
		switch row.Stage {
		case modern.StageDating, modern.StageCasual:
			addHint("become_exclusive", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.become_exclusive", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "become_exclusive"})
		case modern.StageExclusive, modern.StageSteadyNonMarital:
			addHint("shared_trip", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.shared_trip", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "shared_trip"})
			addHint("cohabit", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.cohabit", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "cohabit"})
			if !row.IsSecretAffair {
				addHint("propose", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.propose", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "propose"})
			}
		case modern.StageCohabiting, modern.StageCohabitingCommon:
			addHint("shared_trip", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.shared_trip", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "shared_trip"})
			addHint("propose", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.propose", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "propose"})
		case modern.StageEngaged:
			addHint("shared_trip", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.shared_trip", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "shared_trip"})
			if !row.HasPrenup {
				addHint("draft_prenup", CmdDraftPrenup, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.draft_prenup", nil)), DraftPrenupPayload{TargetID: row.PersonID})
			}
			addHint("marry", CmdMarry, e.RenderTextRef(lang, kernel.NewTextRef("modern.rel.spouse", nil)), MarryPayload{TargetID: row.PersonID})
		}
		if row.RelMode == modern.RelModeMonogamous && !row.IsSecretAffair && row.Stage != modern.StageDating && row.Stage != modern.StageCasual {
			addHint("propose_open_rel", CmdProposeOpenRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.propose_open_rel", nil)), ProposeOpenRelPayload{TargetID: row.PersonID, TargetMode: modern.RelModeOpen})
			addHint("propose_poly_primary", CmdProposeOpenRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.propose_poly_primary", nil)), ProposeOpenRelPayload{TargetID: row.PersonID, TargetMode: modern.RelModePolyPrimary})
		} else if row.RelMode == modern.RelModeOpen || row.RelMode == modern.RelModePolyPrimary {
			addHint("close_relationship", CmdCloseRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.close_relationship", nil)), CloseRelationshipPayload{TargetID: row.PersonID})
		}
		if row.HasActiveDispute {
			addHint("resolve_dispute", CmdResolveDispute, e.RenderTextRef(lang, kernel.NewTextRef("ui.dispute.title", nil)), ResolveDisputePayload{PartnerID: row.PersonID, ActionKind: modern.DisputeActCompromise})
		}
		if row.Strain >= 25 && !row.InCounseling {
			addHint("counseling", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.counseling", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "counseling"})
		}
		if row.IsLDR || row.LDRTravelActive {
			addHint("toggle_ldr_travel", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.toggle_ldr_travel", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "toggle_ldr_travel"})
		}
		if row.Stage != modern.StageEngaged && row.CanMarryDirect {
			addHint("marry", CmdMarry, e.RenderTextRef(lang, kernel.NewTextRef("modern.rel.spouse", nil)), MarryPayload{TargetID: row.PersonID})
		}
		if row.CanMarryDirect && (row.Stage == modern.StageEngaged || row.Stage == modern.StageCohabiting || row.Stage == modern.StageExclusive) {
			rawCU, _ := MarshalPayload(EnterCivilUnionPayload{TargetID: row.PersonID})
			if prevCU := e.Preview(lang, kernel.CommandEnvelope{Type: CmdEnterCivilUnion, Payload: rawCU}); prevCU.Valid {
				addHint("enter_civil_union", CmdEnterCivilUnion, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.enter_civil_union", nil)), EnterCivilUnionPayload{TargetID: row.PersonID})
			}
		}
		rawDM, _ := MarshalPayload(ToggleDiscreetModePayload{TargetID: row.PersonID})
		if prevDM := e.Preview(lang, kernel.CommandEnvelope{Type: CmdToggleDiscreetMode, Payload: rawDM}); prevDM.Valid {
			addHint("toggle_discreet_mode", CmdToggleDiscreetMode, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.toggle_discreet_mode", nil)), ToggleDiscreetModePayload{TargetID: row.PersonID})
		}
		addHint("break_up", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.break_up", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "break_up"})
	case kernel.RelSpouse, kernel.RelCivilPartner:
		rawDM2, _ := MarshalPayload(ToggleDiscreetModePayload{TargetID: row.PersonID})
		if prevDM := e.Preview(lang, kernel.CommandEnvelope{Type: CmdToggleDiscreetMode, Payload: rawDM2}); prevDM.Valid {
			addHint("toggle_discreet_mode", CmdToggleDiscreetMode, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.toggle_discreet_mode", nil)), ToggleDiscreetModePayload{TargetID: row.PersonID})
		}
		if row.HasActiveDispute {
			addHint("resolve_dispute", CmdResolveDispute, e.RenderTextRef(lang, kernel.NewTextRef("ui.dispute.title", nil)), ResolveDisputePayload{PartnerID: row.PersonID, ActionKind: modern.DisputeActCompromise})
		}
		if row.Stage == modern.StageSeparated {
			addHint("reconcile", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.reconcile", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "reconcile"})
			addHint("divorce", CmdDivorce, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.divorce", nil)), DivorcePayload{SpouseID: row.PersonID})
		} else if row.Stage != modern.StageDivorced && row.Stage != modern.StageWidowed {
			addHint("date_night", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.date_night", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "date_night"})
			addHint("shared_trip", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.shared_trip", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "shared_trip"})
			if row.Strain >= 25 && !row.InCounseling {
				addHint("counseling", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.counseling", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "counseling"})
			}
			if row.IsLDR || row.LDRTravelActive {
				addHint("toggle_ldr_travel", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.toggle_ldr_travel", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "toggle_ldr_travel"})
			}
			switch row.RelMode {
			case modern.RelModeMonogamous:
				addHint("propose_open_rel", CmdProposeOpenRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.propose_open_rel", nil)), ProposeOpenRelPayload{TargetID: row.PersonID, TargetMode: modern.RelModeOpen})
				addHint("propose_poly_primary", CmdProposeOpenRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.propose_poly_primary", nil)), ProposeOpenRelPayload{TargetID: row.PersonID, TargetMode: modern.RelModePolyPrimary})
			case modern.RelModeOpen, modern.RelModePolyPrimary:
				addHint("close_relationship", CmdCloseRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.close_relationship", nil)), CloseRelationshipPayload{TargetID: row.PersonID})
			}
			addHint("separate", CmdSeparate, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.separate", nil)), SeparatePayload{SpouseID: row.PersonID})
		}
	case kernel.RelExPartner:
		addHint("rekindle", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.rekindle", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "rekindle"})
	default:
		if row.IsRomanticEligible {
			addHint("ask_out", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.ask_out", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "ask_out"})
			addHint("fling_encounter", CmdFlingEncounter, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.fling_encounter", nil)), FlingEncounterPayload{TargetID: row.PersonID})
			if primRel, primMode := v0122ActivePrimaryEdge(e.State, e.State.ActiveActorID); primRel != nil && primMode == modern.RelModeMonogamous && !modern.HasActiveAffairEdge(e.State, e.State.ActiveActorID) && modern.RelationStage(primRel) != modern.StageDating && modern.RelationStage(primRel) != modern.StageCasual {
				addHint("start_affair", CmdStartAffair, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.start_affair", nil)), StartAffairPayload{TargetID: row.PersonID})
			} else if primRel != nil && (primMode == modern.RelModeOpen || primMode == modern.RelModePolyPrimary) && modern.CountCommittedPartners(e.State, e.State.ActiveActorID) < 3 {
				addHint("add_poly_partner", CmdAddPolyPartner, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.add_poly_partner", nil)), AddPolyPartnerPayload{TargetID: row.PersonID})
			}
		}
	}

	// v0.13.0 Reciprocal Networking, Letters, Warm Intros, & Investor Pitch hints.
	if rel.Kind != kernel.RelRival && rel.Kind != kernel.RelAppMatch && rel.Kind != kernel.RelFling {
		giveKind := modern.GiveHelpProject
		switch rel.Kind {
		case kernel.RelProtege:
			giveKind = modern.GiveMentorGuidance
		case kernel.RelClient, kernel.RelMentor, kernel.RelInvestor:
			giveKind = modern.GiveOfferIntro
		case kernel.RelFriend, kernel.RelCoach, kernel.RelServicePro:
			giveKind = modern.GiveWriteReference
		}
		addHint("network_give", CmdNetworkGive, e.RenderTextRef(lang, kernel.NewTextRef("modern.give."+giveKind, nil)), NetworkGivePayload{TargetID: row.PersonID, Kind: giveKind})
	}
	switch rel.Kind {
	case kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor, kernel.RelBoss, kernel.RelMentor:
		cat := modern.LetterCareer
		switch rel.Kind {
		case kernel.RelTeacher, kernel.RelCoach:
			cat = modern.LetterUndergrad
		case kernel.RelProfessor:
			cat = modern.LetterGradPhD
		}
		addHint("ask_recommendation", CmdAskRecommendation, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.ask_recommendation", nil)), AskRecommendationPayload{TargetID: row.PersonID, Category: cat})
	}
	switch rel.Kind {
	case kernel.RelProfessor, kernel.RelBoss, kernel.RelMentor, kernel.RelColleague, kernel.RelInvestor, kernel.RelClient, kernel.RelFriend:
		addHint("request_intro", CmdRequestIntro, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.request_intro", nil)), RequestIntroPayload{BrokerID: row.PersonID, TargetKind: kernel.RelMentor})
	}
	if rel.Kind == kernel.RelInvestor {
		addHint("pitch_investor", CmdPitchInvestor, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.pitch_investor", nil)), PitchInvestorPayload{InvestorID: row.PersonID})
	}
	return hints
}

// QueryBusinesses returns all alive player-owned businesses for the Businesses tab.
func (e *Engine) QueryBusinesses(lang string) []BusinessRow {
	ws := e.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	var out []BusinessRow
	for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindBusiness {
			continue
		}
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ent, e.Components, modern.CompFirm)
		if !ok {
			continue
		}
		cityName := ""
		if cEnt := ws.Entities.Get(fc.CityID); cEnt != nil {
			cityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		rivalText := ""
		if fc.RivalReaction != "" {
			rivalText = e.RenderTextRef(lang, kernel.NewTextRef("modern.rival."+fc.RivalReaction, nil))
		}
		heirGMName := ""
		if fc.HeirGMID != 0 {
			if hEnt := ws.Entities.Get(fc.HeirGMID); hEnt != nil {
				heirGMName = e.RenderTextRef(lang, hEnt.NameRef)
			}
		}
		premisesName := ""
		if fc.PremisesPropertyID != 0 {
			if pEnt := ws.Entities.Get(fc.PremisesPropertyID); pEnt != nil {
				premisesName = e.RenderTextRef(lang, pEnt.NameRef)
			}
		}
		archID := modern.NormalizeBusinessArchetype(fc.Archetype)
		archSpec, _ := modern.LookupBusinessArchetype(archID)
		archText := e.RenderTextRef(lang, kernel.NewTextRef("modern.business.archetype."+archID, nil))
		licText := ""
		if fc.LicenseTag != "" {
			if licSpec, okL := modern.LookupPrivatePracticeLicense(fc.LicenseTag); okL && e.Bundle != nil {
				if def, hasD := e.Bundle.ItemDef(licSpec.ItemID); hasD {
					licText = e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil))
				}
			}
		}
		bizCash := ws.Ledger.Balance(ent.ID, fc.Currency)
		eqVal := modern.ComputeFirmEquityValue(fc, bizCash)
		ownerEqVal := modern.ComputeOwnerFirmEquityValue(fc, bizCash, ws.ActiveActorID, ws.Clock.Tick)
		canFranchise := !fc.FranchiseNetworkActive && archSpec.Franchisable &&
			fc.Headcount >= modern.FranchisorMinHeadcount && fc.Productivity >= modern.FranchisorMinProductivity

		fcNorm := fc
		modern.NormalizeCapTable(&fcNorm, ws.ActiveActorID)
		stage := fcNorm.FundingStage
		if stage == "" {
			stage = modern.FundingStageBootstrapped
		}
		stageText := e.RenderTextRef(lang, kernel.NewTextRef("modern.funding_stage."+stage, nil))
		founderBps := modern.FounderEquityBps(fcNorm, ws.ActiveActorID)
		hasBoard := modern.HasBoardSeat(fcNorm)

		_, _, scaledWage := e.resolveBusinessGeo(ws, fc.CityID)
		nextSpec, nextBlock := modern.NextFundingRoundSpec(fcNorm, eqVal, scaledWage, ws.Clock.Tick)
		canRaise := nextBlock == "" && nextSpec.Stage != ""
		nextStageText := ""
		if nextSpec.Stage != "" {
			nextStageText = e.RenderTextRef(lang, kernel.NewTextRef("modern.funding_stage."+nextSpec.Stage, nil))
		}
		evUSD := modern.ConvertCurrencyFX(ws, eqVal, fc.Currency, kernel.ReserveCurrency)
		canIPO, ipoBlock := modern.CheckIPOEligibility(fcNorm, evUSD)
		if canIPO {
			if locked, _ := modern.HasActiveLockup(fcNorm, ws.Clock.Tick); locked {
				canIPO = false
				ipoBlock = "investor_lockup"
			}
		}
		canAcq := fcNorm.PublicMarketID == 0 && archID != modern.BizArchetypePrivatePractice && len(e.QueryAcquirableFirms(lang, ent.ID)) > 0

		var cofNames []string
		capRows := make([]CapTableRowDTO, 0, len(fcNorm.CapTable))
		for _, h := range fcNorm.CapTable {
			if !h.Active {
				continue
			}
			holderName := e.RenderTextRef(lang, kernel.NewTextRef("modern.cap_role."+h.Role, nil))
			if h.HolderID != 0 {
				if hEnt := ws.Entities.Get(h.HolderID); hEnt != nil && hEnt.Kind == kernel.KindPerson {
					holderName = e.RenderTextRef(lang, hEnt.NameRef)
				}
			}
			if h.Role == modern.EquityRoleCofounder && h.HolderID != 0 {
				if hEnt := ws.Entities.Get(h.HolderID); hEnt != nil && hEnt.Alive {
					cofNames = append(cofNames, holderName)
				}
			}
			capRows = append(capRows, CapTableRowDTO{
				HolderID:   h.HolderID,
				HolderName: holderName,
				Role:       h.Role,
				RoleText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.cap_role."+h.Role, nil)),
				EquityBps:  h.EquityBps,
				VestedBps:  modern.VestedEquityBps(h, ws.Clock.Tick),
				BoardSeat:  h.BoardSeat,
				Active:     h.Active,
			})
		}

		out = append(out, BusinessRow{
			BusinessID:             ent.ID,
			Name:                   e.RenderTextRef(lang, ent.NameRef),
			SectorID:               fc.SectorID,
			Archetype:              archID,
			ArchetypeText:          archText,
			LicenseTag:             fc.LicenseTag,
			LicenseText:            licText,
			FranchiseRoyaltyBps:    fc.FranchiseRoyaltyBps,
			FranchiseNetworkActive: fc.FranchiseNetworkActive,
			FranchiseNetworkUnits:  fc.FranchiseNetworkUnits,
			PricingLocked:          archSpec.PricingLocked,
			Franchisable:           archSpec.Franchisable,
			CanLaunchFranchise:     canFranchise,
			EstimatedEquityValue:   eqVal,
			EstimatedOwnerEquity:   ownerEqVal,
			CityName:               cityName,
			Currency:               fc.Currency,
			Symbol:                 e.currencySymbol(fc.Currency),
			Headcount:              fc.Headcount,
			HasGM:                  fc.HasGM,
			PricingLever:           fc.PricingLever,
			MarketingLever:         fc.MarketingLever,
			ReinvestLever:          fc.ReinvestLever,
			Productivity:           fc.Productivity,
			MarketShare:            fc.MarketShare,
			MonthlyRevenue:         fc.MonthlyRevenue,
			MonthlyPayroll:         fc.MonthlyPayroll,
			DebtPrincipal:          fc.DebtPrincipal,
			RivalReaction:          fc.RivalReaction,
			RivalReactionText:      rivalText,
			RivalReactionUntil:     fc.RivalReactionUntil,
			HeirGMID:               fc.HeirGMID,
			HeirGMName:             heirGMName,
			MonthlyPremisesCost:    fc.MonthlyPremisesCost,
			PremisesPropertyID:     fc.PremisesPropertyID,
			PremisesName:           premisesName,
			UsingOwnCRE:            fc.PremisesPropertyID != 0,
			FounderEquityBps:       founderBps,
			FundingStage:           stage,
			FundingStageText:       stageText,
			CofounderCount:         len(cofNames),
			CofounderNames:         cofNames,
			BoardPressure:          fcNorm.BoardPressure,
			HasBoardSeat:           hasBoard,
			CanRaiseRound:          canRaise,
			NextRoundStage:         nextSpec.Stage,
			NextRoundText:          nextStageText,
			CanAcquireRival:        canAcq,
			CanIPO:                 canIPO,
			IPOBlockReason:         ipoBlock,
			PositiveEBITDAStreak:   fc.PositiveEBITDAStreak,
			Ticker:                 fc.Ticker,
			CapTable:               capRows,
		})
	}
	return out
}

// QueryHUD returns the borderless 2-line HUD projection localized in lang.
func (e *Engine) QueryHUD(lang, timelineName string) HUDView {
	ws := e.State
	if timelineName == "" {
		timelineName = "main"
	}
	v := HUDView{
		Date:               ws.Clock.FormatLang(ws.Clock.Tick, lang),
		Tick:               ws.Clock.Tick,
		Cadence:            ws.Clock.Cadence.String(),
		FocusKey:           string(ws.Focus),
		FocusText:          e.RenderTextRef(lang, kernel.NewTextRef("core.focus."+string(ws.Focus), nil)),
		PendingInterrupts:  len(ws.PendingInterrupts),
		ActiveTimelineName: timelineName,
		CashSymbol:         "$",
		CashCurrency:       kernel.ReserveCurrency,
		BandwidthCap:       100,
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	v.Alive = actor.Alive
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	scopes := []kernel.EntityID{0}
	if hasPC {
		if pc.ResidenceCountryID != 0 {
			scopes = append(scopes, pc.ResidenceCountryID)
		}
		if pc.ResidenceCityID != 0 {
			scopes = append(scopes, pc.ResidenceCityID)
		}
	}
	scopes = append(scopes, actor.ID)
	v.Health = ws.Modifiers.EvalValue(scopes, "core:stat:health", actor.BaseStats["core:stat:health"], 0, 100, true)
	v.Stress = ws.Modifiers.EvalValue(scopes, "core:stat:stress", actor.BaseStats["core:stat:stress"], 0, 100, true)
	v.Education = ws.Modifiers.EvalValue(scopes, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	v.Reputation = ws.Modifiers.EvalValue(scopes, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	v.NetWorthUSD = e.NetWorthUSD(actor.ID)

	if hasPC {
		v.FullName = e.RenderTextRef(lang, actor.NameRef)
		v.Nationality = e.resolveDisplayNationality(lang, ws, pc)
		v.AgeYears = pc.AgeYears
		v.LifeStage = lifeStageKey(pc.AgeYears)
		v.LifeStageText = e.RenderTextRef(lang, kernel.NewTextRef("modern.stage."+v.LifeStage, nil))
		v.BandwidthUsed = pc.BandwidthUsed
		if pc.BandwidthCap > 0 {
			v.BandwidthCap = pc.BandwidthCap
		}
		v.ChronicBurnout = pc.ChronicBurnout
		v.Bankrupt = ws.Clock.Tick < pc.BankruptUntilTick
		v.EmergencyHousing = pc.HousingMode == modern.HousingEmergency
		v.WelfareActive = pc.WelfareProgram != "" && pc.WelfareMonthsLeft > 0
		if v.WelfareActive {
			v.WelfareProgramText = e.RenderTextRef(lang, kernel.NewTextRef("modern.welfare.program."+pc.WelfareProgram, nil))
		}
		v.Mode = pc.Mode
		v.LegalStatus = pc.LegalStatus
		if v.LegalStatus == "" {
			v.LegalStatus = modern.LegalStatusClean
		}
		v.ComplianceRisk = pc.ComplianceRisk
		v.OffshoreBalanceUSD = pc.OffshoreBalanceUSD
		v.IncarceratedUntilTick = pc.IncarceratedUntilTick
		v.IllicitHeat = pc.IllicitHeat
		v.DirtyProceedsUSD = pc.DirtyProceedsUSD
		v.UnderworldRep = pc.UnderworldRep
		v.ParoleMonthsLeft = pc.ParoleMonthsRemaining
		actConv, _ := modern.CountActiveConvictions(pc.CriminalRecord)
		v.ActiveConvictions = actConv
		v.RacketActive = pc.RacketActive
		hudSyn := loadSyndicate(actor, e.Components)
		v.SyndicateRank = hudSyn.Rank
		if hudSyn.Rank > modern.SyndRankNone {
			v.SyndicateRankText = e.RenderTextRef(lang, kernel.NewTextRef(fmt.Sprintf("modern.syndicate.rank.%d", hudSyn.Rank), nil))
		}
		v.InWitnessProtection = hudSyn.InWitnessProtection
		v.WiretapPct = int(hudSyn.Investigation.WiretapEvidence + 0.5)
		v.BioAgeOffsetYears = pc.BioAgeOffsetYears
		v.AutopilotEnabled = pc.Autopilot.Enabled
		if pc.Autopilot.Preset != "" {
			v.AutopilotPreset = string(modern.NormalizeAutopilotPreset(string(pc.Autopilot.Preset)))
		} else {
			v.AutopilotPreset = string(modern.AutopilotPresetPersonality)
		}
		v.AutopilotMilestones = pc.Autopilot.Milestones
		v.AutopilotPausedReasonKey = pc.Autopilot.PausedReasonKey
		if pc.Autopilot.PausedReasonKey != "" {
			v.AutopilotPausedNote = e.RenderTextRef(lang, kernel.NewTextRef(pc.Autopilot.PausedReasonKey, nil))
		}

		var city modern.CityComponent
		var hasCity bool
		if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			v.CityName = e.RenderTextRef(lang, cityEnt.NameRef)
			city, hasCity, _ = kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)
			if hasCity && city.ActiveDisasterKind != "" && city.ActiveDisasterUntilTick > ws.Clock.Tick {
				v.ActiveDisasterKind = city.ActiveDisasterKind
				v.ActiveDisasterMonthsLeft = int(city.ActiveDisasterUntilTick - ws.Clock.Tick)
			}
		}
		if pc.ClimateTPSUntilTick > ws.Clock.Tick {
			v.ClimateTPSMonthsLeft = int(pc.ClimateTPSUntilTick - ws.Clock.Tick)
			v.ClimateTPSOriginISO3 = pc.ClimateTPSOriginISO3
		}
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			v.CountryName = e.RenderTextRef(lang, cEnt.NameRef)
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok {
				v.CountryISO3 = cc.ISO3
				v.CashCurrency = cc.Currency
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
				if hasCity {
					ownsPrimary := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
					sharedHousing := modern.HasSharedHousingPartner(ws, e.Components, actor.ID, pc.ResidenceCityID)
					agg := e.itemAggregateEffects(ws, actor.ID)
					rentL, livL, _ := household.EstimateMonthlyLivingCostWithHousehold(ws, city, cc, pc, ownsPrimary, sharedHousing, agg)
					livL = household.ApplyGardeningLivingDiscount(livL, e.actorHobbies(ws, actor))
					if pc.PrimaryLeaseContractID != 0 {
						if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
							rentL = modern.ConvertCurrencyFX(ws, lc.Amount, lc.Resource, cc.Currency)
						}
					}
					v.MonthlyRentLocal = rentL
					v.MonthlyLivingLocal = livL
				}
				v.HousingMode = pc.HousingMode
				v.HousingTier = pc.HousingTier
				if v.HousingMode != "" {
					v.HousingModeText = housingModeLabel(lang, v.HousingMode)
					v.HousingTierText = housingTierLabel(lang, v.HousingTier)
				}
				v.OvercrowdedSlots = modern.ComputeOvercrowdedSlots(pc.HousingMode, pc.HousingTier, countMinorChildrenInCity(ws, e.Components, actor.ID, pc.ResidenceCityID))
				if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
					v.MonthlyIncomeLocal, v.MonthlyTaxLocal = e.monthlyIncomeAndTaxLocal(ws, pc, car, cc)
					v.MonthlyTaxLocal += e.monthlyPayrollPensionLocal(ws, pc, car, cc)
				}
				cRung, cTitleKey, cSal, cCamp, cAppr := e.actorCivicSalaryLocal(ws, actor, pc, cc)
				v.CivicRung = cRung
				v.CivicApproval = cAppr
				v.CivicCampaignActive = cCamp
				v.CivicSalaryLocal = cSal
				if cTitleKey != "" {
					v.CivicTitleText = e.RenderTextRef(lang, kernel.NewTextRef(cTitleKey, nil))
				}
				v.MonthlyIncomeLocal += cSal
				v.MonthlyPassiveIncomeLocal = e.monthlyPassiveIncomeLocal(ws, actor, cc)
			}
		}
	}

	var monthlyDebtUSD kernel.Amount
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == actor.ID && (c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt) {
			fx := ws.Ledger.FXRates[c.Resource]
			if fx <= 0 {
				fx = 1.0
			}
			monthlyDebtUSD += kernel.Amount(math.Round(float64(c.Amount) / fx))
		}
	}
	v.MonthlyDebtUSD = monthlyDebtUSD
	return v
}

// QueryDesk projects active opportunities and the latest chronicleLimit entries in reverse chronological order.
func (e *Engine) QueryDesk(lang string, chronicleLimit int) DeskView {
	ws := e.State
	if chronicleLimit <= 0 {
		chronicleLimit = 14
	}
	locked := len(ws.PendingInterrupts) > 0
	opps := make([]OpportunityRow, 0, len(ws.Opportunities))
	for _, o := range ws.Opportunities {
		priceTxt := e.FormatDisplayMoney(o.Price, o.Resource)
		if o.Price <= 0 {
			priceTxt = "Free"
			if lang == "ru" {
				priceTxt = "Бесплатно"
			}
		}
		exp := o.ExpiresAt - ws.Clock.Tick
		if exp < 0 {
			exp = 0
		}
		cat := o.Category
		if cat == "" {
			cat = modern.OpportunityCategory(o.Kind)
		}
		tier := o.Tier
		if tier == "" {
			tier = modern.OppTierLikely
		}
		opps = append(opps, OpportunityRow{
			ID:            o.ID,
			Kind:          o.Kind,
			KindLabel:     e.RenderTextRef(lang, kernel.NewTextRef("modern.opp_kind."+o.Kind, nil)),
			Category:      cat,
			CategoryLabel: e.RenderTextRef(lang, kernel.NewTextRef("modern.opp_cat."+cat, nil)),
			Tier:          tier,
			TierLabel:     e.RenderTextRef(lang, kernel.NewTextRef("modern.opp_tier."+tier, nil)),
			Title:         e.RenderTextRef(lang, o.Title),
			Detail:        e.RenderTextRef(lang, o.Detail),
			PriceText:     priceTxt,
			Pinned:        o.Pinned,
			ExpiresIn:     exp,
			Locked:        locked,
			Choices:       e.buildOpportunityChoices(lang, o),
		})
	}

	// Strictly separate personal Life Story from World News, and filter Desk World News
	// to headlines relevant to the active character's country, currencies, employer/businesses,
	// and active investments (full unfiltered global feed remains on [3] People & World -> World).
	newsCtx := e.buildActorNewsContext()
	chron := make([]ChronicleRow, 0, chronicleLimit)
	worldNews := make([]ChronicleRow, 0, chronicleLimit)
	for i := len(ws.Chronicle) - 1; i >= 0 && (len(chron) < chronicleLimit || len(worldNews) < chronicleLimit); i-- {
		entry := ws.Chronicle[i]
		isWorld := isWorldNewsEntry(entry)
		if isWorld {
			if len(worldNews) >= chronicleLimit || !e.isWorldNewsRelevantToActor(entry, newsCtx) {
				continue
			}
		} else if len(chron) >= chronicleLimit {
			continue
		}
		cause := ""
		if entry.Cause != nil {
			cause = e.RenderTextRefAtTick(lang, *entry.Cause, entry.Tick)
		}
		row := ChronicleRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.FormatLang(entry.Tick, lang),
			Category: entry.Category,
			Tone:     chronicleTone(entry.Text.Key),
			Text:     e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
			Cause:    cause,
		}
		if isWorld {
			worldNews = append(worldNews, row)
		} else {
			chron = append(chron, row)
		}
	}
	var healthView HealthSummaryView
	var hobbiesView HobbiesSummaryView
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); hasPC {
			var curCC modern.CountryComponent
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				curCC, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
			}
			healthView = e.buildHealthSummary(lang, actor, pc, curCC)
			hobbiesView = e.buildHobbiesSummary(lang, actor, curCC)
		}
	}
	return DeskView{
		Opportunities: opps,
		Chronicle:     chron,
		WorldNews:     worldNews,
		LockedByIntr:  locked,
		Health:        healthView,
		Hobbies:       hobbiesView,
	}
}

// chronicleTone classifies a chronicle entry key as "good" (positive highlight), "bad" (warning/negative highlight), or "" (neutral).
func chronicleTone(key string) string {
	switch key {
	case "modern.chron.born", "modern.chron.started_school", "modern.chron.started_secondary",
		"modern.chron.graduated_secondary", "modern.chron.degree_enrolled", "modern.chron.degree_graduated",
		"modern.chron.exam_honors", "modern.chron.uni_exam_passed",
		"modern.chron.child_school_enrolled", "modern.chron.child_uni_admitted",
		"modern.chron.came_of_age", "modern.chron.promoted", "modern.chron.rung_promoted",
		"modern.chron.hired", "modern.chron.business_started",
		"modern.chron.business_exit", "modern.chron.married", "modern.chron.child_born",
		"modern.chron.world_boom_hit", "modern.chron.world_tech_tailwind",
		"modern.chron.trial_acquitted", "modern.chron.released_prison",
		"modern.chron.lobby_success", "modern.chron.biotech_therapy",
		"modern.chron.opportunity", "modern.chron.milestone_peers",
		"modern.chron.new_friend", "modern.chron.interview_passed",
		"modern.chron.offer_negotiated_win", "modern.chron.license_passed",
		"modern.chron.license_recertified", "modern.chron.layoff_transfer_saved",
		"modern.chron.layoff_transfer_extra", "modern.chron.paper_published",
		"modern.chron.patent_granted", "modern.chron.spinout_launched",
		"modern.chron.scholarship_awarded", "modern.chron.scholarship_stipend",
		"modern.chron.enrolled_university", "modern.chron.enrolled_university_basic",
		"modern.chron.screening_clear", "modern.chron.therapy_remission",
		"modern.chron.vacation", "modern.chron.sabbatical_ended",
		"modern.chron.medical_leave_ended", "modern.chron.acute_recovered",
		"modern.chron.injury_recovered", "modern.chron.pet_adopted",
		"modern.chron.habit_craving_resisted", "modern.chron.habit_rehab_done",
		"modern.chron.youth_peer_distanced", "modern.chron.youth_night_school",
		"modern.chron.hobby_started", "modern.chron.hobby_upgraded",
		"modern.chron.hobby_publish_acclaimed", "modern.chron.hobby_publish_hit",
		"modern.chron.hobby_publish_bestseller", "modern.chron.hobby_comp_win",
		"modern.chron.bucket_goal_completed", "modern.chron.bucket_list_all_completed",
		"modern.chron.civil_lawsuit_won", "modern.chron.mh_condition_remitted",
		"modern.chron.civil_union_registered", "modern.chron.church_tax_opt_out",
		"modern.chron.exited_emergency_housing", "modern.chron.welfare_enrolled",
		"modern.chron.day_labor_paid", "modern.chron.emergency_outreach_rescue",
		"modern.chron.state_pension_started", "modern.chron.child_born_v122",
		"modern.chron.adoption_completed", "modern.chron.naturalized",
		"modern.chron.pr_granted", "modern.chron.asylum_granted",
		"modern.chron.franchise_network_launched", "modern.chron.side_hustle_incorporated",
		"modern.chron.cofounder_recruited", "modern.chron.funding_round_closed",
		"modern.chron.firm_acquired", "modern.chron.strategic_buyout_accepted",
		"modern.chron.company_ipo",
		"modern.chron.disaster_insurance_payout", "modern.chron.climate_tps_granted",
		"modern.chron.npc_married", "modern.chron.npc_child_born",
		"modern.chron.heirloom_designated", "modern.chron.dynasty_succeeded":
		return "good"
	case "modern.chron.burnout", "modern.chron.bankruptcy", "modern.chron.bankruptcy_filed",
		"modern.chron.entered_emergency_housing", "modern.chron.nw_crash_shock",
		"modern.chron.job_lost", "modern.chron.laid_off",
		"modern.chron.job_rejected", "modern.chron.business_failed", "modern.chron.tax_audit",
		"modern.chron.exam_struggled",
		"modern.chron.school_missed_primary", "modern.chron.school_missed_secondary",
		"modern.chron.child_school_missed", "modern.chron.degree_rejected",
		"modern.chron.rival_reaction", "modern.chron.divorced", "modern.chron.divorced_settlement",
		"modern.chron.death", "modern.chron.incarcerated", "modern.chron.contract_default",
		"modern.chron.plea_accepted", "modern.chron.trial_convicted_case", "modern.chron.rico_convicted",
		"modern.chron.civic_scandal_impeached", "modern.chron.visa_deported",
		"modern.chron.lobby_failed", "modern.chron.world_inflation_hit",
		"modern.chron.world_recession_hit", "modern.chron.exit_tax",
		"modern.chron.interview_failed", "modern.chron.offer_rescinded",
		"modern.chron.license_failed", "modern.chron.layoff_severance",
		"modern.chron.layoff_lump_sum", "modern.chron.paper_rejected",
		"modern.chron.patent_rejected", "modern.chron.autopilot_paused",
		"modern.chron.acute_onset", "modern.chron.injury_onset",
		"modern.chron.chronic_onset", "modern.chron.chronic_uncontrolled",
		"modern.chron.pet_died", "modern.chron.pet_rehomed",
		"modern.chron.therapy_paused_funds",
		"modern.chron.habit_started", "modern.chron.habit_escalated",
		"modern.chron.habit_relapsed", "modern.chron.habit_auto_lapse",
		"modern.chron.youth_bad_peer", "modern.chron.youth_expelled",
		"modern.chron.hobby_robotics_paused", "modern.chron.pro_athlete_aging_cut",
		"modern.chron.esports_aging_cut", "modern.chron.practice_malpractice_claim",
		"modern.chron.cofounder_dispute_departed",
		"modern.chron.disaster_moderate", "modern.chron.disaster_major",
		"modern.chron.disaster_tsunami", "modern.chron.world_disaster",
		"modern.chron.civil_lawsuit_lost", "modern.chron.mh_condition_onset":
		return "bad"
	default:
		return ""
	}
}

func formatItemCategoryLabel(cat string, ru bool) string {
	switch cat {
	case "gear":
		if ru {
			return "Техника"
		}
		return "Gear"
	case "transport":
		if ru {
			return "Транспорт"
		}
		return "Transport"
	case "health":
		if ru {
			return "Здоровье"
		}
		return "Health"
	case "legal":
		if ru {
			return "Право"
		}
		return "Legal"
	case "credential":
		if ru {
			return "Лицензия"
		}
		return "Credential"
	case "luxury":
		if ru {
			return "Статус"
		}
		return "Luxury"
	case "utility":
		if ru {
			return "Дом"
		}
		return "Home"
	default:
		if ru {
			return "Вещь"
		}
		return "Item"
	}
}

func formatItemBonusesText(def kernel.ItemDef, ru bool) string {
	var parts []string
	ef := def.Effects
	addPct := func(val float64, enFmt, ruFmt string) {
		if val == 0 {
			return
		}
		if ru {
			parts = append(parts, fmt.Sprintf(ruFmt, val*100))
		} else {
			parts = append(parts, fmt.Sprintf(enFmt, val*100))
		}
	}
	if ef.StudyRateBonus > 0 {
		addPct(ef.StudyRateBonus, "+%.0f%% Study", "+%.0f%% Учёба")
	}
	if ef.WorkPerfMonthly > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("+%.1f/мес. эфф.", ef.WorkPerfMonthly))
		} else {
			parts = append(parts, fmt.Sprintf("+%.1f Perf/mo", ef.WorkPerfMonthly))
		}
	}
	if ef.FreelanceYieldBonus > 0 {
		addPct(ef.FreelanceYieldBonus, "+%.0f%% Freelance", "+%.0f%% Фриланс")
	}
	if ef.RemoteInterviewAdd > 0 {
		addPct(ef.RemoteInterviewAdd, "+%.0f%% Remote Odds", "+%.0f%% Удал. оффер")
	}
	if ef.CommuteBWSave > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("-%d нагр. путь", ef.CommuteBWSave))
		} else {
			parts = append(parts, fmt.Sprintf("-%d BW Commute", ef.CommuteBWSave))
		}
	}
	if ef.RemoteBWSave > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("-%d нагр. дом", ef.RemoteBWSave))
		} else {
			parts = append(parts, fmt.Sprintf("-%d BW Work/Study", ef.RemoteBWSave))
		}
	}
	if ef.AmbientStressOffset < 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("%.1f Стресс", ef.AmbientStressOffset))
		} else {
			parts = append(parts, fmt.Sprintf("%.1f Stress", ef.AmbientStressOffset))
		}
	}
	if ef.FoodLivingDiscount > 0 {
		addPct(ef.FoodLivingDiscount, "-%.0f%% Food", "-%.0f%% Еда")
	}
	if ef.UtilLivingDiscount > 0 {
		addPct(ef.UtilLivingDiscount, "-%.0f%% Utilities", "-%.0f%% ЖКУ")
	}
	if ef.MedicalCostDiscount > 0 {
		addPct(ef.MedicalCostDiscount, "-%.0f%% Med Costs", "-%.0f%% Мед. расходы")
	}
	if ef.HealthRegenMonthly > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("+%.2f Здор./мес.", ef.HealthRegenMonthly))
		} else {
			parts = append(parts, fmt.Sprintf("+%.2f Health/mo", ef.HealthRegenMonthly))
		}
	}
	if ef.FriendDecayDiscount > 0 {
		addPct(ef.FriendDecayDiscount, "-%.0f%% Social Decay", "-%.0f%% Спад связей")
	}
	if ef.HobbySpeedBonus > 0 {
		addPct(ef.HobbySpeedBonus, "+%.0f%% Hobby Skill", "+%.0f%% Навык хобби")
	}
	if ef.ResearchOddsBonus > 0 {
		addPct(ef.ResearchOddsBonus, "+%.0f%% Research", "+%.0f%% Наука")
	}
	if ef.ExamPassOneShotEdu > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("+%.1f Обр. (разово)", ef.ExamPassOneShotEdu))
		} else {
			parts = append(parts, fmt.Sprintf("+%.1f Base Edu", ef.ExamPassOneShotEdu))
		}
	}
	if ef.NetworkingBonus > 0 {
		addPct(ef.NetworkingBonus, "+%.0f%% Network", "+%.0f%% Нетворк")
	}
	if ef.StartupCostDiscount > 0 {
		addPct(ef.StartupCostDiscount, "-%.0f%% Startup", "-%.0f%% Стартап")
	}
	if ef.AuditPenaltyDiscount > 0 {
		addPct(ef.AuditPenaltyDiscount, "-%.0f%% Audit Fee", "-%.0f%% Штраф ФНС")
	}
	if ef.DomesticBWSave > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("-%d нагр. быт", ef.DomesticBWSave))
		} else {
			parts = append(parts, fmt.Sprintf("-%d BW Home", ef.DomesticBWSave))
		}
	}
	if ef.CrimeHazardDiscount > 0 {
		addPct(ef.CrimeHazardDiscount, "-%.0f%% Crime Risk", "-%.0f%% Риск угроз")
	}
	if ef.TravelLDRStressExempt {
		if ru {
			parts = append(parts, "Без стресса от перелётов")
		} else {
			parts = append(parts, "No Travel/LDR Stress")
		}
	}
	if ef.WealthYieldBonusBps > 0 {
		pct := float64(ef.WealthYieldBonusBps) / 100.0
		if ru {
			parts = append(parts, fmt.Sprintf("+%.2f%% Дох. капитала", pct))
		} else {
			parts = append(parts, fmt.Sprintf("+%.2f%% Wealth Yield", pct))
		}
	}
	if def.AppreciationPerMonth > 0 {
		pct := def.AppreciationPerMonth * 100.0
		if ru {
			parts = append(parts, fmt.Sprintf("+%.1f%%/мес. Рост цены", pct))
		} else {
			parts = append(parts, fmt.Sprintf("+%.1f%%/mo Value", pct))
		}
	}
	for _, m := range def.GrantedModifiers {
		lbl := string(m.Stat)
		switch m.Stat {
		case "core:stat:education":
			lbl = "Education"
			if ru {
				lbl = "Образование"
			}
		case "core:stat:reputation":
			lbl = "Reputation"
			if ru {
				lbl = "Репутация"
			}
		case "core:stat:health":
			lbl = "Health"
			if ru {
				lbl = "Здоровье"
			}
		case "core:stat:stress":
			lbl = "Stress"
			if ru {
				lbl = "Стресс"
			}
		case "core:stat:credit_score":
			lbl = "Credit"
			if ru {
				lbl = "Кредит"
			}
		}
		parts = append(parts, fmt.Sprintf("%s %+.0f", lbl, m.Value))
	}
	if len(parts) == 0 && len(def.GrantedTags) > 0 {
		for _, tag := range def.GrantedTags {
			parts = append(parts, formatItemTagLabel(tag, ru))
		}
	}
	return strings.Join(parts, " · ")
}

func formatItemTagLabel(tag string, ru bool) string {
	switch tag {
	case "drivers_license":
		if ru {
			return "Водительские права"
		}
		return "Legal motor driving permit"
	case "property_insured":
		if ru {
			return "Страхование жилья"
		}
		return "Homeowners insurance active"
	case "term_life_insured":
		if ru {
			return "Страхование жизни"
		}
		return "Term life protection"
	case "basic_insured":
		if ru {
			return "Базовая медстраховка"
		}
		return "Basic catastrophic medical cover"
	case "insured":
		if ru {
			return "Частная медстраховка"
		}
		return "Private medical insurance"
	case "retained_counsel":
		if ru {
			return "Налоговый и юр. советник"
		}
		return "Retained tax & legal counsel"
	case "home_cooking":
		if ru {
			return "Домашняя кухня (-траты на еду)"
		}
		return "Home-cooking equipment"
	case "grid_resilient":
		if ru {
			return "Резервное питание"
		}
		return "Grid-resilient backup power"
	case "climate_controlled":
		if ru {
			return "Климат-контроль"
		}
		return "Climate-controlled home"
	case "ergonomic_setup":
		if ru {
			return "Эргономичное место"
		}
		return "Ergonomic workspace"
	case "connected_mobile":
		if ru {
			return "Мобильная связь"
		}
		return "Mobile connectivity"
	case "active_commute":
		if ru {
			return "Активная мобильность"
		}
		return "Active commute gear"
	case "remote_ready":
		if ru {
			return "Готов к удалёнке"
		}
		return "Remote-ready setup"
	case "pro_gear":
		if ru {
			return "Проф. оборудование"
		}
		return "Pro-grade workstation"
	case "vehicle":
		if ru {
			return "Личный транспорт"
		}
		return "Personal vehicle"
	case "ev_drivetrain":
		if ru {
			return "Электропривод"
		}
		return "Electric drivetrain"
	case "executive_polish":
		if ru {
			return "Деловой имидж"
		}
		return "Executive presence"
	case "status":
		if ru {
			return "Статус"
		}
		return "Status badge"
	case "leadership":
		if ru {
			return "Лидерство"
		}
		return "Executive leadership"
	case "fitness_gear":
		if ru {
			return "Спортивный инвентарь"
		}
		return "Fitness & training gear"
	case "arts_gear":
		if ru {
			return "Творческое оборудование"
		}
		return "Creative & studio gear"
	case "maker_gear":
		if ru {
			return "Мастерская и робототехника"
		}
		return "Electronics & maker lab"
	case "transit_pass":
		if ru {
			return "Месячный проездной"
		}
		return "Monthly transit pass"
	case "chauffeur_driven":
		if ru {
			return "Личный водитель"
		}
		return "Chauffeur service"
	case "health_wellness":
		if ru {
			return "Укрепление здоровья"
		}
		return "Health & longevity"
	case "home_security":
		if ru {
			return "Охрана дома"
		}
		return "Home security"
	case "biometric_sleep":
		if ru {
			return "Глубокое восстановление сна"
		}
		return "Sleep recovery"
	case "home_medical":
		if ru {
			return "Домашняя диагностика"
		}
		return "Home diagnostics"
	case "ev_charging":
		if ru {
			return "Зарядка и накопитель"
		}
		return "Home charging & battery"
	case "appreciating_collectible":
		if ru {
			return "Инвестиционный актив"
		}
		return "Appreciating collectible"
	case "fine_watches":
		if ru {
			return "Высокое часовое искусство"
		}
		return "Haute horlogerie"
	case "wine_cellar":
		if ru {
			return "Винный погреб"
		}
		return "Investment cellar"
	case "blue_chip_art":
		if ru {
			return "Мировое искусство"
		}
		return "Blue-chip art"
	case "classic_car":
		if ru {
			return "Классическое авто"
		}
		return "Collector car"
	case "marine_vessel":
		if ru {
			return "Морское судно"
		}
		return "Marine vessel"
	case "private_aviation":
		if ru {
			return "Частная авиация"
		}
		return "Private aviation"
	case "gym_club":
		if ru {
			return "Клуб здоровья"
		}
		return "Athletic & recovery club"
	case "personal_trainer":
		if ru {
			return "Персональный тренинг"
		}
		return "Personal coaching"
	case "domestic_staff":
		if ru {
			return "Персонал по дому"
		}
		return "Household staff"
	case "concierge_medicine":
		if ru {
			return "Личный врач"
		}
		return "Concierge medicine"
	case "private_security":
		if ru {
			return "Личная охрана"
		}
		return "Executive protection"
	case "wealth_manager":
		if ru {
			return "Управляющий капиталом"
		}
		return "Wealth advisory"
	default:
		return strings.ReplaceAll(tag, "_", " ")
	}
}

func storeAisleOrder(aisle string) int {
	switch aisle {
	case "tech_office":
		return 0
	case "mobility":
		return 1
	case "home_appliances":
		return 2
	case "personal_luxury":
		return 3
	case "hobby_fitness":
		return 4
	case "ultra_luxury":
		return 5
	default:
		return 6
	}
}

// QueryItems projects Surface 1 (Consumer Store durable goods, owned gear, and Real Estate) plus Plans summary.
func (e *Engine) QueryItems(lang string) ItemsView {
	ws := e.State
	ru := lang == "ru"
	v := ItemsView{CashSymbol: "$", CashCurrency: kernel.ReserveCurrency}
	if ws.ActiveActorID == 0 {
		return v
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	var pc modern.PersonComponent
	var hasPC bool
	var city modern.CityComponent
	var hasCity bool
	var cc modern.CountryComponent
	var hasCC bool
	var carPtr *modern.CareerComponent
	if pComp, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		pc = pComp
		hasPC = true
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			city, hasCity, _ = kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			if cty, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okC {
				cc = cty
				hasCC = true
				v.CashCurrency = cc.Currency
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
			}
		}
	}
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		carPtr = &car
	}
	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)
	v.HomeQuote = e.EstimateCityHomeQuote(lang)

	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if hasCity {
		cityPtr = &city
	}
	if hasCC {
		ccPtr = &cc
	}
	perMo := "/mo"
	if ru {
		perMo = "/мес."
	}

	ownedDefSet := make(map[string]bool)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive {
			continue
		}
		switch ent.Kind {
		case kernel.KindItem:
			ic, ok, _ := kernel.GetComponent[modern.ItemComponent](ent, e.Components, modern.CompItem)
			if !ok {
				continue
			}
			def := kernel.ItemDef{ID: ic.DefID, NameKey: ent.NameRef.Key, Liquidity: ic.Liquidity, UpkeepPerMonth: ic.UpkeepMonthly}
			var hasDef bool
			if e.Bundle != nil {
				if d, exists := e.Bundle.Items[ic.DefID]; exists {
					def = d
					hasDef = true
				}
			}
			surface := ic.Surface
			if surface == "" && hasDef {
				surface = string(def.EffectiveSurface())
			}
			if surface == "" {
				surface = string(kernel.SurfaceStore)
			}
			if surface == string(kernel.SurfaceSubscription) {
				if ic.SubscriptionActive {
					v.ActivePlansCount++
					upLoc := ic.UpkeepMonthly
					if hasDef && ccPtr != nil {
						_, dyn := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD)
						if dyn > 0 {
							upLoc = dyn
						}
					}
					v.ActivePlansMonthlyLocal += modern.ConvertCurrencyFX(ws, upLoc, ic.Currency, v.CashCurrency)
				}
				continue
			}
			if surface != string(kernel.SurfaceStore) {
				continue
			}
			ownedDefSet[ic.DefID] = true
			upkeep := ""
			if ic.UpkeepMonthly > 0 {
				upLoc := ic.UpkeepMonthly
				if hasDef && ccPtr != nil {
					_, dyn := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD)
					if dyn > 0 {
						upLoc = dyn
					}
				}
				upkeep = e.FormatDisplayMoney(upLoc, v.CashCurrency) + perMo
			}
			icCopy := ic
			icCopy.Surface = surface
			resale := modern.EstimateItemResaleValue(icCopy, ws.Clock.Tick)
			var depPct, appPct float64
			if ic.PurchasePrice > 0 && ic.Liquidity > 0 {
				fullBase := float64(ic.PurchasePrice) * ic.Liquidity
				if fullBase > 0 {
					if ic.AppreciationPerMonth > 0 && float64(resale) > fullBase {
						appPct = (float64(resale) / fullBase) - 1.0
					} else {
						depPct = math.Max(0, 1.0-(float64(resale)/fullBase))
					}
				}
			}
			originName := ic.HeirloomOriginNameEN
			if ru && ic.HeirloomOriginNameRU != "" {
				originName = ic.HeirloomOriginNameRU
			}
			v.OwnedItems = append(v.OwnedItems, OwnedItemRow{
				EntityID:             ent.ID,
				DefID:                ic.DefID,
				Name:                 e.RenderTextRef(lang, ent.NameRef),
				CategoryText:         formatItemCategoryLabel(def.Category, ru),
				Surface:              surface,
				StoreAisle:           def.StoreAisle,
				Slot:                 def.Slot,
				PriceText:            e.FormatDisplayMoney(ic.PurchasePrice, ic.Currency),
				ResaleLocal:          resale,
				ResaleText:           e.FormatDisplayMoney(resale, ic.Currency),
				DepreciationPct:      depPct,
				AppreciationPerMonth: ic.AppreciationPerMonth,
				AppreciationPct:      appPct,
				UpkeepText:           upkeep,
				BonusesText:          formatItemBonusesText(def, ru),
				UpkeepLapsed:         ic.UpkeepLapsed,
				SubscribedMonths:     ic.SubscribedMonths,
				IsHeirloom:           ic.IsHeirloom,
				HeirloomOriginName:   originName,
				HeirloomGenCount:     ic.HeirloomGenCount,
			})
		case kernel.KindProperty:
			prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
			if !ok {
				continue
			}
			cityName := ""
			ctryISO := ""
			ctryName := ""
			var propCountryID kernel.EntityID
			propIdx := 1.0
			if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
				cityName = e.RenderTextRef(lang, cEnt.NameRef)
				if ciComp, hasCI, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); hasCI {
					propCountryID = ciComp.CountryID
					if ciComp.PropertyIndex > 0 {
						propIdx = ciComp.PropertyIndex
					}
					if ctEnt := ws.Entities.Get(ciComp.CountryID); ctEnt != nil {
						ctryName = e.RenderTextRef(lang, ctEnt.NameRef)
						if pcc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); hasCC {
							ctryISO = pcc.ISO3
						}
					}
				}
			}
			modern.NormalizePropertyDefaults(&prop, propIdx)
			isCRE := modern.IsCommercialPropertyClass(prop.PropertyClass)
			var areaSqm float64
			switch {
			case isCRE:
				areaSqm = float64(modern.LookupCommercialSpec(prop.PropertyClass, prop.PropertyTier).FloorAreaSqm)
			case modern.IsMultifamilyPropertyClass(prop.PropertyClass):
				areaSqm = float64(modern.LookupMultifamilySpec(prop.PropertyTier).FloorAreaSqm)
			case modern.IsLandAgriPropertyClass(prop.PropertyClass):
				areaSqm = float64(modern.LookupLandAgriSpec(prop.PropertyTier).FloorAreaSqm)
			default:
				rs := modern.LookupResidentialTier(prop.PropertyTier)
				areaSqm = math.Round(rs.BaseAreaSqm * clampFloat(propIdx, 0.8, 1.3))
			}
			var loanRem kernel.Amount
			loanID := prop.LoanEntityID
			if loanID != 0 {
				if lEnt := ws.Entities.Get(loanID); lEnt != nil && lEnt.Alive {
					if lc, hasL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan); hasL {
						loanRem = lc.RemainingPrincipal
					}
				}
			}
			loanRemTxt := ""
			if loanRem > 0 {
				loanRemTxt = e.FormatDisplayMoney(loanRem, prop.Currency)
			}
			bizName := ""
			if prop.OccupiedByBusinessID != 0 {
				if bEnt := ws.Entities.Get(prop.OccupiedByBusinessID); bEnt != nil {
					bizName = e.RenderTextRef(lang, bEnt.NameRef)
				}
			}
			coOwnerName := ""
			if prop.CoOwnerID != 0 {
				if coEnt := ws.Entities.Get(prop.CoOwnerID); coEnt != nil && coEnt.Alive {
					coOwnerName = e.RenderTextRef(lang, coEnt.NameRef)
				}
			}
			renoMonthsLeft := 0
			if prop.PendingRenovationLevel > 0 && prop.RenovationLockUntil > ws.Clock.Tick {
				renoMonthsLeft = int(prop.RenovationLockUntil - ws.Clock.Tick)
			}
			gvAsset := false
			for _, vr := range pc.ActiveVisas {
				if vr.LockedAssetID == ent.ID && (vr.Kind == modern.VisaInvestor || vr.Kind == modern.VisaPermanentRes) {
					gvAsset = true
					break
				}
			}
			tierLabel := propertyTierLabel(lang, prop.PropertyClass, prop.PropertyTier)
			useMode := modern.NormalizePropertyUseMode(prop)
			ownerSharePct := float64(modern.PropertyOwnerShareBps(prop)) / 100.0
			v.OwnedProperties = append(v.OwnedProperties, PropertyRow{
				EntityID:               ent.ID,
				Name:                   e.RenderTextRef(lang, ent.NameRef),
				CityName:               cityName,
				CountryISO3:            ctryISO,
				CountryName:            ctryName,
				IsForeign:              propCountryID != 0 && propCountryID != pc.ResidenceCountryID,
				ValueText:              e.FormatDisplayMoney(prop.CurrentValue, prop.Currency),
				FloorAreaText:          i18n.FormatArea(areaSqm, e.MeasurementUnits(), lang),
				IsPrimary:              prop.IsPrimary,
				UseMode:                useMode,
				UseModeText:            propertyUseModeLabel(lang, useMode),
				ManagedByAgency:        prop.ManagedByAgency,
				PropertyClass:          prop.PropertyClass,
				PropertyClassText:      propertyClassLabel(lang, prop.PropertyClass),
				PropertyTier:           prop.PropertyTier,
				PropertyTierText:       tierLabel,
				IsCommercial:           isCRE,
				Condition:              prop.Condition,
				RenovationLevel:        prop.RenovationLevel,
				PendingRenovationLevel: prop.PendingRenovationLevel,
				RenovationMonthsLeft:   renoMonthsLeft,
				RentAskMult:            prop.RentAskMult,
				VacantMonths:           prop.VacantMonths,
				TenantEvictionActive:   prop.TenantEvictionActive,
				DistressedPurchase:     prop.DistressedPurchase,
				RezonedBonusPct:        int(prop.RezonedBonusBps / 100),
				CoOwnerID:              prop.CoOwnerID,
				CoOwnerName:            coOwnerName,
				CoOwnerSharePct:        ownerSharePct,
				JointMortgage:          prop.JointMortgage,
				TotalUnits:             prop.TotalUnits,
				OccupiedUnits:          prop.OccupiedUnits,
				GoldenVisaAsset:        gvAsset,
				OccupiedByBusinessID:   prop.OccupiedByBusinessID,
				OccupiedByBizName:      bizName,
				LoanEntityID:           loanID,
				LoanRemainingLocal:     loanRem,
				LoanRemainingText:      loanRemTxt,
				CapacityHeadcount:      prop.CapacityHeadcount,
				Currency:               prop.Currency,
			})
		default:
		}
	}

	v.ActivePlansMonthlyText = e.FormatDisplayMoney(v.ActivePlansMonthlyLocal, v.CashCurrency)

	if e.Bundle != nil {
		var ids []string
		for id, def := range e.Bundle.Items {
			if def.FeatureGate != "" {
				continue
			}
			if def.EffectiveSurface() == kernel.SurfaceStore {
				ids = append(ids, id)
			}
		}
		slices.SortFunc(ids, func(a, b string) int {
			da, db := e.Bundle.Items[a], e.Bundle.Items[b]
			if oa, ob := storeAisleOrder(da.StoreAisle), storeAisleOrder(db.StoreAisle); oa != ob {
				if oa < ob {
					return -1
				}
				return 1
			}
			if da.BasePrice != db.BasePrice {
				if da.BasePrice < db.BasePrice {
					return -1
				}
				return 1
			}
			return strings.Compare(a, b)
		})
		var storeCtyID kernel.EntityID
		if cityPtr != nil {
			storeCtyID = cityPtr.CountryID
		} else if hasPC {
			storeCtyID = pc.ResidenceCountryID
		}
		_, _, tradeWar := macroCreditHooks(ws, e.Components, storeCtyID)
		for _, id := range ids {
			def := e.Bundle.Items[id]
			elig := itemEligibilityResult{Eligible: true}
			if hasPC {
				elig = e.evaluateItemEligibility(ws, actor, pc, cc, def)
			}
			alreadyOwned := ownedDefSet[def.ID]
			eligibilityBlocked := !elig.Eligible && !elig.AlreadyOwned
			priceLoc, upkeepLoc := modern.ComputeItemPricingWithShock(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD, tradeWar)
			upkeepTxt := ""
			if upkeepLoc > 0 {
				upkeepTxt = e.FormatDisplayMoney(upkeepLoc, v.CashCurrency) + perMo
			}
			reason := elig.ReasonEN
			if ru {
				reason = elig.ReasonRU
			}
			v.Catalog = append(v.Catalog, CatalogItemRow{
				DefID:                def.ID,
				Name:                 e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil)),
				Category:             def.Category,
				CategoryText:         formatItemCategoryLabel(def.Category, ru),
				Surface:              string(def.EffectiveSurface()),
				StoreAisle:           def.StoreAisle,
				Slot:                 def.Slot,
				PriceLocal:           priceLoc,
				UpkeepLocal:          upkeepLoc,
				PriceText:            e.FormatDisplayMoney(priceLoc, v.CashCurrency),
				UpkeepText:           upkeepTxt,
				BonusesText:          formatItemBonusesText(def, ru),
				DepreciationPerMonth: def.DepreciationPerMonth,
				AppreciationPerMonth: def.AppreciationPerMonth,
				AlreadyOwned:         alreadyOwned,
				EligibilityBlocked:   eligibilityBlocked,
				EligibilityReason:    reason,
				CooldownMonths:       elig.CooldownMonths,
				NonResellable:        def.Liquidity <= 0,
				CanAutoFinance:       slices.Contains(def.GrantedTags, "vehicle") && def.EffectiveSurface() == kernel.SurfaceStore,
			})
		}
	}
	return v
}

func matchesCredentialDomain(pc modern.PersonComponent, car *modern.CareerComponent, def kernel.ItemDef) bool {
	if def.CivicPermit {
		return true
	}
	for _, maj := range def.RequiredMajors {
		if pc.EnrolledMajor == maj || pc.EnrolledMinorMajor == maj {
			return true
		}
		for _, ed := range pc.EarnedDegrees {
			if ed.MajorID == maj || ed.MinorMajorID == maj {
				return true
			}
		}
	}
	for _, sec := range def.RequiredSectors {
		if car != nil && car.EmployerID != 0 && car.SectorID == sec {
			return true
		}
		for _, hist := range pc.CareerHistory {
			if hist.SectorID == sec {
				return true
			}
		}
	}
	return false
}

// QueryCredentials projects Surface 2 (Statutory Board Licenses, Civic Permits, and Industry Certifications).
func (e *Engine) QueryCredentials(lang string, showAll bool) CredentialsView {
	ws := e.State
	ru := lang == "ru"
	v := CredentialsView{CashSymbol: "$", CashCurrency: kernel.ReserveCurrency, ShowAll: showAll}
	if ws.ActiveActorID == 0 {
		return v
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	var pc modern.PersonComponent
	var hasPC bool
	var city modern.CityComponent
	var hasCity bool
	var cc modern.CountryComponent
	var hasCC bool
	var carPtr *modern.CareerComponent
	if pComp, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		pc = pComp
		hasPC = true
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			city, hasCity, _ = kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			if cty, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okC {
				cc = cty
				hasCC = true
				v.CountryISO3 = cc.ISO3
				v.CashCurrency = cc.Currency
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
			}
		}
	}
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		carPtr = &car
	}
	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)

	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if hasCity {
		cityPtr = &city
	}
	if hasCC {
		ccPtr = &cc
	}

	ownedICByDef := make(map[string]modern.ItemComponent)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindItem {
			continue
		}
		ic, ok, _ := kernel.GetComponent[modern.ItemComponent](ent, e.Components, modern.CompItem)
		if !ok {
			continue
		}
		var def kernel.ItemDef
		var hasDef bool
		if e.Bundle != nil {
			def, hasDef = e.Bundle.Items[ic.DefID]
		}
		surface := ic.Surface
		if surface == "" && hasDef {
			surface = string(def.EffectiveSurface())
		}
		if surface != string(kernel.SurfaceCredential) {
			continue
		}
		ownedICByDef[ic.DefID] = ic
		v.OwnedCredentials = append(v.OwnedCredentials, OwnedItemRow{
			EntityID:     ent.ID,
			DefID:        ic.DefID,
			Name:         e.RenderTextRef(lang, ent.NameRef),
			CategoryText: formatItemCategoryLabel(def.Category, ru),
			Surface:      surface,
			PriceText:    e.FormatDisplayMoney(ic.PurchasePrice, ic.Currency),
			BonusesText:  formatItemBonusesText(def, ru),
			CountryISO3:  ic.JurisdictionISO3,
		})
	}

	if e.Bundle == nil {
		return v
	}
	var ids []string
	for id, def := range e.Bundle.Items {
		if def.FeatureGate != "" {
			continue
		}
		if def.EffectiveSurface() == kernel.SurfaceCredential {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		da, db := e.Bundle.Items[a], e.Bundle.Items[b]
		if da.BasePrice != db.BasePrice {
			if da.BasePrice < db.BasePrice {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	})

	var credCtyID kernel.EntityID
	if cityPtr != nil {
		credCtyID = cityPtr.CountryID
	} else if hasPC {
		credCtyID = pc.ResidenceCountryID
	}
	_, _, credTradeWar := macroCreditHooks(ws, e.Components, credCtyID)
	for _, id := range ids {
		def := e.Bundle.Items[id]
		elig := itemEligibilityResult{Eligible: true}
		if hasPC {
			elig = e.evaluateItemEligibility(ws, actor, pc, cc, def)
		}
		ownedIC, hasOwned := ownedICByDef[def.ID]
		alreadyOwned := hasOwned && !elig.NeedsRecert
		eligibilityBlocked := !elig.Eligible && !elig.AlreadyOwned
		relevant := alreadyOwned || elig.NeedsRecert || elig.Eligible || elig.CooldownMonths > 0 || matchesCredentialDomain(pc, carPtr, def)
		if !showAll && !relevant {
			v.HiddenCount++
			continue
		}
		priceLoc, _ := modern.ComputeItemPricingWithShock(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD, credTradeWar)
		recertTxt := ""
		recertPct := 0
		if elig.NeedsRecert {
			feeMult := elig.RecertFeeMult
			if feeMult <= 0 {
				feeMult = 0.35
			}
			recertPct = int(math.Round(feeMult * 100))
			priceLoc = kernel.Amount(math.Round(float64(priceLoc) * feeMult))
			if priceLoc < 100 {
				priceLoc = 100
			}
			recertTxt = e.FormatDisplayMoney(priceLoc, v.CashCurrency)
		}
		examOdds := 0.0
		if hasPC && def.ExamBaseOdds > 0 && def.ExamBaseOdds < 1.0 {
			examOdds = e.computeCredentialExamOddsWithRecert(ws, actor, pc, def, elig).FinalOdds
		}
		reason := elig.ReasonEN
		if ru {
			reason = elig.ReasonRU
		}
		validLocal := hasOwned && !elig.NeedsRecert && (!def.JurisdictionScoped || ownedIC.JurisdictionISO3 == "" || cc.ISO3 == "" || modern.EvaluateLicenseReciprocity(ownedIC.JurisdictionISO3, cc.ISO3, def.ID).AutomaticRecognition)
		row := CatalogItemRow{
			DefID:              def.ID,
			Name:               e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil)),
			Category:           def.Category,
			CategoryText:       formatItemCategoryLabel(def.Category, ru),
			Surface:            string(kernel.SurfaceCredential),
			PriceLocal:         priceLoc,
			PriceText:          e.FormatDisplayMoney(priceLoc, v.CashCurrency),
			BonusesText:        formatItemBonusesText(def, ru),
			AlreadyOwned:       alreadyOwned,
			EligibilityBlocked: eligibilityBlocked,
			EligibilityReason:  reason,
			ExamOdds:           examOdds,
			CooldownMonths:     elig.CooldownMonths,
			NeedsRecert:        elig.NeedsRecert,
			RecertFeePct:       recertPct,
			RecertFeeText:      recertTxt,
			ValidInCurrentISO:  validLocal,
			NonResellable:      true,
		}
		if def.JurisdictionScoped || def.CivicPermit {
			v.Licenses = append(v.Licenses, row)
		} else {
			v.Certifications = append(v.Certifications, row)
		}
	}
	return v
}

// QuerySubscriptions projects Surface 3 (Recurring Cancellable Plans & Insurance Policies).
func (e *Engine) QuerySubscriptions(lang string) SubscriptionsView {
	ws := e.State
	ru := lang == "ru"
	v := SubscriptionsView{CashSymbol: "$", CashCurrency: kernel.ReserveCurrency}
	if ws.ActiveActorID == 0 {
		return v
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	var pc modern.PersonComponent
	var hasPC bool
	var city modern.CityComponent
	var hasCity bool
	var cc modern.CountryComponent
	var hasCC bool
	var carPtr *modern.CareerComponent
	if pComp, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		pc = pComp
		hasPC = true
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			city, hasCity, _ = kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			if cty, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okC {
				cc = cty
				hasCC = true
				v.CountryISO3 = cc.ISO3
				v.CashCurrency = cc.Currency
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
			}
		}
	}
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		carPtr = &car
	}
	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)

	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if hasCity {
		cityPtr = &city
	}
	if hasCC {
		ccPtr = &cc
	}
	v.HealthcareRegime = modern.CountryHealthcareRegime(cc.ISO3, int64(cc.GDPPerCapitaUSD))
	v.HealthcareRegimeText = e.RenderTextRef(lang, kernel.NewTextRef("modern.healthcare.regime."+v.HealthcareRegime, nil))

	perMo := "/mo"
	if ru {
		perMo = "/мес."
	}

	activeByDef := make(map[string]modern.ItemComponent)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindItem {
			continue
		}
		ic, ok, _ := kernel.GetComponent[modern.ItemComponent](ent, e.Components, modern.CompItem)
		if !ok {
			continue
		}
		var def kernel.ItemDef
		var hasDef bool
		if e.Bundle != nil {
			def, hasDef = e.Bundle.Items[ic.DefID]
		}
		surface := ic.Surface
		if surface == "" && hasDef {
			surface = string(def.EffectiveSurface())
		}
		if surface != string(kernel.SurfaceSubscription) || !ic.SubscriptionActive {
			continue
		}
		upLoc := ic.UpkeepMonthly
		if hasDef && ccPtr != nil {
			_, dyn := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD)
			if dyn > 0 {
				upLoc = dyn
			}
		}
		activeByDef[ic.DefID] = ic
		v.TotalMonthlyLocal += modern.ConvertCurrencyFX(ws, upLoc, v.CashCurrency, v.CashCurrency)
		v.ActivePlans = append(v.ActivePlans, OwnedItemRow{
			EntityID:         ent.ID,
			DefID:            ic.DefID,
			Name:             e.RenderTextRef(lang, ent.NameRef),
			CategoryText:     formatItemCategoryLabel(def.Category, ru),
			Surface:          surface,
			Slot:             def.Slot,
			UpkeepText:       e.FormatDisplayMoney(upLoc, v.CashCurrency) + perMo,
			BonusesText:      formatItemBonusesText(def, ru),
			UpkeepLapsed:     ic.UpkeepLapsed,
			SubscribedMonths: ic.SubscribedMonths,
		})
	}
	v.TotalMonthlyText = e.FormatDisplayMoney(v.TotalMonthlyLocal, v.CashCurrency) + perMo

	if e.Bundle == nil {
		return v
	}
	var ids []string
	for id, def := range e.Bundle.Items {
		if def.FeatureGate != "" {
			continue
		}
		if def.ID == "basic_health_plan" && v.HealthcareRegime == modern.HealthcareRegimeUniversal {
			continue
		}
		if def.EffectiveSurface() == kernel.SurfaceSubscription {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		da, db := e.Bundle.Items[a], e.Bundle.Items[b]
		if da.UpkeepPerMonth != db.UpkeepPerMonth {
			if da.UpkeepPerMonth < db.UpkeepPerMonth {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	})
	for _, id := range ids {
		def := e.Bundle.Items[id]
		elig := itemEligibilityResult{Eligible: true}
		if hasPC {
			elig = e.evaluateItemEligibility(ws, actor, pc, cc, def)
		}
		_, isActive := activeByDef[def.ID]
		_, upLoc := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD)
		reason := elig.ReasonEN
		if ru {
			reason = elig.ReasonRU
		}
		v.Catalog = append(v.Catalog, CatalogItemRow{
			DefID:              def.ID,
			Name:               e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil)),
			Category:           def.Category,
			CategoryText:       formatItemCategoryLabel(def.Category, ru),
			Surface:            string(kernel.SurfaceSubscription),
			Slot:               def.Slot,
			PriceLocal:         upLoc,
			UpkeepLocal:        upLoc,
			PriceText:          e.FormatDisplayMoney(upLoc, v.CashCurrency) + perMo,
			UpkeepText:         e.FormatDisplayMoney(upLoc, v.CashCurrency) + perMo,
			BonusesText:        formatItemBonusesText(def, ru),
			AlreadyOwned:       isActive,
			EligibilityBlocked: !elig.Eligible && !elig.AlreadyOwned,
			EligibilityReason:  reason,
			NonResellable:      true,
			SubscriptionActive: isActive,
		})
	}
	return v
}

type actorNewsContext struct {
	countryIDs        map[kernel.EntityID]bool
	countryNames      map[string]bool
	currencies        map[kernel.ResourceID]bool
	sectorIDs         map[string]bool
	firmIDs           map[kernel.EntityID]bool
	ageYears          int
	hasDefaulted      bool
	hasActiveInv      bool
	hasDebtOrMortgage bool
	actorEntityID     kernel.EntityID
}

func (e *Engine) buildActorNewsContext() actorNewsContext {
	ctx := actorNewsContext{
		countryIDs:   make(map[kernel.EntityID]bool),
		countryNames: make(map[string]bool),
		currencies:   make(map[kernel.ResourceID]bool),
		sectorIDs:    make(map[string]bool),
		firmIDs:      make(map[kernel.EntityID]bool),
	}
	ws := e.State
	if ws == nil || ws.ActiveActorID == 0 {
		return ctx
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return ctx
	}
	ctx.actorEntityID = actor.ID
	addCountry := func(cid kernel.EntityID) {
		if cid == 0 {
			return
		}
		ctx.countryIDs[cid] = true
		if cEnt := ws.Entities.Get(cid); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok {
				if cc.Currency != "" {
					ctx.currencies[cc.Currency] = true
				}
				if cc.ISO3 != "" {
					ctx.countryNames[strings.ToLower(cc.ISO3)] = true
				}
			}
			for _, lng := range []string{"en", "ru"} {
				name := strings.ToLower(strings.TrimSpace(e.RenderTextRef(lng, cEnt.NameRef)))
				if name != "" {
					ctx.countryNames[name] = true
				}
			}
		}
	}
	addCityCountry := func(cityID kernel.EntityID) {
		if cityEnt := ws.Entities.Get(cityID); cityEnt != nil {
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); ok {
				addCountry(ci.CountryID)
			}
		}
	}
	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		ctx.ageYears = pc.AgeYears
		addCountry(pc.ResidenceCountryID)
		addCountry(pc.TaxResidencyCountryID)
		addCityCountry(pc.ResidenceCityID)
	}
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		ctx.firmIDs[car.EmployerID] = true
		if car.SectorID != "" {
			ctx.sectorIDs[car.SectorID] = true
		}
		if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, e.Components, modern.CompFirm); hasF {
				addCityCountry(fc.CityID)
				if fc.SectorID != "" {
					ctx.sectorIDs[fc.SectorID] = true
				}
			}
		}
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive {
			continue
		}
		switch ent.Kind {
		case kernel.KindMarket:
			mQty := int64(math.Round(edge.Meta["qty_millis"]))
			if mQty <= 0 {
				mQty = int64(math.Round(edge.Meta["qty"])) * 1000
			}
			if mQty > 0 {
				ctx.hasActiveInv = true
				if mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket); ok {
					addCountry(mc.CountryID)
					if mc.SectorID != "" {
						ctx.sectorIDs[mc.SectorID] = true
					}
					if mc.Currency != "" {
						ctx.currencies[mc.Currency] = true
					}
				}
			}
		case kernel.KindItem:
			if dep, okD, _ := kernel.GetComponent[modern.DepositComponent](ent, e.Components, modern.CompDeposit); okD && dep.Principal > 0 {
				ctx.hasActiveInv = true
				addCountry(dep.CountryID)
			} else if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](ent, e.Components, modern.CompBond); ok && bc.Principal > 0 {
				ctx.hasActiveInv = true
				addCountry(bc.CountryID)
			}
		case kernel.KindFirm, kernel.KindBusiness:
			ctx.hasActiveInv = true
			ctx.firmIDs[ent.ID] = true
			if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ent, e.Components, modern.CompFirm); ok {
				addCityCountry(fc.CityID)
				if fc.SectorID != "" {
					ctx.sectorIDs[fc.SectorID] = true
				}
			}
		case kernel.KindProperty:
			if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty); ok {
				addCityCountry(prop.CityID)
			}
		default:
			// Other owned entity kinds do not contribute country/sector news filters.
		}
	}
	for res := range ws.Ledger.Defs {
		if ws.Ledger.Balance(actor.ID, res) > 0 {
			ctx.currencies[res] = true
		}
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer != actor.ID {
			continue
		}
		if c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt {
			ctx.hasDebtOrMortgage = true
		}
		if c.MissedStreak > 0 {
			ctx.hasDefaulted = true
		}
	}
	return ctx
}

func (e *Engine) isWorldNewsRelevantToActor(entry kernel.ChronicleEntry, rel actorNewsContext) bool {
	if rel.actorEntityID == 0 {
		return true
	}
	matchesCountryParam := func(p kernel.ParamValue) bool {
		if p.Kind == kernel.ParamEntityRef && p.EntityID != 0 {
			return rel.countryIDs[p.EntityID]
		}
		if p.Kind == kernel.ParamString && p.Str != "" {
			return rel.countryNames[strings.ToLower(strings.TrimSpace(p.Str))]
		}
		return false
	}
	hasFinancialExposure := rel.hasActiveInv || rel.hasDebtOrMortgage
	switch entry.Text.Key {
	case "modern.chron.policy_rate":
		// Central bank rate changes only matter on Desk for adults with active loans, mortgages, investments, or businesses.
		if rel.ageYears < 18 || !hasFinancialExposure {
			return false
		}
		if cp, ok := entry.Text.Params["Country"]; ok {
			return matchesCountryParam(cp)
		}
		return false
	case "modern.chron.election", "modern.chron.capital_controls", "modern.chron.country_promoted":
		// Young children (< 14) are insulated from national political/macro churn on Desk (all news stays on World tab).
		if rel.ageYears < 14 {
			return false
		}
		if cp, ok := entry.Text.Params["Country"]; ok {
			return matchesCountryParam(cp)
		}
		return false
	case "modern.chron.redenom":
		if rel.ageYears < 14 {
			return false
		}
		if cp, ok := entry.Text.Params["Currency"]; ok && cp.Str != "" {
			return rel.currencies[kernel.ResourceID(cp.Str)]
		}
		return false
	case "modern.chron.firm_bankrupt":
		if rel.ageYears < 18 {
			return false
		}
		fp, ok := entry.Text.Params["Firm"]
		if !ok || fp.EntityID == 0 {
			return false
		}
		if rel.firmIDs[fp.EntityID] {
			return true
		}
		if fEnt := e.State.Entities.Get(fp.EntityID); fEnt != nil {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, e.Components, modern.CompFirm); hasF {
				inRelevantCountry := false
				if cityEnt := e.State.Entities.Get(fc.CityID); cityEnt != nil {
					if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); hasCi {
						inRelevantCountry = rel.countryIDs[ci.CountryID]
					}
				}
				return inRelevantCountry && rel.sectorIDs[fc.SectorID]
			}
		}
		return false
	case "modern.chron.tech_wave_phase":
		wp, ok := entry.Text.Params["Wave"]
		if !ok || wp.Ref == nil {
			return false
		}
		waveID := strings.TrimPrefix(wp.Ref.Key, "modern.techwave.")
		waves, _ := e.QueryTechWaves("en")
		for _, wd := range waves {
			if wd.ID == waveID {
				return rel.sectorIDs[wd.BoostSectorID] || rel.sectorIDs[wd.DisruptSectorID]
			}
		}
		return false
	case "modern.chron.contract_default":
		return rel.hasDefaulted
	default:
		if cp, ok := entry.Text.Params["Country"]; ok {
			return matchesCountryParam(cp)
		}
		return false
	}
}

// isWorldNewsEntry classifies global macro, politics, FX redenomination, global tech wave transitions,
// and background AI firm closures as World News so they never mix into the character's personal Life Story.
func isWorldNewsEntry(entry kernel.ChronicleEntry) bool {
	return kernel.IsWorldNewsEntry(entry)
}

// FormatInterruptChoiceEffects returns a clean, human-readable summary of the real simulation effects
// applied by storyletID + choiceID (sourced directly from pack storylet definitions).
func (e *Engine) FormatInterruptChoiceEffects(lang, storyletID, choiceID string) string {
	ru := lang == "ru"
	if storyletID == "tax_enforcement_hearing" {
		switch choiceID {
		case "settle_fine":
			if ru {
				return "Оплата штрафа (12% офшора + 1.5% кэша / мин. $15,000) · Снятие обвинений"
			}
			return "Pay compliance fine (12% offshore + 1.5% liquid / min $15,000) · Clear indictment"
		case "contest_trial":
			if ru {
				return "Судебное разбирательство · Победа снимает обвинения, поражение — 12 мес. заключения"
			}
			return "Court trial · Acquittal clears charges, loss brings 12-month custody"
		case "deferred_plan":
			if ru {
				return "Отсрочка блокировки активов · Под проверкой · Риск комплаенса +15 · Стресс +6 · Репутация -4"
			}
			return "Stall asset freeze · Under Audit · Compliance Risk +15 · Stress +6 · Reputation -4"
		}
	}
	if storyletID == "autopilot_guardrail" {
		if ru {
			return "Поставить на паузу для проверки здоровья, стресса и финансов"
		}
		return "Pause simulation to review your health, stress, and finances"
	}
	if summary := e.formatDynamicCareerInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatHealthInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatHabitInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatReproductionInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatEstateInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatConscriptionInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatDisasterInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatV0211InterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatCivilInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if e.Bundle == nil {
		return ""
	}
	st, ok := e.Bundle.Storylets[storyletID]
	if !ok {
		return ""
	}
	var ch *modern.StoryletChoiceDef
	for i := range st.Choices {
		if st.Choices[i].ID == choiceID {
			ch = &st.Choices[i]
			break
		}
	}
	if ch == nil {
		return ""
	}
	usCPI := modern.USCPIIndex(e.State, e.Components)
	var usRedenom float64
	if e.State != nil {
		usRedenom = e.State.RedenomFactor[kernel.ReserveCurrency]
	}
	var parts []string
	if ch.CostUSD > 0 {
		costBase := ch.CostUSD
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if disc := e.medicalStoryletDiscount(e.State, actor, st); disc > 0 {
				costBase = applyPercentDiscountAmount(costBase, disc)
			}
		}
		dispUSD := modern.ScaleLocalReal2026(costBase, usCPI, usRedenom)
		costTxt := e.FormatDisplayMoney(dispUSD, kernel.ReserveCurrency)
		if ru {
			parts = append(parts, "Стоимость "+costTxt)
		} else {
			parts = append(parts, "Cost "+costTxt)
		}
	}
	if ch.CashDeltaUSD > 0 {
		dispUSD := modern.ScaleLocalReal2026(ch.CashDeltaUSD, usCPI, usRedenom)
		cashTxt := e.FormatDisplayMoney(dispUSD, kernel.ReserveCurrency)
		if ru {
			parts = append(parts, "Доход +"+cashTxt)
		} else {
			parts = append(parts, "Cash +"+cashTxt)
		}
	}
	addDelta := func(val float64, enName, ruName string) {
		if val == 0 {
			return
		}
		name := enName
		if ru {
			name = ruName
		}
		parts = append(parts, fmt.Sprintf("%s %+.0f", name, val))
	}
	stressDelta := ch.StressDelta
	if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
		if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); hasPC {
			stressDelta = modern.EffectiveChoiceStressDelta(ch.StressDelta, pc.Traits, ch.TraitAffinity, ch.TraitConflict)
		}
	}
	addDelta(ch.HealthDelta, "Health", "Здоровье")
	addDelta(stressDelta, "Stress", "Стресс")
	addDelta(ch.EducationDelta, "Education", "Образование")
	addDelta(ch.ReputationDelta, "Reputation", "Репутация")
	addDelta(ch.CreditDelta, "Credit", "Кредит")
	if ch.FocusMode == string(kernel.FocusRecover) {
		if ru {
			parts = append(parts, "Фокус: Отдых")
		} else {
			parts = append(parts, "Focus: Rest")
		}
	}
	addDelta(ch.RelStrengthDelta, "Bonds", "Отношения")
	addDelta(ch.PropertyConditionDelta, "Property Cond", "Сост. жилья")
	if ch.BusinessProdDelta != 0 {
		name := "Productivity"
		if ru {
			name = "Продуктивность"
		}
		parts = append(parts, fmt.Sprintf("%s %+.0f%%", name, ch.BusinessProdDelta*100))
	}
	if ch.EmitReliefShock != "" {
		if ru {
			parts = append(parts, "Длительное восстановление")
		} else {
			parts = append(parts, "Recovery Afterglow")
		}
	}
	if len(parts) == 0 {
		if ru {
			return "Без изменений параметров"
		}
		return "No stat changes"
	}
	return strings.Join(parts, " · ")
}

// QueryMarkets projects paginated equities, sovereign bonds, and active debts.
func (e *Engine) QueryMarkets(lang string, offset, limit int) MarketsView {
	ws := e.State
	actorID := ws.ActiveActorID

	rawMkts := ws.Entities.ByKind(kernel.KindMarket)
	// Prioritize 1. company IPO listings, 2. global/regional benchmarks (ETFs/Gold/Commodities/Crypto), 3. country sector indices.
	allMkts := make([]kernel.EntityID, 0, len(rawMkts))
	var ipoMkts, benchMkts, secMkts []kernel.EntityID
	for _, mid := range rawMkts {
		if mEnt := ws.Entities.Get(mid); mEnt != nil {
			if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, e.Components, modern.CompMarket); okM {
				if mc.IsCompanyListing {
					ipoMkts = append(ipoMkts, mid)
					continue
				}
				if modern.NormalizeMarketAssetClass(mc) != modern.AssetClassSectorEquity {
					benchMkts = append(benchMkts, mid)
					continue
				}
			}
		}
		secMkts = append(secMkts, mid)
	}
	allMkts = append(allMkts, ipoMkts...)
	allMkts = append(allMkts, benchMkts...)
	allMkts = append(allMkts, secMkts...)

	if offset < 0 {
		offset = 0
	}
	if offset > len(allMkts) {
		offset = len(allMkts)
	}
	end := len(allMkts)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}

	equities := make([]EquityRow, 0, end-offset)
	for _, mid := range allMkts[offset:end] {
		ent := ws.Entities.Get(mid)
		mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket)
		if !ok {
			continue
		}
		iso3 := ""
		if mc.CountryID == 0 {
			iso3 = "GLB"
		} else if cEnt := ws.Entities.Get(mc.CountryID); cEnt != nil {
			if cc, hasC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasC {
				iso3 = cc.ISO3
			}
		}
		var deltaPct float64
		if mc.PrevPrice > 0 {
			deltaPct = (float64(mc.Price-mc.PrevPrice) / float64(mc.PrevPrice)) * 100.0
		}
		var ownedMillis int64
		if actorID != 0 {
			for _, rid := range ws.Graph.FindBetween(actorID, mid, kernel.RelOwns) {
				rel := ws.Graph.Get(rid)
				m := int64(math.Round(rel.Meta["qty_millis"]))
				if m <= 0 {
					m = int64(math.Round(rel.Meta["qty"])) * 1000
				}
				ownedMillis += m
			}
		}
		cls := modern.NormalizeMarketAssetClass(mc)
		clsText := e.RenderTextRef(lang, kernel.NewTextRef("modern.asset_class."+cls, nil))
		defVol, defDiv := modern.DefaultSectorVolAndDiv(mc.SectorID)
		vol := mc.Volatility
		if vol <= 0 {
			vol = defVol
		}
		var divYieldPct float64
		if !modern.IsNonDividendAssetClass(cls) {
			divYieldPct = defDiv * 100.0
			if mc.Price > 0 && mc.QuarterlyDividend > 0 {
				divYieldPct = (float64(mc.QuarterlyDividend*4) / float64(mc.Price)) * 100.0
			}
		}
		var lockLeft int
		if mc.IsCompanyListing && mc.FounderID == actorID && ws.Clock.Tick < mc.FounderLockupUntil {
			lockLeft = int(mc.FounderLockupUntil - ws.Clock.Tick)
		}
		var peRatio float64
		if !modern.IsNonDividendAssetClass(cls) {
			if divYieldPct > 0 {
				earnMult := 1.0 + clampFloat(float64(mc.LastEarningsSurpriseBps)/10_000.0, -0.35, 0.50)
				peRatio = clampFloat(40.0/(divYieldPct*earnMult), 6.0, 95.0)
			} else {
				peRatio = clampFloat(mc.Beta*18.0, 10.0, 80.0)
			}
		}
		equities = append(equities, EquityRow{
			MarketID:                mid,
			Name:                    e.RenderTextRef(lang, ent.NameRef),
			SectorID:                mc.SectorID,
			CountryISO3:             iso3,
			Currency:                mc.Currency,
			Symbol:                  e.currencySymbol(mc.Currency),
			Price:                   mc.Price,
			PrevPrice:               mc.PrevPrice,
			DeltaPct:                deltaPct,
			History:                 slices.Clone(mc.History),
			OwnedMillis:             ownedMillis,
			QuarterlyDividend:       mc.QuarterlyDividend,
			Beta:                    mc.Beta,
			Volatility:              vol,
			DividendYieldPct:        divYieldPct,
			PE:                      peRatio,
			RateSensitivity:         mc.RateSensitivity,
			MarketDepthUSD:          mc.MarketDepthUSD,
			IsCompanyListing:        mc.IsCompanyListing,
			Ticker:                  mc.Ticker,
			AssetClass:              cls,
			AssetClassText:          clsText,
			FounderLockupLeft:       lockLeft,
			LastEarningsSurpriseBps: mc.LastEarningsSurpriseBps,
		})
	}

	// Sovereign bonds by country + actor holdings (duration PV, term yields, moratorium & haircut state).
	type aggBondHold struct {
		id         kernel.EntityID
		principal  kernel.Amount
		mv         kernel.Amount
		couponRate float64
		tenorMo    int
		matTick    kernel.Tick
		morUntil   kernel.Tick
		haircuts   int
	}
	bondByCountry := make(map[kernel.EntityID]aggBondHold)
	var deposits []DepositRow
	if actorID != 0 {
		for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
			itEnt := ws.Entities.Get(edge.To)
			if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
				continue
			}
			if dep, okD, _ := kernel.GetComponent[modern.DepositComponent](itEnt, e.Components, modern.CompDeposit); okD && dep.Principal > 0 {
				var dISO3, dName string
				if dcEnt := ws.Entities.Get(dep.CountryID); dcEnt != nil {
					dName = e.RenderTextRef(lang, dcEnt.NameRef)
					if dcc, hasDC, _ := kernel.GetComponent[modern.CountryComponent](dcEnt, e.Components, modern.CompCountry); hasDC {
						dISO3 = dcc.ISO3
					}
				}
				deposits = append(deposits, DepositRow{
					DepositID:       itEnt.ID,
					CountryID:       dep.CountryID,
					CountryName:     dName,
					ISO3:            dISO3,
					Currency:        dep.Currency,
					Symbol:          e.currencySymbol(dep.Currency),
					Principal:       dep.Principal,
					AccruedInterest: dep.AccruedInterest,
					AnnualRate:      dep.AnnualRate,
					TenorMonths:     dep.TenorMonths,
					MaturityTick:    dep.MaturityTick,
					EarlyPenaltyBps: dep.EarlyPenaltyBps,
				})
				continue
			}
			if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](itEnt, e.Components, modern.CompBond); ok && bc.Principal > 0 {
				cur := bondByCountry[bc.CountryID]
				cur.id = itEnt.ID
				cur.principal += bc.Principal
				cur.mv += modern.EstimateBondMarketValue(ws, e.Components, bc)
				if bc.CouponRate > 0 {
					cur.couponRate = bc.CouponRate
				} else if cur.couponRate <= 0 && bc.YieldRate > 0 {
					cur.couponRate = bc.YieldRate
				}
				cur.tenorMo = modern.NormalizeBondTenor(bc.TenorMonths)
				cur.matTick = bc.MaturityTick
				if bc.MoratoriumUntilTick > cur.morUntil {
					cur.morUntil = bc.MoratoriumUntilTick
				}
				cur.haircuts += bc.HaircutCount
				bondByCountry[bc.CountryID] = cur
			}
		}
	}
	bonds := make([]BondRow, 0, 6)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
		if !ok {
			continue
		}
		pRate := cEnt.BaseStats["modern:stat:policy_rate"]
		stab := cEnt.BaseStats["modern:stat:stability"]
		inf := cEnt.BaseStats["modern:stat:inflation"]
		held := bondByCountry[cid]
		bonds = append(bonds, BondRow{
			CountryID:           cid,
			CountryName:         e.RenderTextRef(lang, cEnt.NameRef),
			ISO3:                cc.ISO3,
			Currency:            cc.Currency,
			Symbol:              e.currencySymbol(cc.Currency),
			PolicyRate:          pRate,
			LiveYield1Y:         modern.SovereignBondYield(pRate, stab, inf, 12),
			LiveYield5Y:         modern.SovereignBondYield(pRate, stab, inf, 60),
			LiveYield10Y:        modern.SovereignBondYield(pRate, stab, inf, 120),
			OwnedPrincipal:      held.principal,
			OwnedMarketValue:    held.mv,
			CouponRate:          held.couponRate,
			TenorMonths:         held.tenorMo,
			MaturityTick:        held.matTick,
			MoratoriumUntilTick: held.morUntil,
			HaircutCount:        held.haircuts,
			BondEntityID:        held.id,
		})
	}

	// Active debt contracts.
	var debts []DebtRow
	if actorID != 0 {
		for _, c := range ws.Contracts.ActiveOutflows() {
			if c.Payer == actorID && (c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt) {
				debts = append(debts, DebtRow{
					ContractID:   c.ID,
					Kind:         c.Kind,
					KindLabel:    debtKindLabel(lang, c.Kind),
					MonthlyAmt:   c.Amount,
					Arrears:      c.ArrearsAmount,
					Currency:     c.Resource,
					Symbol:       e.currencySymbol(c.Resource),
					MissedStreak: c.MissedStreak,
				})
			}
		}
	}

	var cdQuotes []CDQuoteRow
	var offshoreUSD kernel.Amount
	var offshoreRate float64
	var offshoreEligible bool
	var angelOffers []AngelOfferDTO
	var lpOffers []LPFundOfferDTO
	var activeAngels []AngelHoldingDTO
	var activeLPs []LPFundHoldingDTO
	var angelAccredited, lpQualified bool
	var investorContacts int
	if actorEnt := ws.Entities.Get(actorID); actorEnt != nil {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, e.Components, modern.CompPerson); okPC {
			var resCity *modern.CityComponent
			if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
				if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](ciEnt, e.Components, modern.CompCity); okCi {
					resCity = &ci
				}
			}
			var resCC *modern.CountryComponent
			policyRate := 0.04
			localCcy := kernel.ReserveCurrency
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				policyRate = cEnt.BaseStats["modern:stat:policy_rate"]
				if rcc, okRC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okRC {
					resCC = &rcc
					if rcc.Currency != "" {
						localCcy = rcc.Currency
					}
				}
			}
			var carPtr *modern.CareerComponent
			if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actorEnt, e.Components, modern.CompCareer); okCar {
				carPtr = &car
			}
			agg := modern.AggregateActorItemEffects(ws, e.Components, e.Bundle, actorID, resCity, resCC, &pc, carPtr)
			for _, tenor := range []int{3, 12, 36} {
				cdQuotes = append(cdQuotes, CDQuoteRow{
					TenorMonths:     tenor,
					AnnualRate:      modern.ComputeCDAnnualRate(policyRate, tenor, agg.WealthYieldBonusBps),
					EarlyPenaltyPct: float64(modern.CDEarlyPenaltyBps(tenor)) / 100.0,
				})
			}
			offshoreUSD = pc.OffshoreBalanceUSD
			offshoreEligible = pc.OffshoreBalanceUSD >= modern.OffshorePrivateBankMinUSD
			offshoreRate = modern.OffshorePrivateBankYieldRate(pc.OffshoreJurisdiction, agg.WealthYieldBonusBps)

			_, hasAngel, hasVC, invCnt := modern.ComputeInvestorEdge(ws, actorID)
			investorContacts = invCnt
			nwUSD := e.NetWorthUSD(actorID)
			angelAccredited = nwUSD >= modern.AngelMinNetWorthUSD || hasAngel
			lpQualified = nwUSD >= modern.LPMinNetWorthUSD || hasVC
			for _, o := range modern.GenerateDeterministicAngelOffers(ws, e.Components, actorID, ws.Clock.Tick) {
				minLoc := modern.ConvertCurrencyFX(ws, o.MinTicketUSD, kernel.ReserveCurrency, localCcy)
				maxLoc := modern.ConvertCurrencyFX(ws, o.MaxTicketUSD, kernel.ReserveCurrency, localCcy)
				angelOffers = append(angelOffers, AngelOfferDTO{
					Slot:           o.Slot,
					DealName:       pickLangLocal(lang, o.DealNameEN, o.DealNameRU),
					SectorID:       o.SectorID,
					SectorText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+o.SectorID, nil)),
					MaturityMonths: o.MaturityMonths,
					MinTicketLocal: minLoc,
					MinTicketText:  e.FormatDisplayMoney(minLoc, localCcy),
					MaxTicketLocal: maxLoc,
					MaxTicketText:  e.FormatDisplayMoney(maxLoc, localCcy),
					MinTicketUSD:   o.MinTicketUSD,
					TechWaveBonus:  o.TechWaveBonus,
					InvestorEdge:   o.InvestorEdge,
				})
			}
			for _, o := range modern.GenerateDeterministicLPOffers(ws, e.Components, actorID, ws.Clock.Tick) {
				minLoc := modern.ConvertCurrencyFX(ws, o.MinCommitUSD, kernel.ReserveCurrency, localCcy)
				maxLoc := modern.ConvertCurrencyFX(ws, o.MaxCommitUSD, kernel.ReserveCurrency, localCcy)
				lpOffers = append(lpOffers, LPFundOfferDTO{
					Slot:           o.Slot,
					FundName:       pickLangLocal(lang, o.FundNameEN, o.FundNameRU),
					Strategy:       o.Strategy,
					StrategyText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.lp.strategy."+o.Strategy, nil)),
					SectorID:       o.SectorID,
					SectorText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+o.SectorID, nil)),
					LockupMonths:   o.LockupMonths,
					MinCommitLocal: minLoc,
					MinCommitText:  e.FormatDisplayMoney(minLoc, localCcy),
					MaxCommitLocal: maxLoc,
					MaxCommitText:  e.FormatDisplayMoney(maxLoc, localCcy),
					MinCommitUSD:   o.MinCommitUSD,
					InitialCallPct: int(modern.LPInitialCallBps / 100),
					TechWaveBonus:  o.TechWaveBonus,
				})
			}
			for _, a := range pc.AngelInvestments {
				mLeft := 0
				if a.Status == modern.PrivateWealthStatusActive && a.MaturityTick > ws.Clock.Tick {
					mLeft = int(a.MaturityTick - ws.Clock.Tick)
				}
				stText := pickLangLocal(lang, "Locked", "В работе")
				switch a.Status {
				case modern.PrivateWealthStatusExited:
					stText = pickLangLocal(lang, "Exited", "Выход")
				case modern.PrivateWealthStatusWrittenOff:
					stText = pickLangLocal(lang, "Written off", "Списано")
				}
				activeAngels = append(activeAngels, AngelHoldingDTO{
					ID:            a.ID,
					DealName:      pickLangLocal(lang, a.DealNameEN, a.DealNameRU),
					SectorID:      a.SectorID,
					SectorText:    e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+a.SectorID, nil)),
					Currency:      a.Currency,
					InvestedLocal: a.InvestedLocal,
					InvestedText:  e.FormatDisplayMoney(a.InvestedLocal, a.Currency),
					PayoutText:    e.FormatDisplayMoney(a.ExitPayoutLocal, a.Currency),
					Status:        a.Status,
					StatusText:    stText,
					MonthsLeft:    mLeft,
					ExitMultiple:  a.ExitMultiple,
				})
			}
			for _, lp := range pc.LPFundCommitments {
				mLeft := 0
				if lp.Status == modern.PrivateWealthStatusActive && lp.MaturityTick > ws.Clock.Tick {
					mLeft = int(lp.MaturityTick - ws.Clock.Tick)
				}
				stText := pickLangLocal(lang, "Active", "Активен")
				if lp.Status == modern.PrivateWealthStatusMatured {
					stText = pickLangLocal(lang, "Matured", "Погашен")
				}
				activeLPs = append(activeLPs, LPFundHoldingDTO{
					ID:                 lp.ID,
					FundName:           pickLangLocal(lang, lp.FundNameEN, lp.FundNameRU),
					Strategy:           lp.Strategy,
					StrategyText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.lp.strategy."+lp.Strategy, nil)),
					SectorID:           lp.SectorID,
					Currency:           lp.Currency,
					CommittedText:      e.FormatDisplayMoney(lp.CommittedLocal, lp.Currency),
					CalledText:         e.FormatDisplayMoney(lp.CalledLocal, lp.Currency),
					NAVText:            e.FormatDisplayMoney(lp.CurrentNAVLocal, lp.Currency),
					DistributedText:    e.FormatDisplayMoney(lp.DistributedLocal, lp.Currency),
					Status:             lp.Status,
					StatusText:         stText,
					MonthsLeft:         mLeft,
					RemainingCalls:     lp.RemainingCalls,
					DilutionPenaltyPct: float64(lp.DilutionPenaltyBps) / 100.0,
				})
			}
		}
	}

	return MarketsView{
		Equities:                    equities,
		Bonds:                       bonds,
		Debts:                       debts,
		Deposits:                    deposits,
		CDQuotes:                    cdQuotes,
		OffshoreBalanceUSD:          offshoreUSD,
		OffshoreAnnualRate:          offshoreRate,
		OffshorePrivateBankEligible: offshoreEligible,
		AngelOffers:                 angelOffers,
		LPOffers:                    lpOffers,
		ActiveAngels:                activeAngels,
		ActiveLPs:                   activeLPs,
		AngelAccredited:             angelAccredited,
		LPQualified:                 lpQualified,
		InvestorContactCount:        investorContacts,
	}
}

// QueryCharacter projects Tab 3 (Character, Career, and Items).
func (e *Engine) QueryCharacter(lang string) CharacterView {
	ws := e.State
	v := CharacterView{}
	actor := ws.Entities.Get(ws.ActiveActorID)
	var curCity modern.CityComponent
	var curCC modern.CountryComponent
	var hasCurGeo bool
	if actor != nil {
		v.FullName = e.RenderTextRef(lang, actor.NameRef)
		v.Education = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
		v.Reputation = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
		v.CreditScore = actor.BaseStats["core:stat:credit_score"]

		pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
		if okPC {
			v.AgeYears = pc.AgeYears
			v.LifeStage = lifeStageKey(pc.AgeYears)
			v.LifeStageText = e.RenderTextRef(lang, kernel.NewTextRef("modern.stage."+v.LifeStage, nil))
			v.Nationality = e.resolveDisplayNationality(lang, ws, pc)
			idOv := e.QueryIdentityOverview(lang)
			v.BioSexLabel = idOv.BioSexLabel
			v.GenderLabel = idOv.GenderLabel
			v.OrientationLabel = idOv.OrientationLabel
			v.TransitionLabel = idOv.TransitionLabel
			v.HeritageInline = idOv.HeritageInline
			v.HeritageFull = idOv.HeritageFull
			v.ReligionLabel = idOv.ReligionLabel
			v.ReligiosityLabel = idOv.ReligiosityLabel
			v.UpbringingReligionLabel = idOv.UpbringingReligionLabel
			v.BeliefSummary = idOv.BeliefSummary
			v.CongregationSummary = idOv.CongregationSummary
			v.ChurchTaxActive = idOv.ChurchTaxActive
			v.ChurchTaxNotice = idOv.ChurchTaxNotice
			for _, tr := range pc.Traits {
				v.TraitsText = append(v.TraitsText, e.RenderTextRef(lang, kernel.NewTextRef("modern.trait."+tr, nil)))
			}
			v.EarnedTraits = slices.Clone(pc.EarnedTraits)
			for _, etr := range pc.EarnedTraits {
				v.EarnedTraitsText = append(v.EarnedTraitsText, e.RenderTextRef(lang, kernel.NewTextRef("modern.earned."+etr, nil)))
			}
			v.IsSandbox = pc.Mode == modern.LaunchModeCustomBirth
			v.Innate = pc.Innate.Normalized()
			v.EduSoftCap = modern.SoftCapFor(v.Innate.Intellect)
			v.AboveEduSoftCap = actor.BaseStats["core:stat:education"] > v.EduSoftCap
			v.SocialSoftCap = modern.SoftCapFor(v.Innate.Charisma)
			v.AboveSocialSoftCap = actor.BaseStats["core:stat:reputation"] > v.SocialSoftCap
			congList := pc.RevealedCongenital
			if v.IsSandbox {
				congList = pc.CongenitalTraits
			}
			for _, ctr := range congList {
				v.RevealedCongenitalText = append(v.RevealedCongenitalText, e.RenderTextRef(lang, kernel.NewTextRef("modern.congenital."+ctr, nil)))
			}
			schoolStatus := pc.SchoolStatus
			if schoolStatus == "" {
				switch {
				case pc.AgeYears < 6:
					schoolStatus = modern.SchoolStatusNotYet
				case pc.AgeYears < 18:
					schoolStatus = modern.SchoolStatusEnrolled
				default:
					schoolStatus = modern.SchoolStatusCompleted
				}
			}
			v.SchoolStatus = schoolStatus
			v.SchoolStatusText = e.RenderTextRef(lang, kernel.NewTextRef("modern.school."+schoolStatus, nil))
			if pc.SecondaryTrack != "" {
				v.SecondaryTrackText = e.RenderTextRef(lang, kernel.NewTextRef("modern.track."+pc.SecondaryTrack, nil))
			}
			v.EnrolledDegree = pc.EnrolledDegree
			v.DegreeMonthsLeft = pc.DegreeMonthsLeft
			resISO := e.countryISO3For(ws, pc.ResidenceCountryID, pc.CitizenshipCountryID)
			v.ResidenceCountryISO3 = resISO
			if pc.EnrolledDegree != "" {
				enrISO := pc.EnrolledCountryISO3
				if enrISO == "" {
					enrISO = resISO
				}
				enrFullKey, _ := modern.DegreeLocaleKeys(enrISO, pc.EnrolledDegree, pc.EnrolledMajor)
				v.EnrolledDegreeText = e.RenderTextRef(lang, kernel.NewTextRef(enrFullKey, nil))
				if pc.EnrolledMajor != "" && e.Bundle != nil {
					if fac, ok := e.Bundle.Faculties[pc.EnrolledMajor]; ok {
						v.EnrolledMajorText = e.RenderTextRef(lang, kernel.NewTextRef(fac.ShortKey, nil))
						if pc.EnrolledSpecialization != "" {
							for _, sp := range fac.Specializations {
								if sp.ID == pc.EnrolledSpecialization {
									v.EnrolledSpecText = e.RenderTextRef(lang, kernel.NewTextRef(sp.NameKey, nil))
									break
								}
							}
						}
					}
				}
				if pc.EnrolledMinorMajor != "" && e.Bundle != nil {
					if mFac, ok := e.Bundle.Faculties[pc.EnrolledMinorMajor]; ok {
						v.EnrolledMinorText = e.RenderTextRef(lang, kernel.NewTextRef(mFac.ShortKey, nil))
					}
				}
			}
			v.HasScholarshipVoucher = pc.ScholarshipVoucherPct > 0 && ws.Clock.Tick <= pc.ScholarshipVoucherExpires
			v.PublicationsCount = pc.PublicationsCount
			v.PatentsCount = len(pc.Patents)
			for _, pat := range pc.Patents {
				if !pat.SpinoutLaunched {
					v.UnlaunchedPatentID = pat.ID
					break
				}
			}
			v.Degrees = slices.Clone(pc.Degrees)
			activeCredTags := e.actorActiveCredTags(ws, actor, resISO)
			hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeCredTags, resISO)
			if len(pc.EarnedDegrees) > 0 {
				for _, ed := range pc.EarnedDegrees {
					v.DegreesText = append(v.DegreesText, e.FormatEarnedDegreeLabel(lang, ed, hasMeister))
				}
			} else {
				for _, deg := range pc.Degrees {
					_, shortKey := modern.DegreeLocaleKeys(resISO, deg, "")
					v.DegreesText = append(v.DegreesText, e.RenderTextRef(lang, kernel.NewTextRef(shortKey, nil)))
				}
			}
			v.JobSearchActive = pc.JobSearchActive
			v.NotSeekingJob = pc.NotSeekingJob
			v.JobSearchTargetTrack = pc.JobSearchTargetTrack
			trackKey := "modern.career_track.auto"
			if pc.JobSearchTargetTrack != "" {
				trackKey = "modern.career_track." + pc.JobSearchTargetTrack
			}
			v.JobSearchTargetTrackText = e.RenderTextRef(lang, kernel.NewTextRef(trackKey, nil))
			v.JobSearchTargetBranch = pc.JobSearchTargetBranch
			if pc.ActiveInterview != nil {
				v.ActiveInterviewStage = pc.ActiveInterview.Stage
				v.ActiveInterviewRole = e.resolveCareerRoleLabel(lang, pc.ActiveInterview.CareerDefID, "")
			}
			v.SeveranceMonthsLeft = pc.SeveranceMonthsLeft
			if pc.SeveranceMonthsLeft > 0 && pc.SeveranceMonthlyAmt > 0 {
				v.SeveranceMonthlyText = e.FormatDisplayMoney(pc.SeveranceMonthlyAmt, pc.SeveranceCurrency)
			}
			bgKey := pc.StartingWealthTier
			if bgKey == "" {
				bgKey = "middle"
			}
			v.FamilyWealthClass = pc.FamilyWealthClass
			if pc.FamilyWealthClass != "" {
				v.FamilyWealthClassText = e.RenderTextRef(lang, kernel.NewTextRef("modern.background."+pc.FamilyWealthClass, nil))
				bgKey = pc.FamilyWealthClass
			} else {
				v.FamilyWealthClassText = e.RenderTextRef(lang, kernel.NewTextRef("modern.background."+bgKey, nil))
			}
			v.BackgroundText = e.RenderTextRef(lang, kernel.NewTextRef("modern.background."+bgKey, nil))
			v.TrustFundLockedUSD = modern.ComputeLockedTrustFundsUSD(ws, e.Components, actor.ID)
			for _, tf := range pc.TrustFunds {
				if tf.Status == modern.TrustStatusLocked || tf.Status == modern.TrustStatusStipulationPending {
					if v.TrustFundUnlockAge == 0 || (tf.UnlockAge > 0 && tf.UnlockAge < v.TrustFundUnlockAge) {
						v.TrustFundUnlockAge = tf.UnlockAge
					}
				}
			}
			v.TrustFundRevealed = pc.AgeYears >= 16 && v.TrustFundLockedUSD > 0
			v.ActiveSideHustle = pc.ActiveSideHustle
			v.SideHustleMonths = pc.SideHustleMonths
			v.CanIncorporateSideHustle = pc.ActiveSideHustle != "" &&
				pc.ActiveSideHustle != modern.SideHustleTeenPartTime &&
				pc.SideHustleMonths >= 12 && pc.AgeYears >= 18 && !pc.Retired
			if pc.ActiveSideHustle != "" {
				v.ActiveSideHustleText = e.RenderTextRef(lang, kernel.NewTextRef("modern.hustle."+pc.ActiveSideHustle, nil))
			}
			careTier := pc.ChildCareTier
			if careTier == "" {
				careTier = modern.ChildCareFamily
			}
			v.ChildCareTier = careTier
			v.ChildCareTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.childcare."+careTier, nil))
			pcMode := modern.NormalizeParentCareMode(pc.ParentCareMode)
			v.ParentCareMode = pcMode
			v.ParentCareText = e.RenderTextRef(lang, kernel.NewTextRef("modern.parent_care."+pcMode, nil))
			v.VisitedISO3s = slices.Clone(pc.VisitedISO3s)
			v.TripsTaken = pc.TripsTaken
			v.DynastyGeneration = modern.EffectiveDynastyGeneration(pc)
			if lang == "ru" {
				v.DynastySurname = pc.DynastySurnameRU
			} else {
				v.DynastySurname = pc.DynastySurnameEN
			}
			v.AncestorsCount = len(pc.DynastyLineage)
			v.TaxRetainerActive = pc.TaxRetainerActive || actorHasTaxRetainerItem(ws, e.Components, actor.ID)
			v.ActiveCivilCasesCount = len(pc.ActiveCivilCases)
			v.BucketCompletedCount, v.BucketTotalCount = modern.CountBucketProgress(pc.BucketList)
			if bEnt := ws.Entities.Get(pc.BirthCityID); bEnt != nil {
				v.BirthCityName = e.RenderTextRef(lang, bEnt.NameRef)
				if v.BirthCityName != "" {
					if lang == "ru" {
						if e.Bundle != nil && e.Bundle.Catalog != nil {
							genCity := e.Bundle.Catalog.InflectText("ru", v.BirthCityName, i18n.CaseGen, i18n.GenderUnknown, i18n.ClassCity, bEnt.DefID, "", false)
							v.BirthOriginText = "Родом " + e.Bundle.Catalog.AgreePreposition("ru", "из", genCity, bEnt.DefID, v.BirthCityName)
						} else {
							v.BirthOriginText = "Родом из " + v.BirthCityName
						}
					} else {
						v.BirthOriginText = "Born in " + v.BirthCityName
					}
				}
			}
			if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
				v.ResidenceCityName = e.RenderTextRef(lang, cEnt.NameRef)
				curCity, hasCurGeo, _ = kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
			}
			if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
				v.ResidenceCountryName = e.RenderTextRef(lang, ctEnt.NameRef)
				if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); hasCC {
					curCC = cc
					v.CashSymbol = e.currencySymbol(cc.Currency)
					v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
					if hasCurGeo {
						ownsPrimary := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
						sharedHousing := modern.HasSharedHousingPartner(ws, e.Components, actor.ID, pc.ResidenceCityID)
						agg := e.itemAggregateEffects(ws, actor.ID)
						rentL, livL, _ := household.EstimateMonthlyLivingCostWithHousehold(ws, curCity, curCC, pc, ownsPrimary, sharedHousing, agg)
						if pc.PrimaryLeaseContractID != 0 {
							if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
								rentL = modern.ConvertCurrencyFX(ws, lc.Amount, lc.Resource, curCC.Currency)
							}
						}
						v.MonthlyRentLocal = rentL
						v.MonthlyLivingLocal = livL
					}
					v.ActiveLoans = e.QueryLoans(lang)
					scaledW := modern.ScaledNominalAmount(curCity.MedianFormalWage, curCC.CPIIndex, ws.RedenomFactor[curCC.Currency])
					qualI := e.qualifyingMonthlyIncomeLocal(ws, actor, pc, curCC)
					v.CreditLineLimitLocal = modern.ComputeCreditLineLimit(scaledW, actor.BaseStats["core:stat:credit_score"], qualI)
					if _, creditCrisis, _ := macroCreditHooks(ws, e.Components, pc.ResidenceCountryID); creditCrisis && v.CreditLineLimitLocal > 0 {
						v.CreditLineLimitLocal = (v.CreditLineLimitLocal * 50) / 100
					}
					v.UnionActive = pc.UnionActive
					v.UnionSectorID = pc.UnionSectorID
					if pc.UnionSectorID != "" {
						v.UnionSectorLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+pc.UnionSectorID, nil))
					}
					var unionSalLocal kernel.Amount
					if carTmp, okCT, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCT && carTmp.EmployerID != 0 && carTmp.MonthlySalary > 0 {
						unionSalLocal = modern.ConvertCurrencyFX(ws, carTmp.MonthlySalary, carTmp.Currency, curCC.Currency)
					}
					v.UnionDuesLocal = modern.ComputeUnionMonthlyDues(unionSalLocal, scaledW)
					v.UnionDuesText = e.FormatDisplayMoney(v.UnionDuesLocal, curCC.Currency)
					for _, ln := range v.ActiveLoans {
						switch ln.LoanKind {
						case modern.LoanKindCreditLine:
							v.CreditLineUsedLocal += modern.ConvertCurrencyFX(ws, ln.RemainingPrincipal, ln.Currency, curCC.Currency)
						case modern.LoanKindSBLOC:
							v.SBLOCLoanID = ln.LoanID
							v.SBLOCUsedLocal += modern.ConvertCurrencyFX(ws, ln.RemainingPrincipal, ln.Currency, curCC.Currency)
							v.SBLOCMarginCallCount += ln.MarginCallCount
						}
					}
					v.CreditLineLimitText = e.FormatDisplayMoney(v.CreditLineLimitLocal, curCC.Currency)
					v.CreditLineUsedText = e.FormatDisplayMoney(v.CreditLineUsedLocal, curCC.Currency)

					collatLocal, _, _ := modern.ComputeEligibleSBLOCCollateral(ws, e.Components, actor.ID, curCC.Currency)
					v.SBLOCCollateralLocal = collatLocal
					v.SBLOCCollateralText = e.FormatDisplayMoney(collatLocal, curCC.Currency)
					v.SBLOCLimitLocal = modern.ComputeSBLOCMaxLimit(collatLocal)
					v.SBLOCLimitText = e.FormatDisplayMoney(v.SBLOCLimitLocal, curCC.Currency)
					v.SBLOCUsedText = e.FormatDisplayMoney(v.SBLOCUsedLocal, curCC.Currency)
					v.SBLOCLTVPct = modern.ComputeSBLOCLTV(v.SBLOCUsedLocal, collatLocal) * 100.0
					spreadAdd, _, _ := macroCreditHooks(ws, e.Components, pc.ResidenceCountryID)
					pRate := 0.04
					if ct := ws.Entities.Get(pc.ResidenceCountryID); ct != nil {
						pRate = ct.BaseStats["modern:stat:policy_rate"]
					}
					v.SBLOCAnnualRate, _ = modern.ComputeSBLOCAnnualRate(pRate, spreadAdd)
					v.TotalCharityDonatedText = e.FormatDisplayMoney(pc.TotalCharityDonatedUSD, kernel.ReserveCurrency)
					v.HasPhilanthropistTrait = modern.HasTrait(pc.EarnedTraits, modern.EarnedPhilanthropist)
					v.ActiveAngelCount, v.ActiveLPCount = modern.SortedActiveAngelAndLPCounts(pc)
					if pc.Foundation != nil {
						v.FoundationActive = true
						v.FoundationFocus = modern.NormalizeFoundationFocus(pc.Foundation.Focus)
						v.FoundationFocusLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.foundation.focus."+v.FoundationFocus, nil))
						if pc.Foundation.EscrowEntityID != 0 {
							v.FoundationCorpusLocal = ws.Ledger.Balance(pc.Foundation.EscrowEntityID, pc.Foundation.Currency)
							v.FoundationCorpusText = e.FormatDisplayMoney(v.FoundationCorpusLocal, pc.Foundation.Currency)
						}
						v.FoundationGrantsPaidText = e.FormatDisplayMoney(pc.Foundation.TotalGrantsPaid, pc.Foundation.Currency)
					}
				}
			}
			v.HousingMode = pc.HousingMode
			v.HousingTier = pc.HousingTier
			v.HousingModeText = housingModeLabel(lang, pc.HousingMode)
			v.HousingTierText = housingTierLabel(lang, pc.HousingTier)
			if pc.PrimaryLeaseContractID != 0 && ws.Clock.Tick < pc.LeaseLockUntilTick {
				v.LeaseLockMonths = int(pc.LeaseLockUntilTick - ws.Clock.Tick)
			}
			v.OvercrowdedSlots = modern.ComputeOvercrowdedSlots(pc.HousingMode, pc.HousingTier, countMinorChildrenInCity(ws, e.Components, actor.ID, pc.ResidenceCityID))
			v.LifestyleTier = pc.LifestyleTier
			v.LifestyleText = e.RenderTextRef(lang, kernel.NewTextRef("modern.lifestyle."+pc.LifestyleTier, nil))
			v.ResidencyMonths = pc.ResidencyMonths
			v.ResidencyText = FormatHumanDuration(pc.ResidencyMonths, lang)
			v.BankruptUntilTick = pc.BankruptUntilTick
			v.BankruptcyCount = pc.BankruptcyCount
			v.EmergencyHousingMonths = pc.EmergencyHousingMonths
			if hasCurGeo {
				st := e.computeSurvivalStatus(lang, ws, actor, pc, curCity, curCC)
				v.BankruptMonthsLeft = st.BankruptMonthsLeft
				v.CanFileBankruptcy = st.CanFileBankruptcy
				v.WelfareTierText = st.WelfareTierText
				v.WelfareProgramText = st.WelfareProgramText
				v.WelfareMonthsLeft = pc.WelfareMonthsLeft
				v.WelfareMonthlyText = st.WelfareMonthlyText
				v.CanApplyUI = st.CanApplyUI
				v.CanApplyBasicAid = st.CanApplyBasicAid
				v.CanDayLabor = st.CanDayLabor
				v.CanFamilyShelter = st.CanFamilyShelter
			}
			v.Retired = pc.Retired
			if ws.Clock.Tick < pc.CampaignCooldownUntil {
				v.CampaignCooldownMonths = int(pc.CampaignCooldownUntil - ws.Clock.Tick)
			}
			legalStatus := pc.LegalStatus
			if legalStatus == "" {
				legalStatus = modern.LegalStatusClean
			}
			v.LegalStatus = legalStatus
			v.Incarcerated = legalStatus == modern.LegalStatusIncarcerated
			v.LegalStatusText = e.RenderTextRef(lang, kernel.NewTextRef("modern.legal."+legalStatus, nil))
			v.ConscriptionStatus = string(pc.Conscription.Status)
			v.ConscriptionMonthsLeft = pc.Conscription.MonthsLeft
			if pc.Conscription.Status != modern.ConscriptionStatusNone {
				stText := e.RenderTextRef(lang, kernel.NewTextRef("modern.conscription.status."+string(pc.Conscription.Status), nil))
				if modern.IsInAnyActiveConscription(pc.Conscription) && pc.Conscription.MonthsLeft > 0 {
					dur := FormatHumanDuration(pc.Conscription.MonthsLeft, lang)
					stText = fmt.Sprintf("%s (%s)", stText, dur)
					v.ConscriptionBadge = stText
				} else if pc.Conscription.Status == modern.ConscriptionStatusDeferred || pc.Conscription.Status == modern.ConscriptionStatusEvaded {
					v.ConscriptionBadge = stText
				}
				v.ConscriptionStatusText = stText
			}
			if actor.Tags[modern.TagVeteranService] {
				v.VeteranBadge = e.RenderTextRef(lang, kernel.NewTextRef("modern.conscription.veteran_badge", nil))
			}
			nwUSD := e.NetWorthUSD(actor.ID)
			burnLocal := v.MonthlyRentLocal + v.MonthlyLivingLocal
			if hasCurGeo && burnLocal < curCity.MedianFormalWage/2 {
				scaledFloor := modern.ScaledNominalAmount(curCity.MedianFormalWage/2, curCC.CPIIndex, ws.RedenomFactor[curCC.Currency])
				if scaledFloor > burnLocal {
					burnLocal = scaledFloor
				}
			}
			if burnLocal <= 0 {
				burnLocal = 100_000
			}
			runwayMonths := float64(v.CashLocal) / float64(burnLocal)
			v.FinancialHardship = ws.Clock.Tick < pc.BankruptUntilTick || nwUSD <= 0 || runwayMonths < 2.0
			v.FinanciallyIndependent = !v.FinancialHardship && (nwUSD >= 50_000_000 || runwayMonths >= 24.0)
			v.ComplianceRisk = pc.ComplianceRisk
			v.OffshoreBalanceUSD = pc.OffshoreBalanceUSD
			v.OffshoreJurisdiction = pc.OffshoreJurisdiction
			v.LegalDefenseTier = pc.LegalDefenseTier
			v.IncarceratedUntilTick = pc.IncarceratedUntilTick
			v.IllicitHeat = pc.IllicitHeat
			v.DirtyProceedsUSD = pc.DirtyProceedsUSD
			v.UnderworldRep = pc.UnderworldRep
			v.ParoleMonthsLeft = pc.ParoleMonthsRemaining
			actConv, _ := modern.CountActiveConvictions(pc.CriminalRecord)
			v.ActiveConvictions = actConv
			v.RacketActive = pc.RacketActive
			chSyn := loadSyndicate(actor, e.Components)
			v.SyndicateRank = chSyn.Rank
			if chSyn.Rank > modern.SyndRankNone {
				v.SyndicateRankText = e.RenderTextRef(lang, kernel.NewTextRef(fmt.Sprintf("modern.syndicate.rank.%d", chSyn.Rank), nil))
			}
			v.InWitnessProtection = chSyn.InWitnessProtection
			v.WiretapPct = int(chSyn.Investigation.WiretapEvidence + 0.5)
			v.BioAgeOffsetYears = pc.BioAgeOffsetYears
			v.JournalHistory = slices.Clone(pc.JournalHistory)
			if taxEnt := ws.Entities.Get(pc.TaxResidencyCountryID); taxEnt != nil {
				v.TaxResidencyCountry = e.RenderTextRef(lang, taxEnt.NameRef)
			}
			var monthlyRoyalty kernel.Amount
			localFX := ws.Ledger.FXRates[curCC.Currency]
			if localFX <= 0 {
				localFX = 1.0
			}
			for _, c := range ws.Contracts.ActiveInflows() {
				if c.Payee != actor.ID || c.Kind != "ip_royalty" || c.Amount <= 0 {
					continue
				}
				if curCC.Currency == "" || c.Resource == curCC.Currency {
					monthlyRoyalty += c.Amount
				} else {
					cFX := ws.Ledger.FXRates[c.Resource]
					if cFX <= 0 {
						cFX = 1.0
					}
					monthlyRoyalty += kernel.Amount(math.Round(float64(c.Amount) / cFX * localFX))
				}
			}
			v.MonthlyRoyaltyLocal = monthlyRoyalty
			if monthlyRoyalty > 0 {
				v.MonthlyRoyaltyText = e.FormatDisplayMoney(monthlyRoyalty, curCC.Currency)
			}
		}
		if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); ok && car.EmployerID != 0 {
			v.Employed = true
			if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
				v.EmployerName = e.RenderTextRef(lang, empEnt.NameRef)
			}
			if def, hasDef := e.Bundle.Careers[car.CareerDefID]; hasDef {
				v.RoleName = e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil))
				branch := car.Branch
				if branch == "" {
					branch = def.Branch
				}
				gradeKey := car.GradeKey
				if gradeKey == "" {
					gradeKey = def.GradeKey
				}
				v.RoleBranch = branch
				if branch != "" {
					v.RoleBranchText = e.RenderTextRef(lang, kernel.NewTextRef("modern.branch."+branch, nil))
				}
				if gradeKey != "" {
					v.RoleGradeText = e.RenderTextRef(lang, kernel.NewTextRef("modern.grade."+gradeKey, nil))
				}
				v.RoleBadge = e.FormatCareerGradeBadge(lang, branch, gradeKey)
			} else {
				v.RoleName = e.resolveCareerRoleLabel(lang, car.CareerDefID, car.SectorID)
				branch := car.Branch
				gradeKey := car.GradeKey
				if car.CareerDefID == "direct_offer" {
					if branch == "" {
						branch = modern.BranchCore
					}
					if gradeKey == "" {
						gradeKey = "middle"
					}
				}
				v.RoleBadge = e.FormatCareerGradeBadge(lang, branch, gradeKey)
			}
			remoteTier := car.RemoteTier
			if remoteTier == "" {
				remoteTier = modern.RemoteOnsite
			}
			v.RemoteTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.remote."+remoteTier, nil))
			v.CurrentRung = car.Rung
			v.SalaryText = e.FormatDisplayMoney(car.MonthlySalary, car.Currency)
			v.TenureMonths = car.TenureMonths
			v.TenureText = FormatHumanDuration(car.TenureMonths, lang)
			empCPI, baseCPI := curCC.CPIIndex, car.LastCOLACPIIndex
			if empCtry := ws.Entities.Get(car.EmployerCountryID); empCtry != nil {
				if ecc, hasEC, _ := kernel.GetComponent[modern.CountryComponent](empCtry, e.Components, modern.CompCountry); hasEC && ecc.CPIIndex > 0 {
					empCPI = ecc.CPIIndex
				}
			}
			if empCPI <= 0 {
				empCPI = 1.0
			}
			if baseCPI <= 0 {
				baseCPI = 1.0
			}
			colaGap := modern.ComputeCOLAGap(empCPI, baseCPI)
			v.COLAGapPct = colaGap * 100.0
			if pCur, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okP && pCur.CommandCooldowns != nil {
				if until := pCur.CommandCooldowns[CmdNegotiateCOLARaise]; until > ws.Clock.Tick {
					v.COLACooldownMonths = int(until - ws.Clock.Tick)
				}
			}
			if v.COLACooldownMonths == 0 && car.LastCOLANegotiateTick > 0 && ws.Clock.Tick-car.LastCOLANegotiateTick < 12 {
				v.COLACooldownMonths = int(12 - (ws.Clock.Tick - car.LastCOLANegotiateTick))
			}
			v.COLAAvailable = colaGap >= 0.03 && v.COLACooldownMonths == 0
			if hasCurGeo {
				v.MonthlyIncomeLocal, v.MonthlyTaxLocal = e.monthlyIncomeAndTaxLocal(ws, pc, car, curCC)
				v.MonthlyPensionContribLocal = e.monthlyPayrollPensionLocal(ws, pc, car, curCC)
				v.MonthlyTaxLocal += v.MonthlyPensionContribLocal
			} else {
				v.MonthlyIncomeLocal = car.MonthlySalary
			}
		}
		if hasCurGeo {
			v.MonthlyPassiveIncomeLocal = e.monthlyPassiveIncomeLocal(ws, actor, curCC)
			cRung, cTitleKey, cSal, cCamp, cAppr := e.actorCivicSalaryLocal(ws, actor, pc, curCC)
			v.CivicRung = cRung
			v.CivicApproval = cAppr
			v.CivicCampaignActive = cCamp
			v.CivicSalaryLocal = cSal
			if cTitleKey != "" {
				v.CivicTitleText = e.RenderTextRef(lang, kernel.NewTextRef(cTitleKey, nil))
			}
			v.MonthlyIncomeLocal += cSal
		}
		if retUSD := modern.EstimateTotalRetirementBalanceUSD(ws, pc); retUSD > 0 {
			v.RetirementBalanceText = e.FormatDisplayMoney(retUSD, kernel.ReserveCurrency)
			v.HasRetirementInfo = true
		}
		if pc.Retired && hasCurGeo {
			_, _, _, penMonthly := modern.EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, pc, pc.PensionClaimAge)
			if penMonthly > 0 {
				v.StatePensionText = e.FormatDisplayMoney(penMonthly, curCC.Currency)
				v.HasRetirementInfo = true
			}
		}
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			itEnt := ws.Entities.Get(edge.To)
			if itEnt == nil || !itEnt.Alive {
				continue
			}
			if itEnt.Kind == kernel.KindBusiness {
				v.OwnedBusinessCount++
				continue
			}
			if itEnt.Kind == kernel.KindFirm {
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](itEnt, e.Components, modern.CompFirm); okF && fc.PlayerOwned {
					v.OwnedBusinessCount++
				}
				continue
			}
			if itEnt.Kind != kernel.KindItem {
				continue
			}
			if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](itEnt, e.Components, modern.CompItem); ok {
				if ic.IsHeirloom {
					v.HeirloomCount++
				}
				originName := ic.HeirloomOriginNameEN
				if lang == "ru" && ic.HeirloomOriginNameRU != "" {
					originName = ic.HeirloomOriginNameRU
				}
				v.OwnedItems = append(v.OwnedItems, OwnedItemRow{
					EntityID:           itEnt.ID,
					DefID:              ic.DefID,
					Name:               e.RenderTextRef(lang, itEnt.NameRef),
					PriceText:          e.FormatDisplayMoney(ic.PurchasePrice, ic.Currency),
					IsHeirloom:         ic.IsHeirloom,
					HeirloomOriginName: originName,
					HeirloomGenCount:   ic.HeirloomGenCount,
				})
			}
		}
	}

	perMonth := "/month"
	if lang == "ru" {
		perMonth = "/мес."
	}
	// Active Job Search Board: display discovered vacancies (pc.JobBoardDefIDs) when populated;
	// stays empty until the player actively runs [H: Job Hunt] rather than dumping all global roles.
	var careerList []modern.CareerDef
	var actorDegrees []string
	var earnedDegrees []modern.EarnedDegree
	var activeTags []string
	var effHist []modern.TrackExperience
	var activeCar modern.CareerComponent
	hasMobilityLimit := false
	hasMeister := false
	var hobAct *modern.HobbiesComponent
	var ageYears, cha, coachMo int
	var hasBach bool
	workISO3 := v.ResidenceCountryISO3
	if workISO3 == "" {
		workISO3 = "USA"
	}
	if actor != nil {
		activeCar, _, _ = kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
			v.Health = e.buildHealthSummary(lang, actor, pc, curCC)
			v.Hobbies = e.buildHobbiesSummary(lang, actor, curCC)
			hobAct = e.actorHobbies(ws, actor)
			ageYears = pc.AgeYears
			cha = pc.Innate.Normalized().Charisma
			hcAct, hasHCAct, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
			var hcPtr *modern.HealthComponent
			if hasHCAct {
				hcPtr = &hcAct
			}
			hasMobilityLimit = modern.HasMobilityLimitation(pc.CongenitalTraits, hcPtr)
			actorDegrees = pc.Degrees
			earnedDegrees = pc.EarnedDegrees
			activeTags = e.actorActiveCredTags(ws, actor, workISO3)
			hasMeister = modern.HasMeisterParity(pc.EarnedDegrees, activeTags, workISO3)
			hasBach = modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", workISO3, hasMeister)
			effHist = modern.EffectiveCareerHistory(pc.CareerHistory, activeCar, ws.Clock.Tick)
			coachMo = modern.CoachingMonthsFromHistory(effHist)
			v.TotalWorkMonths = modern.TotalCareerMonths(effHist)
			for _, h := range effHist {
				dec := modern.DecayTrackExperience(h, activeCar, ws.Clock.Tick)
				trackTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.career_track."+h.TrackID, nil))
				peakRoleID := h.PeakRoleDefID
				if peakRoleID == "" {
					peakRoleID = h.LastCareerDefID
				}
				peakRoleName := e.resolveCareerRoleLabel(lang, peakRoleID, h.TrackID)
				gradeKey := h.LastGradeKey
				if e.Bundle != nil {
					if cdef, hasDef := e.Bundle.Careers[peakRoleID]; hasDef && cdef.GradeKey != "" {
						gradeKey = cdef.GradeKey
					}
				}
				if gradeKey == "" {
					gradeKey = "entry"
				}
				v.Resume = append(v.Resume, ResumeTrackRow{
					TrackID:        h.TrackID,
					TrackText:      trackTxt,
					TotalMonths:    h.TotalMonths,
					DurationText:   FormatHumanDuration(h.TotalMonths, lang),
					PeakRung:       h.PeakRung,
					EffectiveRung:  dec.EffRung,
					PeakBranch:     h.PeakBranch,
					PeakGradeBadge: e.FormatCareerGradeBadge(lang, h.PeakBranch, gradeKey),
					PeakGradeText:  e.RenderTextRef(lang, kernel.NewTextRef("modern.grade."+gradeKey, nil)),
					PeakRoleName:   peakRoleName,
					GapMonths:      dec.GapMonths,
					IsStale:        dec.IsStale,
				})
			}
			slices.SortFunc(v.Resume, func(a, b ResumeTrackRow) int {
				if n := cmp.Compare(b.EffectiveRung, a.EffectiveRung); n != 0 {
					return n
				}
				if n := cmp.Compare(b.TotalMonths, a.TotalMonths); n != 0 {
					return n
				}
				return cmp.Compare(a.TrackID, b.TrackID)
			})

			// Build deterministic track cycle order: Auto -> Resume tracks -> Earned Degree favored tracks -> remaining canonical tracks.
			v.CandidateTracks = append(v.CandidateTracks, "")
			for _, r := range v.Resume {
				if r.TrackID != "" && !slices.Contains(v.CandidateTracks, r.TrackID) {
					v.CandidateTracks = append(v.CandidateTracks, r.TrackID)
				}
			}
			if e.Bundle != nil {
				for _, d := range pc.EarnedDegrees {
					if fac, ok := e.Bundle.Faculties[d.MajorID]; ok {
						for _, tr := range fac.FavoredTracks {
							if tr != "" && !slices.Contains(v.CandidateTracks, tr) {
								v.CandidateTracks = append(v.CandidateTracks, tr)
							}
						}
					}
				}
			}
			for _, tr := range modern.CanonicalCareerTracks() {
				if !slices.Contains(v.CandidateTracks, tr) {
					v.CandidateTracks = append(v.CandidateTracks, tr)
				}
			}

			for _, id := range pc.JobBoardDefIDs {
				if cdef, has := e.Bundle.Careers[id]; has {
					careerList = append(careerList, cdef)
				}
			}
		}
	}
	for _, cdef := range careerList {
		estSal := ""
		if hasCurGeo && curCity.MedianFormalWage > 0 {
			scaledWage := modern.ScaledNominalAmount(curCity.MedianFormalWage, curCC.CPIIndex, ws.RedenomFactor[curCC.Currency])
			bps := int64(math.Round(cdef.WageMult * 10_000))
			if sal, err := kernel.MulDiv(scaledWage, bps, 10_000); err == nil {
				estSal = e.FormatDisplayMoney(sal, curCC.Currency) + perMonth
			}
		}
		wlKey := "standard"
		if cdef.BandwidthCost <= 44 {
			wlKey = "light"
		} else if cdef.BandwidthCost >= 50 {
			wlKey = "demanding"
		}
		reqDegText := ""
		if cdef.RequiredDegree != "" {
			_, degShort := modern.DegreeLocaleKeys(workISO3, cdef.RequiredDegree, "")
			reqDegText = e.RenderTextRef(lang, kernel.NewTextRef(degShort, nil))
		}
		techWaiver := modern.HasTechHobbySynergy(hobAct) && (cdef.ID == "it_support_tech" || cdef.ID == "junior_developer")
		degBlocked := cdef.RequiredDegree != "" && !techWaiver && !modern.SatisfiesDegree(earnedDegrees, actorDegrees, cdef.RequiredDegree, "", workISO3, hasMeister)
		mm := modern.EvaluateCareerMajorMatchWithFaculties(cdef, earnedDegrees, actorDegrees, workISO3, hasMeister, e.Bundle.FacultyList())
		expMatch := modern.EvaluateCareerExperienceMatch(cdef, effHist, activeCar, earnedDegrees, actorDegrees, activeTags, workISO3, hasMeister, ws.Clock.Tick)
		majorBlocked := mm.HardBlocked
		licBlocked := cdef.RequiredCredTag != "" && !slices.Contains(activeTags, cdef.RequiredCredTag)
		hobGateBlocked := false
		hobGateReason := ""
		if modern.IsSpecialHobbyCareer(cdef.ID) {
			if okHob, reasonHob := modern.MeetsHobbyCareerGate(cdef.ID, ageYears, v.Reputation, cha, hasBach, hasMobilityLimit, coachMo, hobAct); !okHob {
				hobGateBlocked = true
				hobGateReason = reasonHob
			}
		}
		gateReason := ""
		if lang == "ru" {
			switch {
			case degBlocked:
				gateReason = "Нет диплома"
			case majorBlocked:
				gateReason = "Нужен профиль"
			case licBlocked:
				gateReason = "Нужна лицензия"
			case hobGateBlocked:
				gateReason = localizeHobbyCareerGateReason(hobGateReason, true)
			}
		} else {
			switch {
			case degBlocked:
				gateReason = "No degree"
			case majorBlocked:
				gateReason = "Needs major"
			case licBlocked:
				gateReason = "Needs license"
			case hobGateBlocked:
				gateReason = localizeHobbyCareerGateReason(hobGateReason, false)
			}
		}
		matchBadge := ""
		switch {
		case cdef.RequiredCredTag != "" && slices.Contains(activeTags, cdef.RequiredCredTag):
			matchBadge = e.RenderTextRef(lang, kernel.NewTextRef("modern.match.licensed", nil))
		case expMatch.TrackMatch:
			matchBadge = e.RenderTextRef(lang, kernel.NewTextRef("modern.match.track", nil))
		case mm.ExactMajor:
			matchBadge = e.RenderTextRef(lang, kernel.NewTextRef("modern.match.degree", nil))
		case expMatch.MgmtTransfer || expMatch.AdjacentMatch || mm.MinorMatch:
			matchBadge = e.RenderTextRef(lang, kernel.NewTextRef("modern.match.pivot", nil))
		}
		v.Careers = append(v.Careers, CareerOptionRow{
			DefID:              cdef.ID,
			Name:               e.RenderTextRef(lang, kernel.NewTextRef(cdef.NameKey, nil)),
			SectorID:           cdef.SectorID,
			SectorText:         e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+cdef.SectorID, nil)),
			TrackID:            cdef.TrackID,
			Branch:             cdef.Branch,
			GradeKey:           cdef.GradeKey,
			GradeBadge:         e.FormatCareerGradeBadge(lang, cdef.Branch, cdef.GradeKey),
			Rung:               cdef.Rung,
			RequiredDegree:     cdef.RequiredDegree,
			RequiredDegreeText: reqDegText,
			MinEducation:       cdef.MinEducation,
			WageMult:           cdef.WageMult,
			EstSalaryText:      estSal,
			BandwidthCost:      cdef.BandwidthCost,
			WorkloadText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.workload."+wlKey, nil)),
			RemoteTier:         cdef.RemoteTier,
			RemoteText:         e.RenderTextRef(lang, kernel.NewTextRef("modern.remote."+cdef.RemoteTier, nil)),
			MobilityBlocked:    hasMobilityLimit && cdef.ID == "field_technician",
			DegreeBlocked:      degBlocked,
			MajorBlocked:       majorBlocked,
			LicenseBlocked:     licBlocked,
			GateReason:         gateReason,
			MatchBadge:         matchBadge,
			ExpOddsDelta:       expMatch.InterviewDelta,
		})
	}
	if v.JobSearchTargetTrack != "" {
		matchCount := 0
		for _, row := range v.Careers {
			if row.TrackID == v.JobSearchTargetTrack {
				matchCount++
			}
		}
		if matchCount < 6 {
			v.JobSearchFilterHint = e.buildJobSearchFilterHint(lang, actor, v.JobSearchTargetTrack, v.JobSearchTargetTrackText, earnedDegrees, actorDegrees, activeTags, workISO3, hasMeister)
		}
	}
	return v
}

func (e *Engine) monthlyIncomeAndTaxLocal(
	ws *kernel.WorldState,
	pc modern.PersonComponent,
	car modern.CareerComponent,
	residenceCC modern.CountryComponent,
) (incomeLocal, taxLocal kernel.Amount) {
	incomeLocal = modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, residenceCC.Currency)
	taxRate := residenceCC.IncomeTaxRate
	if pc.TaxResidencyCountryID != 0 && ws != nil {
		if taxEnt := ws.Entities.Get(pc.TaxResidencyCountryID); taxEnt != nil {
			if taxCC, ok, _ := kernel.GetComponent[modern.CountryComponent](taxEnt, e.Components, modern.CompCountry); ok {
				taxRate = taxCC.IncomeTaxRate
			}
		}
	}
	if taxRate < 0 {
		taxRate = 0
	} else if taxRate > 0.65 {
		taxRate = 0.65
	}
	taxBps := int64(math.Round(taxRate * 10_000))
	taxLocal, _ = kernel.MulDiv(incomeLocal, taxBps, 10_000)
	return incomeLocal, taxLocal
}

func (e *Engine) monthlyPayrollPensionLocal(
	ws *kernel.WorldState,
	pc modern.PersonComponent,
	car modern.CareerComponent,
	residenceCC modern.CountryComponent,
) kernel.Amount {
	if ws == nil || car.EmployerID == 0 || car.MonthlySalary <= 0 {
		return 0
	}
	taxCC := residenceCC
	taxCtyID := pc.ResidenceCountryID
	if pc.TaxResidencyCountryID != 0 {
		if taxEnt := ws.Entities.Get(pc.TaxResidencyCountryID); taxEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](taxEnt, e.Components, modern.CompCountry); ok {
				taxCC = cc
				taxCtyID = pc.TaxResidencyCountryID
			}
		}
	}
	if !modern.HasHydratedPension(taxCC) || taxCC.PensionEmpRate <= 0 {
		return 0
	}
	contribBase := modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, taxCC.Currency)
	if med := modern.CountryCityScaledMedianWage(ws, e.Components, taxCtyID, taxCC); med > 0 && contribBase > med*3 {
		contribBase = med * 3
	}
	bps := int64(math.Round(taxCC.PensionEmpRate * 10_000))
	amtTaxCcy, _ := kernel.MulDiv(contribBase, bps, 10_000)
	return modern.ConvertCurrencyFX(ws, amtTaxCcy, taxCC.Currency, residenceCC.Currency)
}

func (e *Engine) buildJobSearchFilterHint(
	lang string,
	actor *kernel.Entity,
	trackID, trackText string,
	earned []modern.EarnedDegree,
	legacy []string,
	activeTags []string,
	workISO3 string,
	hasMeister bool,
) string {
	if e.Bundle == nil {
		return ""
	}
	missingLicTag := ""
	missingDegTier := ""
	for _, c := range e.Bundle.CareerList() {
		if c.TrackID != trackID {
			continue
		}
		if c.RequiredCredTag != "" && !slices.Contains(activeTags, c.RequiredCredTag) && missingLicTag == "" {
			missingLicTag = c.RequiredCredTag
		}
		if c.RequiredDegree != "" && !modern.SatisfiesDegree(earned, legacy, c.RequiredDegree, "", workISO3, hasMeister) && missingDegTier == "" {
			missingDegTier = c.RequiredDegree
		}
	}
	if missingLicTag != "" {
		licName := missingLicTag
		needsRecert := false
		itemIDs := make([]string, 0, len(e.Bundle.Items))
		for id := range e.Bundle.Items {
			itemIDs = append(itemIDs, id)
		}
		slices.Sort(itemIDs)
		for _, id := range itemIDs {
			it := e.Bundle.Items[id]
			if slices.Contains(it.GrantedTags, missingLicTag) {
				licName = e.RenderTextRef(lang, kernel.NewTextRef(it.NameKey, nil))
				if actor != nil && e.State != nil && it.JurisdictionScoped {
					if _, ic, has := e.findOwnedItemByDef(e.State, actor.ID, id); has && ic.JurisdictionISO3 != "" && !modern.EvaluateLicenseReciprocity(ic.JurisdictionISO3, workISO3, id).AutomaticRecognition {
						needsRecert = true
					}
				}
				break
			}
		}
		if needsRecert {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.job_filter.hint_recert", map[string]kernel.ParamValue{
				"License": kernel.StrParam(licName),
				"Country": kernel.StrParam(e.countryDisplayNameByISO3(lang, workISO3)),
				"Track":   kernel.StrParam(trackText),
			}))
		}
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.job_filter.hint_license", map[string]kernel.ParamValue{
			"License": kernel.StrParam(licName),
			"Track":   kernel.StrParam(trackText),
		}))
	}
	if missingDegTier != "" {
		_, degShort := modern.DegreeLocaleKeys(workISO3, missingDegTier, "")
		degName := e.RenderTextRef(lang, kernel.NewTextRef(degShort, nil))
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.job_filter.hint_degree", map[string]kernel.ParamValue{
			"Degree": kernel.StrParam(degName),
			"Track":  kernel.StrParam(trackText),
		}))
	}
	return e.RenderTextRef(lang, kernel.NewTextRef("modern.job_filter.hint_experience", map[string]kernel.ParamValue{
		"Track": kernel.StrParam(trackText),
	}))
}

// QueryWorld projects Tab 4 (Macro Economies & Cities).
func (e *Engine) QueryWorld(lang string) WorldView {
	ws := e.State
	var curCityID kernel.EntityID
	var curCountryID kernel.EntityID
	var actorMNCFootprint []string
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			curCityID = pc.ResidenceCityID
			curCountryID = pc.ResidenceCountryID
		}
		if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okC && car.EmployerID != 0 {
			if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
				if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, e.Components, modern.CompFirm); hasF && fc.MNCGroupID != "" {
					actorMNCFootprint = slices.Clone(fc.MNCFootprintISO3s)
				}
			}
		}
		if len(actorMNCFootprint) == 0 {
			for _, ownEdge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
				if bEnt := ws.Entities.Get(ownEdge.To); bEnt != nil && bEnt.Alive && bEnt.Kind == kernel.KindBusiness {
					if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm); hasF && fc.MNCGroupID != "" {
						actorMNCFootprint = slices.Clone(fc.MNCFootprintISO3s)
						break
					}
				}
			}
		}
	}

	countries := make([]CountryRow, 0, 6)
	isoByCountry := make(map[kernel.EntityID]string, 6)
	ccyByCountry := make(map[kernel.EntityID]kernel.ResourceID, 6)
	cpiByCountry := make(map[kernel.EntityID]float64, 6)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		cc, ok, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
		if !ok {
			continue
		}
		isoByCountry[cid] = cc.ISO3
		ccyByCountry[cid] = cc.Currency
		cpiByCountry[cid] = cc.CPIIndex
		coalition := cc.RulingCoalition
		if coalition == "" {
			coalition = modern.CoalitionCentrist
		}
		cProf := modern.EffectiveCountryCivic(*cc)
		countries = append(countries, CountryRow{
			CountryID:          cid,
			ISO3:               cc.ISO3,
			Name:               e.RenderTextRef(lang, cEnt.NameRef),
			Currency:           cc.Currency,
			Symbol:             e.currencySymbol(cc.Currency),
			GDPGrowth:          cEnt.BaseStats["modern:stat:gdp_growth"],
			Inflation:          cEnt.BaseStats["modern:stat:inflation"],
			PolicyRate:         cEnt.BaseStats["modern:stat:policy_rate"],
			Unemployment:       cEnt.BaseStats["modern:stat:unemployment"],
			FXRate:             ws.Ledger.FXRates[cc.Currency],
			Epoch:              ws.CurrencyEpoch[cc.Currency],
			RulingCoalition:    coalition,
			CoalitionText:      e.RenderTextRef(lang, kernel.NewTextRef("modern.coalition."+coalition, nil)),
			CivicTrack:         cProf.CivicTrack,
			CivicTrackText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.track."+cProf.CivicTrack, nil)),
			NextElectionTick:   cc.NextElectionTick,
			CapitalControlRate: cc.CapitalControlRate,
			IncomeTaxRate:      cc.IncomeTaxRate,
			CapGainsTaxRate:    cc.CapGainsTaxRate,
		})
	}

	cities := make([]CityRow, 0, 8)
	for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
		ent := ws.Entities.Get(cityID)
		ci, ok, _ := kernel.GetComponent[modern.CityComponent](ent, e.Components, modern.CompCity)
		if !ok {
			continue
		}
		ccy := ccyByCountry[ci.CountryID]
		cpi := cpiByCountry[ci.CountryID]
		if cpi == 0 {
			cpi = 1.0
		}
		lat, lon, hasLatLon := e.cityLatLonByDefID(ent.DefID)
		distKm, distText := e.formatDistanceFromActor(lang, ent.DefID, lat, lon, hasLatLon)
		var q CityMobilityQuote
		if tgt, okT := mobilityTargetFromEntity(ws, e.Components, cityID); okT {
			q = e.EstimateCityMobilityQuote(ws, ws.ActiveActorID, tgt)
		} else {
			q = CityMobilityQuote{COLMult: ci.CostOfLivingMult, MoveCostCcy: ccy, VisaFeeCcy: ccy, TotalUpfrontCcy: ccy, VisaStatus: modern.VisaStatusVisaRequired}
		}
		var activeVisa *modern.VisaRecord
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
			if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okP {
				activeVisa = modern.FindActiveVisa(pc.ActiveVisas, isoByCountry[ci.CountryID], ws.Clock.Tick)
			}
		}
		visaFeeTxt := e.FormatDisplayMoney(0, q.VisaFeeCcy)
		if q.VisaFeeLocal > 0 {
			visaFeeTxt = e.FormatDisplayMoney(q.VisaFeeLocal, q.VisaFeeCcy)
		}
		exitTaxTxt := e.FormatDisplayMoney(0, ccy)
		if q.EstExitTaxLocal > 0 {
			exitTaxTxt = e.FormatDisplayMoney(q.EstExitTaxLocal, q.EstExitTaxCcy)
		}
		bestVisaTxt := ""
		if q.BestVisaKind != "" {
			bestVisaTxt = e.RenderTextRef(lang, kernel.NewTextRef("modern.visa."+q.BestVisaKind, nil))
		}
		cityISO := isoByCountry[ci.CountryID]
		isMNCHub := false
		if ci.CountryID != curCountryID && len(actorMNCFootprint) > 0 {
			for _, fp := range actorMNCFootprint {
				if strings.EqualFold(fp, cityISO) {
					isMNCHub = true
					break
				}
			}
		}
		var canReqICT bool
		var ictBlockReason string
		if ci.CountryID != curCountryID {
			if rawICT, mErr := MarshalPayload(RequestICTPayload{TargetCityID: cityID}); mErr == nil {
				prevICT := e.Preview(lang, kernel.CommandEnvelope{Type: CmdRequestICT, Payload: rawICT})
				canReqICT = prevICT.Valid
				ictBlockReason = prevICT.ErrorText
			}
		}
		activeDisKind := ""
		activeDisMonths := 0
		if ci.ActiveDisasterKind != "" && ci.ActiveDisasterUntilTick > ws.Clock.Tick {
			activeDisKind = ci.ActiveDisasterKind
			activeDisMonths = int(ci.ActiveDisasterUntilTick - ws.Clock.Tick)
		}
		cities = append(cities, CityRow{
			CityID:                   cityID,
			DefID:                    ent.DefID,
			Name:                     e.RenderTextRef(lang, ent.NameRef),
			CountryISO3:              cityISO,
			Currency:                 ccy,
			Symbol:                   e.currencySymbol(ccy),
			Population:               ci.Population,
			MedianWage:               modern.ScaledNominalAmount(ci.MedianFormalWage, cpi, ws.RedenomFactor[ccy]),
			COLMult:                  ci.CostOfLivingMult,
			COLDeltaPct:              q.COLDeltaPct,
			PropertyIndex:            ci.PropertyIndex,
			RentIndex:                ci.RentIndex,
			IsCurrent:                cityID == curCityID,
			DistanceKm:               distKm,
			DistanceText:             distText,
			MoveCostLocal:            q.MoveCostLocal,
			MoveCostText:             e.FormatDisplayMoney(q.MoveCostLocal, q.MoveCostCcy),
			VisaFeeLocal:             q.VisaFeeLocal,
			VisaFeeText:              visaFeeTxt,
			EstExitTaxLocal:          q.EstExitTaxLocal,
			EstExitTaxCcy:            q.EstExitTaxCcy,
			EstExitTaxText:           exitTaxTxt,
			TotalUpfrontLocal:        q.TotalUpfrontLocal,
			TotalUpfrontText:         e.FormatDisplayMoney(q.TotalUpfrontLocal, q.TotalUpfrontCcy),
			VisaStatus:               q.VisaStatus,
			VisaStatusText:           e.formatVisaStatusText(lang, q.VisaStatus, q.BlocName, activeVisa),
			BlocName:                 q.BlocName,
			BestVisaKind:             q.BestVisaKind,
			BestVisaText:             bestVisaTxt,
			HostLangID:               q.HostLangID,
			HostLangName:             e.formatLanguageName(lang, q.HostLangID),
			HostLangFluency:          q.HostLangFluency,
			HostLangCEFR:             modern.CEFRBand(q.HostLangFluency),
			CanAffordUpfront:         q.CanAffordUpfront,
			EligibleNow:              q.EligibleNow,
			BlockReason:              e.FormatCommandErrorText(lang, q.BlockReason),
			IsMNCHub:                 isMNCHub,
			CanRequestICT:            canReqICT,
			ICTBlockReason:           ictBlockReason,
			ForeignStampDutyPct:      e.cityForeignStampPct(ws, cityISO),
			NonResidentMaxLTVPct:     e.cityForeignMaxLTV(ws, cityISO),
			GoldenVisaREEligible:     modern.CountryMobilityProfileForISO(cityISO, 45_000).GoldenVisaAllowRealEstate,
			SeismicAnnualProb:        ci.SeismicAnnualProb,
			CycloneAnnualProb:        ci.CycloneAnnualProb,
			FloodAnnualProb:          ci.FloodAnnualProb,
			DroughtHeatAnnualProb:    ci.DroughtHeatAnnualProb,
			CoastalTsunamiRisk:       ci.CoastalTsunamiRisk,
			BuildingCodeResilience:   ci.BuildingCodeResilience,
			ActiveDisasterKind:       activeDisKind,
			ActiveDisasterMonthsLeft: activeDisMonths,
		})
	}
	worldChron := make([]ChronicleRow, 0, 24)
	for i := len(ws.Chronicle) - 1; i >= 0 && len(worldChron) < 24; i-- {
		entry := ws.Chronicle[i]
		if !isWorldNewsEntry(entry) {
			continue
		}
		cause := ""
		if entry.Cause != nil {
			cause = e.RenderTextRefAtTick(lang, *entry.Cause, entry.Tick)
		}
		worldChron = append(worldChron, ChronicleRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.FormatLang(entry.Tick, lang),
			Category: entry.Category,
			Text:     e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
			Cause:    cause,
		})
	}
	var activeShocks []ActiveShockRow
	var creditSpreadAdd float64
	if _, mr, okMR := modern.FindMacroRegime(ws, e.Components); okMR {
		creditSpreadAdd = mr.CreditSpreadAdd
		for _, sh := range mr.ActiveShocks {
			if sh.EndTick <= ws.Clock.Tick {
				continue
			}
			rem := int(sh.EndTick - ws.Clock.Tick)
			if rem < 1 {
				rem = 1
			}
			activeShocks = append(activeShocks, ActiveShockRow{
				Kind:            sh.Kind,
				Title:           e.RenderTextRef(lang, kernel.NewTextRef("modern.macro_shock."+sh.Kind, nil)),
				RemainingMonths: rem,
				Severity:        sh.Severity,
				Global:          len(sh.AffectedCountries) == 0,
				CountryISO3:     isoByCountry[sh.OriginCountryID],
			})
		}
	}
	return WorldView{
		Countries:       countries,
		Cities:          cities,
		WorldChronicle:  worldChron,
		ActiveShocks:    activeShocks,
		CreditSpreadAdd: creditSpreadAdd,
	}
}

func (e *Engine) currencySymbol(r kernel.ResourceID) string {
	norm := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(r))))
	if norm == "" || norm == kernel.ReserveCurrency {
		return "$"
	}
	if e != nil && e.Bundle != nil {
		if def, ok := e.Bundle.ResourceDef(norm); ok && def.Symbol != "" {
			return def.Symbol
		}
	}
	if e != nil && e.State != nil {
		if def, ok := e.State.Ledger.Defs[norm]; ok && def.Symbol != "" {
			return def.Symbol
		}
	}
	if meta, ok := displayCurrencyMeta(string(norm)); ok && meta.Symbol != "" {
		return meta.Symbol
	}
	if e != nil && e.State != nil {
		if poolEnt := e.findSimLODPool(); poolEnt != nil {
			if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); ok {
				upper := strings.ToUpper(string(norm))
				for _, c := range comp.Countries {
					if strings.EqualFold(c.CurrencyCode, upper) && c.CurrencySymbol != "" {
						return c.CurrencySymbol
					}
				}
			}
		}
	}
	return "$"
}

// FormatCompactMoney formats fixed-point minor units (100 = 1.00) using compact readable currency.
func FormatCompactMoney(minor kernel.Amount, symbol string) string {
	return FormatHumanMoney(minor, symbol)
}

// FormatHumanMoney formats fixed-point minor units (100 = 1.00) into clean human-readable currency
// with thousands separators ($12,450, €4,510, -$380) and compact M/B suffixes for large sums.
func FormatHumanMoney(minor kernel.Amount, symbol string) string {
	neg := minor < 0
	absVal := math.Abs(float64(minor)) / 100.0
	sign := ""
	if neg {
		sign = "-"
	}
	switch {
	case absVal >= 1_000_000_000:
		return fmt.Sprintf("%s%s%.2fB", sign, symbol, absVal/1_000_000_000)
	case absVal >= 1_000_000:
		return fmt.Sprintf("%s%s%.2fM", sign, symbol, absVal/1_000_000)
	default:
		whole := int64(math.Round(absVal))
		return fmt.Sprintf("%s%s%s", sign, symbol, formatWithCommas(whole))
	}
}

func formatWithCommas(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for len(s) > 3 {
		parts = append(parts, s[len(s)-3:])
		s = s[:len(s)-3]
	}
	parts = append(parts, s)
	slices.Reverse(parts)
	return strings.Join(parts, ",")
}

// FormatHumanDuration renders a month count as natural years and months ("3 years, 2 months" / "3 г. 2 мес.").
func FormatHumanDuration(months int, lang string) string {
	if months <= 0 {
		if lang == "ru" {
			return "меньше месяца"
		}
		return "< 1 month"
	}
	y := months / 12
	m := months % 12
	if lang == "ru" {
		switch {
		case y > 0 && m > 0:
			return fmt.Sprintf("%d г. %d мес.", y, m)
		case y > 0:
			return fmt.Sprintf("%d %s", y, i18n.FormatAgeRU(y, false))
		default:
			return fmt.Sprintf("%d %s", m, i18n.PluralizeRU(int64(m), "месяц", "месяца", "месяцев"))
		}
	}
	switch {
	case y > 0 && m > 0:
		return fmt.Sprintf("%dy %dm", y, m)
	case y > 0:
		if y == 1 {
			return "1 year"
		}
		return fmt.Sprintf("%d years", y)
	default:
		if m == 1 {
			return "1 month"
		}
		return fmt.Sprintf("%d months", m)
	}
}

// FormatHumanDurationRef returns a core.bilingual TextRef rendering FormatHumanDuration dynamically per language.
func FormatHumanDurationRef(months int) kernel.TextRef {
	return kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam(FormatHumanDuration(months, "en")),
		"ru": kernel.StrParam(FormatHumanDuration(months, "ru")),
	})
}

func (e *Engine) resolveCareerRoleLabel(lang, careerDefID, sectorID string) string {
	if careerDefID == "direct_offer" {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.career.direct_offer", nil))
	}
	if e != nil && e.Bundle != nil {
		if careerDefID != "" {
			if cdef, ok := e.Bundle.Careers[careerDefID]; ok {
				return e.RenderTextRef(lang, kernel.NewTextRef(cdef.NameKey, nil))
			}
		}
		if defID := modern.DefaultCareerIDForSector(sectorID); defID != "" {
			if cdef, ok := e.Bundle.Careers[defID]; ok {
				return e.RenderTextRef(lang, kernel.NewTextRef(cdef.NameKey, nil))
			}
		}
	}
	if sectorID != "" {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+sectorID, nil))
	}
	return careerDefID
}

func (e *Engine) monthlyPassiveIncomeLocal(ws *kernel.WorldState, actor *kernel.Entity, residenceCC modern.CountryComponent) kernel.Amount {
	if e == nil || ws == nil || actor == nil {
		return 0
	}
	targetCcy := residenceCC.Currency
	if targetCcy == "" {
		targetCcy = kernel.ReserveCurrency
	}
	var total kernel.Amount
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive {
			continue
		}
		switch ent.Kind {
		case kernel.KindProperty:
			prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
			if !ok {
				continue
			}
			useMode := modern.NormalizePropertyUseMode(prop)
			if useMode == modern.PropUsePrimary || useMode == modern.PropUseRenovating || prop.OccupiedByBusinessID != 0 || prop.VacantMonths > 0 || prop.TenantEvictionActive {
				continue
			}
			if useMode == modern.PropUseVacation && !prop.ManagedByAgency {
				continue
			}
			rentIdx := 1.0
			if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
				if city, hasCity, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); hasCity && city.RentIndex > 0 {
					rentIdx = city.RentIndex
				}
			}
			total += e.estimatePropertyNetRentLocal(ws, prop, rentIdx, targetCcy)
		case kernel.KindMarket:
			millis := int64(math.Round(edge.Meta["qty_millis"]))
			if millis <= 0 {
				millis = int64(math.Round(edge.Meta["qty"])) * 1000
			}
			if millis <= 0 {
				continue
			}
			mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket)
			if !ok || mc.QuarterlyDividend <= 0 || modern.IsNonDividendAssetClass(modern.NormalizeMarketAssetClass(mc)) {
				continue
			}
			div := mc.QuarterlyDividend
			if mc.Price > 0 && div > mc.Price/10 {
				div = mc.Price / 10
			}
			if qPay, err := kernel.MulDiv(div, millis, 3000); err == nil && qPay > 0 {
				total += modern.ConvertCurrencyFX(ws, qPay, mc.Currency, targetCcy)
			}
		default:
			if dep, okD, _ := kernel.GetComponent[modern.DepositComponent](ent, e.Components, modern.CompDeposit); okD && dep.Principal > 0 && dep.AnnualRate > 0 {
				monthlyBps := int64(math.Round((dep.AnnualRate / 12.0) * 100_000.0))
				if cpn, err := kernel.MulDiv(dep.Principal, monthlyBps, 100_000); err == nil && cpn > 0 {
					total += modern.ConvertCurrencyFX(ws, cpn, dep.Currency, targetCcy)
				}
				continue
			}
			bond, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](ent, e.Components, modern.CompBond)
			if !ok || bond.Principal <= 0 || bond.MoratoriumUntilTick > ws.Clock.Tick {
				continue
			}
			rate := bond.CouponRate
			if rate <= 0 {
				rate = bond.YieldRate
			}
			if rate <= 0 {
				if cEnt := ws.Entities.Get(bond.CountryID); cEnt != nil {
					if r := cEnt.BaseStats["modern:stat:policy_rate"]; r > 0 {
						rate = r
					}
				}
			}
			if rate <= 0 {
				continue
			}
			monthlyBps := int64(math.Round((rate / 12.0) * 100_000.0))
			if coupon, err := kernel.MulDiv(bond.Principal, monthlyBps, 100_000); err == nil && coupon > 0 {
				total += modern.ConvertCurrencyFX(ws, coupon, bond.Currency, targetCcy)
			}
		}
	}
	if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
		if pc.Retired {
			_, _, _, penMonthly := modern.EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, pc, pc.PensionClaimAge)
			if penMonthly > 0 {
				total += penMonthly
			}
		}
		if pc.OffshoreBalanceUSD >= modern.OffshorePrivateBankMinUSD {
			agg := modern.AggregateActorItemEffects(ws, e.Components, e.Bundle, actor.ID, nil, &residenceCC, &pc, nil)
			offRate := modern.OffshorePrivateBankYieldRate(pc.OffshoreJurisdiction, agg.WealthYieldBonusBps)
			monthlyBps := int64(math.Round((offRate / 12.0) * 100_000.0))
			if offUSD, err := kernel.MulDiv(pc.OffshoreBalanceUSD, monthlyBps, 100_000); err == nil && offUSD > 0 {
				total += modern.ConvertCurrencyFX(ws, offUSD, kernel.ReserveCurrency, targetCcy)
			}
		}
	}
	return total
}

func debtKindLabel(lang, kind string) string {
	ru := lang == "ru"
	switch {
	case kind == "mortgage":
		if ru {
			return "Ипотека"
		}
		return "Mortgage"
	case kind == "auto_loan":
		if ru {
			return "Автокредит"
		}
		return "Auto Loan"
	case kind == "credit_line":
		if ru {
			return "Кредитная линия"
		}
		return "Credit Line"
	case kind == modern.LoanKindSBLOC:
		if ru {
			return "Залог портфеля"
		}
		return "SBLOC"
	case strings.HasPrefix(kind, "student_loan"):
		if ru {
			return "Студ. кредит"
		}
		return "Student Loan"
	case kind == "personal_loan":
		if ru {
			return "Потреб. кредит"
		}
		return "Personal Loan"
	case kind == "business_loan":
		if ru {
			return "Бизнес-кредит"
		}
		return "Business Loan"
	case kind == "debt":
		if ru {
			return "Долг"
		}
		return "Debt"
	default:
		if ru {
			return "Кредит"
		}
		return strings.ReplaceAll(kind, "_", " ")
	}
}

func localizeHobbyCareerGateReason(reason string, ru bool) string {
	if !ru {
		switch reason {
		case "age < 16":
			return "Requires age 16+"
		case "age < 17":
			return "Requires age 17+"
		case "requires age 18+":
			return "Requires age 18+"
		default:
			if strings.HasPrefix(reason, "requires ") {
				return "Requires " + strings.TrimPrefix(reason, "requires ")
			}
			return reason
		}
	}
	switch reason {
	case "age < 16":
		return "Доступно с 16 лет"
	case "age < 17":
		return "Доступно с 17 лет"
	case "pro athlete rookie window closes at age 26":
		return "Новичковый порог — до 26 лет"
	case "mobility impairment blocks active pro athlete career":
		return "Ограничение подвижности мешает про-спорту"
	case "requires sports hobby skill >= 78":
		return "Нужен спорт >= 78"
	case "requires prior pro athlete standing, sports skill >= 78, and physical eligibility":
		return "Нужен опыт про-атлета и спорт >= 78"
	case "requires age 18+":
		return "Доступно с 18 лет"
	case "requires former pro athlete history or elite youth squad + Bachelor's degree":
		return "Нужен про-опыт или элитная юн. сборная + диплом"
	case "requires Pro Starter+ career or 5y coaching experience":
		return "Нужен стаж тренера от 5 лет или про-опыт"
	case "requires senior coaching record, Reputation >= 55, and Charisma >= 12":
		return "Нужен стаж ст. тренера, реп. >= 55, хар. >= 12"
	case "requires age 18+ and arts hobby skill >= 72":
		return "От 18 лет и творчество >= 72"
	case "requires arts skill >= 72 and 1+ published work":
		return "Творчество >= 72 и 1+ публикация"
	case "requires arts skill >= 72 and 2+ published works":
		return "Творчество >= 72 и 2+ публикации"
	case "requires arts skill >= 72, 4+ published works, and Reputation >= 65":
		return "Творчество >= 72, 4+ публ., реп. >= 65"
	case "requires age 18+ and chess skill >= 78":
		return "От 18 лет и шахматы >= 78"
	case "requires chess skill >= 86":
		return "Нужны шахматы >= 86"
	case "requires chess skill >= 94 and competition medal":
		return "Нужны шахматы >= 94 и медаль"
	case "pro esports rookie window is ages 16-24":
		return "Окно новичка в киберспорте — 16–24 года"
	case "requires esports hobby skill >= 76":
		return "Нужен киберспорт >= 76"
	case "requires prior pro esports standing or medal and esports >= 80":
		return "Нужен про-статус киберспорта или медаль и навык >= 80"
	case "requires age < 29, esports skill >= 88, and 1+ medal":
		return "Нужен возраст < 29, киберспорт >= 88 и 1+ медаль"
	case "requires age < 30, esports skill >= 94, 2+ medals, and Reputation >= 55":
		return "Возраст < 30, киберспорт >= 94, 2+ медали, реп. >= 55"
	case "requires coding/robotics skill >= 74 and 1+ medal or published work":
		return "Код/робототехника >= 74 и 1+ медаль или работа"
	case "requires coding skill >= 82 and 1+ competition medal":
		return "Программирование >= 82 и 1+ медаль турнира"
	case "requires coding/robotics skill >= 90, 2+ medals, and Reputation >= 45":
		return "Код/робототехника >= 90, 2+ медали, реп. >= 45"
	default:
		return "Требования пути"
	}
}

func lifeStageKey(age int) string {
	switch {
	case age < 6:
		return "childhood"
	case age < 13:
		return "school"
	case age < 18:
		return "teen"
	case age < 60:
		return "adult"
	default:
		return "elder"
	}
}

func (e *Engine) actorOwnsPrimaryHome(actorID, cityID kernel.EntityID) bool {
	for _, edge := range e.State.Graph.Outgoing(actorID, kernel.RelOwns) {
		target := e.State.Entities.Get(edge.To)
		if target == nil || !target.Alive || target.Kind != kernel.KindProperty {
			continue
		}
		if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](target, e.Components, modern.CompProperty); ok && prop.IsPrimary && prop.CityID == cityID {
			return true
		}
	}
	return false
}

func (e *Engine) buildOpportunityChoices(lang string, o kernel.Opportunity) []OpportunityChoiceRow {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	costFull := e.FormatDisplayMoney(o.Price, o.Resource)
	costHalf := e.FormatDisplayMoney(o.Price/2, o.Resource)
	if o.Price <= 0 {
		costFull = pick("Free", "Бесплатно")
		costHalf = pick("Free", "Бесплатно")
	}
	canAffordCost := func(cost kernel.Amount) bool {
		if cost <= 0 || e.State == nil || e.State.ActiveActorID == 0 {
			return true
		}
		prefCcy := o.Resource
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				if cEnt := e.State.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasCC && cc.Currency != "" {
						prefCcy = cc.Currency
					}
				}
			}
		}
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, prefCcy, o.Resource, cost)
	}
	affordFull := canAffordCost(o.Price)
	affordHalf := canAffordCost(o.Price / 2)
	setAfford := func(rows []OpportunityChoiceRow) []OpportunityChoiceRow {
		for i := range rows {
			switch rows[i].ID {
			case "full":
				rows[i].Affordable = affordFull
			case "light":
				rows[i].Affordable = affordHalf
			default:
				rows[i].Affordable = true
			}
		}
		return rows
	}
	actorAge := 18
	alreadyPrimary := false
	if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
		if pcAct, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); hasPC {
			actorAge = pcAct.AgeYears
			alreadyPrimary = e.actorOwnsPrimaryHome(actor.ID, pcAct.ResidenceCityID)
		}
	}
	var choices []OpportunityChoiceRow
	switch o.Kind {
	case "job_offer":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Accept Full-Time Offer", "Принять предложение"), Summary: pick("Start working immediately at competitive local pay", "Начать работу сразу на полной ставке")},
			{ID: "light", Label: pick("Take Advisory / Part-Time", "Взять частичную занятость"), Summary: pick("Lighter workload, lower stress, +Reputation", "Меньше нагрузка и стресс, +Репутация")},
			{ID: "pass", Label: pick("Decline", "Отказаться"), Summary: pick("Skip this offer", "Пропустить предложение")},
		}
	case "skill_grant":
		fullEdu, lightEdu := "+5", "+2.5"
		if actorAge < 18 {
			fullEdu, lightEdu = "+3", "+1.5"
		}
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Enroll Full Program ("+costFull+")", "Пройти полный курс ("+costFull+")"), Summary: pick(fullEdu+" Education (aptitude-scaled)", fullEdu+" к образованию")},
			{ID: "light", Label: pick("Audit Self-Paced ("+costHalf+")", "Сокращённый формат ("+costHalf+")"), Summary: pick(lightEdu+" Education, half cost", lightEdu+" к образованию, полцены")},
			{ID: "pass", Label: pick("Skip For Now", "Отложить"), Summary: pick("Save cash for later", "Сохранить деньги")},
		}
	case "cultural_exchange":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Join Full Immersion ("+costFull+")", "Поехать по полной программе ("+costFull+")"), Summary: pick("+5 Education, +6 Reputation, -6 Stress", "+5 к образованию, +6 к репутации, -6 стресса")},
			{ID: "light", Label: pick("Attend Local Workshop ("+costHalf+")", "Посетить локальную встречу ("+costHalf+")"), Summary: pick("+3 Reputation, -3 Stress, half cost", "+3 к репутации, -3 стресса, полцены")},
			{ID: "pass", Label: pick("Stay Home", "Остаться дома"), Summary: pick("Skip this trip", "Пропустить поездку")},
		}
	case "community_project":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Lead the Initiative (Free)", "Возглавить проект (Бесплатно)"), Summary: pick("+8 Reputation, +2 Education, +6 Stress", "+8 к репутации, +2 к образованию, +6 стресса")},
			{ID: "light", Label: pick("Volunteer One Weekend (Free)", "Помочь на выходных (Бесплатно)"), Summary: pick("+4 Reputation, +1 Stress", "+4 к репутации, +1 стресса")},
			{ID: "pass", Label: pick("Pass", "Пропустить"), Summary: pick("Decline without penalty", "Отказаться без последствий")},
		}
	case "school_club":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Lead the Club (Free)", "Возглавить кружок (Бесплатно)"), Summary: pick("+4 Education, +3 Reputation, +3 Stress", "+4 к образованию, +3 к репутации, +3 стресса")},
			{ID: "light", Label: pick("Join Weekly Sessions (Free)", "Посещать занятия (Бесплатно)"), Summary: pick("+2 Education, +2 Reputation, +1 Stress", "+2 к образованию, +2 к репутации, +1 стресса")},
			{ID: "pass", Label: pick("Skip", "Пропустить"), Summary: pick("Keep afternoons free", "Освободить время после уроков")},
		}
	case "uni_scholarship":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Accept Scholarship Seat ("+costFull+")", "Принять стипендию ("+costFull+")"), Summary: pick("+6 Education, +3 Reputation & 100% tuition voucher", "+6 к образованию, +3 к репутации и грант на вуз")},
			{ID: "light", Label: pick("Attend Open Seminar ("+costHalf+")", "Посетить открытый семинар ("+costHalf+")"), Summary: pick("+4 Education, half cost, no full-time commitment", "+4 к образованию, полцены, без полной нагрузки")},
			{ID: "pass", Label: pick("Decline For Now", "Отказаться"), Summary: pick("Decline this scholarship seat", "Отказаться от гранта")},
		}
	case "lab_exchange":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Join Visiting Lab ("+costFull+")", "Поехать в лабораторию ("+costFull+")"), Summary: pick("+10 Education, +8 Reputation, -2 Stress", "+10 к образованию, +8 к репутации, -2 стресса")},
			{ID: "light", Label: pick("Remote Research Colloquium ("+costHalf+")", "Онлайн-коллоквиум ("+costHalf+")"), Summary: pick("+4 Education, +4 Reputation, half cost", "+4 к образованию, +4 к репутации, полцены")},
			{ID: "pass", Label: pick("Skip Exchange", "Пропустить"), Summary: pick("Stay local for now", "Остаться дома")},
		}
	case "headhunter_pitch":
		stretchSum := pick("Competitive stretch salary with transparent interview odds", "Конкурентная зарплата (зависит от шансов интервью)")
		if cdef, hasDef := e.Bundle.Careers[o.CareerDefID]; hasDef && cdef.WageMult > 0 {
			effMult := math.Max(cdef.WageMult, 1.25)
			stretchSum = pick(fmt.Sprintf("~%.2fx local median wage (transparent interview odds)", effMult), fmt.Sprintf("Около %.2fx медианы города (шансы интервью)", effMult))
		}
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Interview for Stretch Role", "Пройти интервью на сильную роль"), Summary: stretchSum},
			{ID: "light", Label: pick("Take Advisory Consult", "Взять платную консультацию"), Summary: pick("Guaranteed advisory fee +4 Reputation", "Гарантированный гонорар и +4 к репутации")},
			{ID: "pass", Label: pick("Decline Pitch", "Отказаться"), Summary: pick("Pass on recruiter outreach", "Отклонить предложение рекрутера")},
		}
	case "research_fellowship":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Compete for Full Fellowship", "Податься на полную стипендию"), Summary: pick("+10 Education, +6 Reputation & research stipend (odds roll)", "+10 к образованию, +6 к репутации и грант (конкурс)")},
			{ID: "light", Label: pick("Deliver Guest Lecture", "Провести гостевую лекцию"), Summary: pick("Guaranteed +4 Education, +3 Reputation", "Гарантированно +4 к образованию и +3 к репутации")},
			{ID: "pass", Label: pick("Pass", "Пропустить"), Summary: pick("Skip this fellowship round", "Пропустить набор")},
		}
	case "cofounder_pitch":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Co-Found Venture ("+costFull+")", "Войти сооснователем ("+costFull+")"), Summary: pick("Persistent 60/40 CapTable venture + matched seed, 48m vest", "Постоянный бизнес (60/40 в капитале + доля партнёра, вестинг 48м)")},
			{ID: "light", Label: pick("Join as Advisor ("+costHalf+")", "Войти советником ("+costHalf+")"), Summary: pick("Half cost, guaranteed +4 Education & +4 Reputation", "Полцены, гарантированно +4 к образованию и +4 к репутации")},
			{ID: "pass", Label: pick("Walk Away", "Отказаться"), Summary: pick("Preserve cash", "Сохранить капитал")},
		}
	case "franchise_buyout":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Acquire Franchise ("+costFull+")", "Выкупить франшизу ("+costFull+")"), Summary: pick("Own a seeded, manager-run Consumer business", "Готовый бизнес с капиталом и наёмным директором")},
			{ID: "light", Label: pick("Silent Partner Share ("+costHalf+")", "Доля пассивного партнёра ("+costHalf+")"), Summary: pick("Half capital · dividend roll (1.2x/0.7x) +4 Rep +3 Edu", "Полцены · дивиденды (1.2x/0.7x) по шансам, +4 реп., +3 обр.")},
			{ID: "pass", Label: pick("Pass Deal", "Отказаться"), Summary: pick("Keep funds liquid", "Сохранить ликвидность")},
		}
	case "expat_posting":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Accept Expat Posting", "Принять зарубежное назначение"), Summary: pick("Relocate abroad, +10 Rep, +5 Edu & 1.2x + 24m expat stipend", "Переезд за рубеж, +10 реп., +5 обр., бонус 1.2x и 24м стипендия")},
			{ID: "light", Label: pick("Lead Remote Taskforce", "Возглавить удалённую группу"), Summary: pick("+5 Reputation & 0.4x bonus, stay home", "+5 к репутации и бонус 0.4x без переезда")},
			{ID: "pass", Label: pick("Decline Posting", "Отказаться"), Summary: pick("Stay in current role", "Остаться на текущем месте")},
		}
	case "business_trip":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Go on Branch Business Trip", "Поехать в командировку"), Summary: pick("+4 Reputation, +3 Performance, 0.2x per-diem (no relocation)", "+4 к репутации, +3 эфф., суточные 0.2x (без переезда)")},
			{ID: "light", Label: pick("Join Remotely", "Подключиться онлайн"), Summary: pick("+2 Reputation, no travel", "+2 к репутации без поездки")},
			{ID: "pass", Label: pick("Decline Trip", "Отказаться"), Summary: pick("Stay in regular workflow", "Остаться на основном месте")},
		}
	case "discount_property":
		fullLbl := pick("Buy Residence ("+costFull+")", "Купить жильё ("+costFull+")")
		fullSum := pick("Own primary home — cuts monthly housing costs by 75%", "Своё жильё — снижает расходы на проживание на 75%")
		if alreadyPrimary {
			fullLbl = pick("Buy Investment Unit ("+costFull+")", "Купить доходный объект ("+costFull+")")
			fullSum = pick("Agency-managed investment property (keeps current primary home)", "Инвест-недвижимость под управлением агентства")
		}
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: fullLbl, Summary: fullSum},
			{ID: "light", Label: pick("Co-Invest Minority Share ("+costHalf+")", "Войти в долю ("+costHalf+")"), Summary: pick("Half cost, +4 Reputation & investment experience", "Полцены, +4 к репутации и опыт инвестиций")},
			{ID: "pass", Label: pick("Walk Away", "Отказаться"), Summary: pick("Keep cash liquid", "Сохранить свободные деньги")},
		}
	default: // micro_venture
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Launch Full Side Project ("+costFull+")", "Запустить проект полностью ("+costFull+")"), Summary: pick("Higher upside payout + Reputation (with execution odds)", "Высокий доход + Репутация (зависит от навыков)")},
			{ID: "light", Label: pick("Run Small Pilot ("+costHalf+")", "Запустить малый пилот ("+costHalf+")"), Summary: pick("Half cost, +2 Stress, guaranteed +3 Education", "Полцены, +2 стресса, +3 к образованию")},
			{ID: "pass", Label: pick("Pass", "Отказаться"), Summary: pick("Keep cash for now", "Сохранить свободные средства")},
		}
	}
	return setAfford(choices)
}

// EstimateCommandExtraMonths returns additional preparation months (0..2) when an action pushes
// beyond the active character's natural aptitude soft cap (e.g. applying for an over-cap career role or degree).
func (e *Engine) EstimateCommandExtraMonths(cmd kernel.CommandEnvelope) int {
	if e.Bundle == nil {
		return 0
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil {
		return 0
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok {
		return 0
	}
	softCap := modern.SoftCapFor(pc.Innate.Normalized().Intellect)
	switch cmd.Type {
	case CmdApplyJob:
		var p ApplyJobPayload
		if err := json.Unmarshal(cmd.Payload, &p); err != nil {
			return 0
		}
		if cdef, has := e.Bundle.Careers[p.CareerDefID]; has {
			return modern.OverCapExtraMonths(cdef.MinEducation, softCap)
		}
	case CmdEnrollEducation:
		var p EnrollEducationPayload
		if err := json.Unmarshal(cmd.Payload, &p); err == nil && p.Kind == "degree" {
			if spec, has := modern.DegreeSpecFor(p.DegreeTier); has {
				return modern.OverCapExtraMonths(spec.MinEducation, softCap)
			}
		}
	}
	return 0
}

// IsInterruptChoiceBlocked reports whether an interrupt storylet option is blocked by the
// active character's congenital condition.
func (e *Engine) IsInterruptChoiceBlocked(storyletID, choiceID string) bool {
	if e == nil || e.State == nil {
		return false
	}
	if e.isHabitInterruptChoiceBlocked(storyletID, choiceID) {
		return true
	}
	if e.isConscriptionInterruptChoiceBlocked(storyletID, choiceID) {
		return true
	}
	if e.Bundle == nil {
		return false
	}
	st, ok := e.Bundle.Storylets[storyletID]
	if !ok {
		return false
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil || !actor.Alive {
		return false
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return false
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	for _, ch := range st.Choices {
		if ch.ID == choiceID {
			return ch.IsBlockedByMobilityOrCongenital(pc.CongenitalTraits, &hc)
		}
	}
	return false
}

func (e *Engine) formatDisasterInterruptEffects(lang, storyletID, choiceID string) string {
	if storyletID != modern.StoryletDisasterStrike && storyletID != modern.StoryletDisasterTsunamiEvac {
		return ""
	}
	ru := lang == "ru"
	switch choiceID {
	case "evacuate":
		if cost, ccy, _ := e.disasterInterruptCostLocal(e.State, storyletID, choiceID); cost > 0 {
			costTxt := e.FormatDisplayMoney(cost, ccy)
			if ru {
				return "Стоимость " + costTxt + " · Здоровье +2 · Стресс -4"
			}
			return "Cost " + costTxt + " · Health +2 · Stress -4"
		}
		if ru {
			return "Здоровье +2 · Стресс -4"
		}
		return "Health +2 · Stress -4"
	case "shelter_rebuild":
		if ru {
			return "Бесплатно · Стресс -2 · Сост. жилья +3"
		}
		return "Free · Stress -2 · Property Cond +3"
	case "mutual_aid":
		if ru {
			return "Бесплатно · Репутация +3 · Отношения +2 · Восстановление"
		}
		return "Free · Reputation +3 · Bonds +2 · Recovery Afterglow"
	}
	return ""
}

// CanAffordInterruptChoice reports whether the active actor has sufficient cash (including AutoFX)
// to pay any upfront CPI-scaled cash cost (CostUSD or negative CashDeltaUSD) required by the choice.
func (e *Engine) CanAffordInterruptChoice(storyletID, choiceID string) bool {
	if e == nil || e.Bundle == nil || e.State == nil {
		return true
	}
	if costLocal, ccy, poolID := e.healthInterruptCostLocal(e.State, e.State.Entities.Get(e.State.ActiveActorID), storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.habitInterruptCostLocal(e.State, e.State.Entities.Get(e.State.ActiveActorID), storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.romanceInterruptCostLocal(e.State, storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.reproductionInterruptCostLocal(e.State, storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.conscriptionInterruptCostLocal(e.State, storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.crimeInterruptCostLocal(e.State, e.State.Entities.Get(e.State.ActiveActorID), storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.disasterInterruptCostLocal(e.State, storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.v0211InterruptCostLocal(e.State, storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if len(e.State.PendingInterrupts) > 0 && e.State.PendingInterrupts[0].StoryletID == storyletID {
		if costLocal, ccy, poolID := e.civilInterruptCostLocal(e.State, e.State.PendingInterrupts[0], choiceID); costLocal > 0 && poolID != 0 {
			return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
		}
		if costLocal, ccy, poolID := e.businessInterruptCostLocal(e.State, e.State.PendingInterrupts[0], choiceID); costLocal > 0 && poolID != 0 {
			return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
		}
		if costLocal, ccy, poolID := e.realEstateInterruptCostLocal(e.State, e.State.PendingInterrupts[0], choiceID); costLocal > 0 && poolID != 0 {
			return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
		}
	}
	st, ok := e.Bundle.Storylets[storyletID]
	if !ok {
		return true
	}
	var chosen *modern.StoryletChoiceDef
	for i := range st.Choices {
		if st.Choices[i].ID == choiceID {
			chosen = &st.Choices[i]
			break
		}
	}
	if chosen == nil {
		return true
	}
	if env, hasCmd, shouldRun := e.desireChoiceCommand(e.State, chosen); hasCmd {
		if !shouldRun {
			return true
		}
		h, ok := e.handlers[env.Type]
		if !ok || h == nil {
			return false
		}
		_, err := h.Plan(e.State, env.Payload)
		return err == nil
	}
	upfrontUSD := chosen.CostUSD
	if chosen.CashDeltaUSD < 0 && -chosen.CashDeltaUSD > upfrontUSD {
		upfrontUSD = -chosen.CashDeltaUSD
	}
	if upfrontUSD <= 0 {
		return true
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return false
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return false
	}
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if countryEnt == nil {
		return false
	}
	cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, e.Components, modern.CompCountry)
	if !hasCC || cc.HouseholdPoolID == 0 {
		return true
	}
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	if disc := e.medicalStoryletDiscount(ws, actor, st); disc > 0 {
		upfrontUSD = applyPercentDiscountAmount(upfrontUSD, disc)
	}
	localAmt := modern.ScaleUSDReal2026ToLocal(upfrontUSD, modern.USCPIIndex(ws, e.Components), fx)
	if localAmt <= 0 {
		return true
	}
	return canAffordWithAutoFX(ws, actor.ID, cc.Currency, cc.Currency, localAmt)
}

func (e *Engine) buildHealthSummary(lang string, actor *kernel.Entity, pc modern.PersonComponent, cc modern.CountryComponent) HealthSummaryView {
	ws := e.State
	prof := modern.HealthProfileFor(cc)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	careMode := modern.NormalizeParentCareMode(pc.ParentCareMode)
	v := HealthSummaryView{
		HealthcareRegimeText:  e.RenderTextRef(lang, kernel.NewTextRef("modern.healthcare.regime."+prof.Regime, nil)),
		PaidSickTierText:      e.RenderTextRef(lang, kernel.NewTextRef("modern.healthcare.paid_sick."+prof.PaidSickTier, nil)),
		EffectiveBioAge:       modern.EffectiveBioAge(pc.AgeYears, pc, &hc),
		TherapyActive:         hc.TherapyActive,
		TherapyStreakMonths:   hc.TherapyStreakMonths,
		PsychMedActive:        hc.PsychMedActive,
		PsychMedStreakMonths:  hc.PsychMedStreakMonths,
		SocialIsolationMonths: hc.SocialIsolationMonths,
		AcquiredMobilityLimit: hc.AcquiredMobilityImpaired,
		ParentCareMode:        careMode,
		ParentCareText:        e.RenderTextRef(lang, kernel.NewTextRef("modern.parent_care."+careMode, nil)),
		VisitedISO3s:          slices.Clone(pc.VisitedISO3s),
		TripsTaken:            pc.TripsTaken,
	}
	if hc.MorbidityDamperUntilTick > ws.Clock.Tick {
		v.ScreeningDamperMonths = int(hc.MorbidityDamperUntilTick - ws.Clock.Tick)
	}
	if hc.SabbaticalUntilTick > ws.Clock.Tick {
		v.OnSabbatical = true
		v.SabbaticalMonthsLeft = int(hc.SabbaticalUntilTick - ws.Clock.Tick)
	}
	if hc.MedicalLeaveUntilTick > ws.Clock.Tick {
		v.OnMedicalLeave = true
		v.MedicalLeaveMonthsLeft = int(hc.MedicalLeaveUntilTick - ws.Clock.Tick)
		v.MedicalLeavePayPct = int(math.Round(hc.MedicalLeavePayRatio * 100))
	}
	if pc.ParentalLeaveUntilTick > ws.Clock.Tick {
		v.OnParentalLeave = true
		v.ParentalLeaveMonthsLeft = int(pc.ParentalLeaveUntilTick - ws.Clock.Tick)
		v.ParentalLeavePayPct = int(math.Round(pc.ParentalLeavePayRatio * 100))
	}
	if hc.Acute != nil {
		v.HasAcute = true
		v.AcuteMonthsLeft = hc.Acute.MonthsLeft
		v.AcuteText = fmt.Sprintf("%s (%s)",
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.acute."+hc.Acute.Kind, nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.severity."+hc.Acute.Severity, nil)),
		)
	}
	if hc.Injury != nil {
		v.HasInjury = true
		v.InjuryMonthsLeft = hc.Injury.MonthsLeft
		v.InjuryText = fmt.Sprintf("%s (%s)",
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.injury."+hc.Injury.Kind, nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.severity."+hc.Injury.Severity, nil)),
		)
	}
	for _, c := range hc.Chronics {
		v.ChronicsText = append(v.ChronicsText, fmt.Sprintf("%s (%s)",
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.chronic."+c.Kind, nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.stage."+c.Stage, nil)),
		))
	}
	for _, mh := range modern.ActiveMentalHealthConditions(&hc) {
		v.MentalHealthHints = append(v.MentalHealthHints, e.RenderTextRef(lang, kernel.NewTextRef(modern.MentalHealthTreatmentHintKey(mh.Kind), nil)))
	}
	for _, p := range hc.Pets {
		origin := modern.PetOriginShelter
		if p.Origin == modern.PetOriginBreeder {
			origin = modern.PetOriginBreeder
		}
		v.Pets = append(v.Pets, PetRow{
			ID:               p.ID,
			Species:          p.Species,
			SpeciesText:      e.RenderTextRef(lang, kernel.NewTextRef("modern.pet.species."+p.Species, nil)),
			Name:             e.RenderTextRef(lang, kernel.NewTextRef(p.NameKey, nil)),
			Origin:           origin,
			OriginText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.pet.origin."+origin, nil)),
			AgeMonths:        p.AgeMonths,
			Health:           p.Health,
			ShortfallMonths:  p.ShortfallMonths,
			TrainingSkill:    p.TrainingSkill,
			TherapyCertified: p.TherapyCertified,
			ShowAwards:       p.ShowAwards,
		})
	}
	if hc.RehabUntilTick > ws.Clock.Tick {
		v.InRehab = true
		v.RehabMonthsLeft = int(hc.RehabUntilTick - ws.Clock.Tick)
	}
	for _, h := range hc.Habits {
		if h.Stage == "" || h.Stage == modern.HabitStageNone {
			continue
		}
		v.Habits = append(v.Habits, HabitRow{
			Kind:        h.Kind,
			KindText:    e.RenderTextRef(lang, kernel.NewTextRef("modern.habit.kind."+h.Kind, nil)),
			Stage:       h.Stage,
			StageText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.habit.stage."+h.Stage, nil)),
			MonthsSober: h.MonthsSober,
			Withdrawal:  h.WithdrawalLeft,
			MedAssisted: h.MedAssistedUntilTick > ws.Clock.Tick,
			RehabBoost:  h.RehabBoostUntilTick > ws.Clock.Tick,
		})
	}
	v.YouthConduct = YouthConductView{
		TruancyScore:        hc.YouthConduct.TruancyScore,
		BadCompanyLevel:     hc.YouthConduct.BadCompanyLevel,
		DelinquencyCount:    hc.YouthConduct.DelinquencyCount,
		DisciplinaryStrikes: hc.YouthConduct.DisciplinaryStrikes,
	}
	return v
}

func (e *Engine) buildHobbiesSummary(lang string, actor *kernel.Entity, curCC modern.CountryComponent) HobbiesSummaryView {
	ws := e.State
	v := HobbiesSummaryView{}
	if actor == nil || ws == nil {
		return v
	}
	hob := e.actorHobbies(ws, actor)
	if hob != nil {
		v.PublishedWorks = hob.PublishedWorks
		v.CompetitionMedals = hob.CompetitionMedals
		v.ScholarshipPct = int(math.Round(modern.HobbyAthleticScholarshipFrac(hob) * 100))
		v.ProAthletePeakRung = hob.ProAthletePeakRung
		for _, h := range hob.Hobbies {
			row := HobbySummaryRow{
				Discipline:     h.Discipline,
				DisciplineText: e.RenderTextRef(lang, kernel.NewTextRef("modern.hobby.discipline."+h.Discipline, nil)),
				Domain:         h.Domain,
				DomainText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.hobby.domain."+h.Domain, nil)),
				Tier:           h.Tier,
				TierText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.hobby.tier."+h.Tier, nil)),
				Skill:          h.Skill,
				Active:         h.Active,
				BandwidthCost:  h.BandwidthCost,
				MonthsActive:   h.MonthsActive,
				AwardsCount:    h.AwardsCount,
				InjuryPaused:   h.InjuryPaused,
			}
			if h.Active {
				v.Active = append(v.Active, row)
			} else {
				v.Archived = append(v.Archived, row)
			}
		}
	}
	ccy := curCC.Currency
	if ccy == "" {
		ccy = kernel.ReserveCurrency
	}
	if ws.Contracts != nil {
		localFX := ws.Ledger.FXRates[ccy]
		if localFX <= 0 {
			localFX = 1.0
		}
		var creativeRoy kernel.Amount
		for _, c := range ws.Contracts.ActiveInflows() {
			if c.Payee != actor.ID || c.Kind != "creative_royalty" || c.Amount <= 0 {
				continue
			}
			if c.Resource == ccy {
				creativeRoy += c.Amount
			} else {
				cFX := ws.Ledger.FXRates[c.Resource]
				if cFX <= 0 {
					cFX = 1.0
				}
				creativeRoy += kernel.Amount(math.Round(float64(c.Amount) / cFX * localFX))
			}
		}
		v.MonthlyCreativeRoyaltyLocal = creativeRoy
		if creativeRoy > 0 {
			v.MonthlyCreativeRoyaltyText = e.FormatDisplayMoney(creativeRoy, ccy)
		}
	}
	return v
}

// QueryLoans returns all active debt obligations and reusable credit lines owed by the active actor.
func (e *Engine) QueryLoans(lang string) []LoanRow {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return nil
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return nil
	}
	cs := actor.BaseStats["core:stat:credit_score"]
	var out []LoanRow
	for _, lid := range modern.SortedLoanIDsForActor(ws, actor.ID) {
		lEnt := ws.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		lc, ok, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan)
		if !ok {
			continue
		}
		var colName string
		var colVal kernel.Amount
		if lc.CollateralEntityID != 0 {
			if cEnt := ws.Entities.Get(lc.CollateralEntityID); cEnt != nil {
				colName = e.RenderTextRef(lang, cEnt.NameRef)
				if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](cEnt, e.Components, modern.CompProperty); okP {
					colVal = prop.CurrentValue
				}
			}
		}
		var mPay kernel.Amount
		if lc.ContractID != 0 {
			if mc := ws.Contracts.Get(lc.ContractID); mc != nil && mc.Active {
				mPay = mc.Amount
			}
		}
		canRefi := false
		refiReason := ""
		if lc.LoanKind == modern.LoanKindMortgage && lc.RemainingPrincipal > 0 {
			canRefi = true
			lastTouch := lEnt.CreatedAt
			if lc.LastRefiTick > lastTouch {
				lastTouch = lc.LastRefiTick
			}
			switch {
			case cs < 620:
				canRefi = false
				refiReason = pickLangLocal(lang, "Requires 620+ Credit Score", "Нужен рейтинг 620+")
			case ws.Clock.Tick < lastTouch+12:
				canRefi = false
				refiReason = pickLangLocal(lang, fmt.Sprintf("12m lock (%dm left)", (lastTouch+12)-ws.Clock.Tick), fmt.Sprintf("Ожидание (%d мес.)", (lastTouch+12)-ws.Clock.Tick))
			case colVal <= 0 || float64(lc.RemainingPrincipal)/float64(colVal) > 0.8501:
				canRefi = false
				refiReason = pickLangLocal(lang, "LTV exceeds 85%", "LTV выше 85%")
			}
		}
		out = append(out, LoanRow{
			LoanID:              lid,
			ContractID:          lc.ContractID,
			LoanKind:            lc.LoanKind,
			LoanKindText:        loanKindLabel(lang, lc.LoanKind),
			RateType:            lc.RateType,
			RateTypeText:        rateTypeLabel(lang, lc.RateType),
			CollateralEntityID:  lc.CollateralEntityID,
			CollateralName:      colName,
			Currency:            lc.Currency,
			OriginalPrincipal:   lc.OriginalPrincipal,
			RemainingPrincipal:  lc.RemainingPrincipal,
			RemainingText:       e.FormatDisplayMoney(lc.RemainingPrincipal, lc.Currency),
			CreditLimit:         lc.CreditLimit,
			CreditLimitText:     e.FormatDisplayMoney(lc.CreditLimit, lc.Currency),
			MonthlyPaymentLocal: mPay,
			MonthlyPaymentText:  e.FormatDisplayMoney(mPay, lc.Currency),
			AnnualRate:          lc.AnnualRate,
			PMISpread:           lc.PMISpread,
			RemainingMonths:     lc.RemainingMonths,
			CanRefinance:        canRefi,
			RefiBlockReason:     refiReason,
			MarginCallCount:     lc.MarginCallCount,
		})
	}
	return out
}

// QueryHousingSummary returns current primary housing configuration, lease lock details, and 5 rental tiers.
func (e *Engine) QueryHousingSummary(lang string) HousingSummaryView {
	v := HousingSummaryView{Currency: kernel.ReserveCurrency}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return v
	}
	v.Currency = cc.Currency
	v.Mode = pc.HousingMode
	if v.Mode == "" {
		v.Mode = modern.HousingRoommates
	}
	v.Tier = pc.HousingTier
	if v.Tier == "" {
		v.Tier = modern.Tier1BR
	}
	v.ModeText = housingModeLabel(lang, v.Mode)
	v.TierText = housingTierLabel(lang, v.Tier)
	v.HasLivingLocalParent = actorHasLivingLocalParent(ws, e.Components, actor.ID, pc.ResidenceCityID)
	for _, eid := range e.sortedOwnedPropertyIDs(actor.ID) {
		if pEnt := ws.Entities.Get(eid); pEnt != nil && pEnt.Alive {
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, e.Components, modern.CompProperty); okP &&
				prop.CityID == pc.ResidenceCityID && !modern.IsIncomeOnlyPropertyClass(prop.PropertyClass) && prop.OccupiedByBusinessID == 0 {
				v.HasOwnedLocalHome = true
				break
			}
		}
	}
	v.OvercrowdedSlots = modern.ComputeOvercrowdedSlots(pc.HousingMode, pc.HousingTier, countMinorChildrenInCity(ws, e.Components, actor.ID, pc.ResidenceCityID))

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	shortStay := modern.IsShortStayNomadRent(pc, ws.Clock.Tick)
	curRent := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, pc.HousingMode, pc.HousingTier, false, false)
	if shortStay && (pc.HousingMode == modern.HousingRent || pc.HousingMode == modern.HousingRoommates) && curRent > 0 {
		if adj, errAdj := kernel.MulDiv(curRent, 118, 100); errAdj == nil && adj > 0 {
			curRent = adj
		}
	}
	if pc.PrimaryLeaseContractID != 0 {
		if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
			v.ActiveLease = true
			curRent = modern.ConvertCurrencyFX(ws, lc.Amount, lc.Resource, cc.Currency)
			if ws.Clock.Tick < pc.LeaseLockUntilTick {
				v.LeaseLockMonthsLeft = int(pc.LeaseLockUntilTick - ws.Clock.Tick)
				v.EarlyBreakFeeText = e.FormatDisplayMoney(lc.Amount*2, lc.Resource)
			}
		}
	}
	v.DepositHeldText = e.FormatDisplayMoney(pc.LeaseDepositHeld, cc.Currency)
	v.CurrentRentText = e.FormatDisplayMoney(curRent, cc.Currency)
	st := e.computeSurvivalStatus(lang, ws, actor, pc, city, cc)
	v.EmergencyHousingMonths = pc.EmergencyHousingMonths
	v.WelfareTierText = st.WelfareTierText
	v.WelfareProgramText = st.WelfareProgramText
	v.WelfareMonthsLeft = pc.WelfareMonthsLeft
	v.CanApplyBasicAid = st.CanApplyBasicAid
	v.CanFamilyShelter = st.CanFamilyShelter

	for _, t := range modern.AllResidentialTiers() {
		spec := modern.LookupResidentialTier(t)
		r := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, modern.HousingRent, t, false, false)
		if shortStay && r > 0 {
			if adj, errAdj := kernel.MulDiv(r, 118, 100); errAdj == nil && adj > 0 {
				r = adj
			}
		}
		dep, _ := kernel.MulDiv(r, 15, 10)
		v.Options = append(v.Options, HousingTierOption{
			Tier:             t,
			TierText:         housingTierLabel(lang, t),
			MonthlyRentLocal: r,
			MonthlyRentText:  e.FormatDisplayMoney(r, cc.Currency),
			DepositLocal:     dep,
			DepositText:      e.FormatDisplayMoney(dep, cc.Currency),
			AdultCap:         spec.AdultCap,
			ChildCap:         spec.ChildCap,
			AreaSqm:          int(math.Round(spec.BaseAreaSqm)),
		})
	}
	return v
}

func countMinorChildrenInCity(ws *kernel.WorldState, reg *kernel.ComponentRegistry, pid, cityID kernel.EntityID) int {
	n := 0
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelChild) {
		ch := ws.Entities.Get(edge.To)
		if ch == nil || !ch.Alive {
			continue
		}
		if cpc, ok, _ := kernel.GetComponent[modern.PersonComponent](ch, reg, modern.CompPerson); ok && cpc.AgeYears < 18 && cpc.ResidenceCityID == cityID {
			n++
		}
	}
	return n
}

func housingModeLabel(lang, mode string) string {
	switch mode {
	case modern.HousingParents:
		return pickLangLocal(lang, "With Parents", "С родителями")
	case modern.HousingRoommates:
		return pickLangLocal(lang, "Roommates", "Соседи (комната)")
	case modern.HousingRent:
		return pickLangLocal(lang, "Renting", "Аренда")
	case modern.HousingOwnedPrimary:
		return pickLangLocal(lang, "Owned Home", "Своё жильё")
	case modern.HousingEmergency:
		return pickLangLocal(lang, "Emergency Housing", "Экстренное жильё")
	default:
		return pickLangLocal(lang, "Standard", "Стандарт")
	}
}

type survivalStatusSummary struct {
	BankruptMonthsLeft int
	CanFileBankruptcy  bool
	WelfareTier        string
	WelfareTierText    string
	WelfareProgramText string
	WelfareMonthlyText string
	CanApplyUI         bool
	CanApplyBasicAid   bool
	CanDayLabor        bool
	CanFamilyShelter   bool
}

func (e *Engine) computeSurvivalStatus(
	lang string,
	ws *kernel.WorldState,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
) survivalStatusSummary {
	var out survivalStatusSummary
	if ws.Clock.Tick < pc.BankruptUntilTick {
		out.BankruptMonthsLeft = int(pc.BankruptUntilTick - ws.Clock.Tick)
	}
	tier := modern.EffectiveWelfareTier(cc)
	out.WelfareTier = tier
	out.WelfareTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.welfare.tier."+tier, nil))
	if pc.WelfareProgram != "" && pc.WelfareMonthsLeft > 0 {
		out.WelfareProgramText = e.RenderTextRef(lang, kernel.NewTextRef("modern.welfare.program."+pc.WelfareProgram, nil))
		payCcy := pc.WelfareCurrency
		if payCcy == "" {
			payCcy = cc.Currency
		}
		out.WelfareMonthlyText = e.FormatDisplayMoney(pc.WelfareMonthlyLocal, payCcy)
	}
	if pc.AgeYears < 18 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		return out
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	cash := ws.Ledger.Balance(actor.ID, cc.Currency)
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	employed := hasCar && car.EmployerID != 0
	pol := modern.WelfarePolicyFor(tier)
	citOrPR := modern.IsCitizenOrPermanentResident(pc, cc.ISO3, ws.Clock.Tick)

	if ws.Clock.Tick >= pc.BankruptUntilTick {
		ins := modern.ComputeInsolvencyMetrics(ws, e.Components, actor.ID, scaledWage, cc.Currency)
		out.CanFileBankruptcy = ins.CanFileVoluntary || ins.MeetsInvoluntary
	}
	if !employed && pc.WelfareProgram != modern.WelfareProgramUnemployment && pol.UIMaxMonths > 0 &&
		pc.LastLayoffInvoluntary && pc.LastLayoffSalaryLocal > 0 && ws.Clock.Tick <= pc.LastLayoffTick+3 {
		if mAmt, mLen := modern.ComputeUIBenefitMonthly(pol, pc.LastLayoffSalaryLocal, scaledWage, citOrPR); mAmt > 0 && mLen > 0 {
			out.CanApplyUI = true
		}
	}
	if pc.WelfareProgram != modern.WelfareProgramBasicAid {
		if mAmt := modern.ComputeSocialAssistMonthly(pol, scaledWage, citOrPR); mAmt > 0 {
			phaseOut, _ := kernel.MulDiv(scaledWage, 250, 100)
			salCap, _ := kernel.MulDiv(scaledWage, 85, 100)
			if (scaledWage <= 0 || cash < phaseOut) && (!employed || scaledWage <= 0 || car.MonthlySalary < salCap) {
				out.CanApplyBasicAid = true
			}
		}
	}
	if ws.StoryletCooldowns == nil || ws.StoryletCooldowns["day_labor"] <= ws.Clock.Tick {
		lowCashCap, _ := kernel.MulDiv(scaledWage, 150, 100)
		if !employed || pc.HousingMode == modern.HousingEmergency || (scaledWage > 0 && cash < lowCashCap) {
			out.CanDayLabor = true
		}
	}
	if pc.HousingMode != modern.HousingParents &&
		(pc.HousingMode == modern.HousingEmergency || (pc.HousingMode == modern.HousingRoommates && (scaledWage <= 0 || cash < scaledWage))) &&
		modern.HasLivingLocalParent(ws, e.Components, actor.ID, pc.ResidenceCityID, 30) {
		out.CanFamilyShelter = true
	}
	return out
}

// QueryRealEstateCities returns ordered domestic, promoted, and flagship global/Golden-Visa RE destination cities.
func (e *Engine) QueryRealEstateCities(lang string) []RealEstateCityOption {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	actor, pc, _, _, err := e.activeActorContext(ws)
	if err != nil {
		_ = actor
		return nil
	}
	citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
	cits := modern.EffectiveCitizenships(pc, citISO)
	polFor := func(iso string) modern.ForeignRealEstatePolicy {
		hasBloc, _ := modern.SharesMobilityBloc(cits, iso)
		av := modern.FindActiveVisa(pc.ActiveVisas, iso, ws.Clock.Tick)
		isPR := av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor)
		return modern.LookupForeignRealEstatePolicy(cits, hasBloc, isPR, iso)
	}

	seen := make(map[string]bool)
	var out []RealEstateCityOption
	appendPromotedCity := func(cityID kernel.EntityID) {
		cEnt := ws.Entities.Get(cityID)
		if cEnt == nil || !cEnt.Alive {
			return
		}
		ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		if !hasCi {
			return
		}
		if cEnt.DefID != "" && seen[cEnt.DefID] {
			return
		}
		ctryEnt := ws.Entities.Get(ci.CountryID)
		cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, e.Components, modern.CompCountry)
		if !hasCC {
			return
		}
		if cEnt.DefID != "" {
			seen[cEnt.DefID] = true
		}
		pol := polFor(cc.ISO3)
		out = append(out, RealEstateCityOption{
			CityID:        cityID,
			CityDefID:     cEnt.DefID,
			CityName:      e.RenderTextRef(lang, cEnt.NameRef),
			CountryISO3:   cc.ISO3,
			CountryName:   e.RenderTextRef(lang, ctryEnt.NameRef),
			Currency:      cc.Currency,
			IsLocal:       cityID == pc.ResidenceCityID,
			IsForeign:     pol.IsForeign,
			StampDutyPct:  float64(pol.StampDutyBps) / 100.0,
			MaxLTVPct:     pol.MaxLTVPct,
			GoldenVisaRE:  modern.CountryMobilityProfileForISO(cc.ISO3, 45_000).GoldenVisaAllowRealEstate,
			PropertyIndex: ci.PropertyIndex,
		})
	}
	appendPromotedCity(pc.ResidenceCityID)
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		appendPromotedCity(cid)
	}

	if poolEnt := e.findSimLODPool(); poolEnt != nil {
		if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); ok {
			ctryByISO := make(map[string]modern.SimLODCountry, len(comp.Countries))
			for _, c := range comp.Countries {
				ctryByISO[c.ISO3] = c
			}
			curatedTargets := []struct {
				iso string
				id  string
			}{
				{"GRC", "world:city:grc_athens"},
				{"ARE", "world:city:are_dubai"},
				{"PRT", "world:city:prt_lisbon"},
				{"GBR", "world:city:gbr_london"},
				{"CHE", "world:city:che_zurich"},
				{"CYP", "world:city:cyp_nicosia"},
				{"MLT", "world:city:mlt_valletta"},
				{"HUN", "world:city:hun_budapest"},
				{"PAN", "world:city:pan_panama_city"},
				{"MYS", "world:city:mys_kuala_lumpur"},
				{"AUS", "world:city:aus_sydney"},
				{"CAN", "world:city:can_toronto"},
			}
			for _, tgt := range curatedTargets {
				var pick *modern.SimLODCity
				for i := range comp.Cities {
					c := &comp.Cities[i]
					if c.ID == tgt.id {
						pick = c
						break
					}
				}
				if pick == nil {
					for i := range comp.Cities {
						c := &comp.Cities[i]
						if c.CountryISO3 == tgt.iso && c.IsCapital {
							pick = c
							break
						}
					}
				}
				if pick == nil || seen[pick.ID] {
					continue
				}
				seen[pick.ID] = true
				ctry := ctryByISO[pick.CountryISO3]
				cityName := pick.NameEN
				ctryName := ctry.NameEN
				if lang == "ru" {
					if pick.NameRU != "" {
						cityName = pick.NameRU
					}
					if ctry.NameRU != "" {
						ctryName = ctry.NameRU
					}
				}
				pol := polFor(pick.CountryISO3)
				out = append(out, RealEstateCityOption{
					CityID:        pick.EntityID,
					CityDefID:     pick.ID,
					CityName:      cityName,
					CountryISO3:   pick.CountryISO3,
					CountryName:   ctryName,
					Currency:      kernel.ResourceID(strings.ToLower(ctry.CurrencyCode)),
					IsForeign:     pol.IsForeign,
					StampDutyPct:  float64(pol.StampDutyBps) / 100.0,
					MaxLTVPct:     pol.MaxLTVPct,
					GoldenVisaRE:  modern.CountryMobilityProfileForISO(pick.CountryISO3, 45_000).GoldenVisaAllowRealEstate,
					PropertyIndex: pick.PropertyIndex,
				})
			}
		}
	}
	return out
}

func (e *Engine) cityForeignStampPct(ws *kernel.WorldState, iso string) float64 {
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
			cits := modern.EffectiveCitizenships(pc, citISO)
			hasBloc, _ := modern.SharesMobilityBloc(cits, iso)
			av := modern.FindActiveVisa(pc.ActiveVisas, iso, ws.Clock.Tick)
			isPR := av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor)
			return float64(modern.LookupForeignRealEstatePolicy(cits, hasBloc, isPR, iso).StampDutyBps) / 100.0
		}
	}
	return 0
}

func (e *Engine) cityForeignMaxLTV(ws *kernel.WorldState, iso string) int {
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
			cits := modern.EffectiveCitizenships(pc, citISO)
			hasBloc, _ := modern.SharesMobilityBloc(cits, iso)
			av := modern.FindActiveVisa(pc.ActiveVisas, iso, ws.Clock.Tick)
			isPR := av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor)
			return modern.LookupForeignRealEstatePolicy(cits, hasBloc, isPR, iso).MaxLTVPct
		}
	}
	return 80
}

func housingTierLabel(lang, tier string) string {
	switch tier {
	case modern.TierStudio:
		return pickLangLocal(lang, "Studio", "Студия")
	case modern.Tier1BR:
		return pickLangLocal(lang, "1-BR Apartment", "1-комн. квартира")
	case modern.TierFamily:
		return pickLangLocal(lang, "Family Home", "Семейный дом")
	case modern.TierSuburban:
		return pickLangLocal(lang, "Suburban House", "Загородный дом")
	case modern.TierPenthouse:
		return pickLangLocal(lang, "Luxury Penthouse", "Пентхаус")
	case modern.TierLuxuryVilla:
		return pickLangLocal(lang, "Luxury Villa Estate", "Загородная вилла")
	case modern.TierPrivateIsland:
		return pickLangLocal(lang, "Private Compound / Island", "Частный остров / поместье")
	default:
		return pickLangLocal(lang, "1-BR Apartment", "1-комн. квартира")
	}
}

func propertyTierLabel(lang, cls, tier string) string {
	switch modern.NormalizePropertyClass(cls) {
	case modern.PropClassRetail, modern.PropClassOffice, modern.PropClassWarehouse:
		return commGradeLabel(lang, tier)
	case modern.PropClassMultifamily:
		switch tier {
		case modern.MFGrade12Unit:
			return pickLangLocal(lang, "12-Unit Building", "Доходный дом (12 кв.)")
		case modern.MFGrade40Unit:
			return pickLangLocal(lang, "40-Unit Complex", "Жилой комплекс (40 кв.)")
		default:
			return pickLangLocal(lang, "4-Plex Apartment", "Таунхаус на 4 квартиры")
		}
	case modern.PropClassLandAgri:
		switch tier {
		case modern.LandGradeCropland:
			return pickLangLocal(lang, "Commercial Cropland", "Пахотные земли")
		case modern.LandGradeTimberland:
			return pickLangLocal(lang, "Managed Timberland", "Лесное угодье")
		default:
			return pickLangLocal(lang, "Small Acreage Plot", "Загородный участок")
		}
	default:
		return housingTierLabel(lang, tier)
	}
}

func propertyUseModeLabel(lang, useMode string) string {
	switch useMode {
	case modern.PropUsePrimary:
		return pickLangLocal(lang, "Primary Home", "Основное жильё")
	case modern.PropUseVacation:
		return pickLangLocal(lang, "Vacation Retreat", "Для отдыха / дача")
	case modern.PropUseCommercialSelf:
		return pickLangLocal(lang, "Own Business Premises", "Помещение бизнеса")
	case modern.PropUseCommercialRent:
		return pickLangLocal(lang, "Commercial Lease", "Коммерческая аренда")
	case modern.PropUseRenovating:
		return pickLangLocal(lang, "Under Renovation", "Идёт капремонт")
	default:
		return pickLangLocal(lang, "Rented Out", "Сдаётся в аренду")
	}
}

func propertyClassLabel(lang, cls string) string {
	switch modern.NormalizePropertyClass(cls) {
	case modern.PropClassMultifamily:
		return pickLangLocal(lang, "Multifamily Building", "Доходный дом (многокв.)")
	case modern.PropClassLandAgri:
		return pickLangLocal(lang, "Agri / Timber Land", "Земля (агро и лес)")
	case modern.PropClassRetail:
		return pickLangLocal(lang, "Commercial Retail", "Торговая площадь")
	case modern.PropClassOffice:
		return pickLangLocal(lang, "Commercial Office", "Офисный блок")
	case modern.PropClassWarehouse:
		return pickLangLocal(lang, "Commercial Warehouse", "Складской терминал")
	default:
		return pickLangLocal(lang, "Residential", "Жилая недвижимость")
	}
}

func commGradeLabel(lang, grade string) string {
	switch grade {
	case modern.CommGradeSmall:
		return pickLangLocal(lang, "Small Suite", "Малый блок")
	case modern.CommGradePrime:
		return pickLangLocal(lang, "Prime Flagship", "Премиум-блок")
	default:
		return pickLangLocal(lang, "Mid-Size Floor", "Средний блок")
	}
}

func loanKindLabel(lang, kind string) string {
	switch kind {
	case modern.LoanKindAuto:
		return pickLangLocal(lang, "Auto Loan", "Автокредит")
	case modern.LoanKindCreditLine:
		return pickLangLocal(lang, "Credit Line", "Кредитная линия")
	case modern.LoanKindSBLOC:
		return pickLangLocal(lang, "SBLOC", "Кредит под портфель")
	default:
		return pickLangLocal(lang, "Mortgage", "Ипотека")
	}
}

func rateTypeLabel(lang, rt string) string {
	if rt == modern.RateTypeVariable {
		return pickLangLocal(lang, "ARM (Variable)", "Плавающая (ARM)")
	}
	return pickLangLocal(lang, "Fixed Rate", "Фиксированная")
}

func capitalizeFirstRune(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError && size == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func (e *Engine) resolveDisplayNationality(lang string, ws *kernel.WorldState, pc modern.PersonComponent) string {
	nat := pc.NationalityEN
	if lang != "ru" {
		return nat
	}
	if pc.NationalityRU != "" {
		nat = pc.NationalityRU
	}
	if pc.GenderIdentity == modern.GenderNonBinary {
		citISO := e.countryISO3For(ws, pc.CitizenshipCountryID, pc.ResidenceCountryID)
		if citISO != "" {
			_, ruNB := statsdb.ResolveNationalityForGender(citISO, pc.GenderIdentity)
			if !strings.HasPrefix(ruNB, "Человек (") && ruNB != "Житель" {
				return ruNB
			}
			cID := pc.CitizenshipCountryID
			if cID == 0 {
				cID = pc.ResidenceCountryID
			}
			if cEnt := ws.Entities.Get(cID); cEnt != nil && e.Bundle != nil && e.Bundle.Catalog != nil {
				ctName := e.RenderTextRef("ru", cEnt.NameRef)
				if ctName != "" {
					lexKey := "iso3:" + strings.ToUpper(citISO)
					genCt := e.Bundle.Catalog.InflectText("ru", ctName, i18n.CaseGen, i18n.GenderUnknown, i18n.ClassCountry, lexKey, "", false)
					prep := e.Bundle.Catalog.AgreePreposition("ru", "из", genCt, lexKey, ctName)
					return capitalizeFirstRune(prep)
				}
			}
			if ruNB != "" {
				return ruNB
			}
		}
	}
	return nat
}

// QueryTravelCatalog returns deterministically sorted countries with tourist-visa requirement and base local pricing.
func (e *Engine) QueryTravelCatalog(lang string) []TravelDestinationRow {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	actor, pc, city, resCC, err := e.activeActorContext(ws)
	if err != nil {
		return nil
	}
	citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
	cits := modern.EffectiveCitizenships(pc, citISO)
	hasVacHome := false
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if pEnt := ws.Entities.Get(edge.To); pEnt != nil && pEnt.Alive && pEnt.Kind == kernel.KindProperty {
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, e.Components, modern.CompProperty); okP && modern.NormalizePropertyUseMode(prop) == modern.PropUseVacation {
				hasVacHome = true
				break
			}
		}
	}
	rows := make([]TravelDestinationRow, 0, len(ws.Entities.ByKind(kernel.KindCountry)))
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
		if !okC || cc.ISO3 == "" {
			continue
		}
		isDom := strings.EqualFold(cc.ISO3, resCC.ISO3)
		visaReq := false
		baseUSD := modern.ComputeDestinationTripUSD(isDom, modern.TripStyleStandard, modern.TripCompSolo, hasVacHome)
		if !isDom {
			needsVisa, visaFeeUSD, blocked := modern.RequiresTouristVisa(cits, cc.ISO3, cc.GDPPerCapitaUSD)
			if blocked {
				continue
			}
			if needsVisa {
				visaReq = true
				baseUSD += visaFeeUSD
			}
		}
		costLocal, _ := e.actorHealthServiceCost(ws, actor, &city, &resCC, baseUSD, false)
		rows = append(rows, TravelDestinationRow{
			ISO3:          strings.ToUpper(cc.ISO3),
			CountryName:   e.RenderTextRef(lang, cEnt.NameRef),
			Currency:      cc.Currency,
			VisaRequired:  visaReq,
			IsDomestic:    isDom,
			Visited:       slices.Contains(pc.VisitedISO3s, strings.ToUpper(cc.ISO3)),
			BaseCostLocal: costLocal,
			BaseCostText:  e.FormatDisplayMoney(costLocal, resCC.Currency),
		})
	}
	slices.SortFunc(rows, func(a, b TravelDestinationRow) int {
		if a.IsDomestic != b.IsDomestic {
			if a.IsDomestic {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ISO3, b.ISO3)
	})
	return rows
}

func (e *Engine) formatMemorialSubtitle(lang string, actor *kernel.Entity, pc modern.PersonComponent, fullName string, ageYears int, alive bool) string {
	if lang == "ru" {
		if !alive {
			nameGen := fullName
			if e.Bundle != nil && e.Bundle.Catalog != nil {
				g := e.personGenderAtTick(lang, pc, e.State.Clock.Tick)
				nameGen = e.Bundle.Catalog.InflectText("ru", fullName, i18n.CaseGen, g, i18n.ClassPersonFull, actor.DefID, pc.CulturePoolID, true)
			}
			return fmt.Sprintf("Памяти %s — прожито %d %s", nameGen, ageYears, i18n.FormatAgeRU(ageYears, false))
		}
		return fmt.Sprintf("%s на пенсии в %d %s — выберите наследие", fullName, ageYears, i18n.FormatAgeRU(ageYears, false))
	}
	if !alive {
		unit := "years"
		if ageYears == 1 {
			unit = "year"
		}
		return fmt.Sprintf("In memory of %s — lived %d %s", fullName, ageYears, unit)
	}
	return fmt.Sprintf("%s retired at age %d — choose your legacy", fullName, ageYears)
}

// AssetLiquidationPreset describes one quantity preset in the Markets [S] Liquidation Modal.
type AssetLiquidationPreset struct {
	PresetKey   string
	Label       string
	Millis      int64
	GrossLocal  kernel.Amount
	GrossText   string
	LockedClamp bool
}

// AssetLiquidationView projects sellable shares, IPO/collateral locks, and batch-liquidation totals.
type AssetLiquidationView struct {
	MarketID                 kernel.EntityID
	AssetName                string
	Ticker                   string
	Currency                 kernel.ResourceID
	OwnedSharesMillis        int64
	MaxSellableMillis        int64
	LockReason               string
	LockMonthsLeft           int
	LockBadgeText            string
	Presets                  []AssetLiquidationPreset
	AllHoldingsSellableCount int
	AllHoldingsGrossLocal    kernel.Amount
	AllHoldingsGrossText     string
}

// QueryAssetLiquidationOptions computes safe selling presets (1 share/remainder, 25%, 50%, Max Sellable)
// clamped against 6m IPO founder lockups and SBLOC 50% LTV collateral floors, plus Sell All totals.
func (e *Engine) QueryAssetLiquidationOptions(lang string, marketID kernel.EntityID) AssetLiquidationView {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	v := AssetLiquidationView{
		MarketID: marketID,
		Currency: kernel.ReserveCurrency,
	}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actorID := ws.ActiveActorID

	// Compute portfolio-wide sellable holdings above lockups/collateral floors.
	_, _, _, resCC, geoErr := e.activeActorContext(ws)
	portCcy := kernel.ReserveCurrency
	if geoErr == nil && resCC.Currency != "" {
		portCcy = resCC.Currency
	}
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, e.Components, modern.CompMarket)
		if !okM || mc.Price <= 0 {
			continue
		}
		maxM, _, _ := ComputeMaxSellableAssetMillis(ws, e.Components, actorID, mid)
		if maxM <= 0 {
			continue
		}
		if gross, gErr := kernel.MulDiv(mc.Price, maxM, 1000); gErr == nil && gross > 0 {
			v.AllHoldingsSellableCount++
			v.AllHoldingsGrossLocal += modern.ConvertCurrencyFX(ws, gross, mc.Currency, portCcy)
		}
	}
	v.AllHoldingsGrossText = e.FormatDisplayMoney(v.AllHoldingsGrossLocal, portCcy)

	if marketID == 0 {
		return v
	}
	mEnt := ws.Entities.Get(marketID)
	if mEnt == nil || !mEnt.Alive {
		return v
	}
	mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, e.Components, modern.CompMarket)
	if !okM {
		return v
	}
	v.AssetName = e.RenderTextRef(lang, mEnt.NameRef)
	v.Ticker = mc.Ticker
	v.Currency = mc.Currency

	var ownedMillis int64
	for _, rid := range ws.Graph.FindBetween(actorID, marketID, kernel.RelOwns) {
		rel := ws.Graph.Get(rid)
		if rel == nil {
			continue
		}
		m := int64(math.Round(rel.Meta["qty_millis"]))
		if m <= 0 {
			m = int64(math.Round(rel.Meta["qty"])) * 1000
		}
		ownedMillis += m
	}
	v.OwnedSharesMillis = ownedMillis

	maxSell, lockReason, lockMo := ComputeMaxSellableAssetMillis(ws, e.Components, actorID, marketID)
	v.MaxSellableMillis = maxSell
	v.LockReason = lockReason
	v.LockMonthsLeft = lockMo
	switch lockReason {
	case "ipo_lockup":
		v.LockBadgeText = pick(
			fmt.Sprintf("IPO Lockup (%dm left)", lockMo),
			fmt.Sprintf("Блокировка IPO (ещё %d мес.)", lockMo),
		)
	case "sbloc_collateral":
		v.LockBadgeText = pick(
			"Clamped to SBLOC 50% LTV collateral headroom",
			"Ограничено залогом портфеля (макс. 50% LTV)",
		)
	}

	if ownedMillis <= 0 {
		return v
	}
	makePreset := func(key, label string, rawMillis int64, clamped bool) AssetLiquidationPreset {
		m := rawMillis
		if m > maxSell {
			m = maxSell
			clamped = true
		}
		if m < 0 {
			m = 0
		}
		var gross kernel.Amount
		if mc.Price > 0 && m > 0 {
			if g, errG := kernel.MulDiv(mc.Price, m, 1000); errG == nil {
				gross = g
			}
		}
		return AssetLiquidationPreset{
			PresetKey:   key,
			Label:       label,
			Millis:      m,
			GrossLocal:  gross,
			GrossText:   e.FormatDisplayMoney(gross, mc.Currency),
			LockedClamp: clamped || (maxSell < ownedMillis && m == maxSell),
		}
	}

	if ownedMillis < 1000 {
		remLabel := fmt.Sprintf("Remainder (%.3f sh.)", float64(ownedMillis)/1000.0)
		if ru {
			remLabel = fmt.Sprintf("Остаток (%.3f шт.)", float64(ownedMillis)/1000.0)
		}
		v.Presets = append(v.Presets, makePreset("remainder", remLabel, ownedMillis, false))
	} else {
		oneLabel := pick("1 share", "1 акция")
		v.Presets = append(v.Presets, makePreset("1_share", oneLabel, 1000, false))
		p25 := max((ownedMillis*25)/100, 1)
		p50 := max((ownedMillis*50)/100, 1)
		v.Presets = append(v.Presets, makePreset("25_pct", "25%", p25, false))
		v.Presets = append(v.Presets, makePreset("50_pct", "50%", p50, false))
		maxLabel := fmt.Sprintf("Max Sellable (%.2f sh.)", float64(maxSell)/1000.0)
		if ru {
			maxLabel = fmt.Sprintf("Макс. к продаже (%.2f шт.)", float64(maxSell)/1000.0)
		}
		v.Presets = append(v.Presets, makePreset("max_sellable", maxLabel, maxSell, maxSell < ownedMillis))
	}
	return v
}

// LifestyleOptionRow projects one selectable tier inside LifestyleModal [S].
type LifestyleOptionRow struct {
	Tier             string
	Label            string
	MonthlyCostLocal kernel.Amount
	MonthlyCostText  string
	BWCost           int
	StressDelta      float64
	HealthCueText    string
	RepCueText       string
	Current          bool
	Unaffordable     bool
}

// QueryLifestyleOptions projects all 5 canonical lifestyle tiers with real localized upkeep & deltas.
func (e *Engine) QueryLifestyleOptions(lang string) []LifestyleOptionRow {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return nil
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return nil
	}
	cashLocal := ws.Ledger.Balance(actor.ID, cc.Currency)
	ownsPrimary := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
	sharedHousing := modern.HasSharedHousingPartner(ws, e.Components, actor.ID, pc.ResidenceCityID)
	agg := e.itemAggregateEffects(ws, actor.ID)
	hobPtr := e.actorHobbies(ws, actor)

	var leaseRent kernel.Amount
	if pc.PrimaryLeaseContractID != 0 {
		if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
			leaseRent = modern.ConvertCurrencyFX(ws, lc.Amount, lc.Resource, cc.Currency)
		}
	}

	tiers := []struct {
		tier   string
		bw     int
		stress float64
		hpCue  string
		repCue string
	}{
		{
			tier:   modern.LifestyleFrugal,
			bw:     8,
			stress: 3.0,
			hpCue:  pick("0", "0"),
			repCue: pick("Minimal budget", "Миним. статус"),
		},
		{
			tier:   modern.LifestyleModest,
			bw:     5,
			stress: 0.0,
			hpCue:  pick("0", "0"),
			repCue: pick("Balanced baseline", "Стандарт"),
		},
		{
			tier:   modern.LifestyleComfortable,
			bw:     6,
			stress: -2.0,
			hpCue:  pick("+0.25/mo buffer", "+0.25/мес. буфер"),
			repCue: pick("Warm hosting", "Уют и гости"),
		},
		{
			tier:   modern.LifestyleLuxury,
			bw:     12,
			stress: -3.5,
			hpCue:  pick("+0.25/mo buffer", "+0.25/мес. буфер"),
			repCue: pick("+Elite prestige", "+Престиж"),
		},
		{
			tier:   modern.LifestyleUltra,
			bw:     15,
			stress: -4.5,
			hpCue:  pick("+0.25/mo buffer", "+0.25/мес. буфер"),
			repCue: pick("+Ultra status & events", "+Ультра-статус"),
		},
	}

	out := make([]LifestyleOptionRow, 0, len(tiers))
	for _, spec := range tiers {
		probePC := pc
		probePC.LifestyleTier = spec.tier
		_, livEst, totEst := household.EstimateMonthlyLivingCostWithHousehold(ws, city, cc, probePC, ownsPrimary, sharedHousing, agg)
		adjLiv := household.ApplyGardeningLivingDiscount(livEst, hobPtr)
		if adjLiv < livEst {
			totEst -= (livEst - adjLiv)
		}
		if leaseRent > 0 {
			totEst = leaseRent + adjLiv
		}
		out = append(out, LifestyleOptionRow{
			Tier:             spec.tier,
			Label:            e.RenderTextRef(lang, kernel.NewTextRef("modern.lifestyle."+spec.tier, nil)),
			MonthlyCostLocal: totEst,
			MonthlyCostText:  e.FormatDisplayMoney(totEst, cc.Currency),
			BWCost:           spec.bw,
			StressDelta:      spec.stress,
			HealthCueText:    spec.hpCue,
			RepCueText:       spec.repCue,
			Current:          pc.LifestyleTier == spec.tier || (pc.LifestyleTier == "" && spec.tier == modern.LifestyleModest),
			Unaffordable:     cashLocal < totEst,
		})
	}
	return out
}

// ChroniclePageView holds a filtered and paginated slice of the Chronicle reverse-chronological log.
type ChroniclePageView struct {
	Category   string
	Offset     int
	Limit      int
	TotalCount int
	Rows       []ChronicleRow
}

func matchesChronicleCategory(entry kernel.ChronicleEntry, cat string) bool {
	switch cat {
	case "", "all":
		return !isWorldNewsEntry(entry)
	case "everything":
		return true
	case "career":
		return entry.Category == "career" || entry.Category == "education" || entry.Category == "study" || entry.Category == "tech"
	case "finance":
		return entry.Category == "finance" || entry.Category == "market" || entry.Category == "economy" || entry.Category == "business" || entry.Category == "item" || entry.Category == "autopilot"
	case "family":
		return entry.Category == "family" || entry.Category == "social" || entry.Category == "life" || entry.Category == "hobby"
	case "health":
		return entry.Category == "health"
	case "world":
		return isWorldNewsEntry(entry)
	default:
		return entry.Category == cat
	}
}

// QueryChroniclePage returns filtered, paginated reverse-chronological Chronicle rows.
func (e *Engine) QueryChroniclePage(lang, category string, offset, limit int) ChroniclePageView {
	if category == "" {
		category = "all"
	}
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 24
	}
	v := ChroniclePageView{
		Category: category,
		Offset:   offset,
		Limit:    limit,
	}
	if e == nil || e.State == nil {
		return v
	}
	ws := e.State
	var matched []int
	for i := len(ws.Chronicle) - 1; i >= 0; i-- {
		if matchesChronicleCategory(ws.Chronicle[i], category) {
			matched = append(matched, i)
		}
	}
	v.TotalCount = len(matched)
	if offset >= v.TotalCount {
		return v
	}
	end := min(offset+limit, v.TotalCount)
	v.Rows = make([]ChronicleRow, 0, end-offset)
	for _, idx := range matched[offset:end] {
		entry := ws.Chronicle[idx]
		cause := ""
		if entry.Cause != nil {
			cause = e.RenderTextRefAtTick(lang, *entry.Cause, entry.Tick)
		}
		v.Rows = append(v.Rows, ChronicleRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.FormatLang(entry.Tick, lang),
			Category: entry.Category,
			Tone:     chronicleTone(entry.Text.Key),
			Text:     e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
			Cause:    cause,
		})
	}
	return v
}

// EthnicityOptionRow projects one selectable heritage ethnicity for the Custom Birth Launch Wizard.
type EthnicityOptionRow struct {
	EthnicityID string
	Label       string
	WeightBps   int
}

// QueryCountryEthnicities returns deterministic sorted ethnicity options for cityDefID / iso3.
func QueryCountryEthnicities(lang, iso3, cityDefID string) []EthnicityOptionRow {
	weights, ok := statsdb.CityEthnicityWeights(cityDefID)
	if !ok || len(weights) == 0 {
		weights, ok = statsdb.CountryEthnicityWeights(iso3)
	}
	if !ok || len(weights) == 0 {
		return nil
	}
	sorted := make([]statsdb.EthnicityWeight, len(weights))
	copy(sorted, weights)
	slices.SortFunc(sorted, func(a, b statsdb.EthnicityWeight) int {
		if a.WeightBPS != b.WeightBPS {
			return cmp.Compare(b.WeightBPS, a.WeightBPS)
		}
		return strings.Compare(a.EthnicityID, b.EthnicityID)
	})
	rows := make([]EthnicityOptionRow, 0, len(sorted))
	for _, w := range sorted {
		label := w.EthnicityID
		if spec, found := statsdb.LookupEthnicity(w.EthnicityID); found {
			if lang == "ru" && spec.LabelRU != "" {
				label = spec.LabelRU
			} else if spec.LabelEN != "" {
				label = spec.LabelEN
			}
		}
		rows = append(rows, EthnicityOptionRow{
			EthnicityID: w.EthnicityID,
			Label:       label,
			WeightBps:   w.WeightBPS,
		})
	}
	return rows
}
