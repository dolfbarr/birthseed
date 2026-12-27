package packs

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

const (
	MaxTabShortCells     = 9
	MaxHUDLabelCells     = 8
	MaxFacultyShortCells = 16
	MaxNatDegShortCells  = 18

	// Numeric domain ceilings for untrusted/mod packs (QA-37).
	maxSectorBasePriceUSD   kernel.Amount = 1_000_000_000_000     // $10B per share (minor units)
	maxSectorMarketDepthUSD kernel.Amount = 1_000_000_000_000_000 // $10T (minor units)
	maxMoneyDomainUSD       kernel.Amount = 1_000_000_000_000_000 // $10T (minor units)
	maxCareerWageMult       float64       = 50.0
	maxCareerBandwidthCost  int           = 100
	maxCareerRung           int           = 20
	maxCareerMinAge         int           = 120
	maxCountryAnnualBirths  int64         = 1_000_000_000
	maxCityPopulation       int64         = 500_000_000
)

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func checkFloatRange(errs *[]string, scope, field string, v, lo, hi float64) {
	if !isFinite(v) || v < lo || v > hi {
		*errs = append(*errs, fmt.Sprintf("%s %s (%v) must be finite and within [%v, %v]", scope, field, v, lo, hi))
	}
}

// Check runs hardened static validation across gameplay defs, cross-references,
// economic bounds, locale key/placeholder/plural parity, and terminal cell-width budgets.
func Check(b *LoadedBundle) error {
	return CheckWithOptions(b, CheckOptions{})
}

// CheckWithOptions runs Tier 1 (Universal) plus optional Tier 2 (Modern-2026 Strict) validation.
func CheckWithOptions(b *LoadedBundle, opts CheckOptions) error {
	diags := CheckDiagnostics(b, opts)
	if len(diags) > 0 {
		msgs := make([]string, 0, len(diags))
		for _, d := range diags {
			msgs = append(msgs, d.Message)
		}
		return fmt.Errorf("packcheck failed (%d issue(s)):\n- %s", len(msgs), strings.Join(msgs, "\n- "))
	}
	return nil
}

// CheckDiagnostics executes tiered validation and returns structured diagnostics suitable for --json output.
func CheckDiagnostics(b *LoadedBundle, opts CheckOptions) []CheckDiagnostic {
	if b == nil {
		return []CheckDiagnostic{{Severity: "error", Code: "BUNDLE_NIL", Message: "packcheck: bundle is nil"}}
	}
	var errs []string
	strictModern := b.HasPack("modern-2026") || opts.StrictSync || opts.StrictI18n
	reqLangs := requiredCheckLanguages(b, strictModern)

	if b.Calendar.TicksPerYear <= 0 {
		errs = append(errs, fmt.Sprintf("calendar ticks_per_year must be > 0, got %d", b.Calendar.TicksPerYear))
	}

	statIDs := make([]kernel.StatID, 0, len(b.Stats))
	for id := range b.Stats {
		statIDs = append(statIDs, id)
	}
	slices.Sort(statIDs)
	for _, id := range statIDs {
		s := b.Stats[id]
		if s.HasBounds {
			if s.Min > s.Max {
				errs = append(errs, fmt.Sprintf("stat %q min (%v) > max (%v)", id, s.Min, s.Max))
			}
			if s.Default < s.Min || s.Default > s.Max {
				errs = append(errs, fmt.Sprintf("stat %q default (%v) out of bounds [%v, %v]", id, s.Default, s.Min, s.Max))
			}
		}
	}

	for _, r := range b.ResourceList() {
		if !isFinite(r.BaseFX) || r.BaseFX <= 0 || r.BaseFX > 1e12 {
			errs = append(errs, fmt.Sprintf("resource %q base_fx must be > 0 and finite (<= 1e12), got %v", r.ID, r.BaseFX))
		}
		if r.Symbol == "" {
			errs = append(errs, fmt.Sprintf("resource %q missing symbol", r.ID))
		}
	}
	if len(b.Countries) > 0 || b.ReserveCurrency != "" {
		resCur := b.EffectiveReserveCurrency()
		if resDef, ok := b.Resources[resCur]; !ok {
			errs = append(errs, fmt.Sprintf("reserve_currency %q not found in resources", resCur))
		} else if resDef.BaseFX != 1.0 {
			errs = append(errs, fmt.Sprintf("reserve_currency %q must have base_fx=1.0 (got %v)", resCur, resDef.BaseFX))
		}
	}

	itemIDs := make([]string, 0, len(b.Items))
	for id := range b.Items {
		itemIDs = append(itemIDs, id)
	}
	slices.Sort(itemIDs)
	for _, id := range itemIDs {
		errs = append(errs, checkItemDef(id, b.Items[id], b, reqLangs)...)
	}
	errs = append(errs, checkItemSlotCollisions(itemIDs, b)...)

	errs = append(errs, checkGeographyAndSectors(b, reqLangs)...)
	errs = append(errs, checkMNCs(b, reqLangs)...)
	errs = append(errs, checkScenariosWithLangs(b, reqLangs)...)
	errs = append(errs, checkRitualsAndCollections(b, reqLangs)...)
	if strictModern || b.WorldEarth != nil || b.Religions != nil || b.TuitionTiers != nil || b.Names != nil || b.Heritage != nil {
		errs = append(errs, checkWorldTables(b)...)
	}
	errs = append(errs, checkFaculties(b, reqLangs)...)
	errs = append(errs, checkCareersAndStorylets(b, reqLangs)...)
	errs = append(errs, checkLocalesTiered(b.Catalog, strictModern)...)
	if strictModern && b.Catalog != nil && b.Catalog.HasKey("en", "modern.pet.species.dog") {
		for _, sp := range modern.AllPetSpecies() {
			if !modern.IsValidPetSpecies(sp) {
				errs = append(errs, fmt.Sprintf("canonical pet species %q failed IsValidPetSpecies", sp))
			}
			errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "pet_species", sp, "modern.pet.species."+sp)...)
		}
		for _, disc := range modern.AllHobbyDisciplines() {
			spec, ok := modern.HobbySpecFor(disc)
			if !ok {
				errs = append(errs, fmt.Sprintf("canonical hobby %q missing spec", disc))
				continue
			}
			errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "hobby_discipline", disc, "modern.hobby.discipline."+disc)...)
			errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "hobby_domain", spec.Domain, "modern.hobby.domain."+spec.Domain)...)
		}
	}

	out := make([]CheckDiagnostic, 0, len(errs))
	for _, msg := range errs {
		out = append(out, CheckDiagnostic{
			Severity: "error",
			Code:     "PACKCHECK_ERROR",
			Message:  msg,
		})
	}
	return out
}

func requiredCheckLanguages(b *LoadedBundle, strictModern bool) []string {
	if strictModern {
		return []string{"en", "ru"}
	}
	if b != nil && b.Catalog != nil {
		hasEN := len(b.Catalog.Bundles["en"]) > 0
		hasRU := len(b.Catalog.Bundles["ru"]) > 0
		if hasEN && hasRU {
			return []string{"en", "ru"}
		}
		if hasEN {
			return []string{"en"}
		}
		langs := b.Languages()
		if len(langs) > 0 {
			return langs
		}
	}
	return []string{"en", "ru"}
}

