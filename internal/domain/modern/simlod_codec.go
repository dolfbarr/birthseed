package modern

import (
	"encoding/json"
	"fmt"
	"maps"
	"sync"

	"worldline/internal/kernel"
)

var (
	simLODProviderMu      sync.RWMutex
	simLODProviderFn      func() (map[string]SimLODCountry, map[string]SimLODCity)
	simLODStaticOnce      sync.Once
	simLODStaticCountries map[string]SimLODCountry
	simLODStaticCities    map[string]SimLODCity
)

// RegisterSimLODStaticProvider registers a lazy callback returning canonical immutable SimLOD static baselines
// indexed by country ISO3 and city ID so snapshots only persist dynamic cohort fields when static attributes match.
func RegisterSimLODStaticProvider(fn func() (map[string]SimLODCountry, map[string]SimLODCity)) {
	simLODProviderMu.Lock()
	simLODProviderFn = fn
	simLODProviderMu.Unlock()
}

func getSimLODStatics() (map[string]SimLODCountry, map[string]SimLODCity, bool) {
	simLODStaticOnce.Do(func() {
		simLODProviderMu.RLock()
		fn := simLODProviderFn
		simLODProviderMu.RUnlock()
		if fn != nil {
			simLODStaticCountries, simLODStaticCities = fn()
		}
	})
	return simLODStaticCountries, simLODStaticCities, len(simLODStaticCountries) > 0 && len(simLODStaticCities) > 0
}

type simLODWireV1 struct {
	Countries []SimLODCountry `json:"countries,omitempty"`
	Cities    []SimLODCity    `json:"cities,omitempty"`
}

type simLODCountryWireV2 struct {
	ISO3            string          `json:"iso3,omitempty"`
	FXRate          float64         `json:"fx,omitempty"`
	Population      int64           `json:"pop,omitempty"`
	AnnualBirths    int64           `json:"births,omitempty"`
	GDPPerCapitaUSD float64         `json:"gdp_pc,omitempty"`
	PotentialGDP    float64         `json:"pot_gdp,omitempty"`
	GDPGrowth       float64         `json:"growth,omitempty"`
	Inflation       float64         `json:"inf,omitempty"`
	PolicyRate      float64         `json:"rate,omitempty"`
	Unemployment    float64         `json:"unemp,omitempty"`
	Stability       float64         `json:"stab,omitempty"`
	CPIIndex        float64         `json:"cpi,omitempty"`
	Promoted        bool            `json:"prom,omitempty"`
	EntityID        kernel.EntityID `json:"eid,omitempty"`
	Full            *SimLODCountry  `json:"full,omitempty"`
}

type simLODCityWireV2 struct {
	ID               string          `json:"id,omitempty"`
	CountryISO3      string          `json:"iso3,omitempty"`
	Population       int64           `json:"pop,omitempty"`
	MedianFormalWage kernel.Amount   `json:"wage,omitempty"`
	CostOfLivingMult float64         `json:"col,omitempty"`
	PropertyIndex    float64         `json:"prop,omitempty"`
	RentIndex        float64         `json:"rent,omitempty"`
	MonthlyDepthUSD  kernel.Amount   `json:"depth,omitempty"`
	Promoted         bool            `json:"prom,omitempty"`
	EntityID         kernel.EntityID `json:"eid,omitempty"`
	Full             *SimLODCity     `json:"full,omitempty"`
}

type simLODWireV2 struct {
	V         int                   `json:"v"`
	Countries []simLODCountryWireV2 `json:"c,omitempty"`
	Cities    []simLODCityWireV2    `json:"ci,omitempty"`
}

func zeroSimLODCountryDynamic(c *SimLODCountry) {
	c.FXRate = 0
	c.Population = 0
	c.AnnualBirths = 0
	c.GDPPerCapitaUSD = 0
	c.PotentialGDP = 0
	c.GDPGrowth = 0
	c.Inflation = 0
	c.PolicyRate = 0
	c.Unemployment = 0
	c.Stability = 0
	c.CPIIndex = 0
	c.Promoted = false
	c.EntityID = 0
}

func simLODCountryStaticEqual(a, b SimLODCountry) bool {
	zeroSimLODCountryDynamic(&a)
	zeroSimLODCountryDynamic(&b)
	return a == b
}

func simLODCityStaticEqual(a, b SimLODCity) bool {
	return a.ID == b.ID &&
		a.CountryISO3 == b.CountryISO3 &&
		a.NameEN == b.NameEN &&
		a.NameRU == b.NameRU &&
		a.Latitude == b.Latitude &&
		a.Longitude == b.Longitude &&
		a.TZOffset == b.TZOffset &&
		a.IsCapital == b.IsCapital &&
		a.SeismicAnnualProb == b.SeismicAnnualProb &&
		a.CycloneAnnualProb == b.CycloneAnnualProb &&
		a.FloodAnnualProb == b.FloodAnnualProb &&
		a.DroughtHeatAnnualProb == b.DroughtHeatAnnualProb &&
		a.CoastalTsunamiRisk == b.CoastalTsunamiRisk &&
		a.BuildingCodeResilience == b.BuildingCodeResilience &&
		maps.Equal(a.SectorBonuses, b.SectorBonuses)
}

