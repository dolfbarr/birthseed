package i18n

import (
	"fmt"
	"math"
	"strings"
)

// Canonical global measurement unit systems (all simulation data is stored in Metric SI).
const (
	UnitsMetric   = "metric"
	UnitsImperial = "imperial"
)

// NormalizeUnits normalizes any empty or unknown unit preference to UnitsMetric.
func NormalizeUnits(units string) string {
	if strings.EqualFold(strings.TrimSpace(units), UnitsImperial) {
		return UnitsImperial
	}
	return UnitsMetric
}

// FormatArea converts a canonical SI area in square meters (m²) into localized Metric or Imperial text.
// Examples: "68 m²" / "68 м²", "732 sq ft" / "732 кв. фута".
func FormatArea(sqm float64, units, lang string) string {
	if math.IsNaN(sqm) || math.IsInf(sqm, 0) || sqm < 0 {
		sqm = 0
	}
	ru := lang == "ru"
	if NormalizeUnits(units) == UnitsImperial {
		sqft := int64(math.Round(sqm * 10.7639104))
		num := formatIntGrouped(sqft, ru)
		if ru {
			return num + " " + ruPluralWord(sqft, "кв. фут", "кв. фута", "кв. футов")
		}
		return num + " sq ft"
	}
	m2 := int64(math.Round(sqm))
	num := formatIntGrouped(m2, ru)
	if ru {
		return num + " м²"
	}
	return num + " m²"
}

// FormatDistance converts a canonical SI distance in kilometers (km) into localized Metric or Imperial text.
// Examples: "1,050 km" / "1 050 км", "652 mi" / "652 мили".
func FormatDistance(km float64, units, lang string) string {
	if math.IsNaN(km) || math.IsInf(km, 0) || km < 0 {
		km = 0
	}
	ru := lang == "ru"
	if NormalizeUnits(units) == UnitsImperial {
		mi := int64(math.Round(km * 0.621371192))
		num := formatIntGrouped(mi, ru)
		if ru {
			return num + " " + ruPluralWord(mi, "миля", "мили", "миль")
		}
		return num + " mi"
	}
	k := int64(math.Round(km))
	num := formatIntGrouped(k, ru)
	if ru {
		return num + " км"
	}
	return num + " km"
}

// FormatHeight converts a canonical SI height in centimeters (cm) into localized Metric or Imperial text.
// Examples: "178 cm" / "178 см", `5'10"` / "5 фт 10 д.".
func FormatHeight(cm float64, units, lang string) string {
	if math.IsNaN(cm) || math.IsInf(cm, 0) || cm < 0 {
		cm = 0
	}
	ru := lang == "ru"
	if NormalizeUnits(units) == UnitsImperial {
		totalInches := int64(math.Round(cm / 2.54))
		feet := totalInches / 12
		inches := totalInches % 12
		if ru {
			return fmt.Sprintf("%d фт %d д.", feet, inches)
		}
		return fmt.Sprintf("%d'%d\"", feet, inches)
	}
	c := int64(math.Round(cm))
	if ru {
		return fmt.Sprintf("%d см", c)
	}
	return fmt.Sprintf("%d cm", c)
}

// FormatWeight converts a canonical SI mass in kilograms (kg) into localized Metric or Imperial text.
// Examples: "74 kg" / "74 кг", "163 lb" / "163 фунта".
func FormatWeight(kg float64, units, lang string) string {
	if math.IsNaN(kg) || math.IsInf(kg, 0) || kg < 0 {
		kg = 0
	}
	ru := lang == "ru"
	if NormalizeUnits(units) == UnitsImperial {
		lb := int64(math.Round(kg * 2.20462262))
		num := formatIntGrouped(lb, ru)
		if ru {
			return num + " " + ruPluralWord(lb, "фунт", "фунта", "фунтов")
		}
		return num + " lb"
	}
	k := int64(math.Round(kg))
	num := formatIntGrouped(k, ru)
	if ru {
		return num + " кг"
	}
	return num + " kg"
}

// FormatTemp converts a canonical SI temperature in Celsius (°C) into localized Metric or Imperial text.
// Examples: "22°C" vs "72°F".
func FormatTemp(celsius float64, units, _ string) string {
	if math.IsNaN(celsius) || math.IsInf(celsius, 0) {
		celsius = 0
	}
	if NormalizeUnits(units) == UnitsImperial {
		f := int64(math.Round(celsius*9.0/5.0 + 32.0))
		return fmt.Sprintf("%d°F", f)
	}
	c := int64(math.Round(celsius))
	return fmt.Sprintf("%d°C", c)
}

// FormatSpeed converts a canonical SI speed in km/h into localized Metric or Imperial text.
// Examples: "110 km/h" / "110 км/ч", "68 mph" / "68 миль/ч".
func FormatSpeed(kmh float64, units, lang string) string {
	if math.IsNaN(kmh) || math.IsInf(kmh, 0) || kmh < 0 {
		kmh = 0
	}
	ru := lang == "ru"
	if NormalizeUnits(units) == UnitsImperial {
		mph := int64(math.Round(kmh * 0.621371192))
		num := formatIntGrouped(mph, ru)
		if ru {
			return num + " " + ruPluralWord(mph, "миля/ч", "мили/ч", "миль/ч")
		}
		return num + " mph"
	}
	k := int64(math.Round(kmh))
	num := formatIntGrouped(k, ru)
	if ru {
		return num + " км/ч"
	}
	return num + " km/h"
}

func ruPluralWord(n int64, one, few, many string) string {
	switch PluralCategoryFor("ru", n) {
	case PluralOne:
		return one
	case PluralFew:
		return few
	default:
		return many
	}
}

func formatIntGrouped(n int64, spaceSep bool) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	sep := ","
	if spaceSep {
		sep = " "
	}
	var out strings.Builder
	if neg {
		out.WriteByte('-')
	}
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		if len(s) > rem {
			out.WriteString(sep)
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out.WriteString(sep)
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}
