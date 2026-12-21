// Command gen_golden generates the immutable v1.0.0 golden fixture corpus under testdata/golden/v1.0.0.
// It is strictly an opt-in maintenance binary and is never invoked automatically by `go test`.
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

type fixtureDigest struct {
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type snapshotBaseline struct {
	Tick                 kernel.Tick     `json:"tick"`
	SimVersion           string          `json:"sim_version"`
	ActiveActorID        kernel.EntityID `json:"active_actor_id"`
	EntityCount          int             `json:"entity_count"`
	LivingContactCount   int             `json:"living_contact_count"`
	DeceasedContactCount int             `json:"deceased_contact_count"`
	DeceasedWithCause    int             `json:"deceased_with_cause"`
	DeceasedWithoutCause int             `json:"deceased_without_cause"`
	OwnedEquityCount     int             `json:"owned_equity_count"`
	PropertyCount        int             `json:"property_count"`
	BusinessCount        int             `json:"business_count"`
	ItemCount            int             `json:"item_count"`
	HeirloomMaxGen       int             `json:"heirloom_max_gen"`
	BondCount            int             `json:"bond_count"`
	DepositCount         int             `json:"deposit_count"`
	LoanCount            int             `json:"loan_count"`
	ActiveContractCount  int             `json:"active_contract_count"`
	DegreeCount          int             `json:"degree_count"`
	CareerHistoryCount   int             `json:"career_history_count"`
	RetirementCount      int             `json:"retirement_count"`
	DynastyGeneration    int             `json:"dynasty_generation"`
	AncestorCount        int             `json:"ancestor_count"`
	OffshoreBalanceUSD   kernel.Amount   `json:"offshore_balance_usd"`
	FoundationBalanceUSD kernel.Amount   `json:"foundation_balance_usd"`
	NetWorthUSD          kernel.Amount   `json:"net_worth_usd"`
}

type goldenManifest struct {
	GitCommit           string                      `json:"git_commit"`
	SimVersion          string                      `json:"sim_version"`
	SnapshotFormatVer   int                         `json:"snapshot_format_version"`
	PackSimHash         string                      `json:"pack_sim_hash"`
	WorldDataHash       string                      `json:"world_data_hash"`
	SQLiteSchemaVersion int                         `json:"sqlite_schema_version"`
	ConfigSchemaVersion int                         `json:"config_schema_version"`
	Fixtures            map[string]fixtureDigest    `json:"fixtures"`
	Snapshots           map[string]snapshotBaseline `json:"snapshots"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "gen_golden: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("gen_golden", flag.ContinueOnError)
	fs.SetOutput(out)
	outDirFlag := fs.String("out", "testdata/golden/v1.0.0", "output directory for frozen golden fixtures")
	prefixFlag := fs.String("prefix", "v1.0.0", "filename prefix for frozen golden fixtures (e.g. v1.0.0 or v2.0.0)")
	gitCommit := fs.String("commit", "e0e81f612a926d13968d83f51b4a237af24929cf", "baseline git commit SHA recorded in MANIFEST.json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	outDir := filepath.Clean(*outDirFlag)
	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return fmt.Errorf("mkdir %s: %w", outDir, err)
	}
	root, err := os.OpenRoot(outDir)
	if err != nil {
		return fmt.Errorf("open root %s: %w", outDir, err)
	}
	defer func() { _ = root.Close() }()

	engBase, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
	if err != nil {
		return err
	}
	manifest := goldenManifest{
		GitCommit:           *gitCommit,
		SimVersion:          sim.SimVersion,
		SnapshotFormatVer:   kernel.SnapshotFormatVersion,
		PackSimHash:         engBase.Bundle.SimPackHash(),
		WorldDataHash:       storage.DefaultWorldDataDigest(),
		SQLiteSchemaVersion: storage.CurrentSchemaVersion,
		ConfigSchemaVersion: config.CurrentSchemaVersion,
		Fixtures:            make(map[string]fixtureDigest),
		Snapshots:           make(map[string]snapshotBaseline),
	}

	type snapSpec struct {
		name  string
		build func() ([]byte, error)
	}
	pfx := *prefixFlag
	specs := []snapSpec{
		{name: pfx + "_fresh_newborn.json.gz", build: buildFreshNewborn},
		{name: pfx + "_mid_career_family.json.gz", build: buildMidCareerFamily},
		{name: pfx + "_uhnw_founder_syndicate_civic.json.gz", build: buildUHNWFounderSyndicateCivic},
		{name: pfx + "_dynasty_3gen_heirlooms.json.gz", build: buildDynasty3GenHeirlooms},
		{name: pfx + "_item_v1_upcast.json.gz", build: buildItemV1Upcast},
	}

	for _, sp := range specs {
		rawSnap, bErr := sp.build()
		if bErr != nil {
			return fmt.Errorf("build %s: %w", sp.name, bErr)
		}
		base, vErr := verifyAndBaselineSnapshot(rawSnap)
		if vErr != nil {
			return fmt.Errorf("verify %s: %w", sp.name, vErr)
		}
		manifest.Snapshots[sp.name] = base
		if wErr := writeGzipFile(root, sp.name, rawSnap); wErr != nil {
			return fmt.Errorf("write %s: %w", sp.name, wErr)
		}
	}

	if err := buildGoldenSQLite(root, pfx+"_timeline.sqlite"); err != nil {
		return fmt.Errorf("build sqlite fixture: %w", err)
	}
	if err := buildGoldenConfig(filepath.Join(outDir, pfx+"_config.yaml")); err != nil {
		return fmt.Errorf("build config fixture: %w", err)
	}

	allFiles := []string{
		pfx + "_fresh_newborn.json.gz",
		pfx + "_mid_career_family.json.gz",
		pfx + "_uhnw_founder_syndicate_civic.json.gz",
		pfx + "_dynasty_3gen_heirlooms.json.gz",
		pfx + "_item_v1_upcast.json.gz",
		pfx + "_timeline.sqlite",
		pfx + "_config.yaml",
	}
	for _, fn := range allFiles {
		digest, size, dErr := sha256File(root, fn)
		if dErr != nil {
			return fmt.Errorf("digest %s: %w", fn, dErr)
		}
		manifest.Fixtures[fn] = fixtureDigest{SHA256: digest, Bytes: size}
	}

	mBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}
	mBytes = append(mBytes, '\n')
	if err := root.WriteFile("MANIFEST.json", mBytes, 0o600); err != nil {
		return fmt.Errorf("write MANIFEST.json: %w", err)
	}
	_, _ = fmt.Fprintf(out, "Generated %d immutable v1.0.0 fixtures + MANIFEST.json under %s\n", len(allFiles), outDir)
	return nil
}

func buildFreshNewborn() ([]byte, error) {
	eng, err := sim.NewPlayableModernEngine(10010, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		return nil, err
	}
	if err := stepResolve(eng, 12); err != nil {
		return nil, err
	}
	return eng.EncodeSnapshot()
}

func buildMidCareerFamily() ([]byte, error) {
	eng, err := sim.NewPlayableModernEngine(10020, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         38,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     120_000_000, // $1.2M
		StartingEducation:   88,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		return nil, err
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// 1. Add clinical + law degrees, CareerHistory, JobBoardDefIDs, pension history, bucket list & credentials.
	pc.EarnedDegrees = append(pc.EarnedDegrees,
		modern.EarnedDegree{Tier: modern.DegreeProfessional, MajorID: "medicine_clinical", CountryISO3: "USA", GradTick: ws.Clock.Tick - 60},
		modern.EarnedDegree{Tier: modern.DegreeMasters, MajorID: "law_jurisprudence", CountryISO3: "USA", GradTick: ws.Clock.Tick - 24},
	)
	pc.Degrees = append(pc.Degrees, modern.DegreeProfessional, modern.DegreeMasters)
	pc.JobBoardDefIDs = []string{"attending_physician", "legal_counsel"}
	pc.CareerHistory = append(pc.CareerHistory, modern.TrackExperience{
		TrackID: "medicine", SectorID: "healthcare", TotalMonths: 72, PeakRung: 4, PeakBranch: "ic",
		PeakRoleDefID: "attending_physician", PeakRungTick: ws.Clock.Tick, LastWorkedTick: ws.Clock.Tick, LastCareerDefID: "attending_physician",
	})
	if pc.PensionContribMonthsByISO == nil {
		pc.PensionContribMonthsByISO = make(map[string]int)
	}
	pc.PensionContribMonthsByISO["USA"] = 120
	if pc.PensionAvgRealWageByISO == nil {
		pc.PensionAvgRealWageByISO = make(map[string]kernel.Amount)
	}
	pc.PensionAvgRealWageByISO["USA"] = 950_000
	pc.UnionActive = true
	pc.UnionSectorID = "healthcare"
	pc.UnionJoinedTick = ws.Clock.Tick - 12
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 50_000_000, "payroll_seed")
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "attending_physician", SectorID: "healthcare", TrackID: "medicine", Branch: "ic",
		EmployerID: firm.ID, EmployerCountryID: pc.ResidenceCountryID, EmployerCityID: pc.ResidenceCityID,
		MonthlySalary: 1_800_000, BaseMonthlySalary: 1_800_000, Currency: "usd", Rung: 4, TenureMonths: 48, Performance: 82,
	})

	// Credentials (medical_board_license & bar_exam_license) + store/subscription items.
	for _, credID := range []string{"medical_board_license", "bar_exam_license"} {
		credEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindItem, DefID: credID, Alive: true,
			NameRef: kernel.NewTextRef("modern.item."+credID, nil),
		})
		_ = kernel.SetComponent(credEnt, eng.Components, modern.CompItem, modern.ItemComponent{
			DefID: credID, Surface: string(kernel.SurfaceCredential), Currency: "usd",
			JurisdictionISO3: "USA", AcquiredTick: ws.Clock.Tick - 24,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: credEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick - 24})
	}
	for _, itemID := range []string{"used_laptop", "health_plan_plus", "renter_home_insurance", "drivers_license"} {
		if err := mustApply(eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: itemID}); err != nil {
			return nil, fmt.Errorf("buy %s: %w", itemID, err)
		}
	}

	// 2. Active ModifierStack entries, HealthComponent, HobbiesComponent & Retirement contribution.
	_ = ws.Modifiers.Add(kernel.Modifier{
		ID: "afterglow:golden_test", EntityID: actor.ID, Stat: "core:stat:stress",
		Op: kernel.ModAdd, Value: -2.0, SourceTag: "afterglow:family_trip", ExpiresAt: ws.Clock.Tick + 6,
	})
	_ = ws.Modifiers.Add(kernel.Modifier{
		ID: "item:ambient:golden", EntityID: actor.ID, Stat: "core:stat:stress",
		Op: kernel.ModAdd, Value: -1.5, SourceTag: "item:ambient",
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, modern.HealthComponent{
		Chronics: []modern.ChronicCondition{{Kind: "hypertension", Stage: "managed", Severity: 0.25, OnsetTick: ws.Clock.Tick - 12}},
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: "running", Domain: modern.HobbyDomainSports, Skill: 45, Tier: "casual", Active: true, MonthsActive: 24}},
	})
	if err := mustApply(eng, sim.CmdContributeRetirement, sim.ContributeRetirementPayload{Amount: 1_500_000}); err != nil {
		return nil, fmt.Errorf("contribute retirement: %w", err)
	}
	bl := eng.QueryBucketList("en")
	for _, g := range bl.Goals {
		if !g.Selected {
			_ = mustApply(eng, sim.CmdToggleBucketGoal, sim.ToggleBucketGoalPayload{GoalID: g.GoalID})
			break
		}
	}

	// 3. Owned primary property + mortgage, equities, bond & fixed-term CD.
	if err := mustApply(eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: pc.ResidenceCityID, PurchasePrice: 40_000_000, DownPayment: 12_000_000,
		IsPrimary: true, RateType: modern.RateTypeFixed, TermMonths: 360,
	}); err != nil {
		return nil, fmt.Errorf("mortgage: %w", err)
	}
	mkts := ws.Entities.ByKind(kernel.KindMarket)
	if len(mkts) > 0 {
		if err := mustApply(eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mkts[0], Qty: 25}); err != nil {
			return nil, fmt.Errorf("buy asset: %w", err)
		}
	}
	if err := mustApply(eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: 3_000_000, TenorMonths: 60}); err != nil {
		return nil, fmt.Errorf("buy bond: %w", err)
	}
	if err := mustApply(eng, sim.CmdOpenCD, sim.OpenCDPayload{CountryID: pc.ResidenceCountryID, Principal: 2_000_000, TenorMonths: 12}); err != nil {
		return nil, fmt.Errorf("open CD: %w", err)
	}

	// 4. Living Spouse + Minor Child + 2 Deceased Parents/Relatives (one with DeathCauseKey, one with "" legacy empty key).
	spouse := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:spouse_golden", Alive: true, CreatedAt: ws.Clock.Tick,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("David Miller"), "ru": kernel.StrParam("Дэвид Миллер")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 22},
	})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "David Miller", FullNameRU: "Дэвид Миллер", AgeYears: 39,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID, BirthTick: ws.Clock.Tick - 39*12,
	})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "software_engineer", SectorID: "tech", EmployerID: firm.ID, MonthlySalary: 900_000, Currency: "usd", Rung: 3,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 88, CreatedAt: ws.Clock.Tick})

	child := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:child_golden", Alive: true, CreatedAt: ws.Clock.Tick,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Maya Miller"), "ru": kernel.StrParam("Майя Миллер")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 96, "core:stat:stress": 8},
	})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Maya Miller", FullNameRU: "Майя Миллер", AgeYears: 7, ChildSchoolPlan: modern.ChildSchoolTutored,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID, BirthTick: ws.Clock.Tick - 7*12,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 95, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 95, CreatedAt: ws.Clock.Tick})

	deadWithCause := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:dead_cause", Alive: false, CreatedAt: ws.Clock.Tick - 400,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Arthur Miller"), "ru": kernel.StrParam("Артур Миллер")}),
	})
	_ = kernel.SetComponent(deadWithCause, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Arthur Miller", FullNameRU: "Артур Миллер", AgeYears: 68, DeathCauseKey: modern.DeathCauseCardiovascular,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID, BirthTick: ws.Clock.Tick - 70*12,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadWithCause.ID, Kind: kernel.RelParent, Tags: []string{"father"}, Strength: 85, CreatedAt: 0})

	deadLegacy := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:dead_legacy", Alive: false, CreatedAt: ws.Clock.Tick - 420,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Helen Carter"), "ru": kernel.StrParam("Хелен Картер")}),
	})
	_ = kernel.SetComponent(deadLegacy, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Helen Carter", FullNameRU: "Хелен Картер", AgeYears: 74, DeathCauseKey: "",
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID, BirthTick: ws.Clock.Tick - 80*12,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadLegacy.ID, Kind: kernel.RelAuntUncle, Strength: 60, CreatedAt: 0})

	modern.RebuildActorItemTags(ws, eng.Components, eng.Bundle, actor)
	if err := stepResolve(eng, 3); err != nil {
		return nil, err
	}
	return eng.EncodeSnapshot()
}

func buildUHNWFounderSyndicateCivic() ([]byte, error) {
	eng, err := sim.NewPlayableModernEngine(10030, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 32, CountryISO3: "VNM", CityDefID: "world:city:vnm_ho_chi_minh_city",
		StartingCashUSD: 6_000_000_000, StartingEducation: 90,
	})
	if err != nil {
		return nil, err
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 1.0 {
		return nil, fmt.Errorf("expected high FX for VNM, got %.2f", fx)
	}
	fxInt := kernel.Amount(fx)

	// 1. Start business, scale via M&A + take public (retaining founder lockup on IPO market).
	if err := mustApply(eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
		CityID: pc.ResidenceCityID, SectorID: "tech", SeedCapital: 10_000_000 * fxInt, Archetype: modern.BizArchetypeSaaSDigital, HireManager: true,
	}); err != nil {
		return nil, fmt.Errorf("start business: %w", err)
	}
	var bizID kernel.EntityID
	for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if ent := ws.Entities.Get(e.To); ent != nil && ent.Kind == kernel.KindBusiness {
			bizID = ent.ID
			break
		}
	}
	_ = ws.Ledger.Mint(0, bizID, cc.Currency, 500_000_000*fxInt, "scale_reserve")
	rival := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindFirm, Alive: true, DefID: "modern:firm:vnm_golden_rival",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Saigon Cloud Co"), "ru": kernel.StrParam("Сайгон Клауд")}),
	})
	_ = ws.Ledger.Mint(0, rival.ID, cc.Currency, 20_000_000*fxInt, "rival_cash")
	_ = kernel.SetComponent(rival, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: cc.Currency, Headcount: 15, Productivity: 1.2,
		TrailingEBITDA: []kernel.Amount{2_000_000 * fxInt, 2_200_000 * fxInt, 2_400_000 * fxInt},
	})
	if err := stepResolve(eng, 3); err != nil {
		return nil, err
	}
	curFX := ws.Ledger.FXRates[cc.Currency]
	fcB, _, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(bizID), eng.Components, modern.CompFirm)
	fcB.Headcount = 150
	fcB.MarketShare = 0.30
	fcB.DistressStreak = 0
	fcB.PositiveEBITDAStreak = 24
	fcB.MonthlyRevenue = modern.USDToLocalRounded(200_000_000, curFX)
	fcB.TrailingEBITDA = []kernel.Amount{
		modern.USDToLocalRounded(100_000_000, curFX),
		modern.USDToLocalRounded(105_000_000, curFX),
		modern.USDToLocalRounded(110_000_000, curFX),
	}
	_ = kernel.SetComponent(ws.Entities.Get(bizID), eng.Components, modern.CompFirm, fcB)
	if err := mustApply(eng, sim.CmdAcquireFirm, sim.AcquireFirmPayload{BuyerBusinessID: bizID, TargetFirmID: rival.ID, LeveragePct: 40}); err != nil {
		return nil, fmt.Errorf("acquire rival: %w", err)
	}
	if err := mustApply(eng, sim.CmdTakeCompanyPublic, sim.TakeCompanyPublicPayload{BusinessID: bizID, SecondarySellPct: 10}); err != nil {
		return nil, fmt.Errorf("take public: %w", err)
	}

	// 2. Commercial + Vacation real estate (cash), Equity + Bond + SBLOC draw, Offshore + Foundation + Angel + LP.
	if err := mustApply(eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: pc.ResidenceCityID, PurchasePrice: 40_000_000, DownPayment: 40_000_000,
		PropertyClass: modern.PropClassOffice, PropertyTier: modern.CommGradeMid, UseMode: modern.PropUseCommercialRent, CashPurchase: true,
	}); err != nil {
		return nil, fmt.Errorf("buy commercial RE: %w", err)
	}
	if err := mustApply(eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: pc.ResidenceCityID, PurchasePrice: 30_000_000, DownPayment: 30_000_000,
		UseMode: modern.PropUseVacation, CashPurchase: true,
	}); err != nil {
		return nil, fmt.Errorf("buy vacation RE: %w", err)
	}

	// Find a non-IPO eligible market for SBLOC collateral.
	var regMkt kernel.EntityID
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mid), eng.Components, modern.CompMarket)
		if ok && !mc.IsCompanyListing && mc.Price > 0 {
			regMkt = mid
			break
		}
	}
	if regMkt != 0 {
		if err := mustApply(eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: regMkt, Qty: 100}); err != nil {
			return nil, fmt.Errorf("buy market for SBLOC: %w", err)
		}
	}
	if err := mustApply(eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: modern.USDToLocalRounded(5_000_000, curFX), TenorMonths: 60}); err != nil {
		return nil, fmt.Errorf("buy bond: %w", err)
	}
	chSBLOC := eng.QueryCharacter("en")
	if chSBLOC.SBLOCLimitLocal > 100_000 {
		if err := mustApply(eng, sim.CmdDrawSBLOC, sim.DrawSBLOCPayload{Amount: chSBLOC.SBLOCLimitLocal / 2}); err != nil {
			return nil, fmt.Errorf("draw SBLOC: %w", err)
		}
	}

	if err := mustApply(eng, sim.CmdOffshoreTransfer, sim.OffshoreTransferPayload{Direction: "deposit", AmountUSD: 15_000_000, Jurisdiction: "SGP"}); err != nil {
		return nil, fmt.Errorf("offshore transfer: %w", err)
	}
	if err := mustApply(eng, sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: modern.USDToLocalRounded(20_000_000, curFX), Focus: "health"}); err != nil {
		return nil, fmt.Errorf("foundation: %w", err)
	}
	if err := mustApply(eng, sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 5_000_000}); err != nil {
		return nil, fmt.Errorf("angel: %w", err)
	}
	if err := mustApply(eng, sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 50_000_000}); err != nil {
		return nil, fmt.Errorf("LP fund: %w", err)
	}

	// 3. Syndicate, CriminalRecord, CivicOffice, CivilCase, Active MacroShock & TechWaves.
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc2.UnderworldRep = 65
	pc2.CriminalRecord = append(pc2.CriminalRecord, modern.ConvictionRecord{
		OffenseID: modern.OffenseShellTaxFraud, Class: modern.OffenseClassMisdemeanor, CountryISO3: "VNM",
		ConvictedTick: ws.Clock.Tick - 12, SentenceMonths: 0, Expunged: false,
	})
	pc2.CivicOffice = &modern.CivicOfficeState{
		CountryID: pc2.ResidenceCountryID, CountryISO3: "VNM", CityID: pc2.ResidenceCityID, Currency: cc.Currency,
		Track: modern.CivicTrackOPB, Rung: 2, TitleKey: "modern.civic.title.r2", TermStartTick: ws.Clock.Tick, TermEndTick: ws.Clock.Tick + 48,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc2)
	if err := mustApply(eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
		CityID: pc2.ResidenceCityID, SectorID: "tech", Archetype: modern.BizArchetypeSaaSDigital, SeedCapital: 5_000_000 * fxInt, HireManager: true,
	}); err != nil {
		return nil, fmt.Errorf("start syndicate front business: %w", err)
	}
	if err := mustApply(eng, sim.CmdFoundSyndicateCrew, sim.FoundSyndicateCrewPayload{Archetype: modern.SyndicateBratva}); err != nil {
		return nil, fmt.Errorf("syndicate: %w", err)
	}
	if err := mustApply(eng, sim.CmdFileCivilLawsuit, sim.FileCivilLawsuitPayload{Kind: modern.CivilKindIPPatent, RetainCounsel: false}); err != nil {
		return nil, fmt.Errorf("civil lawsuit: %w", err)
	}

	mrEnt, mr := modern.FindOrCreateMacroRegime(ws, eng.Components)
	if mrEnt != nil {
		mr.ActiveShocks = append(mr.ActiveShocks, modern.ActiveMacroShock{
			ID: "shock_golden_v1", Kind: "energy_shock", Severity: 0.4, StartTick: ws.Clock.Tick, EndTick: ws.Clock.Tick + 12, OriginCountryID: pc2.ResidenceCountryID,
		})
		_ = kernel.SetComponent(mrEnt, eng.Components, modern.CompMacroRegime, mr)
	}
	if err := stepResolve(eng, 2); err != nil {
		return nil, err
	}
	return eng.EncodeSnapshot()
}

func buildDynasty3GenHeirlooms() ([]byte, error) {
	eng, err := sim.NewPlayableModernEngine(10040, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 52, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 250_000_000, StartingEducation: 88,
	})
	if err != nil {
		return nil, err
	}
	ws := eng.State
	gen1 := ws.Entities.Get(ws.ActiveActorID)
	gen1PC, _, _ := kernel.GetComponent[modern.PersonComponent](gen1, eng.Components, modern.CompPerson)

	if err := mustApply(eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "luxury_watch"}); err != nil {
		return nil, err
	}
	var watchID kernel.EntityID
	for _, e := range ws.Graph.Outgoing(gen1.ID, kernel.RelOwns) {
		if it := ws.Entities.Get(e.To); it != nil && it.Kind == kernel.KindItem {
			if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](it, eng.Components, modern.CompItem); ok && ic.DefID == "luxury_watch" {
				watchID = it.ID
				break
			}
		}
	}
	if err := mustApply(eng, sim.CmdDesignateHeirloom, sim.DesignateHeirloomPayload{ItemEntityID: watchID}); err != nil {
		return nil, err
	}

	gen2 := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, DefID: "modern:person:golden_gen2", CreatedAt: ws.Clock.Tick,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Klara Weber"), "ru": kernel.StrParam("Клара Вебер")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 94, "core:stat:happiness": 80, "core:stat:energy": 90, "core:stat:stress": 14},
	})
	_ = kernel.SetComponent(gen2, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Klara Weber", FullNameRU: "Клара Вебер", AgeYears: 22, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		ResidenceCountryID: gen1PC.ResidenceCountryID, ResidenceCityID: gen1PC.ResidenceCityID, BirthTick: ws.Clock.Tick - 22*12,
	})
	_ = kernel.SetComponent(gen2, eng.Components, modern.CompHealth, modern.HealthComponent{})
	ws.Graph.Add(kernel.Relation{From: gen1.ID, To: gen2.ID, Kind: kernel.RelChild, Strength: 92, CreatedAt: 1})
	ws.Graph.Add(kernel.Relation{From: gen2.ID, To: gen1.ID, Kind: kernel.RelParent, Strength: 92, CreatedAt: 1})

	gen3 := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, DefID: "modern:person:golden_gen3", CreatedAt: ws.Clock.Tick,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Lukas Weber"), "ru": kernel.StrParam("Лукас Вебер")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 96, "core:stat:happiness": 82, "core:stat:energy": 92, "core:stat:stress": 10},
	})
	_ = kernel.SetComponent(gen3, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Lukas Weber", FullNameRU: "Лукас Вебер", AgeYears: 19, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		CitizenshipISO3s: []string{"DEU", "CHE"},
		ActiveVisas:      []modern.VisaRecord{{CountryISO3: "GBR", Kind: "student", GrantedAtTick: 1, ExpiresAtTick: 60}},
		LanguageFluencies: map[string]float64{
			"deu": 1.0, "eng": 0.78, "fra": 0.42,
		},
		Conscription:       modern.ConscriptionState{Status: modern.ConscriptionStatusCompleted, CountryISO3: "DEU"},
		ResidenceCountryID: gen1PC.ResidenceCountryID, ResidenceCityID: gen1PC.ResidenceCityID, BirthTick: ws.Clock.Tick - 19*12,
	})
	_ = kernel.SetComponent(gen3, eng.Components, modern.CompHealth, modern.HealthComponent{})
	modern.WireExtendedKinEdges(ws, gen2.ID, 0, gen3.ID)

	// Cousin + InLaw edges for extended-kin graph coverage.
	cousin := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, DefID: "modern:person:golden_cousin", CreatedAt: ws.Clock.Tick,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Jonas Weber"), "ru": kernel.StrParam("Йонас Вебер")}),
	})
	_ = kernel.SetComponent(cousin, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Jonas Weber", FullNameRU: "Йонас Вебер", AgeYears: 20,
		ResidenceCountryID: gen1PC.ResidenceCountryID, ResidenceCityID: gen1PC.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: gen3.ID, To: cousin.ID, Kind: kernel.RelCousin, Symmetric: true, Strength: 68, CreatedAt: 1})
	ws.Graph.Add(kernel.Relation{From: gen3.ID, To: cousin.ID, Kind: kernel.RelInLaw, Symmetric: true, Strength: 55, CreatedAt: 1})

	if err := mustApply(eng, sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{ChildID: gen2.ID, Amount: 5_000_000, UnlockAge: 25}); err != nil {
		return nil, err
	}
	if err := stepResolve(eng, 12); err != nil {
		return nil, err
	}
	ws.Entities.Get(gen1.ID).Alive = false
	if err := mustApply(eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: gen2.ID}); err != nil {
		return nil, err
	}
	if err := stepResolve(eng, 12); err != nil {
		return nil, err
	}
	ws.Entities.Get(gen2.ID).Alive = false
	if err := mustApply(eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: gen3.ID}); err != nil {
		return nil, err
	}
	if err := stepResolve(eng, 6); err != nil {
		return nil, err
	}
	return eng.EncodeSnapshot()
}

func buildItemV1Upcast() ([]byte, error) {
	eng, err := sim.NewPlayableModernEngine(10050, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 15_000_000, StartingEducation: 75,
	})
	if err != nil {
		return nil, err
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if err := mustApply(eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"}); err != nil {
		return nil, err
	}
	if err := mustApply(eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "health_plan_plus"}); err != nil {
		return nil, err
	}
	if actor.Tags == nil {
		actor.Tags = make(map[string]bool)
	}
	actor.Tags["pro_gear"] = true
	_ = ws.Modifiers.Add(kernel.Modifier{
		ID: "item:legacy:edu", EntityID: actor.ID, Stat: "core:stat:education", Op: kernel.ModAdd, Value: 3, SourceTag: "item:legacy",
	})

	rawSnap, err := eng.EncodeSnapshot()
	if err != nil {
		return nil, err
	}
	var env kernel.SnapshotEnvelope
	if err := json.Unmarshal(rawSnap, &env); err != nil {
		return nil, err
	}
	var decWS kernel.WorldState
	if err := json.Unmarshal(env.StatePayload, &decWS); err != nil {
		return nil, err
	}
	for _, id := range decWS.Entities.ByKind(kernel.KindItem) {
		it := decWS.Entities.Get(id)
		if compEnv, ok := it.Components[modern.CompItem]; ok {
			compEnv.SchemaVersion = 1
			it.Components[modern.CompItem] = compEnv
		}
	}
	newStatePayload, err := json.Marshal(&decWS)
	if err != nil {
		return nil, err
	}
	env.SimVersion = "0.10.4"
	env.StatePayload = newStatePayload
	env.Checksum = computeEnvelopeChecksum(env)
	return json.Marshal(env)
}

func buildGoldenSQLite(root *os.Root, fileName string) error {
	tmpDir, err := os.MkdirTemp("", "birthseed-golden-sqlite-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, tmpDir)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	eng, err := sim.NewPlayableModernEngine(10060, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 24, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 20_000_000, StartingEducation: 75,
	})
	if err != nil {
		return err
	}
	rootSnap, err := eng.EncodeSnapshot()
	if err != nil {
		return err
	}
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "main",
		Name:        "Main",
		Seed:        eng.State.Seed,
		PackSimHash: eng.Bundle.SimPackHash(),
		Packs:       eng.Bundle.Order,
	}, rootSnap); err != nil {
		return err
	}

	rawLaptop, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	cmd1 := kernel.CommandEnvelope{TimelineID: "main", SeqNo: 1, Tick: eng.State.Clock.Tick, Type: sim.CmdBuyItem, Payload: rawLaptop}
	if _, err := eng.Apply(cmd1); err != nil {
		return err
	}
	if err := stepResolve(eng, 2); err != nil {
		return err
	}
	if err := store.RecordTurn(ctx, "main", storage.TurnBatch{
		HeadTick:     eng.State.Clock.Tick,
		HeadSeq:      1,
		HeadChronSeq: 2,
		Commands:     []kernel.CommandEnvelope{cmd1},
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 1, Seq: 1, ActorID: 0, Category: "macro", Text: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Global expansion steady."), "ru": kernel.StrParam("Мировой рост стабилен.")})},
			{Tick: 2, Seq: 2, ActorID: eng.State.ActiveActorID, Category: "life", Text: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Bought starter laptop."), "ru": kernel.StrParam("Куплен ноутбук.")})},
		},
		Telemetry: []storage.TelemetryPoint{
			{Tick: 1, EntityID: eng.State.ActiveActorID, Metric: "nw_usd", Value: float64(eng.NetWorthUSD(eng.State.ActiveActorID))},
			{Tick: 2, EntityID: eng.State.ActiveActorID, Metric: "nw_usd", Value: float64(eng.NetWorthUSD(eng.State.ActiveActorID))},
		},
	}); err != nil {
		return err
	}

	forkSnap, err := eng.EncodeSnapshot()
	if err != nil {
		return err
	}
	if _, err := store.ForkTimeline(ctx, "main", "fork-1", "Pivot Path", eng.State.Clock.Tick, 1, 2, forkSnap); err != nil {
		return err
	}
	rawBond, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: eng.State.Entities.ByKind(kernel.KindCountry)[0], Principal: 200_000, TenorMonths: 60})
	cmdFork := kernel.CommandEnvelope{TimelineID: "fork-1", SeqNo: 2, Tick: eng.State.Clock.Tick, Type: sim.CmdBuyBond, Payload: rawBond}
	if _, err := eng.Apply(cmdFork); err != nil {
		return err
	}
	if err := stepResolve(eng, 2); err != nil {
		return err
	}
	forkHeadSnap, err := eng.EncodeSnapshot()
	if err != nil {
		return err
	}
	if err := store.RecordTurn(ctx, "fork-1", storage.TurnBatch{
		HeadTick:     eng.State.Clock.Tick,
		HeadSeq:      2,
		HeadChronSeq: 3,
		Commands:     []kernel.CommandEnvelope{cmdFork},
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: eng.State.Clock.Tick, Seq: 3, ActorID: eng.State.ActiveActorID, Category: "finance", Text: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Purchased sovereign bond."), "ru": kernel.StrParam("Куплена гособлигация.")})},
		},
		Telemetry: []storage.TelemetryPoint{
			{Tick: eng.State.Clock.Tick, EntityID: eng.State.ActiveActorID, Metric: "nw_usd", Value: float64(eng.NetWorthUSD(eng.State.ActiveActorID))},
		},
	}); err != nil {
		return err
	}
	store.SaveKeyframeAsync("fork-1", eng.State.Clock.Tick, 2, forkHeadSnap)
	dbPath := store.DBPath()
	if err := store.Close(); err != nil {
		return err
	}
	rawDB, err := os.ReadFile(filepath.Clean(dbPath)) // #nosec G304 G703 -- internal temp path from OpenTimelineStore
	if err != nil {
		return err
	}
	return root.WriteFile(fileName, rawDB, 0o600)
}

func buildGoldenConfig(destPath string) error {
	cfg := config.Config{
		SchemaVersion:          config.CurrentSchemaVersion,
		Language:               "ru",
		DisplayCurrency:        "eur",
		MeasurementUnits:       "metric",
		ASCIIMode:              false,
		NerdFonts:              true,
		DefaultCadence:         "1m",
		StorytellerPreset:      "calm",
		DefaultBirthRegion:     "europe",
		ProMarketsMode:         true,
		AutoInvestMode:         "index",
		LogFileMode:            "off",
		AutopilotDefault:       false,
		AutopilotPreset:        "balanced",
		AutopilotMilestoneMode: "custom",
		AutopilotMilestones: config.AutopilotMilestones{
			MarriageOrProposal:      true,
			ChildBirthOrAdoption:    true,
			UniversityGraduation:    false,
			LayoffOrTermination:     true,
			ArrestIndictmentAudit:   true,
			InternationalRelocation: false,
			ChronicIllnessOrCrisis:  true,
			DeathOrHeirSelection:    true,
		},
		PronounPolicy: "historical",
	}
	return config.Save(destPath, cfg)
}

func verifyAndBaselineSnapshot(raw []byte) (snapshotBaseline, error) {
	eng, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
	if err != nil {
		return snapshotBaseline{}, err
	}
	env, err := eng.LoadSnapshot(raw)
	if err != nil {
		return snapshotBaseline{}, err
	}
	ws := eng.State
	if err := ws.Ledger.VerifyConservation(); err != nil {
		return snapshotBaseline{}, fmt.Errorf("conservation failed: %w", err)
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	var base snapshotBaseline
	base.Tick = ws.Clock.Tick
	base.SimVersion = env.SimVersion
	base.ActiveActorID = ws.ActiveActorID
	base.EntityCount = len(ws.Entities.AllIDs())
	base.PropertyCount = len(ws.Entities.ByKind(kernel.KindProperty))
	base.BusinessCount = len(ws.Entities.ByKind(kernel.KindBusiness))
	for _, id := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(id)
		if ent == nil {
			continue
		}
		if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](ent, eng.Components, modern.CompItem); ok {
			base.ItemCount++
			if ic.HeirloomGenCount > base.HeirloomMaxGen {
				base.HeirloomMaxGen = ic.HeirloomGenCount
			}
		}
		if _, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](ent, eng.Components, modern.CompBond); ok {
			base.BondCount++
		}
		if _, ok, _ := kernel.GetComponent[modern.DepositComponent](ent, eng.Components, modern.CompDeposit); ok {
			base.DepositCount++
		}
	}
	base.LoanCount = len(ws.Entities.ByKind(kernel.KindLoan))
	base.ActiveContractCount = len(ws.Contracts.ActiveInflows()) + len(ws.Contracts.ActiveOutflows())
	base.DegreeCount = len(pc.EarnedDegrees)
	base.CareerHistoryCount = len(pc.CareerHistory)
	base.RetirementCount = len(pc.RetirementAccounts)
	base.DynastyGeneration = pc.DynastyGeneration
	base.AncestorCount = len(pc.DynastyLineage)
	base.OffshoreBalanceUSD = pc.OffshoreBalanceUSD
	if pc.Foundation != nil {
		base.FoundationBalanceUSD = ws.Ledger.Balance(pc.Foundation.EscrowEntityID, pc.Foundation.Currency)
	}
	base.NetWorthUSD = eng.NetWorthUSD(ws.ActiveActorID)

	seenContacts := make(map[kernel.EntityID]bool)
	for _, rel := range ws.Graph.Outgoing(actor.ID, "") {
		if rel.Kind == kernel.RelOwns {
			if mEnt := ws.Entities.Get(rel.To); mEnt != nil && mEnt.Kind == kernel.KindMarket && rel.Meta["qty_millis"] > 0 {
				base.OwnedEquityCount++
			}
		}
		other := ws.Entities.Get(rel.OtherEnd(actor.ID))
		if other != nil && other.Kind == kernel.KindPerson && !seenContacts[other.ID] {
			seenContacts[other.ID] = true
			if other.Alive {
				base.LivingContactCount++
			} else {
				base.DeceasedContactCount++
				opc, _, _ := kernel.GetComponent[modern.PersonComponent](other, eng.Components, modern.CompPerson)
				if opc.DeathCauseKey != "" {
					base.DeceasedWithCause++
				} else {
					base.DeceasedWithoutCause++
				}
			}
		}
	}
	return base, nil
}

func stepResolve(eng *sim.Engine, ticks int) error {
	for i := 0; i < ticks; i++ {
		guard := 0
		for len(eng.State.PendingInterrupts) > 0 {
			guard++
			if guard > 16 {
				return fmt.Errorf("exceeded interrupt resolution guard")
			}
			intr := eng.State.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				return fmt.Errorf("interrupt %s has no choices", intr.ID)
			}
			if err := mustApply(eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
				InterruptID: intr.ID,
				ChoiceID:    intr.Choices[0].ID,
			}); err != nil {
				return fmt.Errorf("resolve interrupt %s: %w", intr.ID, err)
			}
		}
		if _, err := eng.StepOneTick(); err != nil {
			return err
		}
	}
	return nil
}

func mustApply(eng *sim.Engine, cmdType string, payload any) error {
	var raw []byte
	if payload != nil {
		b, err := sim.MarshalPayload(payload)
		if err != nil {
			return err
		}
		raw = b
	}
	_, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	return err
}

func computeEnvelopeChecksum(env kernel.SnapshotEnvelope) string {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "v=%d|sim=%s|pack=%s|wd=%s|t=%d|",
		env.FormatVersion, env.SimVersion, env.PackSimHash, env.WorldDataHash, env.Tick)
	_, _ = h.Write(env.PRNGState)
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write(env.StatePayload)
	return hex.EncodeToString(h.Sum(nil))
}

func writeGzipFile(root *os.Root, fileName string, raw []byte) error {
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := gz.Write(raw); err != nil {
		_ = gz.Close()
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return root.WriteFile(fileName, buf.Bytes(), 0o600)
}

func sha256File(root *os.Root, fileName string) (string, int64, error) {
	b, err := root.ReadFile(fileName)
	if err != nil {
		return "", 0, err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), int64(len(b)), nil
}
