package sim

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// SurvivalCurvePoint holds one age point S(age) in [0..1] on a country's Gompertz survival curve (v2.14.0 D2).
type SurvivalCurvePoint struct {
	Age      int     `json:"age"`
	Survival float64 `json:"survival"` // 0..1
}

// GompertzSurvivalView represents the cohort survival curve S(age) 0..100y with current age marker & percentile.
type GompertzSurvivalView struct {
	CountryISO3        string               `json:"country_iso3"`
	CountryName        string               `json:"country_name"`
	LifeExpectancy     float64              `json:"life_expectancy"`
	CurrentAge         int                  `json:"current_age"`
	SurvivalAtAge      float64              `json:"survival_at_age"`
	LongevityPctBetter float64              `json:"longevity_pct_better"` // % of birth cohort outlived
	Points             []SurvivalCurvePoint `json:"points"`
}

// MigrationArcDTO describes one personal migration segment on the world map overlay.
type MigrationArcDTO struct {
	FromISO3 string  `json:"from_iso3"`
	ToISO3   string  `json:"to_iso3"`
	FromLat  float64 `json:"from_lat"`
	FromLon  float64 `json:"from_lon"`
	ToLat    float64 `json:"to_lat"`
	ToLon    float64 `json:"to_lon"`
	FromCity string  `json:"from_city"`
	ToCity   string  `json:"to_city"`
}

// MigrationOverlayView aggregates birth pin, lived/visited ISOs, and personal migration arcs.
type MigrationOverlayView struct {
	BirthISO3   string            `json:"birth_iso3"`
	BirthCity   string            `json:"birth_city"`
	BirthLat    float64           `json:"birth_lat"`
	BirthLon    float64           `json:"birth_lon"`
	CurrentISO3 string            `json:"current_iso3"`
	LivedISOs   []string          `json:"lived_isos"`
	VisitedISOs []string          `json:"visited_isos"`
	Arcs        []MigrationArcDTO `json:"arcs"`
}

// OnThisDayEntry represents a Chronicle flash from 10, 20, or 30 years ago.
type OnThisDayEntry struct {
	YearsAgo   int              `json:"years_ago"`
	Tick       kernel.Tick      `json:"tick"`
	Date       string           `json:"date"`
	Category   string           `json:"category"`
	Text       string           `json:"text"`
	Scope      string           `json:"scope,omitempty"`
	Sentiment  string           `json:"sentiment,omitempty"`
	Importance string           `json:"importance,omitempty"`
	Domain     string           `json:"domain,omitempty"`
	WorldNews  bool             `json:"world_news,omitempty"`
	CountryID  wire.EntityIDStr `json:"country_id,omitempty"`
}

// SeasonalWeatherDTO provides a hemisphere-aware seasonal climate/weather HUD badge.
type SeasonalWeatherDTO struct {
	SeasonKey  string  `json:"season_key"` // spring | summer | autumn | winter
	Label      string  `json:"label"`
	TempC      int     `json:"temp_c"`
	ClimateTag string  `json:"climate_tag"` // tropical | temperate | arid | cold
	Hemisphere string  `json:"hemisphere"`  // north | south | equatorial
	Latitude   float64 `json:"latitude"`
}

// MultiCountryPensionRow surfaces per-country pension contribution months, totalization status, and projected FX payout.
type MultiCountryPensionRow struct {
	ISO3              string `json:"iso3"`
	Months            int    `json:"months"`
	VestMonths        int    `json:"vest_months"`
	Totalized         bool   `json:"totalized"`
	Vested            bool   `json:"vested"`
	EstMonthlyDisplay string `json:"est_monthly_display"`
}

