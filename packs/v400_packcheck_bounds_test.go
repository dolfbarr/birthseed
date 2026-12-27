package packs

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV400PackCheckNumericDomainAndFinitenessBounds(t *testing.T) {
	t.Parallel()

	base, err := LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	if err := Check(base); err != nil {
		t.Fatalf("embedded modern-2026 bundle must pass Check() cleanly: %v", err)
	}

	cases := []struct {
		name      string
		mutate    func(b *LoadedBundle)
		wantMatch string
	}{
		{
			name: "sector_base_price_overflow",
			mutate: func(b *LoadedBundle) {
				s := b.Sectors["tech"]
				s.BasePriceUSD = 9_000_000_000_000_000_000
				b.Sectors["tech"] = s
			},
			wantMatch: "price/depth out of domain",
		},
		{
			name: "sector_negative_volatility",
			mutate: func(b *LoadedBundle) {
				s := b.Sectors["tech"]
				s.Volatility = -5.0
				b.Sectors["tech"] = s
			},
			wantMatch: "volatility",
		},
		{
			name: "sector_nan_beta",
			mutate: func(b *LoadedBundle) {
				s := b.Sectors["tech"]
				s.Beta = math.NaN()
				b.Sectors["tech"] = s
			},
			wantMatch: "beta",
		},
		{
			name: "sector_inf_dividend_yield",
			mutate: func(b *LoadedBundle) {
				s := b.Sectors["tech"]
				s.DividendYield = math.Inf(1)
				b.Sectors["tech"] = s
			},
			wantMatch: "dividend_yield",
		},
		{
			name: "sector_nan_io_input",
			mutate: func(b *LoadedBundle) {
				s := b.Sectors["tech"]
				ioCopy := make(map[string]float64, len(s.IOInputs))
				for k, v := range s.IOInputs {
					ioCopy[k] = v
				}
				ioCopy["energy"] = math.NaN()
				s.IOInputs = ioCopy
				b.Sectors["tech"] = s
			},
			wantMatch: "io_inputs",
		},
		{
			name: "career_extreme_wage_mult",
			mutate: func(b *LoadedBundle) {
				c := b.Careers["software_engineer"]
				c.WageMult = 1e9
				b.Careers["software_engineer"] = c
			},
			wantMatch: "wage_mult/bandwidth_cost out of domain",
		},
		{
			name: "career_nan_wage_mult",
			mutate: func(b *LoadedBundle) {
				c := b.Careers["software_engineer"]
				c.WageMult = math.NaN()
				b.Careers["software_engineer"] = c
			},
			wantMatch: "wage_mult/bandwidth_cost out of domain",
		},
		{
			name: "career_excessive_bandwidth",
			mutate: func(b *LoadedBundle) {
				c := b.Careers["software_engineer"]
				c.BandwidthCost = 250
				b.Careers["software_engineer"] = c
			},
			wantMatch: "wage_mult/bandwidth_cost out of domain",
		},
		{
			name: "career_invalid_layoff_risk",
			mutate: func(b *LoadedBundle) {
				c := b.Careers["software_engineer"]
				c.LayoffRisk = -0.2
				b.Careers["software_engineer"] = c
			},
			wantMatch: "layoff_risk",
		},
		{
			name: "career_invalid_min_education",
			mutate: func(b *LoadedBundle) {
				c := b.Careers["software_engineer"]
				c.MinEducation = 140.0
				b.Careers["software_engineer"] = c
			},
			wantMatch: "min_education",
		},
		{
			name: "country_negative_income_tax",
			mutate: func(b *LoadedBundle) {
				c := b.Countries["modern:country:usa"]
				c.IncomeTaxRate = -0.25
				b.Countries["modern:country:usa"] = c
			},
			wantMatch: "income_tax_rate",
		},
		{
			name: "country_nan_life_expectancy",
			mutate: func(b *LoadedBundle) {
				c := b.Countries["modern:country:usa"]
				c.LifeExpectancy = math.NaN()
				b.Countries["modern:country:usa"] = c
			},
			wantMatch: "life_expectancy",
		},
		{
			name: "country_inf_init_inflation",
			mutate: func(b *LoadedBundle) {
				c := b.Countries["modern:country:usa"]
				c.InitInflation = math.Inf(1)
				b.Countries["modern:country:usa"] = c
			},
			wantMatch: "init_inflation",
		},
		{
			name: "country_invalid_tz_offset",
			mutate: func(b *LoadedBundle) {
				c := b.Countries["modern:country:usa"]
				c.TZOffset = 99
				b.Countries["modern:country:usa"] = c
			},
			wantMatch: "tz_offset",
		},
		{
			name: "city_inf_col_mult",
			mutate: func(b *LoadedBundle) {
				ci := b.Cities["modern:city:nyc"]
				ci.CostOfLivingMult = math.Inf(1)
				b.Cities["modern:city:nyc"] = ci
			},
			wantMatch: "wage/col out of domain",
		},
		{
			name: "city_nan_sector_bonus",
			mutate: func(b *LoadedBundle) {
				ci := b.Cities["modern:city:nyc"]
				ci.SectorBonuses = map[string]float64{"tech": math.NaN()}
				b.Cities["modern:city:nyc"] = ci
			},
			wantMatch: "sector_bonuses",
		},
		{
			name: "bilateral_out_of_range_strength",
			mutate: func(b *LoadedBundle) {
				b.Bilateral = append([]BilateralDef(nil), b.Bilateral...)
				b.Bilateral[0].Strength = 4.5
			},
			wantMatch: "strength",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cloned := base.Clone()
			tc.mutate(cloned)
			cloned.populateListCaches()
			err := Check(cloned)
			if err == nil {
				t.Fatalf("expected Check() error matching %q, got nil", tc.wantMatch)
			}
			if !strings.Contains(err.Error(), tc.wantMatch) {
				t.Fatalf("expected Check() error containing %q, got: %v", tc.wantMatch, err)
			}
		})
	}
}

func TestV400HostileDiskPackRejectedByCheck(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	packDir := filepath.Join(dir, "hostile-bounds")
	if err := os.MkdirAll(filepath.Join(packDir, "locale"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	files := map[string]string{
		"pack.yaml": `id: hostile-bounds
version: "1.0.0"
kind: mod
depends_on:
  - core
  - modern-2026
`,
		"sectors.yaml": `sectors:
  - id: hostile_sec
    name_key: "hostile.sector.sec"
    base_price_usd: 9000000000000000000
    dividend_yield: 0.02
    rate_sensitivity: 1.0
    inflation_passthrough: 0.5
    beta: 1.0
    volatility: -5.0
    market_depth_usd: 1000000
`,
		"locale/en.yaml": `strings:
  hostile.sector.sec:
    text: "Hostile"
`,
		"locale/ru.yaml": `strings:
  hostile.sector.sec:
    text: "Враждебный"
`,
	}
	for rel, content := range files {
		if err := os.WriteFile(filepath.Join(packDir, rel), []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	b, err := LoadLayered(LoadOptions{PackDirs: []string{dir}})
	if err != nil {
		t.Fatalf("LoadLayered: %v", err)
	}
	checkErr := Check(b)
	if checkErr == nil {
		t.Fatal("expected Check() to reject hostile disk pack with extreme price and negative volatility")
	}
	if !strings.Contains(checkErr.Error(), "price/depth out of domain") || !strings.Contains(checkErr.Error(), "volatility") {
		t.Fatalf("expected both price/depth and volatility errors, got: %v", checkErr)
	}
}