func checkItemDef(id string, it kernel.ItemDef, b *LoadedBundle, reqLangs []string) []string {
	var errs []string
	if it.BasePrice < 0 || it.UpkeepPerMonth < 0 {
		errs = append(errs, fmt.Sprintf("item %q has negative price/upkeep", id))
	}
	if it.Liquidity < 0 || it.Liquidity > 1 {
		errs = append(errs, fmt.Sprintf("item %q liquidity (%v) out of [0,1]", id, it.Liquidity))
	}
	if it.DepreciationPerMonth < 0 || it.DepreciationPerMonth > 0.5 {
		errs = append(errs, fmt.Sprintf("item %q depreciation_per_month (%v) out of [0,0.5]", id, it.DepreciationPerMonth))
	}
	if it.AppreciationPerMonth < 0 || it.AppreciationPerMonth > 0.05 {
		errs = append(errs, fmt.Sprintf("item %q appreciation_per_month (%v) out of [0,0.05]", id, it.AppreciationPerMonth))
	}
	if it.AppreciationPerMonth > 0 && it.DepreciationPerMonth > 0 {
		errs = append(errs, fmt.Sprintf("item %q cannot set both appreciation_per_month and depreciation_per_month", id))
	}
	if it.NameKey != "" {
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "item", id, it.NameKey)...)
	}
	for _, m := range it.GrantedModifiers {
		if _, ok := b.Stats[m.Stat]; !ok {
			errs = append(errs, fmt.Sprintf("item %q modifier references unknown stat %q", id, m.Stat))
		}
	}
	if it.RequiredMinAge < 0 {
		errs = append(errs, fmt.Sprintf("item %q required_min_age (%d) must be >= 0", id, it.RequiredMinAge))
	}
	if it.MaxAge < 0 || (it.MaxAge > 0 && it.MaxAge < it.EffectiveMinAge()) {
		errs = append(errs, fmt.Sprintf("item %q max_age (%d) must be 0 or >= min_age (%d)", id, it.MaxAge, it.EffectiveMinAge()))
	}
	if it.ExamBaseOdds < 0 || it.ExamBaseOdds > 1 {
		errs = append(errs, fmt.Sprintf("item %q exam_base_odds (%v) out of [0,1]", id, it.ExamBaseOdds))
	}
	switch it.Surface {
	case "", kernel.SurfaceStore, kernel.SurfaceCredential, kernel.SurfaceSubscription:
	default:
		errs = append(errs, fmt.Sprintf("item %q has invalid surface %q", id, it.Surface))
	}
	switch it.PricingModel {
	case "", kernel.PricingGlobalHardware, kernel.PricingLocalPPP, kernel.PricingExamFee, kernel.PricingRegionalIndexed, kernel.PricingAssetTier:
	default:
		errs = append(errs, fmt.Sprintf("item %q has invalid pricing_model %q", id, it.PricingModel))
	}
	switch it.ExamFeeScope {
	case "", "domestic", "global":
	default:
		errs = append(errs, fmt.Sprintf("item %q has invalid exam_fee_scope %q", id, it.ExamFeeScope))
	}
	switch it.Surface {
	case kernel.SurfaceStore:
		if it.StoreAisle == "" {
			errs = append(errs, fmt.Sprintf("store item %q missing store_aisle", id))
		}
		if it.Slot == "" {
			errs = append(errs, fmt.Sprintf("store item %q missing slot", id))
		}
		for _, m := range it.GrantedModifiers {
			if m.Stat == "core:stat:education" && m.Value > 0 {
				errs = append(errs, fmt.Sprintf("store item %q forbids positive education modifier", id))
			}
			if m.Stat == "modern:stat:efficiency" && m.Value > 0 {
				errs = append(errs, fmt.Sprintf("store item %q forbids positive efficiency modifier", id))
			}
			if m.Stat == "core:stat:stress" && m.Value < 0 {
				errs = append(errs, fmt.Sprintf("store item %q forbids unconditional negative stress modifier", id))
			}
		}
	case kernel.SurfaceCredential:
		if it.Liquidity != 0 || it.UpkeepPerMonth != 0 {
			errs = append(errs, fmt.Sprintf("credential item %q must have zero liquidity and upkeep_per_month", id))
		}
		for _, m := range it.GrantedModifiers {
			if m.Stat == "core:stat:education" && m.Value > 0 {
				errs = append(errs, fmt.Sprintf("credential item %q forbids permanent positive education modifier", id))
			}
		}
	case kernel.SurfaceSubscription:
		if it.BasePrice != 0 || it.UpkeepPerMonth <= 0 || it.Liquidity != 0 {
			errs = append(errs, fmt.Sprintf("subscription item %q must have base_price=0, upkeep_per_month>0, liquidity=0", id))
		}
	}
	for _, deg := range it.RequiredDegrees {
		if _, ok := modern.DegreeSpecFor(deg); !ok {
			errs = append(errs, fmt.Sprintf("item %q references unknown required_degree %q", id, deg))
		}
	}
	if len(b.Faculties) > 0 {
		for _, maj := range it.RequiredMajors {
			if _, ok := b.Faculties[maj]; !ok {
				errs = append(errs, fmt.Sprintf("item %q references unknown required_major %q", id, maj))
			}
		}
	}
	if len(b.Sectors) > 0 {
		for _, sec := range it.RequiredSectors {
			if _, ok := b.Sectors[sec]; !ok {
				errs = append(errs, fmt.Sprintf("item %q references unknown required_sector %q", id, sec))
			}
		}
	}
	return errs
}

func checkItemSlotCollisions(itemIDs []string, b *LoadedBundle) []string {
	var errs []string
	bySlot := make(map[string][]string)
	for _, id := range itemIDs {
		it := b.Items[id]
		if it.Slot == "" {
			continue
		}
		bySlot[it.Slot] = append(bySlot[it.Slot], id)
	}
	slots := make([]string, 0, len(bySlot))
	for s := range bySlot {
		slots = append(slots, s)
	}
	slices.Sort(slots)
	for _, slot := range slots {
		ids := bySlot[slot]
		if len(ids) < 2 {
			continue
		}
		for i := 0; i < len(ids); i++ {
			a := b.Items[ids[i]]
			for j := i + 1; j < len(ids); j++ {
				c := b.Items[ids[j]]
				if len(a.Effects.HobbyDomains) == 0 && len(c.Effects.HobbyDomains) == 0 {
					continue
				}
				lo, hi := a, c
				if c.BasePrice < a.BasePrice {
					lo, hi = c, a
				}
				subset := true
				for _, dom := range lo.Effects.HobbyDomains {
					if !slices.Contains(hi.Effects.HobbyDomains, dom) {
						subset = false
						break
					}
				}
				equalPriceConflict := a.BasePrice == c.BasePrice && len(lo.Effects.HobbyDomains) != len(hi.Effects.HobbyDomains)
				if !subset || equalPriceConflict {
					errs = append(errs, fmt.Sprintf("items %q and %q share slot %q with conflicting hobby_domains (%v vs %v)", ids[i], ids[j], slot, a.Effects.HobbyDomains, c.Effects.HobbyDomains))
				}
			}
		}
	}
	return errs
}