// QueryGompertzSurvivalCurve computes a calibrated Gompertz-Makeham survival curve S(age) 0..100y
// matching the residence/birth country's UN WPP life expectancy.
func (e *Engine) QueryGompertzSurvivalCurve(lang string) GompertzSurvivalView {
	if lang != "ru" {
		lang = "en"
	}
	out := GompertzSurvivalView{LifeExpectancy: 73.0}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return out
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return out
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok {
		return out
	}
	out.CurrentAge = pc.AgeYears
	if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okC {
			out.CountryISO3 = cc.ISO3
			out.CountryName = e.RenderTextRef(lang, ctEnt.NameRef)
			if cc.LifeExpectancy > 30 {
				out.LifeExpectancy = cc.LifeExpectancy
			}
		}
	}
	// Gompertz S(x) = exp(-(alpha/beta)*(exp(beta*x)-1) - makeham*x) calibrated to LE.
	beta := 0.088
	modalAge := out.LifeExpectancy + 5.5
	alpha := beta * math.Exp(-beta*modalAge)
	makeham := 0.0004
	if out.LifeExpectancy < 65 {
		makeham = 0.0022
	} else if out.LifeExpectancy < 74 {
		makeham = 0.0010
	}
	evalS := func(age int) float64 {
		if age <= 0 {
			return 1.0
		}
		x := float64(age)
		cumH := (alpha/beta)*(math.Exp(beta*x)-1.0) + makeham*x
		return math.Round(math.Exp(-cumH)*10000.0) / 10000.0
	}
	pts := make([]SurvivalCurvePoint, 0, 21)
	for age := 0; age <= 100; age += 5 {
		pts = append(pts, SurvivalCurvePoint{Age: age, Survival: evalS(age)})
	}
	out.Points = pts
	out.SurvivalAtAge = evalS(pc.AgeYears)
	out.LongevityPctBetter = math.Round((1.0-out.SurvivalAtAge)*1000.0) / 10.0
	return out
}

// QueryMigrationArcs builds personal birth pin, lived/visited ISO lists, and city-to-city migration arcs.
func (e *Engine) QueryMigrationArcs(lang string) MigrationOverlayView {
	if lang != "ru" {
		lang = "en"
	}
	out := MigrationOverlayView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return out
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return out
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok {
		return out
	}
	resolveCity := func(cityID kernel.EntityID) (iso, name string, lat, lon float64) {
		if cEnt := ws.Entities.Get(cityID); cEnt != nil {
			name = e.RenderTextRef(lang, cEnt.NameRef)
			lat, lon, _ = e.cityLatLonByDefID(cEnt.DefID)
			if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC && ci.CountryID != 0 {
				if ctEnt := ws.Entities.Get(ci.CountryID); ctEnt != nil {
					if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okCC {
						iso = cc.ISO3
					}
				}
			}
		}
		return
	}
	bISO, bName, bLat, bLon := resolveCity(pc.BirthCityID)
	cISO, cName, cLat, cLon := resolveCity(pc.ResidenceCityID)
	out.BirthISO3 = bISO
	out.BirthCity = bName
	out.BirthLat = bLat
	out.BirthLon = bLon
	out.CurrentISO3 = cISO
	for iso := range pc.CountryStayMonths {
		if iso != "" {
			out.LivedISOs = append(out.LivedISOs, iso)
		}
	}
	if bISO != "" && !slices.Contains(out.LivedISOs, bISO) {
		out.LivedISOs = append(out.LivedISOs, bISO)
	}
	if cISO != "" && !slices.Contains(out.LivedISOs, cISO) {
		out.LivedISOs = append(out.LivedISOs, cISO)
	}
	slices.Sort(out.LivedISOs)
	out.VisitedISOs = slices.Clone(pc.VisitedISO3s)
	slices.Sort(out.VisitedISOs)

	// Build arc from birth city -> current city if migrated (plus intermediate MemoryAnchor cities).
	type stop struct {
		iso, city string
		lat, lon  float64
	}
	var stops []stop
	if bISO != "" {
		stops = append(stops, stop{iso: bISO, city: bName, lat: bLat, lon: bLon})
	}
	anchors := slices.Clone(pc.MemoryAnchors)
	slices.SortFunc(anchors, func(a, b modern.MemoryAnchor) int {
		if a.Tick < b.Tick {
			return -1
		}
		if a.Tick > b.Tick {
			return 1
		}
		return 0
	})
	for _, a := range anchors {
		if a.CityID == 0 {
			continue
		}
		aISO, aCity, aLat, aLon := resolveCity(a.CityID)
		if aISO == "" {
			continue
		}
		if len(stops) == 0 || stops[len(stops)-1].city != aCity {
			stops = append(stops, stop{iso: aISO, city: aCity, lat: aLat, lon: aLon})
		}
	}
	if cISO != "" && (len(stops) == 0 || stops[len(stops)-1].city != cName) {
		stops = append(stops, stop{iso: cISO, city: cName, lat: cLat, lon: cLon})
	}
	for i := 1; i < len(stops); i++ {
		if stops[i-1].city == stops[i].city {
			continue
		}
		out.Arcs = append(out.Arcs, MigrationArcDTO{
			FromISO3: stops[i-1].iso,
			ToISO3:   stops[i].iso,
			FromLat:  stops[i-1].lat,
			FromLon:  stops[i-1].lon,
			ToLat:    stops[i].lat,
			ToLon:    stops[i].lon,
			FromCity: stops[i-1].city,
			ToCity:   stops[i].city,
		})
	}
	return out
}

