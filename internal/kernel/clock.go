package kernel

import "fmt"

// CalendarDef maps monotonic simulation ticks to human-readable calendar dates.
// Replacing CalendarDef enables daily, seasonal, yearly, or sci-fi cycle scales.
type CalendarDef struct {
	StartYear       int      `yaml:"start_year" json:"start_year"`
	TicksPerYear    int64    `yaml:"ticks_per_year" json:"ticks_per_year"`
	UnitName        string   `yaml:"unit_name" json:"unit_name"`
	TicksPerQuarter int64    `yaml:"ticks_per_quarter" json:"ticks_per_quarter"`
	DefaultCadence  int64    `yaml:"default_cadence" json:"default_cadence"`
	EraPrefix       string   `yaml:"era_prefix,omitempty" json:"era_prefix,omitempty"`
	EraSuffix       string   `yaml:"era_suffix,omitempty" json:"era_suffix,omitempty"`
	SubUnitNames    []string `yaml:"sub_unit_names,omitempty" json:"sub_unit_names,omitempty"`
	AllowedCadences []int64  `yaml:"allowed_cadences,omitempty" json:"allowed_cadences,omitempty"`
}

// TicksPerYearInt returns the calendar ticks-per-year (defaulting to 12 if unset).
func (c Clock) TicksPerYearInt() int64 {
	if c.Calendar.TicksPerYear > 0 {
		return c.Calendar.TicksPerYear
	}
	return 12
}

// TicksPerYearFloat returns TicksPerYearInt as float64.
func (c Clock) TicksPerYearFloat() float64 {
	return float64(c.TicksPerYearInt())
}

// TicksPerQuarterInt returns the calendar ticks-per-quarter (defaulting to max(1, TicksPerYear/4)).
func (c Clock) TicksPerQuarterInt() int64 {
	if c.Calendar.TicksPerQuarter > 0 {
		return c.Calendar.TicksPerQuarter
	}
	q := c.TicksPerYearInt() / 4
	if q <= 0 {
		return 1
	}
	return q
}

// DefaultMonthlyCalendar returns the standard modern calendar (1 tick = 1 month, start 2026).
func DefaultMonthlyCalendar() CalendarDef {
	return CalendarDef{
		StartYear:       2026,
		TicksPerYear:    12,
		UnitName:        "month",
		TicksPerQuarter: 3,
		DefaultCadence:  int64(CadenceQuarterly),
	}
}

// Clock tracks current simulation tick, cadence, and calendar mapping.
type Clock struct {
	Tick     Tick        `json:"tick"`
	Cadence  TurnCadence `json:"cadence"`
	Calendar CalendarDef `json:"calendar"`
}

// NewClock initializes a clock from a CalendarDef.
func NewClock(cal CalendarDef) Clock {
	if cal.TicksPerYear <= 0 {
		cal = DefaultMonthlyCalendar()
	}
	cad := TurnCadence(cal.DefaultCadence)
	if cad <= 0 {
		cad = CadenceQuarterly
	}
	return Clock{
		Tick:     0,
		Cadence:  cad,
		Calendar: cal,
	}
}

// Year returns the calendar year for tick t.
func (c Clock) Year(t Tick) int {
	tpy := c.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	if t >= 0 {
		return c.Calendar.StartYear + int(int64(t)/tpy)
	}
	// Floor division for negative ticks.
	return c.Calendar.StartYear + int((int64(t)-tpy+1)/tpy)
}

// SubUnit returns the 1-based sub-unit (e.g., month 1..12) within the year.
func (c Clock) SubUnit(t Tick) int {
	tpy := c.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	rem := int64(t) % tpy
	if rem < 0 {
		rem += tpy
	}
	return int(rem) + 1
}

// Quarter returns the 1-based quarter (1..4) when TicksPerQuarter > 0.
func (c Clock) Quarter(t Tick) int {
	if c.Calendar.TicksPerQuarter <= 0 {
		return 1
	}
	tpy := c.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	rem := int64(t) % tpy
	if rem < 0 {
		rem += tpy
	}
	return int(rem/c.Calendar.TicksPerQuarter) + 1
}

// IsQuarterBoundary returns true when tick t lands on the start of a calendar quarter.
func (c Clock) IsQuarterBoundary(t Tick) bool {
	if c.Calendar.TicksPerQuarter <= 0 {
		return true
	}
	rem := int64(t) % c.Calendar.TicksPerQuarter
	if rem < 0 {
		rem += c.Calendar.TicksPerQuarter
	}
	return rem == 0
}

// Format returns a concise English human-readable date string (e.g. "2026-04 (Q2)").
func (c Clock) Format(t Tick) string {
	return c.FormatLang(t, "en")
}

// FormatLang returns a localized concise date string (e.g. "2026-04 (Q2)" in EN or "2026-04 (2 кв.)" in RU).
func (c Clock) FormatLang(t Tick, lang string) string {
	y := c.Year(t)
	u := c.SubUnit(t)
	if c.Calendar.TicksPerYear == 12 && c.Calendar.EraPrefix == "" && c.Calendar.EraSuffix == "" && len(c.Calendar.SubUnitNames) == 0 {
		if lang == "ru" {
			return fmt.Sprintf("%04d-%02d (%d кв.)", y, u, c.Quarter(t))
		}
		return fmt.Sprintf("%04d-%02d (Q%d)", y, u, c.Quarter(t))
	}
	yearStr := fmt.Sprintf("%04d", y)
	if c.Calendar.EraPrefix != "" {
		yearStr = c.Calendar.EraPrefix + yearStr
	}
	var base string
	if u >= 1 && u <= len(c.Calendar.SubUnitNames) && c.Calendar.SubUnitNames[u-1] != "" {
		base = fmt.Sprintf("%s %s", yearStr, c.Calendar.SubUnitNames[u-1])
	} else {
		unit := c.Calendar.UnitName
		if unit == "" {
			unit = "tick"
		}
		base = fmt.Sprintf("%s %s %d", yearStr, unit, u)
	}
	if c.Calendar.EraSuffix != "" {
		base += c.Calendar.EraSuffix
	}
	return base
}
