package sim

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

// DisplayCurrencyLocal disables display conversion and renders amounts in their native currency.
const DisplayCurrencyLocal = "local"

// DisplayPriceBasis constants select nominal currency vs 2026 constant purchasing power vs PPP Int$ display (v2.14.0 D4 / v2.18.0 H2).
const (
	DisplayPriceBasisNominal  = "nominal"
	DisplayPriceBasisReal2026 = "real_2026"
	DisplayPriceBasisPPP2026  = "ppp_2026"
)

// NormalizeDisplayPriceBasis canonicalizes a price basis mode to "nominal", "real_2026", or "ppp_2026".
func NormalizeDisplayPriceBasis(basis string) string {
	switch strings.ToLower(strings.TrimSpace(basis)) {
	case DisplayPriceBasisReal2026, "real2026", "2026":
		return DisplayPriceBasisReal2026
	case DisplayPriceBasisPPP2026, "ppp", "int$":
		return DisplayPriceBasisPPP2026
	default:
		return DisplayPriceBasisNominal
	}
}

const displayFXScale int64 = 1_000_000

// DisplayCurrencyInfo describes one supported UI presentation currency.
type DisplayCurrencyInfo struct {
	Code       string
	Label      string
	Symbol     string
	IssuerISO3 string
	BaselineFX float64 // units per 1 USD (2026 baseline fallback)
}

var displayCurrencyTable = []DisplayCurrencyInfo{
	{Code: DisplayCurrencyLocal, Label: "Local", Symbol: "", IssuerISO3: "", BaselineFX: 1.0},
	{Code: "usd", Label: "USD", Symbol: "$", IssuerISO3: "USA", BaselineFX: 1.0},
	{Code: "eur", Label: "EUR", Symbol: "€", IssuerISO3: "DEU", BaselineFX: 0.92},
	{Code: "gbp", Label: "GBP", Symbol: "£", IssuerISO3: "GBR", BaselineFX: 0.79},
	{Code: "rub", Label: "RUB", Symbol: "₽", IssuerISO3: "RUS", BaselineFX: 92.0},
	{Code: "jpy", Label: "JPY", Symbol: "¥", IssuerISO3: "JPN", BaselineFX: 150.0},
	{Code: "chf", Label: "CHF", Symbol: "CHF ", IssuerISO3: "CHE", BaselineFX: 0.88},
	{Code: "cny", Label: "CNY", Symbol: "CN¥", IssuerISO3: "CHN", BaselineFX: 7.22},
}

// AllDisplayCurrencies returns the canonical ordered list of supported display currencies.
func AllDisplayCurrencies() []DisplayCurrencyInfo {
	out := make([]DisplayCurrencyInfo, len(displayCurrencyTable))
	copy(out, displayCurrencyTable)
	return out
}

// NormalizeDisplayCurrency canonicalizes display currency strings to one of the 8 supported codes.
func NormalizeDisplayCurrency(code string) string {
	norm := strings.ToLower(strings.TrimSpace(code))
	for _, info := range displayCurrencyTable {
		if info.Code == norm {
			return norm
		}
	}
	return DisplayCurrencyLocal
}

func displayCurrencyMeta(code string) (DisplayCurrencyInfo, bool) {
	norm := strings.ToLower(strings.TrimSpace(code))
	for _, info := range displayCurrencyTable {
		if info.Code == norm {
			return info, true
		}
	}
	return DisplayCurrencyInfo{}, false
}

// AvailableDisplayCurrencies returns the active ruleset's display currencies (always starting with Local).
func (e *Engine) AvailableDisplayCurrencies() []DisplayCurrencyInfo {
	if e != nil && e.Bundle != nil && e.Bundle.RulesetDef != nil && len(e.Bundle.RulesetDef.DisplayCurrencies) > 0 {
		out := make([]DisplayCurrencyInfo, 0, 1+len(e.Bundle.RulesetDef.DisplayCurrencies))
		out = append(out, DisplayCurrencyInfo{Code: DisplayCurrencyLocal, Label: "Local", Symbol: "", BaselineFX: 1.0})
		for _, dc := range e.Bundle.RulesetDef.DisplayCurrencies {
			code := strings.ToLower(strings.TrimSpace(dc.Code))
			if code == "" || code == DisplayCurrencyLocal {
				continue
			}
			lbl := dc.LabelEN
			if lbl == "" {
				lbl = strings.ToUpper(code)
			}
			fx := 1.0
			if e.State != nil && e.State.Ledger != nil && e.State.Ledger.FXRates[dc.Ccy] > 0 {
				fx = e.State.Ledger.FXRates[dc.Ccy]
			} else if res, ok := e.Bundle.Resources[dc.Ccy]; ok && res.BaseFX > 0 {
				fx = res.BaseFX
			}
			out = append(out, DisplayCurrencyInfo{
				Code:       code,
				Label:      lbl,
				Symbol:     dc.Symbol,
				BaselineFX: fx,
			})
		}
		return out
	}
	return AllDisplayCurrencies()
}