func checkGeographyAndSectors(b *LoadedBundle, reqLangs []string) []string {
	var errs []string
	bounds := b.RulesetDef.EffectiveValidationBounds()
	for _, c := range b.CountryList() {
		scope := fmt.Sprintf("country %q", c.ID)
		if _, ok := b.Resources[c.Currency]; !ok {
			errs = append(errs, fmt.Sprintf("country %q references unknown currency %q", c.ID, c.Currency))
		}
		if !isFinite(c.IncomeGini) || c.IncomeGini < bounds.IncomeGiniMin || c.IncomeGini > bounds.IncomeGiniMax {
			errs = append(errs, fmt.Sprintf("country %q income_gini %v out of [%.2f, %.2f]", c.ID, c.IncomeGini, bounds.IncomeGiniMin, bounds.IncomeGiniMax))
		}
		if !isFinite(c.WealthGini) || c.WealthGini < bounds.WealthGiniMin || c.WealthGini > bounds.WealthGiniMax {
			errs = append(errs, fmt.Sprintf("country %q wealth_gini %v out of [%.2f, %.2f]", c.ID, c.WealthGini, bounds.WealthGiniMin, bounds.WealthGiniMax))
		}
		if c.AnnualBirths <= 0 || c.AnnualBirths > maxCountryAnnualBirths {
			errs = append(errs, fmt.Sprintf("country %q annual_births (%d) must be within (0, %d]", c.ID, c.AnnualBirths, maxCountryAnnualBirths))
		}
		if !isFinite(c.LifeExpectancy) || c.LifeExpectancy < bounds.LifeExpectancyMin || c.LifeExpectancy > bounds.LifeExpectancyMax {
			errs = append(errs, fmt.Sprintf("country %q life_expectancy %v out of [%.0f, %.0f]", c.ID, c.LifeExpectancy, bounds.LifeExpectancyMin, bounds.LifeExpectancyMax))
		}
		checkFloatRange(&errs, scope, "potential_gdp", c.PotentialGDP, -0.20, 0.30)
		checkFloatRange(&errs, scope, "target_inflation", c.TargetInflation, -0.10, 1.00)
		checkFloatRange(&errs, scope, "natural_unemp", c.NaturalUnemp, 0.0, 0.80)
		checkFloatRange(&errs, scope, "neutral_rate", c.NeutralRate, -0.10, 1.00)
		checkFloatRange(&errs, scope, "init_gdp", c.InitGDP, -0.50, 0.50)
		checkFloatRange(&errs, scope, "init_inflation", c.InitInflation, -0.20, 5.00)
		checkFloatRange(&errs, scope, "init_policy_rate", c.InitPolicyRate, -0.10, 5.00)
		checkFloatRange(&errs, scope, "init_unemployment", c.InitUnemployment, 0.0, 0.90)
		checkFloatRange(&errs, scope, "init_stability", c.InitStability, 0.0, 100.0)
		checkFloatRange(&errs, scope, "income_tax_rate", c.IncomeTaxRate, 0.0, 0.95)
		checkFloatRange(&errs, scope, "cap_gains_tax_rate", c.CapGainsTaxRate, 0.0, 0.95)
		checkFloatRange(&errs, scope, "inheritance_tax_rate", c.InheritanceTaxRate, 0.0, 0.95)
		if c.ExitTaxThreshold < 0 || c.ExitTaxThreshold > maxMoneyDomainUSD {
			errs = append(errs, fmt.Sprintf("country %q exit_tax_threshold (%d) out of [0, %d]", c.ID, c.ExitTaxThreshold, maxMoneyDomainUSD))
		}
		if c.TZOffset < -12 || c.TZOffset > 14 {
			errs = append(errs, fmt.Sprintf("country %q tz_offset (%d) out of [-12, 14]", c.ID, c.TZOffset))
		}
		checkFloatRange(&errs, scope, "primary_enroll_rate", c.PrimaryEnrollRate, 0.0, 1.0)
		checkFloatRange(&errs, scope, "secondary_enroll_rate", c.SecondaryEnrollRate, 0.0, 1.0)
		checkFloatRange(&errs, scope, "tertiary_enroll_rate", c.TertiaryEnrollRate, 0.0, 1.0)
		checkFloatRange(&errs, scope, "child_labour_rate", c.ChildLabourRate, 0.0, 1.0)
		checkFloatRange(&errs, scope, "healthcare_oop_share", c.HealthcareOOPShare, 0.0, 1.0)
		checkFloatRange(&errs, scope, "tobacco_prev", c.TobaccoPrev, 0.0, 1.0)
		checkFloatRange(&errs, scope, "aud_prev", c.AUDPrev, 0.0, 1.0)
		checkFloatRange(&errs, scope, "gdp_per_capita_usd", c.GDPPerCapitaUSD, 0.0, 10_000_000.0)
		if !isFinite(c.WealthParetoAlpha) || (c.WealthParetoAlpha != 0 && (c.WealthParetoAlpha <= 1.0 || c.WealthParetoAlpha > 10.0)) {
			errs = append(errs, fmt.Sprintf("country %q wealth_pareto_alpha (%v) must be 0 or finite within (1.0, 10.0]", c.ID, c.WealthParetoAlpha))
		}
		if !isFinite(c.IllnessRiskMult) || (c.IllnessRiskMult != 0 && (c.IllnessRiskMult <= 0.0 || c.IllnessRiskMult > 20.0)) {
			errs = append(errs, fmt.Sprintf("country %q illness_risk_mult (%v) must be 0 or finite within (0, 20.0]", c.ID, c.IllnessRiskMult))
		}
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "country", c.ID, c.NameKey)...)
	}
	for _, ci := range b.CityList() {
		scope := fmt.Sprintf("city %q", ci.ID)
		if _, ok := b.Countries[ci.CountryID]; !ok {
			errs = append(errs, fmt.Sprintf("city %q references unknown country %q", ci.ID, ci.CountryID))
		}
		if ci.Population < 0 || ci.Population > maxCityPopulation {
			errs = append(errs, fmt.Sprintf("city %q population (%d) out of [0, %d]", ci.ID, ci.Population, maxCityPopulation))
		}
		if ci.MedianFormalWage <= 0 || ci.MedianFormalWage > maxMoneyDomainUSD || !isFinite(ci.CostOfLivingMult) || ci.CostOfLivingMult <= 0 || ci.CostOfLivingMult > 50.0 {
			errs = append(errs, fmt.Sprintf("city %q wage/col out of domain (wage=%d, col=%v)", ci.ID, ci.MedianFormalWage, ci.CostOfLivingMult))
		}
		checkFloatRange(&errs, scope, "property_index", ci.PropertyIndex, 0.0, 100.0)
		checkFloatRange(&errs, scope, "rent_index", ci.RentIndex, 0.0, 100.0)
		if ci.MonthlyDepthUSD < 0 || ci.MonthlyDepthUSD > maxMoneyDomainUSD {
			errs = append(errs, fmt.Sprintf("city %q monthly_depth_usd (%d) out of [0, %d]", ci.ID, ci.MonthlyDepthUSD, maxMoneyDomainUSD))
		}
		if len(ci.SectorBonuses) > 0 {
			bonusKeys := make([]string, 0, len(ci.SectorBonuses))
			for secID := range ci.SectorBonuses {
				bonusKeys = append(bonusKeys, secID)
			}
			slices.Sort(bonusKeys)
			for _, secID := range bonusKeys {
				checkFloatRange(&errs, scope, "sector_bonuses["+secID+"]", ci.SectorBonuses[secID], -1.0, 5.0)
			}
		}
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "city", ci.ID, ci.NameKey)...)
	}
	for _, bi := range b.Bilateral {
		if _, ok := b.Countries[bi.From]; !ok {
			errs = append(errs, fmt.Sprintf("bilateral from unknown country %q", bi.From))
		}
		if _, ok := b.Countries[bi.To]; !ok {
			errs = append(errs, fmt.Sprintf("bilateral to unknown country %q", bi.To))
		}
		checkFloatRange(&errs, fmt.Sprintf("bilateral %q->%q", bi.From, bi.To), "strength", bi.Strength, -1.0, 1.0)
	}
	for _, sec := range b.SectorList() {
		scope := fmt.Sprintf("sector %q", sec.ID)
		if sec.BasePriceUSD <= 0 || sec.BasePriceUSD > maxSectorBasePriceUSD || sec.MarketDepthUSD <= 0 || sec.MarketDepthUSD > maxSectorMarketDepthUSD {
			errs = append(errs, fmt.Sprintf("sector %q price/depth out of domain (price=%d, depth=%d)", sec.ID, sec.BasePriceUSD, sec.MarketDepthUSD))
		}
		checkFloatRange(&errs, scope, "dividend_yield", sec.DividendYield, 0.0, 0.50)
		checkFloatRange(&errs, scope, "rate_sensitivity", sec.RateSensitivity, -10.0, 10.0)
		checkFloatRange(&errs, scope, "inflation_passthrough", sec.InflationPassthrough, -2.0, 3.0)
		checkFloatRange(&errs, scope, "beta", sec.Beta, -5.0, 5.0)
		checkFloatRange(&errs, scope, "volatility", sec.Volatility, 0.0, 2.0)
		if len(sec.IOInputs) > 0 {
			colSum := 0.0
			inKeys := make([]string, 0, len(sec.IOInputs))
			for inSec := range sec.IOInputs {
				inKeys = append(inKeys, inSec)
			}
			slices.Sort(inKeys)
			for _, inSec := range inKeys {
				w := sec.IOInputs[inSec]
				if _, ok := b.Sectors[inSec]; !ok {
					errs = append(errs, fmt.Sprintf("sector %q io_inputs references unknown sector %q", sec.ID, inSec))
				}
				if !isFinite(w) || w < 0 || w >= 0.65 {
					errs = append(errs, fmt.Sprintf("sector %q io_inputs[%q]=%v out of [0, 0.65)", sec.ID, inSec, w))
				}
				if isFinite(w) {
					colSum += w
				}
			}
			if !isFinite(colSum) || colSum > 0.65 {
				errs = append(errs, fmt.Sprintf("sector %q Leontief IO column sum %.3f exceeds spectral radius ceiling 0.65", sec.ID, colSum))
			}
		}
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "sector", sec.ID, sec.NameKey)...)
	}
	return errs
}

