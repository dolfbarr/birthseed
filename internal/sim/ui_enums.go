package sim

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// Re-exported domain value types, constants, and pure stateless helpers for UI/CLI consumers.
// Keeps internal/tui strictly decoupled from internal/domain/modern.
type (
	AutopilotPreset       = modern.AutopilotPreset
	MilestoneGuardrails   = modern.MilestoneGuardrails
	JournalPoint          = modern.JournalPoint
	ReligionID            = modern.ReligionID
	BusinessArchetypeSpec = modern.BusinessArchetypeSpec
	SameSexUnionTier      = modern.SameSexUnionTier
	GenderLGRTier         = modern.GenderLGRTier
)

const (
	LaunchModeRandomBirth = modern.LaunchModeRandomBirth
	LaunchModeCustomBirth = modern.LaunchModeCustomBirth
	LaunchModeScenario    = modern.LaunchModeScenario

	QuickStartNone  = modern.QuickStartNone
	QuickStartAge18 = modern.QuickStartAge18
	QuickStartAge25 = modern.QuickStartAge25
	QuickStartAge35 = modern.QuickStartAge35
	QuickStartAge50 = modern.QuickStartAge50

	ScenarioStatusActive = modern.ScenarioStatusActive
	ScenarioStatusWon    = modern.ScenarioStatusWon
	ScenarioStatusFailed = modern.ScenarioStatusFailed

	ScenarioMedalNone   = modern.ScenarioMedalNone
	ScenarioMedalBronze = modern.ScenarioMedalBronze
	ScenarioMedalSilver = modern.ScenarioMedalSilver
	ScenarioMedalGold   = modern.ScenarioMedalGold

	FamilyClassExtremePoverty = modern.FamilyClassExtremePoverty
	FamilyClassWorkingClass   = modern.FamilyClassWorkingClass
	FamilyClassMiddleClass    = modern.FamilyClassMiddleClass
	FamilyClassAffluent       = modern.FamilyClassAffluent
	FamilyClassUltraWealthy   = modern.FamilyClassUltraWealthy

	GenderWoman     = modern.GenderWoman
	GenderMan       = modern.GenderMan
	GenderNonBinary = modern.GenderNonBinary
	BioSexFemale    = modern.BioSexFemale
	BioSexMale      = modern.BioSexMale

	ReligionUnaffiliated = modern.ReligionUnaffiliated
	ReligiositySecular   = modern.ReligiositySecular
	ReligiosityCultural  = modern.ReligiosityCultural
	ReligiosityObservant = modern.ReligiosityObservant
	ReligiosityDevout    = modern.ReligiosityDevout

	OrientHetero = modern.OrientHetero
	OrientHomo   = modern.OrientHomo
	OrientBi     = modern.OrientBi
	OrientAro    = modern.OrientAro

	AutopilotPresetPersonality = modern.AutopilotPresetPersonality
	AutopilotPresetCautious    = modern.AutopilotPresetCautious
	AutopilotPresetAmbitious   = modern.AutopilotPresetAmbitious
	AutopilotPresetBalanced    = modern.AutopilotPresetBalanced
	AutopilotPresetUnderworld  = modern.AutopilotPresetUnderworld

	MilestoneModeAll      = modern.MilestoneModeAll
	MilestoneModeStandard = modern.MilestoneModeStandard
	MilestoneModeMinimal  = modern.MilestoneModeMinimal
	MilestoneModeOff      = modern.MilestoneModeOff

	HousingParents         = modern.HousingParents
	HousingRoommates       = modern.HousingRoommates
	HousingEmergency       = modern.HousingEmergency
	HousingRent            = modern.HousingRent
	HousingOwnedPrimary    = modern.HousingOwnedPrimary
	WelfareProgramBasicAid = modern.WelfareProgramBasicAid

	PropClassResidential  = modern.PropClassResidential
	PropClassMultifamily  = modern.PropClassMultifamily
	PropClassLandAgri     = modern.PropClassLandAgri
	PropClassRetail       = modern.PropClassRetail
	PropClassOffice       = modern.PropClassOffice
	PropClassWarehouse    = modern.PropClassWarehouse
	PropUsePrimary        = modern.PropUsePrimary
	PropUseRental         = modern.PropUseRental
	PropUseVacation       = modern.PropUseVacation
	PropUseCommercialRent = modern.PropUseCommercialRent

	TierStudio          = modern.TierStudio
	Tier1BR             = modern.Tier1BR
	TierFamily          = modern.TierFamily
	TierSuburban        = modern.TierSuburban
	TierPenthouse       = modern.TierPenthouse
	TierLuxuryVilla     = modern.TierLuxuryVilla
	TierPrivateIsland   = modern.TierPrivateIsland
	CommGradeSmall      = modern.CommGradeSmall
	CommGradeMid        = modern.CommGradeMid
	CommGradePrime      = modern.CommGradePrime
	MFGrade4Plex        = modern.MFGrade4Plex
	MFGrade12Unit       = modern.MFGrade12Unit
	MFGrade40Unit       = modern.MFGrade40Unit
	LandGradeSmallPlot  = modern.LandGradeSmallPlot
	LandGradeCropland   = modern.LandGradeCropland
	LandGradeTimberland = modern.LandGradeTimberland

	RateTypeFixed           = modern.RateTypeFixed
	RateTypeVariable        = modern.RateTypeVariable
	LoanKindCreditLine      = modern.LoanKindCreditLine
	LoanKindMortgage        = modern.LoanKindMortgage
	LoanKindReverseMortgage = modern.LoanKindReverseMortgage

	BizArchetypeStandard            = modern.BizArchetypeStandard
	BizArchetypePrivatePractice     = modern.BizArchetypePrivatePractice
	BizArchetypeHospitalityVenue    = modern.BizArchetypeHospitalityVenue
	BizArchetypeSmallRetailShop     = modern.BizArchetypeSmallRetailShop
	BizArchetypeConvenienceMiniMart = modern.BizArchetypeConvenienceMiniMart
	BizArchetypeSpecialtyCafeChain  = modern.BizArchetypeSpecialtyCafeChain
	BizArchetypeCasino              = modern.BizArchetypeCasino
	RaceTierAmateur                 = modern.RaceTierAmateur
	RaceTierPro                     = modern.RaceTierPro
	GambleProfileTableLowEdge       = modern.GambleProfileTableLowEdge
	GambleProfileSlotsStandard      = modern.GambleProfileSlotsStandard
	GambleProfileHighRoller         = modern.GambleProfileHighRoller
	MenuTierCasual                  = modern.MenuTierCasual
	MenuTierBistro                  = modern.MenuTierBistro
	MenuTierFineDining              = modern.MenuTierFineDining
	HygieneBudgetMinimal            = modern.HygieneBudgetMinimal
	HygieneBudgetStandard           = modern.HygieneBudgetStandard
	HygieneBudgetStrict             = modern.HygieneBudgetStrict
	ProtoDomainSoftware             = modern.ProtoDomainSoftware
	ProtoDomainHardware             = modern.ProtoDomainHardware
	ProtoDomainCleanEnergy          = modern.ProtoDomainCleanEnergy
	ProtoDomainBiotech              = modern.ProtoDomainBiotech
	ProtoCommercialLicense          = modern.ProtoCommercialLicense
	ProtoCommercialProductLaunch    = modern.ProtoCommercialProductLaunch
	SportDisciplineCombatMMA        = modern.SportDisciplineCombatMMA
	SportDisciplineBoxing           = modern.SportDisciplineBoxing
	SportDisciplineTeamCircuit      = modern.SportDisciplineTeamCircuit
	SportDisciplineTrackField       = modern.SportDisciplineTrackField
	SportPostRoleCoach              = modern.SportPostRoleCoach
	SportPostRoleCommentator        = modern.SportPostRoleCommentator
	FundingStageSeriesA             = modern.FundingStageSeriesA
	FundingStageSeriesB             = modern.FundingStageSeriesB
	MaxActiveCofounders             = modern.MaxActiveCofounders

	BranchCore       = modern.BranchCore
	BranchIC         = modern.BranchIC
	BranchManagement = modern.BranchManagement

	DegreeVocational        = modern.DegreeVocational
	DegreeBachelors         = modern.DegreeBachelors
	DegreeMasters           = modern.DegreeMasters
	DegreeMBA               = modern.DegreeMBA
	DegreePhD               = modern.DegreePhD
	DegreeProfessional      = modern.DegreeProfessional
	EduPayCash              = modern.EduPayCash
	EduPayParentsFull       = modern.EduPayParentsFull
	EduPayParentsCopay      = modern.EduPayParentsCopay
	EduPayICLLoan           = modern.EduPayICLLoan
	EduPayLoan              = modern.EduPayLoan
	SchoolStatusNotEnrolled = modern.SchoolStatusNotEnrolled

	AssetClassIndexETF     = modern.AssetClassIndexETF
	AssetClassBalancedFund = modern.AssetClassBalancedFund
	AssetClassTargetDate   = modern.AssetClassTargetDate
	AssetClassREIT         = modern.AssetClassREIT
	AssetClassCompanyStock = modern.AssetClassCompanyStock

	BankingTierUnbanked    = modern.BankingTierUnbanked
	BankingTierMobileMoney = modern.BankingTierMobileMoney
	BankingTierFormalBank  = modern.BankingTierFormalBank

	LifestyleFrugal      = modern.LifestyleFrugal
	LifestyleModest      = modern.LifestyleModest
	LifestyleComfortable = modern.LifestyleComfortable
	LifestyleLuxury      = modern.LifestyleLuxury
	LifestyleUltra       = modern.LifestyleUltra

	ContactCatFamily        = modern.ContactCatFamily
	ContactCatPartnerDating = modern.ContactCatPartnerDating
	ContactCatFriends       = modern.ContactCatFriends
	ContactCatWorkBoss      = modern.ContactCatWorkBoss
	ContactCatUsefulHobby   = modern.ContactCatUsefulHobby
	RelModeMonogamous       = modern.RelModeMonogamous
	StageAcquaintance       = modern.StageAcquaintance
	StageDivorced           = modern.StageDivorced
	StageWidowed            = modern.StageWidowed

	DatingPlatformSerious    = modern.DatingPlatformSerious
	DatingPlatformCasual     = modern.DatingPlatformCasual
	DatingPlatformMatchmaker = modern.DatingPlatformMatchmaker
	DatingIntentCasual       = modern.DatingIntentCasual
	DatingIntentLongTerm     = modern.DatingIntentLongTerm
	DatingIntentMarriage     = modern.DatingIntentMarriage
	DatingRadiusLocal        = modern.DatingRadiusLocal
	DatingRadiusCrossBorder  = modern.DatingRadiusCrossBorder
	DatingBioAuthentic       = modern.DatingBioAuthentic
	DatingBioPolished        = modern.DatingBioPolished
	DatingBioExaggerated     = modern.DatingBioExaggerated
	DatingProfileBWCost      = modern.DatingProfileBWCost
	MaxDatingQueue           = modern.MaxDatingQueue

	PrenatalPrepStandard      = modern.PrenatalPrepStandard
	PrenatalPrepComprehensive = modern.PrenatalPrepComprehensive
	AdoptBracketInfant        = modern.AdoptBracketInfant
	AdoptBracketYoung         = modern.AdoptBracketYoung
	AdoptBracketOlder         = modern.AdoptBracketOlder
	ParentCareNone            = modern.ParentCareNone
	HabitStageRemission       = modern.HabitStageRemission

	TripStyleBudget   = modern.TripStyleBudget
	TripStyleStandard = modern.TripStyleStandard
	TripStyleLuxury   = modern.TripStyleLuxury
	TripCompSolo      = modern.TripCompSolo
	TripCompPartner   = modern.TripCompPartner
	TripCompFamily    = modern.TripCompFamily
	HoneymoonBaseUSD  = modern.HoneymoonBaseUSD

	WillPresetIntestate      = modern.WillPresetIntestate
	WillPresetEqualFamily    = modern.WillPresetEqualFamily
	WillPresetPrimaryHeir    = modern.WillPresetPrimaryHeir
	WillPresetCharityLegacy  = modern.WillPresetCharityLegacy
	TrustStipNone            = modern.TrustStipNone
	TrustStipCleanRecord     = modern.TrustStipCleanRecord
	TrustStipBachelorsDegree = modern.TrustStipBachelorsDegree
	TermLifeTier2x           = modern.TermLifeTier2x
	TermLifeTier5x           = modern.TermLifeTier5x
	TermLifeTier10x          = modern.TermLifeTier10x

	LegalStatusClean        = modern.LegalStatusClean
	LegalStatusArrested     = modern.LegalStatusArrested
	LegalStatusFugitive     = modern.LegalStatusFugitive
	LegalStatusIndicted     = modern.LegalStatusIndicted
	LegalStatusIncarcerated = modern.LegalStatusIncarcerated
	LegalStatusParole       = modern.LegalStatusParole
	LegalStatusUnderAudit   = modern.LegalStatusUnderAudit

	PrisonRoutineGEDStudy     = modern.PrisonRoutineGEDStudy
	PrisonRoutineWorkshop     = modern.PrisonRoutineWorkshop
	PrisonRoutineYardPT       = modern.PrisonRoutineYardPT
	PrisonRoutineHustle       = modern.PrisonRoutineHustle
	OffenseUndergroundRkt     = modern.OffenseUndergroundRkt
	RacketProtectionExtortion = modern.RacketProtectionExtortion
	BribePoliceChief          = modern.BribePoliceChief
	SyndRankCapo              = modern.SyndRankCapo
	CivilOutcomeWon           = modern.CivilOutcomeWon
	CivilOutcomeLost          = modern.CivilOutcomeLost
	MaxActiveCivilCases       = modern.MaxActiveCivilCases
)