// NormalizeDisplayCurrencyForEngine canonicalizes code against the active ruleset's display currencies
// and the built-in display currency table.
func (e *Engine) NormalizeDisplayCurrencyForEngine(code string) string {
	norm := strings.ToLower(strings.TrimSpace(code))
	for _, info := range e.AvailableDisplayCurrencies() {
		if info.Code == norm {
			return norm
		}
	}
	return NormalizeDisplayCurrency(norm)
}

// SetDisplayCurrency sets non-serialized UI presentation currency on Engine without touching WorldState or RNG.
func (e *Engine) SetDisplayCurrency(code string) {
	if e == nil {
		return
	}
	norm := e.NormalizeDisplayCurrencyForEngine(code)
	if e.displayCurrency != norm {
		e.displayCurrency = norm
		e.mutSeq++
	}
}

// DisplayCurrency returns the active UI presentation currency ("local" or explicit code).
func (e *Engine) DisplayCurrency() string {
	if e == nil || e.displayCurrency == "" {
		return DisplayCurrencyLocal
	}
	return e.NormalizeDisplayCurrencyForEngine(e.displayCurrency)
}

// SetDisplayPriceBasis configures non-serialized "nominal" vs "real_2026" purchasing-power presentation
// without mutating WorldState or RNG.
func (e *Engine) SetDisplayPriceBasis(basis string) {
	if e == nil {
		return
	}
	norm := NormalizeDisplayPriceBasis(basis)
	if e.displayPriceBasis != norm {
		e.displayPriceBasis = norm
		e.mutSeq++
	}
}

// DisplayPriceBasis returns the active presentation price basis ("nominal" or "real_2026").
func (e *Engine) DisplayPriceBasis() string {
	if e == nil || e.displayPriceBasis == "" {
		return DisplayPriceBasisNominal
	}
	return NormalizeDisplayPriceBasis(e.displayPriceBasis)
}

// PriceBasisDeflator returns the pure presentation-layer CPI/Redenomination deflator (> 0) for sourceCcy
// to convert nominal amounts into constant 2026 purchasing power: real2026 = nominal / (CPIIndex / RedenomFactor).
func (e *Engine) PriceBasisDeflator(sourceCcy kernel.ResourceID) float64 {
	if e == nil || e.State == nil {
		return 1.0
	}
	src := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(sourceCcy))))
	if src == "" {
		src = e.State.ReserveCurrency()
	}
	redenom := e.State.RedenomFactor[src]
	if redenom <= 0 {
		redenom = 1
	}
	cpi := 0.0
	for _, cid := range e.State.Entities.ByKind(kernel.KindCountry) {
		cEnt := e.State.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok && cc.Currency == src && cc.CPIIndex > 0 {
			cpi = cc.CPIIndex
			break
		}
	}
	if cpi <= 0 {
		if poolEnt := e.findSimLODPool(); poolEnt != nil {
			if comp, ok, _ := kernel.BorrowComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); ok {
				upper := strings.ToUpper(string(src))
				for _, c := range comp.Countries {
					if strings.EqualFold(c.CurrencyCode, upper) && c.CPIIndex > 0 {
						cpi = c.CPIIndex
						break
					}
				}
			}
		}
	}
	if cpi <= 0 {
		cpi = 1.0
	}
	deflator := cpi / float64(redenom)
	if deflator <= 0 || math.IsNaN(deflator) || math.IsInf(deflator, 0) {
		return 1.0
	}
	return deflator
}