func checkMNCs(b *LoadedBundle, reqLangs []string) []string {
	var errs []string
	seenLegacy := make(map[string]string)
	for _, m := range b.MNCList() {
		if strings.TrimSpace(m.ID) == "" {
			errs = append(errs, "mnc entry has empty id")
		}
		for _, legacyID := range m.LegacyIDs {
			lid := strings.TrimSpace(legacyID)
			if lid == "" || !strings.HasPrefix(lid, "mnc:") {
				errs = append(errs, fmt.Sprintf("mnc %q has invalid legacy_id %q", m.ID, legacyID))
				continue
			}
			if _, activeConflict := b.MNCs[lid]; activeConflict {
				errs = append(errs, fmt.Sprintf("mnc %q legacy_id %q collides with active mnc id", m.ID, lid))
			}
			if prev, dup := seenLegacy[lid]; dup {
				errs = append(errs, fmt.Sprintf("mnc %q duplicates legacy_id %q already claimed by %q", m.ID, lid, prev))
			}
			seenLegacy[lid] = m.ID
		}
		if _, ok := b.Sectors[m.SectorID]; !ok {
			errs = append(errs, fmt.Sprintf("mnc %q references unknown sector_id %q", m.ID, m.SectorID))
		}
		if strings.TrimSpace(m.HQISO3) == "" || len(m.FootprintISO3s) == 0 {
			errs = append(errs, fmt.Sprintf("mnc %q missing hq_iso3 or footprint_iso3s", m.ID))
		}
		for _, cID := range m.FootprintCities {
			if strings.HasPrefix(cID, "world:city:") {
				slug := strings.TrimPrefix(cID, "world:city:")
				if len(slug) < 5 || !strings.Contains(slug, "_") {
					errs = append(errs, fmt.Sprintf("mnc %q has malformed footprint_city %q", m.ID, cID))
				}
				continue
			}
			if _, ok := b.Cities[cID]; !ok {
				errs = append(errs, fmt.Sprintf("mnc %q references unknown footprint_city %q", m.ID, cID))
			}
		}
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "mnc", m.ID, m.NameKey)...)
	}
	return errs
}

func checkFaculties(b *LoadedBundle, reqLangs []string) []string {
	var errs []string
	for _, f := range b.FacultyList() {
		if f.ID == "" || f.ISCEDFCode == "" {
			errs = append(errs, fmt.Sprintf("faculty %q missing id or isced_f_code", f.ID))
		}
		if f.PackTier != "core" && f.PackTier != "expanded" {
			errs = append(errs, fmt.Sprintf("faculty %q invalid pack_tier %q", f.ID, f.PackTier))
		}
		if f.DurationMult <= 0 || f.TuitionMult <= 0 {
			errs = append(errs, fmt.Sprintf("faculty %q duration_mult/tuition_mult must be > 0", f.ID))
		}
		if len(f.AllowedTiers) == 0 {
			errs = append(errs, fmt.Sprintf("faculty %q must specify at least one allowed_tier", f.ID))
		}
		for _, t := range f.AllowedTiers {
			if _, ok := modern.DegreeSpecFor(t); !ok {
				errs = append(errs, fmt.Sprintf("faculty %q references unknown allowed_tier %q", f.ID, t))
			}
		}
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "faculty", f.ID, f.NameKey)...)
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "faculty_short", f.ID, f.ShortKey)...)
		for _, sp := range f.Specializations {
			if sp.ID == "" {
				errs = append(errs, fmt.Sprintf("faculty %q has specialization with empty id", f.ID))
			}
			errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "specialization", f.ID+"."+sp.ID, sp.NameKey)...)
		}
	}
	if len(b.Faculties) > 0 && len(b.Careers) > 0 {
		referencedFacs := make(map[string]bool, len(b.Faculties))
		referencedSpecs := make(map[string]bool)
		for _, c := range b.CareerList() {
			for _, maj := range c.RequiredMajors {
				referencedFacs[maj] = true
			}
			for _, sp := range c.PreferredSpecs {
				referencedSpecs[sp] = true
			}
		}
		for _, f := range b.FacultyList() {
			if !referencedFacs[f.ID] {
				errs = append(errs, fmt.Sprintf("faculty %q is not referenced by any career required_majors", f.ID))
			}
			for _, sp := range f.Specializations {
				if sp.BonusTag == "" || sp.OddsBonus <= 0 {
					errs = append(errs, fmt.Sprintf("specialization %q.%q missing bonus_tag or positive odds_bonus", f.ID, sp.ID))
				}
				if !referencedSpecs[sp.ID] {
					errs = append(errs, fmt.Sprintf("specialization %q.%q is orphaned (0 career preferred_specs)", f.ID, sp.ID))
				}
			}
		}
	}
	return errs
}