// Pure stateless catalog & normalization helpers delegated for UI consumers.
func AllCanonicalReligions() []ReligionID { return modern.AllCanonicalReligions() }

func NormalizeAutopilotPreset(s string) AutopilotPreset { return modern.NormalizeAutopilotPreset(s) }

func InferMilestoneMode(g MilestoneGuardrails) string { return modern.InferMilestoneMode(g) }

func NormalizePropertyClass(propClass string) string { return modern.NormalizePropertyClass(propClass) }

func AllPropertyClasses() []string { return modern.AllPropertyClasses() }

func IsCommercialPropertyClass(propClass string) bool {
	return modern.IsCommercialPropertyClass(propClass)
}

func IsMultifamilyPropertyClass(propClass string) bool {
	return modern.IsMultifamilyPropertyClass(propClass)
}

func IsLandAgriPropertyClass(propClass string) bool { return modern.IsLandAgriPropertyClass(propClass) }

func IsIncomeOnlyPropertyClass(propClass string) bool {
	return modern.IsIncomeOnlyPropertyClass(propClass)
}

func AllCommercialGrades() []string { return modern.AllCommercialGrades() }

func AllMultifamilyGrades() []string { return modern.AllMultifamilyGrades() }

func AllLandAgriGrades() []string { return modern.AllLandAgriGrades() }