func (e *Engine) applyPriceBasisDeflation(minor kernel.Amount, sourceCcy kernel.ResourceID) kernel.Amount {
	if e == nil || e.DisplayPriceBasis() != DisplayPriceBasisReal2026 || minor == 0 {
		return minor
	}
	deflator := e.PriceBasisDeflator(sourceCcy)
	if math.Abs(deflator-1.0) < 1e-6 {
		return minor
	}
	scaledDef := int64(math.Round(deflator * float64(displayFXScale)))
	if scaledDef <= 0 {
		return minor
	}
	neg := minor < 0
	absMinor := minor
	if neg {
		if minor == math.MinInt64 {
			absMinor = math.MaxInt64
		} else {
			absMinor = -minor
		}
	}
	out, err := kernel.MulDiv(absMinor, displayFXScale, scaledDef)
	if err != nil {
		return minor
	}
	if neg {
		return -out
	}
	return out
}

// SetMeasurementUnits sets non-serialized UI measurement units ("metric" or "imperial") without touching WorldState or RNG.
func (e *Engine) SetMeasurementUnits(units string) {
	if e == nil {
		return
	}
	norm := i18n.NormalizeUnits(units)
	if e.measurementUnits != norm {
		e.measurementUnits = norm
		e.mutSeq++
	}
}

// MeasurementUnits returns the active UI measurement system ("metric" or "imperial").
func (e *Engine) MeasurementUnits() string {
	if e == nil || e.measurementUnits == "" {
		return i18n.UnitsMetric
	}
	return i18n.NormalizeUnits(e.measurementUnits)
}

// LiveFXRatePerUSD resolves the live exchange rate (units per 1 USD) and canonical symbol for ccy
// using a deterministic 4-tier hierarchy: Reserve USD -> Active SFC Ledger -> Live SimLOD Cohort -> 2026 Baseline.
func (e *Engine) LiveFXRatePerUSD(ccy kernel.ResourceID) (float64, string) {
	norm := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(ccy))))
	resCur := kernel.ReserveCurrency
	if e != nil && e.State != nil {
		resCur = e.State.ReserveCurrency()
	}
	if norm == "" || norm == resCur {
		if resCur == kernel.ReserveCurrency {
			return 1.0, "$"
		}
		return 1.0, e.currencySymbol(resCur)
	}

	sym := ""
	meta, hasMeta := displayCurrencyMeta(string(norm))
	if !hasMeta && e != nil {
		for _, info := range e.AvailableDisplayCurrencies() {
			if info.Code == string(norm) {
				meta = info
				hasMeta = true
				break
			}
		}
	}
	if hasMeta && meta.Symbol != "" {
		sym = meta.Symbol
	}

	// Tier 2: Active SFC Ledger (includes post-redenomination rates for promoted/core economies).
	if e != nil && e.State != nil {
		if fx := e.State.Ledger.FXRates[norm]; fx > 0 && !math.IsNaN(fx) && !math.IsInf(fx, 0) {
			if sym == "" {
				sym = e.currencySymbol(norm)
			}
			return fx, sym
		}
	}

	// Tier 3: Live SimLOD statistical cohort pool (PPP-drifting FX updated every tick).
	if e != nil && e.State != nil {
		if poolEnt := e.findSimLODPool(); poolEnt != nil {
			if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); ok {
				if hasMeta && meta.IssuerISO3 != "" {
					for _, c := range comp.Countries {
						if c.ISO3 == meta.IssuerISO3 && c.FXRate > 0 && !math.IsNaN(c.FXRate) && !math.IsInf(c.FXRate, 0) {
							return c.FXRate, sym
						}
					}
				}
				upper := strings.ToUpper(string(norm))
				for _, c := range comp.Countries {
					if strings.EqualFold(c.CurrencyCode, upper) && c.FXRate > 0 && !math.IsNaN(c.FXRate) && !math.IsInf(c.FXRate, 0) {
						if sym == "" {
							sym = c.CurrencySymbol
						}
						if sym == "" {
							sym = "$"
						}
						return c.FXRate, sym
					}
				}
			}
		}
	}

	// Tier 4: Static 2026 baseline fallback.
	if hasMeta && meta.BaselineFX > 0 {
		return meta.BaselineFX, sym
	}
	if sym == "" && e != nil {
		sym = e.currencySymbol(norm)
	}
	if sym == "" {
		sym = "$"
	}
	return 1.0, sym
}