func checkCareersAndStorylets(b *LoadedBundle, reqLangs []string) []string {
	var errs []string
	grantedItemTags := make(map[string]bool)
	for _, it := range b.Items {
		for _, tag := range it.GrantedTags {
			grantedItemTags[tag] = true
		}
	}
	consumedCredTags := make(map[string]bool)
	itemIDs := make([]string, 0, len(b.Items))
	for id := range b.Items {
		itemIDs = append(itemIDs, id)
	}
	slices.Sort(itemIDs)
	for _, id := range itemIDs {
		it := b.Items[id]
		for _, tag := range it.RequiredCredTags {
			consumedCredTags[tag] = true
			if len(b.Items) > 0 && !grantedItemTags[tag] {
				errs = append(errs, fmt.Sprintf("item %q requires cred_tag %q not granted by any item", id, tag))
			}
		}
	}
	for _, c := range b.CareerList() {
		if len(b.Sectors) > 0 {
			if _, ok := b.Sectors[c.SectorID]; !ok {
				errs = append(errs, fmt.Sprintf("career %q references unknown sector %q", c.ID, c.SectorID))
			}
		}
		if !isFinite(c.WageMult) || c.WageMult <= 0 || c.WageMult > maxCareerWageMult || c.BandwidthCost <= 0 || c.BandwidthCost > maxCareerBandwidthCost {
			errs = append(errs, fmt.Sprintf("career %q wage_mult/bandwidth_cost out of domain (wage_mult=%v, bandwidth_cost=%d)", c.ID, c.WageMult, c.BandwidthCost))
		}
		checkFloatRange(&errs, fmt.Sprintf("career %q", c.ID), "min_education", c.MinEducation, 0.0, 100.0)
		checkFloatRange(&errs, fmt.Sprintf("career %q", c.ID), "layoff_risk", c.LayoffRisk, 0.0, 1.0)
		if c.MinAge < 0 || c.MinAge > maxCareerMinAge {
			errs = append(errs, fmt.Sprintf("career %q min_age (%d) out of [0, %d]", c.ID, c.MinAge, maxCareerMinAge))
		}
		if c.Rung < 0 || c.Rung > maxCareerRung {
			errs = append(errs, fmt.Sprintf("career %q rung (%d) out of [0, %d]", c.ID, c.Rung, maxCareerRung))
		}
		switch c.RemoteTier {
		case modern.RemoteOnsite, modern.RemoteDomestic, modern.RemoteRegional, modern.RemoteGlobal:
		default:
			errs = append(errs, fmt.Sprintf("career %q has invalid remote_tier %q", c.ID, c.RemoteTier))
		}
		switch c.Branch {
		case "", modern.BranchCore, modern.BranchIC, modern.BranchManagement:
		default:
			errs = append(errs, fmt.Sprintf("career %q has invalid branch %q", c.ID, c.Branch))
		}
		if c.GradeKey != "" {
			errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "career_grade", c.ID, "modern.grade."+c.GradeKey)...)
		}
		if c.TrackID != "" && len(b.Faculties) > 0 {
			errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "career_track", c.ID, "modern.career_track."+c.TrackID)...)
		}
		if c.RequiredDegree != "" {
			if _, ok := modern.DegreeSpecFor(c.RequiredDegree); !ok {
				errs = append(errs, fmt.Sprintf("career %q references unknown required_degree %q", c.ID, c.RequiredDegree))
			}
		}
		if c.RequiredCredTag != "" {
			consumedCredTags[c.RequiredCredTag] = true
			if len(b.Items) > 0 && !grantedItemTags[c.RequiredCredTag] {
				errs = append(errs, fmt.Sprintf("career %q requires cred_tag %q not granted by any item", c.ID, c.RequiredCredTag))
			}
		}
		switch c.MajorGateMode {
		case "", modern.MajorGateHard, modern.MajorGateSoft:
		default:
			errs = append(errs, fmt.Sprintf("career %q has invalid major_gate_mode %q", c.ID, c.MajorGateMode))
		}
		if len(b.Faculties) > 0 {
			for _, maj := range c.RequiredMajors {
				if _, ok := b.Faculties[maj]; !ok {
					errs = append(errs, fmt.Sprintf("career %q references unknown required_major %q", c.ID, maj))
				}
			}
			for _, sp := range c.PreferredSpecs {
				foundSpec := false
				for _, fac := range b.Faculties {
					for _, fsp := range fac.Specializations {
						if fsp.ID == sp {
							foundSpec = true
							break
						}
					}
					if foundSpec {
						break
					}
				}
				if !foundSpec {
					errs = append(errs, fmt.Sprintf("career %q references unknown preferred_spec %q", c.ID, sp))
				}
			}
		}
		if c.NextCareerID != "" {
			if nxt, ok := b.Careers[c.NextCareerID]; !ok {
				errs = append(errs, fmt.Sprintf("career %q references unknown next_career_id %q", c.ID, c.NextCareerID))
			} else {
				if c.TrackID != "" && nxt.TrackID != "" && nxt.TrackID != c.TrackID {
					errs = append(errs, fmt.Sprintf("career %q next_career_id %q crosses track (%q -> %q)", c.ID, c.NextCareerID, c.TrackID, nxt.TrackID))
				}
				if c.Rung > 0 && nxt.Rung > 0 && nxt.Rung <= c.Rung {
					errs = append(errs, fmt.Sprintf("career %q next_career_id %q does not increase rung (%d -> %d)", c.ID, c.NextCareerID, c.Rung, nxt.Rung))
				}
			}
		}
		if c.NextICCareerID != "" || c.NextMgmtCareerID != "" {
			if c.NextICCareerID == "" || c.NextMgmtCareerID == "" {
				errs = append(errs, fmt.Sprintf("career %q must define both next_ic_career_id and next_mgmt_career_id", c.ID))
			}
			if c.NextICCareerID != "" {
				if nxt, ok := b.Careers[c.NextICCareerID]; !ok {
					errs = append(errs, fmt.Sprintf("career %q references unknown next_ic_career_id %q", c.ID, c.NextICCareerID))
				} else {
					if c.TrackID != "" && nxt.TrackID != "" && nxt.TrackID != c.TrackID {
						errs = append(errs, fmt.Sprintf("career %q next_ic_career_id %q crosses track (%q -> %q)", c.ID, c.NextICCareerID, c.TrackID, nxt.TrackID))
					}
					if c.Rung > 0 && nxt.Rung > 0 && nxt.Rung <= c.Rung {
						errs = append(errs, fmt.Sprintf("career %q next_ic_career_id %q does not increase rung (%d -> %d)", c.ID, c.NextICCareerID, c.Rung, nxt.Rung))
					}
					if nxt.Branch != modern.BranchIC {
						errs = append(errs, fmt.Sprintf("career %q next_ic_career_id %q targets non-ic branch %q", c.ID, c.NextICCareerID, nxt.Branch))
					}
				}
			}
			if c.NextMgmtCareerID != "" {
				if nxt, ok := b.Careers[c.NextMgmtCareerID]; !ok {
					errs = append(errs, fmt.Sprintf("career %q references unknown next_mgmt_career_id %q", c.ID, c.NextMgmtCareerID))
				} else {
					if c.TrackID != "" && nxt.TrackID != "" && nxt.TrackID != c.TrackID {
						errs = append(errs, fmt.Sprintf("career %q next_mgmt_career_id %q crosses track (%q -> %q)", c.ID, c.NextMgmtCareerID, c.TrackID, nxt.TrackID))
					}
					if c.Rung > 0 && nxt.Rung > 0 && nxt.Rung <= c.Rung {
						errs = append(errs, fmt.Sprintf("career %q next_mgmt_career_id %q does not increase rung (%d -> %d)", c.ID, c.NextMgmtCareerID, c.Rung, nxt.Rung))
					}
					if nxt.Branch != modern.BranchManagement {
						errs = append(errs, fmt.Sprintf("career %q next_mgmt_career_id %q targets non-management branch %q", c.ID, c.NextMgmtCareerID, nxt.Branch))
					}
				}
			}
		}
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "career", c.ID, c.NameKey)...)
	}
	if len(b.Items) > 0 && (len(b.Careers) > 0 || len(consumedCredTags) > 0) {
		for _, id := range itemIDs {
			it := b.Items[id]
			if !it.JurisdictionScoped || it.CivicPermit {
				continue
			}
			consumed := false
			for _, tag := range it.GrantedTags {
				if consumedCredTags[tag] {
					consumed = true
					break
				}
			}
			if !consumed {
				errs = append(errs, fmt.Sprintf("jurisdiction-scoped license %q granted_tags %v not consumed by any career or item required_cred_tag", id, it.GrantedTags))
			}
		}
	}
	for _, st := range b.StoryletList() {
		for _, tag := range st.RequiredTags {
			consumedCredTags[tag] = true
		}
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "storylet", st.ID, st.TitleKey)...)
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "storylet", st.ID, st.BodyKey)...)
		if st.MinAge < 0 || (st.MaxAge > 0 && st.MaxAge < st.MinAge) {
			errs = append(errs, fmt.Sprintf("storylet %q has invalid age range [%d, %d]", st.ID, st.MinAge, st.MaxAge))
		}
		if st.MinEducation < 0 || st.MinEducation > 100 || st.MaxEducation < 0 || st.MaxEducation > 100 || (st.MaxEducation > 0 && st.MaxEducation < st.MinEducation) {
			errs = append(errs, fmt.Sprintf("storylet %q has invalid education range [%v, %v]", st.ID, st.MinEducation, st.MaxEducation))
		}
		switch st.RequireMaritalStatus {
		case "", "single", "married":
		default:
			errs = append(errs, fmt.Sprintf("storylet %q has invalid require_marital_status %q", st.ID, st.RequireMaritalStatus))
		}
		for _, reg := range st.RequireRegions {
			if !b.RulesetDef.IsValidRegion(reg) {
				errs = append(errs, fmt.Sprintf("storylet %q has invalid require_region %q", st.ID, reg))
			}
		}
		tpy := int(b.Calendar.TicksPerYear)
		if tpy <= 0 {
			tpy = 12
		}
		for _, m := range st.RequireMonthIn {
			if m < 1 || m > tpy {
				errs = append(errs, fmt.Sprintf("storylet %q has invalid require_month_in %d (must be 1..%d)", st.ID, m, tpy))
			}
		}
		for _, sh := range st.RequireMacroShocks {
			switch sh {
			case modern.ShockEnergy, modern.ShockCreditCrisis, modern.ShockTradeWar,
				modern.ShockSovereignHaircut, modern.ShockHousingBoom, modern.ShockHousingBust:
			default:
				errs = append(errs, fmt.Sprintf("storylet %q has invalid require_macro_shock %q", st.ID, sh))
			}
		}
		for _, secID := range st.RequireSectorIDs {
			if _, ok := b.Sectors[secID]; !ok {
				errs = append(errs, fmt.Sprintf("storylet %q references unknown require_sector_id %q", st.ID, secID))
			}
		}
		for _, hm := range st.RequireHousingModes {
			switch hm {
			case modern.HousingParents, modern.HousingRoommates, modern.HousingRent,
				modern.HousingOwnedPrimary, modern.HousingEmergency:
			default:
				errs = append(errs, fmt.Sprintf("storylet %q has invalid require_housing_mode %q", st.ID, hm))
			}
		}
		if st.RequireActiveHobby != "" {
			if _, ok := modern.HobbySpecFor(st.RequireActiveHobby); !ok {
				errs = append(errs, fmt.Sprintf("storylet %q references unknown require_active_hobby %q", st.ID, st.RequireActiveHobby))
			}
		}
		if st.MinHobbySkill < 0 || st.MinHobbySkill > 100 {
			errs = append(errs, fmt.Sprintf("storylet %q has invalid min_hobby_skill %v", st.ID, st.MinHobbySkill))
		}
		if st.MinSyndicateRank < 0 || st.MinSyndicateRank > 5 {
			errs = append(errs, fmt.Sprintf("storylet %q has invalid min_syndicate_rank %d", st.ID, st.MinSyndicateRank))
		}
		if st.MinParentAge < 0 || st.MinPublications < 0 {
			errs = append(errs, fmt.Sprintf("storylet %q has negative min_parent_age (%d) or min_publications (%d)", st.ID, st.MinParentAge, st.MinPublications))
		}
		if st.TargetRole != "" && len(b.Careers) > 0 {
			if _, ok := b.Careers[st.TargetRole]; !ok {
				errs = append(errs, fmt.Sprintf("storylet %q references unknown target_role %q", st.ID, st.TargetRole))
			}
		}
		for _, reqItem := range st.RequiredOwnedItems {
			if len(b.Items) > 0 {
				if _, okItem := b.Items[reqItem]; !okItem && !grantedItemTags[reqItem] {
					errs = append(errs, fmt.Sprintf("storylet %q references unknown required_owned_items entry %q", st.ID, reqItem))
				}
			}
		}
		switch st.RequirePartnerStage {
		case "", "acquaintance", "dating", "exclusive", "cohabiting", "engaged", "married", "casual", "steady", "long_term_cohab":
		default:
			errs = append(errs, fmt.Sprintf("storylet %q has invalid require_partner_stage %q", st.ID, st.RequirePartnerStage))
		}
		for _, sk := range st.RequireSecretKinds {
			if !modern.IsValidSecretKind(sk) {
				errs = append(errs, fmt.Sprintf("storylet %q references invalid require_secret_kinds entry %q", st.ID, sk))
			}
		}
		if len(st.Choices) == 0 {
			errs = append(errs, fmt.Sprintf("storylet %q must define at least one choice", st.ID))
			continue
		}
		if st.Critical && (len(st.Choices) < 2 || len(st.Choices) > 5) {
			errs = append(errs, fmt.Sprintf("critical storylet %q must define 2-5 choices (got %d)", st.ID, len(st.Choices)))
		}
		hasSafeChoice := false
		for _, ch := range st.Choices {
			errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "storylet_choice", st.ID+"."+ch.ID, ch.LabelKey)...)
			if ch.TraitGrantChance < 0 || ch.TraitGrantChance > 1 {
				errs = append(errs, fmt.Sprintf("storylet %q choice %q trait_grant_chance (%v) out of [0,1]", st.ID, ch.ID, ch.TraitGrantChance))
			}
			if ch.TraitGrantChance > 0 && ch.GrantTrait == "" {
				errs = append(errs, fmt.Sprintf("storylet %q choice %q sets trait_grant_chance without grant_trait", st.ID, ch.ID))
			}
			if ch.GrantTrait != "" {
				errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "storylet_grant_trait", st.ID+"."+ch.ID, "modern.trait."+ch.GrantTrait)...)
			}
			if ch.BuyItemDefID != "" {
				if _, ok := b.Items[ch.BuyItemDefID]; !ok {
					errs = append(errs, fmt.Sprintf("storylet %q choice %q references unknown buy_item_def_id %q", st.ID, ch.ID, ch.BuyItemDefID))
				}
			}
			if ch.EnrollSubscriptionID != "" {
				if _, ok := b.Items[ch.EnrollSubscriptionID]; !ok {
					errs = append(errs, fmt.Sprintf("storylet %q choice %q references unknown enroll_subscription_id %q", st.ID, ch.ID, ch.EnrollSubscriptionID))
				}
			}
			if ch.StartHobbyDiscipline != "" {
				if _, ok := modern.HobbySpecFor(ch.StartHobbyDiscipline); !ok {
					errs = append(errs, fmt.Sprintf("storylet %q choice %q references unknown start_hobby_discipline %q", st.ID, ch.ID, ch.StartHobbyDiscipline))
				}
			}
			if ch.EmitReliefShock != "" {
				if _, ok := modern.ReliefShockForStoryletPreset(ch.EmitReliefShock); !ok {
					errs = append(errs, fmt.Sprintf("storylet %q choice %q references unknown emit_relief_shock preset %q", st.ID, ch.ID, ch.EmitReliefShock))
				} else {
					errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "storylet_relief", st.ID+"."+ch.ID, "modern.relief.story_"+ch.EmitReliefShock)...)
				}
			}
			if ch.SeedSecretKind != "" && !modern.IsValidSecretKind(ch.SeedSecretKind) {
				errs = append(errs, fmt.Sprintf("storylet %q choice %q references invalid seed_secret_kind %q", st.ID, ch.ID, ch.SeedSecretKind))
			}
			for _, tag := range ch.AddTags {
				if strings.TrimSpace(tag) == "" {
					errs = append(errs, fmt.Sprintf("storylet %q choice %q has empty add_tags entry", st.ID, ch.ID))
				}
			}
			for _, tag := range ch.RemoveTags {
				if strings.TrimSpace(tag) == "" {
					errs = append(errs, fmt.Sprintf("storylet %q choice %q has empty remove_tags entry", st.ID, ch.ID))
				}
			}
			if math.IsNaN(ch.CashDeltaWageMult) || math.IsInf(ch.CashDeltaWageMult, 0) || ch.CashDeltaWageMult < -100 || ch.CashDeltaWageMult > 100 {
				errs = append(errs, fmt.Sprintf("storylet %q choice %q cash_delta_wage_mult (%v) out of [-100,100]", st.ID, ch.ID, ch.CashDeltaWageMult))
			}
			if ch.ChainDelayTicks < 0 {
				errs = append(errs, fmt.Sprintf("storylet %q choice %q chain_delay_ticks (%d) must be >= 0", st.ID, ch.ID, ch.ChainDelayTicks))
			}
			if ch.ChainStoryletID != "" {
				if ch.ChainStoryletID == st.ID {
					errs = append(errs, fmt.Sprintf("storylet %q choice %q chain_storylet_id cannot self-loop", st.ID, ch.ID))
				} else if _, ok := b.Storylets[ch.ChainStoryletID]; !ok {
					errs = append(errs, fmt.Sprintf("storylet %q choice %q references unknown chain_storylet_id %q", st.ID, ch.ID, ch.ChainStoryletID))
				}
			}
			if ch.CostUSD <= 0 && ch.CashDeltaUSD >= 0 && ch.CashDeltaWageMult >= 0 && len(ch.BlocksCongenitalTraits) == 0 {
				hasSafeChoice = true
			}
		}
		if st.Critical && !hasSafeChoice {
			errs = append(errs, fmt.Sprintf("critical storylet %q lacks an unconditional free choice (soft-lock risk)", st.ID))
		}
	}
	// Detect zero-delay chain_storylet_id cycles across storylets.
	errs = append(errs, checkStoryletChainCycles(b)...)
	return errs
}

