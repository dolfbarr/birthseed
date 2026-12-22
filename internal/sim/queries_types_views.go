package sim

import (
	"encoding/json"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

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
	ChildhoodActivityText      string
	RetirementPursuitText      string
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
	RegulatedTrainingSummary   string
	JudicialRestrictionNote    string
	SuspendedCredentialsNote   string
	AptitudeClues              []string
	SandboxAptitudeSummary     string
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
	DebtToGDP          float64
	SovereignRating    string
	SanctionCount      int
	TradePactCount     int
	TariffCount        int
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
	TrailingEBITDA         kernel.Amount
	RDAllocBps             int64
	RDProgramsCount        int
	DebtTranchesCount      int
	ExecutiveRole          string
	DividendPayoutBps      int64
	FrozenByCountryID      kernel.EntityID
	Ticker                 string
	CapTable               []CapTableRowDTO
	// v2.12.0 B1 Hospitality & Multi-Venue SMB Operations
	IsHospitality     bool
	VenueCount        int
	CanExpandVenue    bool
	ExpandVenueCost   kernel.Amount
	MenuTier          string
	MenuTierText      string
	OriginCuisineISO3 string
	KitchenFOHRatio   float64
	HygieneBudgetTier string
	HygieneScore      float64
	StarRating        int
	ReputationScore   float64
	ReviewTrend       float64
	IsCasino          bool
	CasinoCompliance  float64
	CasinoSuspended   bool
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
	PeakNetWorthUSD   kernel.Amount
	PeakCashUSD       kernel.Amount
	Education         float64
	Reputation        float64
	LivingPetCount    int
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