// ConvertForDisplay converts a monetary amount from sourceCcy into the active DisplayCurrency
// (and optional 2026 constant purchasing power or PPP International-Dollar Int$ basis) using exact 128-bit kernel.MulDiv arithmetic.
func (e *Engine) ConvertForDisplay(minor kernel.Amount, sourceCcy kernel.ResourceID) (kernel.Amount, string) {
	if e != nil && e.DisplayPriceBasis() == DisplayPriceBasisPPP2026 {
		return e.convertToPPPIntDollars(minor, sourceCcy), "Int$"
	}
	conv, sym := e.convertNominalForDisplay(minor, sourceCcy)
	if e != nil && e.DisplayPriceBasis() == DisplayPriceBasisReal2026 {
		targetCcy := sourceCcy
		if dc := e.DisplayCurrency(); dc != DisplayCurrencyLocal {
			targetCcy = kernel.ResourceID(dc)
		}
		conv = e.applyPriceBasisDeflation(conv, targetCcy)
	}
	return conv, sym
}

// convertToPPPIntDollars converts minor in sourceCcy into 2026 PPP International Dollars (Int$)
// anchored to the country's real local wage/price level vs US baseline ($5,500/mo = 550,000 cents).
func (e *Engine) convertToPPPIntDollars(minor kernel.Amount, sourceCcy kernel.ResourceID) kernel.Amount {
	if e == nil || e.State == nil || minor == 0 {
		return minor
	}
	realLocal := e.applyPriceBasisDeflationRaw(minor, sourceCcy)
	// Find country PPP conversion factor from median wage anchor or spot FX * GDP-per-capita Balassa-Samuelson ratio.
	src := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(sourceCcy))))
	if src == "" {
		src = e.State.ReserveCurrency()
	}
	if src == kernel.ReserveCurrency {
		return realLocal
	}
	fx, _ := e.LiveFXRatePerUSD(src)
	if fx <= 0 {
		fx = 1.0
	}
	// Balassa-Samuelson price-level ratio: lower-income countries have lower domestic price levels (higher PPP Int$ per spot USD).
	priceLevelRatio := 1.0
	for _, cid := range e.State.Entities.ByKind(kernel.KindCountry) {
		cEnt := e.State.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		if cc, ok, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok && cc.Currency == src && cc.GDPPerCapitaUSD > 0 {
			// Empirical ICP Penn World Table PLI approximation: (GDPpc / 75000)^0.38 clamped [0.28, 1.35]
			priceLevelRatio = clampFloat(math.Pow(cc.GDPPerCapitaUSD/75000.0, 0.38), 0.28, 1.35)
			break
		}
	}
	pppFX := fx * priceLevelRatio
	scaledFX := int64(math.Round(pppFX * float64(displayFXScale)))
	if scaledFX <= 0 {
		scaledFX = displayFXScale
	}
	neg := realLocal < 0
	absM := realLocal
	if neg {
		absM = -realLocal
	}
	out, err := kernel.MulDiv(absM, displayFXScale, scaledFX)
	if err != nil {
		return realLocal
	}
	if neg {
		return -out
	}
	return out
}

func (e *Engine) applyPriceBasisDeflationRaw(minor kernel.Amount, sourceCcy kernel.ResourceID) kernel.Amount {
	if e == nil || minor == 0 {
		return minor
	}
	deflator := e.PriceBasisDeflator(sourceCcy)
	if math.Abs(deflator-1.0) < 1e-6 {
		return minor
	}
	scaledDef := int64(math.Round(deflator * float64(displayFXScale)))
	if scaledDef <= 0 {
		return minor
	}
	neg := minor < 0
	absMinor := minor
	if neg {
		absMinor = -minor
	}
	out, err := kernel.MulDiv(absMinor, displayFXScale, scaledDef)
	if err != nil {
		return minor
	}
	if neg {
		return -out
	}
	return out
}

func (e *Engine) convertNominalToCurrency(minor kernel.Amount, sourceCcy, targetCcy kernel.ResourceID) (kernel.Amount, string) {
	src := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(sourceCcy))))
	if src == "" {
		src = kernel.ReserveCurrency
	}
	dst := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(targetCcy))))
	if dst == "" || dst == DisplayCurrencyLocal || dst == src {
		if meta, ok := displayCurrencyMeta(string(src)); ok && meta.Symbol != "" {
			return minor, meta.Symbol
		}
		if e != nil {
			return minor, e.currencySymbol(src)
		}
		return minor, "$"
	}

	srcFX, _ := e.LiveFXRatePerUSD(src)
	dstFX, dstSym := e.LiveFXRatePerUSD(dst)
	if srcFX <= 0 || dstFX <= 0 || math.IsNaN(srcFX) || math.IsNaN(dstFX) {
		return minor, dstSym
	}

	srcScaled := int64(math.Round(srcFX * float64(displayFXScale)))
	dstScaled := int64(math.Round(dstFX * float64(displayFXScale)))
	if srcScaled <= 0 {
		srcScaled = 1
	}
	if dstScaled <= 0 {
		dstScaled = 1
	}

	neg := minor < 0
	absMinor := minor
	if neg {
		if minor == math.MinInt64 {
			absMinor = math.MaxInt64
		} else {
			absMinor = -minor
		}
	}
	usdMinor, err := kernel.MulDiv(absMinor, displayFXScale, srcScaled)
	if err != nil {
		return minor, dstSym
	}
	dstMinor, err := kernel.MulDiv(usdMinor, dstScaled, displayFXScale)
	if err != nil {
		return minor, dstSym
	}
	if neg {
		dstMinor = -dstMinor
	}
	return dstMinor, dstSym
}