func checkStoryletChainCycles(b *LoadedBundle) []string {
	var errs []string
	// 0=unvisited, 1=visiting, 2=done
	state := make(map[string]int, len(b.Storylets))
	var dfs func(id string) bool
	dfs = func(id string) bool {
		state[id] = 1
		st, ok := b.Storylets[id]
		if ok {
			for _, ch := range st.Choices {
				if ch.ChainStoryletID != "" && ch.ChainDelayTicks == 0 {
					next := ch.ChainStoryletID
					if state[next] == 1 {
						errs = append(errs, fmt.Sprintf("storylet %q participates in zero-delay chain_storylet_id cycle via %q", id, next))
						return true
					}
					if state[next] == 0 && dfs(next) {
						return true
					}
				}
			}
		}
		state[id] = 2
		return false
	}
	for _, st := range b.StoryletList() {
		if state[st.ID] == 0 {
			dfs(st.ID)
		}
	}
	return errs
}

func checkLocaleKeyExistsLangs(cat *i18n.Catalog, langs []string, kind, id, key string) []string {
	var errs []string
	for _, lang := range langs {
		if !cat.HasKey(lang, key) {
			errs = append(errs, fmt.Sprintf("%s %q references missing %s locale key %q", kind, id, lang, key))
		}
	}
	return errs
}

