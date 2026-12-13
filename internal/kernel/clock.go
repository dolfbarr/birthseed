package kernel

import "fmt"

// CalendarDef maps monotonic simulation ticks to human-readable calendar dates.
// Replacing CalendarDef enables daily, seasonal, yearly, or sci-fi cycle scales.
type CalendarDef struct {
	StartYear       int    `yaml:"start_year" json:"start_year"`
	TicksPerYear    int64  `yaml:"ticks_per_year" json:"ticks_per_year"`
	UnitName        string `yaml:"unit_name" json:"unit_name"`
	TicksPerQuarter int64  `yaml:"ticks_per_quarter" json:"ticks_per_quarter"`
	DefaultCadence  int64  `yaml:"default_cadence" json:"default_cadence"`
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
	if c.Calendar.TicksPerYear == 12 {
		if lang == "ru" {
			return fmt.Sprintf("%04d-%02d (%d кв.)", y, u, c.Quarter(t))
		}
		return fmt.Sprintf("%04d-%02d (Q%d)", y, u, c.Quarter(t))
	}
	return fmt.Sprintf("%04d %s %d", y, c.Calendar.UnitName, u)
}