func AllResidentialPurchaseTiers() []string { return modern.AllResidentialPurchaseTiers() }

func CanonicalBusinessArchetypes() []BusinessArchetypeSpec {
	return modern.CanonicalBusinessArchetypes()
}

func DefaultSectorForArchetype(archID string) string { return modern.DefaultSectorForArchetype(archID) }

func ArchetypeSupportsSector(archID, sectorID string) bool {
	return modern.ArchetypeSupportsSector(archID, sectorID)
}

func LookupBusinessArchetype(id string) (BusinessArchetypeSpec, bool) {
	return modern.LookupBusinessArchetype(id)
}

func IsBusinessCompatibleWithCRE(sectorID, archetype, propClass string) bool {
	return modern.IsBusinessCompatibleWithCRE(sectorID, archetype, propClass)
}

func NormalizeBondTenor(tenor int) int { return modern.NormalizeBondTenor(tenor) }

func IsNonDividendAssetClass(assetClass string) bool {
	return modern.IsNonDividendAssetClass(assetClass)
}

func HeirloomResaleBonusBps(genCount int) int64 { return modern.HeirloomResaleBonusBps(genCount) }

func IsBloodRelativeKind(relKind string) bool { return modern.IsBloodRelativeKind(relKind) }

func AllWeddingTiers() []string { return modern.AllWeddingTiers() }

func WeddingCeremonyUSD(tier string) kernel.Amount { return modern.WeddingCeremonyUSD(tier) }

func WeddingReliefMultiplier(tier string, honeymoon bool) float64 {
	return modern.WeddingReliefMultiplier(tier, honeymoon)
}

func WeddingReputationDelta(tier string) float64 { return modern.WeddingReputationDelta(tier) }

func WeddingBondDelta(tier string) float64 { return modern.WeddingBondDelta(tier) }

func NormalizeTripCompanions(raw string) string { return modern.NormalizeTripCompanions(raw) }

func NormalizePrisonRoutine(r string) string { return modern.NormalizePrisonRoutine(r) }
func AllCrewRoles() []string                 { return modern.AllCrewRoles() }