// MarshalJSON encodes SimLODComponent in compact SchemaVersion-2 layout, omitting static fields when identical
// to the canonical baseline dataset and preserving custom/modified entries losslessly.
func (s SimLODComponent) MarshalJSON() ([]byte, error) {
	if len(s.Countries) == 0 && len(s.Cities) == 0 {
		return []byte("{}"), nil
	}
	baseCountries, baseCities, hasStatic := getSimLODStatics()
	wire := simLODWireV2{
		V:         2,
		Countries: make([]simLODCountryWireV2, len(s.Countries)),
		Cities:    make([]simLODCityWireV2, len(s.Cities)),
	}
	for i, c := range s.Countries {
		if hasStatic {
			if base, ok := baseCountries[c.ISO3]; ok && simLODCountryStaticEqual(c, base) {
				wire.Countries[i] = simLODCountryWireV2{
					ISO3:            c.ISO3,
					FXRate:          c.FXRate,
					Population:      c.Population,
					AnnualBirths:    c.AnnualBirths,
					GDPPerCapitaUSD: c.GDPPerCapitaUSD,
					PotentialGDP:    c.PotentialGDP,
					GDPGrowth:       c.GDPGrowth,
					Inflation:       c.Inflation,
					PolicyRate:      c.PolicyRate,
					Unemployment:    c.Unemployment,
					Stability:       c.Stability,
					CPIIndex:        c.CPIIndex,
					Promoted:        c.Promoted,
					EntityID:        c.EntityID,
				}
				continue
			}
		}
		cp := c
		wire.Countries[i] = simLODCountryWireV2{Full: &cp}
	}
	for i, ci := range s.Cities {
		if hasStatic {
			if base, ok := baseCities[ci.ID]; ok && simLODCityStaticEqual(ci, base) {
				wire.Cities[i] = simLODCityWireV2{
					ID:               ci.ID,
					CountryISO3:      ci.CountryISO3,
					Population:       ci.Population,
					MedianFormalWage: ci.MedianFormalWage,
					CostOfLivingMult: ci.CostOfLivingMult,
					PropertyIndex:    ci.PropertyIndex,
					RentIndex:        ci.RentIndex,
					MonthlyDepthUSD:  ci.MonthlyDepthUSD,
					Promoted:         ci.Promoted,
					EntityID:         ci.EntityID,
				}
				continue
			}
		}
		cp := ci
		wire.Cities[i] = simLODCityWireV2{Full: &cp}
	}
	return json.Marshal(wire)
}

// UnmarshalJSON decodes either legacy v1 full payloads or compact v2 dynamic-only SimLOD payloads.
func (s *SimLODComponent) UnmarshalJSON(data []byte) error {
	var head struct {
		V int `json:"v"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	if head.V == 0 {
		var legacy simLODWireV1
		if err := json.Unmarshal(data, &legacy); err != nil {
			return err
		}
		s.Countries = legacy.Countries
		s.Cities = legacy.Cities
		return nil
	}
	if head.V != 2 {
		return fmt.Errorf("unsupported simlod payload version %d", head.V)
	}
	var w2 simLODWireV2
	if err := json.Unmarshal(data, &w2); err != nil {
		return err
	}
	baseCountries, baseCities, hasStatic := getSimLODStatics()
	if len(w2.Countries) > 0 {
		s.Countries = make([]SimLODCountry, len(w2.Countries))
		for i, entry := range w2.Countries {
			if entry.Full != nil {
				s.Countries[i] = *entry.Full
				continue
			}
			if !hasStatic {
				return fmt.Errorf("simlod static provider missing for compact country %q", entry.ISO3)
			}
			base, ok := baseCountries[entry.ISO3]
			if !ok {
				return fmt.Errorf("simlod static baseline missing country %q", entry.ISO3)
			}
			base.FXRate = entry.FXRate
			base.Population = entry.Population
			base.AnnualBirths = entry.AnnualBirths
			base.GDPPerCapitaUSD = entry.GDPPerCapitaUSD
			base.PotentialGDP = entry.PotentialGDP
			base.GDPGrowth = entry.GDPGrowth
			base.Inflation = entry.Inflation
			base.PolicyRate = entry.PolicyRate
			base.Unemployment = entry.Unemployment
			base.Stability = entry.Stability
			base.CPIIndex = entry.CPIIndex
			base.Promoted = entry.Promoted
			base.EntityID = entry.EntityID
			s.Countries[i] = base
		}
	} else {
		s.Countries = nil
	}
	if len(w2.Cities) > 0 {
		s.Cities = make([]SimLODCity, len(w2.Cities))
		for i, entry := range w2.Cities {
			if entry.Full != nil {
				s.Cities[i] = *entry.Full
				continue
			}
			if !hasStatic {
				return fmt.Errorf("simlod static provider missing for compact city %q", entry.ID)
			}
			base, ok := baseCities[entry.ID]
			if !ok {
				return fmt.Errorf("simlod static baseline missing city %q", entry.ID)
			}
			if len(base.SectorBonuses) > 0 {
				base.SectorBonuses = maps.Clone(base.SectorBonuses)
			}
			base.Population = entry.Population
			base.MedianFormalWage = entry.MedianFormalWage
			base.CostOfLivingMult = entry.CostOfLivingMult
			base.PropertyIndex = entry.PropertyIndex
			base.RentIndex = entry.RentIndex
			base.MonthlyDepthUSD = entry.MonthlyDepthUSD
			base.Promoted = entry.Promoted
			base.EntityID = entry.EntityID
			s.Cities[i] = base
		}
	} else {
		s.Cities = nil
	}
	return nil
}

func upcastSimLODV1ToV2(fromVersion int, raw json.RawMessage) (int, json.RawMessage, error) {
	if fromVersion >= 2 {
		return fromVersion, raw, nil
	}
	var comp SimLODComponent
	if err := json.Unmarshal(raw, &comp); err != nil {
		return fromVersion, nil, err
	}
	compact, err := json.Marshal(comp)
	if err != nil {
		return fromVersion, nil, err
	}
	return 2, compact, nil
}