func (e *Engine) convertNominalForDisplay(minor kernel.Amount, sourceCcy kernel.ResourceID) (kernel.Amount, string) {
	return e.convertNominalToCurrency(minor, sourceCcy, kernel.ResourceID(e.DisplayCurrency()))
}

// FormatDisplayMoney converts minor from sourceCcy into the active DisplayCurrency (and active PriceBasis) and renders human-readable money.
func (e *Engine) FormatDisplayMoney(minor kernel.Amount, sourceCcy kernel.ResourceID) string {
	conv, sym := e.ConvertForDisplay(minor, sourceCcy)
	return FormatHumanMoney(conv, sym)
}

// FormatDisplayMoneyPreferLocal converts a reserve/source money amount into the active actor's
// local currency when DisplayCurrency is Local ("local" / "") and PriceBasis is not PPP2026,
// otherwise delegating to FormatDisplayMoney (QA-20: prevents hardcoded USD "$" in Life Book & Save Previews).
func (e *Engine) FormatDisplayMoneyPreferLocal(minor kernel.Amount, sourceCcy kernel.ResourceID) string {
	if e != nil && e.State != nil {
		dc := e.DisplayCurrency()
		if (dc == "" || dc == DisplayCurrencyLocal) && e.DisplayPriceBasis() != DisplayPriceBasisPPP2026 {
			localCcy := e.actorLocalCurrency()
			normSrc := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(sourceCcy))))
			normLoc := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(localCcy))))
			if normLoc != "" && normLoc != normSrc {
				conv, sym := e.convertNominalToCurrency(minor, normSrc, normLoc)
				if e.DisplayPriceBasis() == DisplayPriceBasisReal2026 {
					conv = e.applyPriceBasisDeflation(conv, normLoc)
				}
				return FormatHumanMoney(conv, sym)
			}
		}
	}
	return e.FormatDisplayMoney(minor, sourceCcy)
}

// FormatNominalMoney always formats minor in nominal (undeflated) DisplayCurrency for tooltips and nominal drawers.
func (e *Engine) FormatNominalMoney(minor kernel.Amount, sourceCcy kernel.ResourceID) string {
	conv, sym := e.convertNominalForDisplay(minor, sourceCcy)
	return FormatHumanMoney(conv, sym)
}

// DisplayCurrencyLabel returns a localized display label for code ("Local"/"Местная" or ISO code).
func (e *Engine) DisplayCurrencyLabel(lang, code string) string {
	norm := strings.ToLower(strings.TrimSpace(code))
	if norm == "" || norm == DisplayCurrencyLocal {
		if e != nil && e.Bundle != nil && e.Bundle.Catalog != nil {
			if s := e.Bundle.Catalog.Render(lang, "ui.currency.local", nil, nil); s != "" && !strings.HasPrefix(s, "[missing:") {
				return s
			}
		}
		return "Local"
	}
	if e != nil && e.Bundle != nil && e.Bundle.Catalog != nil {
		if res, ok := e.Bundle.Resources[kernel.ResourceID(norm)]; ok && res.NameKey != "" {
			if s := e.Bundle.Catalog.Render(lang, res.NameKey, nil, nil); s != "" && !strings.HasPrefix(s, "[missing:") {
				return strings.ToUpper(norm) + " · " + s
			}
		}
	}
	for _, info := range e.AvailableDisplayCurrencies() {
		if info.Code == norm {
			return info.Label
		}
	}
	return strings.ToUpper(norm)
}