func checkLocalesTiered(cat *i18n.Catalog, strictModern bool) []string {
	if cat == nil {
		return []string{"locale catalog is nil"}
	}
	var errs []string
	enKeys := cat.Keys("en")
	ruKeys := cat.Keys("ru")

	if strictModern || (len(enKeys) > 0 && len(ruKeys) > 0) {
		for _, k := range enKeys {
			if !cat.HasKey("ru", k) {
				errs = append(errs, fmt.Sprintf("locale key %q present in en but missing in ru", k))
			}
		}
		for _, k := range ruKeys {
			if !cat.HasKey("en", k) {
				errs = append(errs, fmt.Sprintf("locale key %q present in ru but missing in en", k))
			}
		}
	}

	for _, k := range enKeys {
		enEntry := cat.Bundles["en"][k]
		ruEntry, ok := cat.Bundles["ru"][k]
		if !ok {
			if enEntry.IsPlural() {
				errs = append(errs, checkPluralEntry("en", k, enEntry)...)
				for catName, txt := range enEntry.Forms {
					for _, ve := range i18n.ValidateTemplate("en", txt) {
						errs = append(errs, fmt.Sprintf("locale key %q en.%s template error: %s", k, catName, ve))
					}
				}
			} else {
				for _, ve := range i18n.ValidateTemplate("en", enEntry.Text) {
					errs = append(errs, fmt.Sprintf("locale key %q en template error: %s", k, ve))
				}
				errs = append(errs, checkWidthBudget("en", k, enEntry.Text)...)
			}
			continue
		}
		if enEntry.IsPlural() != ruEntry.IsPlural() {
			errs = append(errs, fmt.Sprintf("locale key %q plural mismatch between en and ru", k))
			continue
		}
		if enEntry.IsPlural() {
			errs = append(errs, checkPluralEntry("en", k, enEntry)...)
			errs = append(errs, checkPluralEntry("ru", k, ruEntry)...)
			enPH := i18n.Placeholders(enEntry.Forms[i18n.PluralOther])
			enVerbs := extractPrintfVerbs(enEntry.Forms[i18n.PluralOther])
			for catName, txt := range enEntry.Forms {
				for _, ve := range i18n.ValidateTemplate("en", txt) {
					errs = append(errs, fmt.Sprintf("locale key %q en.%s template error: %s", k, catName, ve))
				}
			}
			for catName, txt := range ruEntry.Forms {
				for _, ve := range i18n.ValidateTemplate("ru", txt) {
					errs = append(errs, fmt.Sprintf("locale key %q ru.%s template error: %s", k, catName, ve))
				}
				ruPH := i18n.Placeholders(txt)
				if !slices.Equal(enPH, ruPH) {
					errs = append(errs, fmt.Sprintf("locale key %q ru.%s placeholders %v != en %v", k, catName, ruPH, enPH))
				}
				ruVerbs := extractPrintfVerbs(txt)
				if !slices.Equal(enVerbs, ruVerbs) {
					errs = append(errs, fmt.Sprintf("locale key %q ru.%s printf verbs %v != en %v", k, catName, ruVerbs, enVerbs))
				}
				errs = append(errs, checkRUUntranslatedASCII(k+"."+string(catName), txt)...)
			}
		} else {
			for _, ve := range i18n.ValidateTemplate("en", enEntry.Text) {
				errs = append(errs, fmt.Sprintf("locale key %q en template error: %s", k, ve))
			}
			for _, ve := range i18n.ValidateTemplate("ru", ruEntry.Text) {
				errs = append(errs, fmt.Sprintf("locale key %q ru template error: %s", k, ve))
			}
			if ruEntry.Gender != "" && i18n.ParseGender(ruEntry.Gender) == i18n.GenderUnknown {
				errs = append(errs, fmt.Sprintf("locale key %q ru invalid gender %q", k, ruEntry.Gender))
			}
			if ruEntry.Prep != "" && ruEntry.Prep != "в" && ruEntry.Prep != "на" {
				errs = append(errs, fmt.Sprintf("locale key %q ru invalid prep %q", k, ruEntry.Prep))
			}
			for ck, cv := range ruEntry.Cases {
				if _, okC := i18n.ParseCase(ck); !okC {
					errs = append(errs, fmt.Sprintf("locale key %q ru invalid case override %q", k, ck))
				}
				errs = append(errs, checkRUUntranslatedASCII(k+".cases."+ck, cv)...)
			}
			enPH := i18n.Placeholders(enEntry.Text)
			ruPH := i18n.Placeholders(ruEntry.Text)
			if k != "core.bilingual" && !slices.Equal(enPH, ruPH) {
				errs = append(errs, fmt.Sprintf("locale key %q placeholders mismatch: en=%v ru=%v", k, enPH, ruPH))
			}
			enVerbs := extractPrintfVerbs(enEntry.Text)
			ruVerbs := extractPrintfVerbs(ruEntry.Text)
			if k != "core.bilingual" && !slices.Equal(enVerbs, ruVerbs) {
				errs = append(errs, fmt.Sprintf("locale key %q printf verbs mismatch: en=%v ru=%v", k, enVerbs, ruVerbs))
			}
			errs = append(errs, checkWidthBudget("en", k, enEntry.Text)...)
			errs = append(errs, checkWidthBudget("ru", k, ruEntry.Text)...)
			errs = append(errs, checkRUUntranslatedASCII(k, ruEntry.Text)...)
		}
	}

	// Validate additional community locale overlays (e.g. de, ja, fr, es) for templates, placeholders, and width budgets.
	extraLangs := make([]string, 0, len(cat.Bundles))
	for l := range cat.Bundles {
		if l != "en" && l != "ru" {
			extraLangs = append(extraLangs, l)
		}
	}
	slices.Sort(extraLangs)
	for _, lang := range extraLangs {
		for _, k := range cat.Keys(lang) {
			entry := cat.Bundles[lang][k]
			enEntry, hasEN := cat.Bundles["en"][k]
			if entry.IsPlural() {
				errs = append(errs, checkPluralEntry(lang, k, entry)...)
				var enPH []string
				if hasEN && enEntry.IsPlural() {
					enPH = i18n.Placeholders(enEntry.Forms[i18n.PluralOther])
				}
				for catName, txt := range entry.Forms {
					for _, ve := range i18n.ValidateTemplate(lang, txt) {
						errs = append(errs, fmt.Sprintf("locale key %q %s.%s template error: %s", k, lang, catName, ve))
					}
					if hasEN && enEntry.IsPlural() {
						ph := i18n.Placeholders(txt)
						if !slices.Equal(enPH, ph) {
							errs = append(errs, fmt.Sprintf("locale key %q %s.%s placeholders %v != en %v", k, lang, catName, ph, enPH))
						}
					}
				}
			} else {
				for _, ve := range i18n.ValidateTemplate(lang, entry.Text) {
					errs = append(errs, fmt.Sprintf("locale key %q %s template error: %s", k, lang, ve))
				}
				if hasEN && !enEntry.IsPlural() {
					enPH := i18n.Placeholders(enEntry.Text)
					ph := i18n.Placeholders(entry.Text)
					if !slices.Equal(enPH, ph) {
						errs = append(errs, fmt.Sprintf("locale key %q placeholders mismatch: en=%v %s=%v", k, enPH, lang, ph))
					}
				}
				errs = append(errs, checkWidthBudget(lang, k, entry.Text)...)
			}
		}
	}
	return errs
}