// QueryOnThisDay returns Chronicle memories from 10, 20, or 30 years ago matching the current calendar month.
func (e *Engine) QueryOnThisDay(lang string) []OnThisDayEntry {
	if lang != "ru" {
		lang = "en"
	}
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	tpy := kernel.Tick(ws.Clock.Calendar.TicksPerYear)
	if tpy <= 0 {
		tpy = 12
	}
	cur := ws.Clock.Tick
	newsCtx := e.buildActorNewsContext()
	var out []OnThisDayEntry
	for _, yearsAgo := range []int{10, 20, 30} {
		delta := kernel.Tick(yearsAgo) * tpy
		if cur < delta {
			continue
		}
		targetTick := cur - delta
		for i := len(ws.Chronicle) - 1; i >= 0; i-- {
			entry := ws.Chronicle[i]
			if entry.Tick != targetTick {
				continue
			}
			if kernel.IsWorldNewsEntry(entry) {
				continue
			}
			if ws.ActiveActorID != 0 && entry.ActorID != 0 && entry.ActorID != ws.ActiveActorID {
				continue
			}
			cls := e.ClassifyChronicleEntryForActor(entry, newsCtx)
			item := OnThisDayEntry{
				YearsAgo:   yearsAgo,
				Tick:       entry.Tick,
				Date:       e.FormatTickDate(entry.Tick, lang),
				Category:   entry.Category,
				Text:       e.RenderTextRef(lang, entry.Text),
				Scope:      cls.Scope,
				Sentiment:  cls.Sentiment,
				Importance: cls.Importance,
				Domain:     cls.Domain,
				WorldNews:  cls.WorldNews,
			}
			if cls.CountryID != 0 {
				item.CountryID = wire.NewEntityIDStr(cls.CountryID)
			}
			out = append(out, item)
			break
		}
	}
	return out
}