// DisplayCurrencySpotHint returns a live spot-rate badge for the Settings modal (e.g. "1 USD ≈ €0.92").
func (e *Engine) DisplayCurrencySpotHint(lang, code string) string {
	norm := NormalizeDisplayCurrency(code)
	if norm == DisplayCurrencyLocal {
		if lang == "ru" {
			return "Без конвертации (валюта страны/актива)"
		}
		return "No conversion (native country/asset currency)"
	}
	if norm == "usd" {
		if lang == "ru" {
			return "Базовая резервная валюта ($1.00)"
		}
		return "Reserve currency ($1.00)"
	}
	fx, sym := e.LiveFXRatePerUSD(kernel.ResourceID(norm))
	if fx >= 20 {
		return fmt.Sprintf("1 USD ≈ %s%.1f", sym, fx)
	}
	return fmt.Sprintf("1 USD ≈ %s%.2f", sym, fx)
}

// HaversineKm returns great-circle Earth distance in kilometers between two WGS84 coordinate pairs.
func HaversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKm = 6371.0
	rad := math.Pi / 180.0
	dLat := (lat2 - lat1) * rad
	dLon := (lon2 - lon1) * rad
	lat1Rad := lat1 * rad
	lat2Rad := lat2 * rad
	sinHalfLat := math.Sin(dLat / 2.0)
	sinHalfLon := math.Sin(dLon / 2.0)
	a := sinHalfLat*sinHalfLat + math.Cos(lat1Rad)*math.Cos(lat2Rad)*sinHalfLon*sinHalfLon
	if a > 1.0 {
		a = 1.0
	}
	if a < 0 {
		a = 0
	}
	return 2.0 * earthRadiusKm * math.Asin(math.Sqrt(a))
}

var coreCityFallbackCoords = map[string][2]float64{
	"modern:city:nyc":       {40.7128, -74.0060},
	"modern:city:austin":    {30.2672, -97.7431},
	"modern:city:berlin":    {52.5200, 13.4050},
	"modern:city:frankfurt": {50.1109, 8.6821},
	"modern:city:tokyo":     {35.6762, 139.6503},
	"modern:city:singapore": {1.3521, 103.8198},
	"modern:city:istanbul":  {41.0082, 28.9784},
	"modern:city:lagos":     {6.5244, 3.3792},
	"modern:city:abuja":     {9.0765, 7.3986},
}

func (e *Engine) cityLatLonByDefID(defID string) (float64, float64, bool) {
	if defID == "" {
		return 0, 0, false
	}
	if _, _, _, _, _, cityMap := storage.DefaultFullEarthDatasetRef(); cityMap != nil {
		if ci, ok := cityMap[defID]; ok && (ci.Latitude != 0 || ci.Longitude != 0) {
			return ci.Latitude, ci.Longitude, true
		}
	}
	if e != nil && e.State != nil {
		if poolEnt := e.findSimLODPool(); poolEnt != nil {
			if comp, ok, _ := kernel.BorrowComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); ok {
				for _, ci := range comp.Cities {
					if ci.ID == defID && (ci.Latitude != 0 || ci.Longitude != 0) {
						return ci.Latitude, ci.Longitude, true
					}
				}
			}
		}
	}
	if coords, ok := coreCityFallbackCoords[defID]; ok {
		return coords[0], coords[1], true
	}
	return 0, 0, false
}

func (e *Engine) actorCityLatLon() (string, float64, float64, bool) {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return "", 0, 0, false
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil {
		return "", 0, 0, false
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok || pc.ResidenceCityID == 0 {
		return "", 0, 0, false
	}
	cityEnt := e.State.Entities.Get(pc.ResidenceCityID)
	if cityEnt == nil {
		return "", 0, 0, false
	}
	lat, lon, has := e.cityLatLonByDefID(cityEnt.DefID)
	return cityEnt.DefID, lat, lon, has
}

func (e *Engine) formatDistanceFromActor(lang, targetDefID string, targetLat, targetLon float64, hasTarget bool) (float64, string) {
	curDefID, curLat, curLon, hasCur := e.actorCityLatLon()
	if !hasCur || !hasTarget {
		return 0, ""
	}
	if targetDefID != "" && targetDefID == curDefID {
		return 0, ""
	}
	km := HaversineKm(curLat, curLon, targetLat, targetLon)
	if km < 1.0 {
		return 0, ""
	}
	return km, i18n.FormatDistance(km, e.MeasurementUnits(), lang)
}

func estimateCityUnitFloorAreaSqm(propertyIndex float64) float64 {
	return clampFloat(math.Round(78.0-16.0*(propertyIndex-1.0)), 42.0, 115.0)
}