var allowedRULatinTokens = map[string]bool{
	"birthseed": true,
	"licenses":  true,
	"en":        true,
	"ru":        true,
	"ctrl":      true,
	"alt":       true,
	"shift":     true,
	"tab":       true,
	"esc":       true,
	"enter":     true,
	"space":     true,
	"pgup":      true,
	"pgdn":      true,
	"pgdown":    true,
	"home":      true,
	"end":       true,
	"f2":        true,
	"ok":        true,
	"vip":       true,
	"wpp":       true,
	"iso":       true,
	"iso3":      true,
	"config":    true,
	"yaml":      true,
	"usd":       true,
	"eur":       true,
	"gbp":       true,
	"jpy":       true,
	"rub":       true,
	"inr":       true,
	"pln":       true,
	"cad":       true,
	"aud":       true,
	"chf":       true,
	"cny":       true,
	"rmb":       true,
	"mnc":       true,
	"whv":       true,
	"ict":       true,
	"dnv":       true,
	"lgr":       true,
	"ip":        true,
	"ipo":       true,
	"etf":       true,
	"fx":        true,
	"cpi":       true,
	"gdp":       true,
	"ppp":       true,
	"ebitda":    true,
	"roi":       true,
	"vc":        true,
	"ai":        true,
	"it":        true,
	"saas":      true,
	"pr":        true,
	"hr":        true,
	"ceo":       true,
	"cto":       true,
	"cfo":       true,
	"vp":        true,
	"gm":        true,
	"mba":       true,
	"phd":       true,
	"md":        true,
	"jd":        true,
	"mbbs":      true,
	"ll":        true,
	"hnd":       true,
	"ba":        true,
	"bs":        true,
	"ma":        true,
	"ms":        true,
	"bl":        true,
	"atpl":      true,
	"cpa":       true,
	"llp":       true,
	"reit":      true,
	"ag":        true,
	"nd":        true,
	"cefr":      true,
	"stem":      true,
	"ects":      true,
	"kyc":       true,
	"aml":       true,
	"ngo":       true,
	"esg":       true,
	"eu":        true,
	"un":        true,
	"us":        true,
	"uk":        true,
	"ie":        true,
	"sim":       true,
	"iq":        true,
	"kpi":       true,
	"rsu":       true,
	"ux":        true,
	"esg/de":    true,
}

func checkRUUntranslatedASCII(key, text string) []string {
	if text == "" {
		return nil
	}
	var b strings.Builder
	inBrace := false
	for i := 0; i < len(text); i++ {
		if i+1 < len(text) && text[i] == '{' && text[i+1] == '{' {
			inBrace = true
			i++
			continue
		}
		if inBrace {
			if i+1 < len(text) && text[i] == '}' && text[i+1] == '}' {
				inBrace = false
				i++
			}
			b.WriteByte(' ')
			continue
		}
		b.WriteByte(text[i])
	}
	cleaned := b.String()
	var toks []string
	cur := strings.Builder{}
	flush := func() {
		if cur.Len() > 0 {
			tok := cur.String()
			cur.Reset()
			low := strings.ToLower(tok)
			if len([]rune(tok)) >= 2 && !allowedRULatinTokens[low] && !isAllowedCodeToken(tok) {
				toks = append(toks, tok)
			}
		}
	}
	for _, r := range cleaned {
		if unicode.Is(unicode.Latin, r) || (r >= '0' && r <= '9' && cur.Len() > 0 && cur.String() != "x") {
			cur.WriteRune(r)
		} else {
			if cur.Len() == 1 && cur.String() == "x" && r >= '0' && r <= '9' {
				cur.Reset()
				continue
			}
			flush()
		}
	}
	flush()
	if len(toks) > 0 {
		return []string{fmt.Sprintf("ru locale key %q contains untranslated Latin/English token(s) %v in %q", key, toks, text)}
	}
	return nil
}

func isAllowedCodeToken(tok string) bool {
	if len(tok) == 2 && (tok[0] == 'A' || tok[0] == 'B' || tok[0] == 'C' || tok[0] == 'Q' || tok[0] == 'L') && tok[1] >= '1' && tok[1] <= '9' {
		return true
	}
	if len(tok) == 3 && (strings.ToUpper(tok) == tok) {
		// Allow ISO3 country codes (USA, DEU, JPN, etc.) only if all caps and 3 letters? No: VET, LDR, IUD, IVF could slip through! Keep strict allowlist.
		return false
	}
	return false
}

var printfVerbRe = regexp.MustCompile(`%%|%((?:\[\d+\])?[#0\-+]*(?:\d+)?(?:\.\d+)?[vTtbcdoOqxXUeEfFgGsp])`)

func extractPrintfVerbs(text string) []string {
	if !strings.Contains(text, "%") {
		return nil
	}
	matches := printfVerbRe.FindAllStringSubmatch(text, -1)
	var verbs []string
	for _, m := range matches {
		if m[0] == "%%" || m[1] == "" {
			continue
		}
		verbs = append(verbs, "%"+m[1])
	}
	return verbs
}

func checkPluralEntry(lang, key string, e i18n.Entry) []string {
	var errs []string
	for _, req := range i18n.RequiredPluralForms(lang) {
		if txt, ok := e.Forms[req]; !ok || txt == "" {
			errs = append(errs, fmt.Sprintf("locale key %q (%s) missing required CLDR plural form %q", key, lang, req))
		}
	}
	return errs
}

func checkWidthBudget(lang, key, text string) []string {
	w := ansi.StringWidth(text)
	if strings.HasPrefix(key, "tab.") && strings.HasSuffix(key, ".short") && w > MaxTabShortCells {
		return []string{fmt.Sprintf("locale key %q (%s) width %d exceeds tab.*.short budget %d (%q)", key, lang, w, MaxTabShortCells, text)}
	}
	if strings.HasPrefix(key, "hud.") && w > MaxHUDLabelCells {
		return []string{fmt.Sprintf("locale key %q (%s) width %d exceeds hud.* budget %d (%q)", key, lang, w, MaxHUDLabelCells, text)}
	}
	if strings.HasPrefix(key, "modern.faculty.") && strings.HasSuffix(key, ".short") && w > MaxFacultyShortCells {
		return []string{fmt.Sprintf("locale key %q (%s) width %d exceeds modern.faculty.*.short budget %d (%q)", key, lang, w, MaxFacultyShortCells, text)}
	}
	if strings.HasPrefix(key, "modern.natdeg.") && strings.HasSuffix(key, ".short") && w > MaxNatDegShortCells {
		return []string{fmt.Sprintf("locale key %q (%s) width %d exceeds modern.natdeg.*.short budget %d (%q)", key, lang, w, MaxNatDegShortCells, text)}
	}
	return nil
}