// QuerySeasonalWeather returns a hemisphere-aware seasonal weather/climate HUD descriptor from City latitude and Tick%12.
func (e *Engine) QuerySeasonalWeather(lang string) SeasonalWeatherDTO {
	if lang != "ru" {
		lang = "en"
	}
	out := SeasonalWeatherDTO{SeasonKey: "spring", TempC: 18, ClimateTag: "temperate", Hemisphere: "north"}
	if e == nil || e.State == nil {
		return out
	}
	_, lat, _, hasCoord := e.actorCityLatLon()
	if !hasCoord {
		lat = 40.0
	}
	out.Latitude = lat
	month := int(e.State.Clock.Tick % 12) // 0=Jan..11=Dec
	absLat := math.Abs(lat)
	effMonth := month
	switch {
	case absLat < 10.0:
		out.Hemisphere = "equatorial"
	case lat < 0:
		out.Hemisphere = "south"
		effMonth = (month + 6) % 12
	default:
		out.Hemisphere = "north"
	}

	// PT-56: Smooth continuous latitude/seasonal curve (no hard step cliff at 15°).
	phase := -math.Cos(2.0 * math.Pi * float64(effMonth) / 12.0) // -1 at Jan (coolest), +1 at Jul (warmest)
	meanC := clampFloat(28.0-0.0062*absLat*absLat, -12.0, 29.0)
	ampC := 1.2 + 12.5*math.Min(1.0, math.Pow(absLat/52.0, 1.4))
	out.TempC = int(math.Round(meanC + phase*ampC))

	if absLat < 23.5 {
		out.ClimateTag = "tropical"
		switch {
		case effMonth >= 4 && effMonth <= 9:
			out.SeasonKey = "wet"
		case (effMonth == 11 || effMonth <= 1) && absLat >= 15.0:
			out.SeasonKey = "mild"
		default:
			out.SeasonKey = "dry"
		}
	} else {
		switch {
		case effMonth == 11 || effMonth <= 1:
			out.SeasonKey = "winter"
		case effMonth >= 2 && effMonth <= 4:
			out.SeasonKey = "spring"
		case effMonth >= 5 && effMonth <= 7:
			out.SeasonKey = "summer"
		default:
			out.SeasonKey = "autumn"
		}
		if absLat >= 55 {
			out.ClimateTag = "cold"
		} else if absLat <= 30 {
			out.ClimateTag = "warm"
		}
	}
	seasonTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.season."+out.SeasonKey, nil))
	if e.MeasurementUnits() == "imperial" {
		tempF := int(math.Round(float64(out.TempC)*9.0/5.0 + 32.0))
		out.Label = fmt.Sprintf("%s · %d°F", seasonTxt, tempF)
	} else {
		out.Label = fmt.Sprintf("%s · %d°C", seasonTxt, out.TempC)
	}
	return out
}

// QueryMultiCountryPensions surfaces PensionContribMonthsByISO and bilateral totalization cleanly for Money/Retirement UI.
func (e *Engine) QueryMultiCountryPensions() []MultiCountryPensionRow {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return nil
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil {
		return nil
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok || len(pc.PensionContribMonthsByISO) == 0 {
		return nil
	}
	isos := make([]string, 0, len(pc.PensionContribMonthsByISO))
	totalizedSum := 0
	for iso, months := range pc.PensionContribMonthsByISO {
		if months <= 0 {
			continue
		}
		isos = append(isos, iso)
		if modern.IsPensionTotalizationISO(iso) {
			totalizedSum += months
		}
	}
	slices.Sort(isos)
	rows := make([]MultiCountryPensionRow, 0, len(isos))
	for _, iso := range isos {
		months := pc.PensionContribMonthsByISO[iso]
		tot := modern.IsPensionTotalizationISO(iso)
		vestMonths := 120
		vested := months >= vestMonths || (tot && totalizedSum >= vestMonths)
		avgWage := pc.PensionAvgRealWageByISO[iso]
		estUSD := kernel.Amount(0)
		if vested && avgWage > 0 {
			yearsFrac := math.Min(1.0, float64(months)/420.0)
			estUSD = kernel.Amount(math.Round(float64(avgWage) * 0.45 * yearsFrac))
		}
		rows = append(rows, MultiCountryPensionRow{
			ISO3:              iso,
			Months:            months,
			VestMonths:        vestMonths,
			Totalized:         tot,
			Vested:            vested,
			EstMonthlyDisplay: e.FormatDisplayMoney(estUSD, kernel.ReserveCurrency),
		})
	}
	return rows
}
