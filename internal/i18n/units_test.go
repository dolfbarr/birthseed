package i18n_test

import (
	"math"
	"testing"

	"worldline/internal/i18n"
)

func TestUnitsFormattingMetricAndImperialBilingual(t *testing.T) {
	t.Parallel()

	if i18n.NormalizeUnits("IMPERIAL") != i18n.UnitsImperial {
		t.Fatal("expected IMPERIAL normalization")
	}
	if i18n.NormalizeUnits("bogus") != i18n.UnitsMetric {
		t.Fatal("expected unknown unit to default to metric")
	}

	// Area
	if got := i18n.FormatArea(68, i18n.UnitsMetric, "en"); got != "68 m²" {
		t.Fatalf("FormatArea metric EN = %q", got)
	}
	if got := i18n.FormatArea(68, i18n.UnitsMetric, "ru"); got != "68 м²" {
		t.Fatalf("FormatArea metric RU = %q", got)
	}
	if got := i18n.FormatArea(68, i18n.UnitsImperial, "en"); got != "732 sq ft" {
		t.Fatalf("FormatArea imperial EN = %q", got)
	}
	if got := i18n.FormatArea(68, i18n.UnitsImperial, "ru"); got != "732 кв. фута" {
		t.Fatalf("FormatArea imperial RU = %q", got)
	}
	if got := i18n.FormatArea(100, i18n.UnitsImperial, "en"); got != "1,076 sq ft" {
		t.Fatalf("FormatArea large imperial EN = %q", got)
	}
	if got := i18n.FormatArea(0, i18n.UnitsImperial, "ru"); got != "0 кв. футов" {
		t.Fatalf("FormatArea 0 imperial RU = %q", got)
	}
	if got := i18n.FormatArea(math.NaN(), i18n.UnitsMetric, "en"); got != "0 m²" {
		t.Fatalf("FormatArea NaN = %q", got)
	}

	// Distance
	if got := i18n.FormatDistance(1050, i18n.UnitsMetric, "en"); got != "1,050 km" {
		t.Fatalf("FormatDistance metric EN = %q", got)
	}
	if got := i18n.FormatDistance(1050, i18n.UnitsMetric, "ru"); got != "1 050 км" {
		t.Fatalf("FormatDistance metric RU = %q", got)
	}
	if got := i18n.FormatDistance(1050, i18n.UnitsImperial, "en"); got != "652 mi" {
		t.Fatalf("FormatDistance imperial EN = %q", got)
	}
	if got := i18n.FormatDistance(8920, i18n.UnitsImperial, "ru"); got != "5 543 мили" {
		t.Fatalf("FormatDistance imperial RU = %q", got)
	}
	if got := i18n.FormatDistance(1.61, i18n.UnitsImperial, "ru"); got != "1 миля" {
		t.Fatalf("FormatDistance 1 mile RU = %q", got)
	}
	if got := i18n.FormatDistance(-10, i18n.UnitsMetric, "en"); got != "0 km" {
		t.Fatalf("FormatDistance negative = %q", got)
	}

	// Height (including 5'11.6" -> 6'0" carry!)
	if got := i18n.FormatHeight(178, i18n.UnitsMetric, "en"); got != "178 cm" {
		t.Fatalf("FormatHeight metric EN = %q", got)
	}
	if got := i18n.FormatHeight(178, i18n.UnitsMetric, "ru"); got != "178 см" {
		t.Fatalf("FormatHeight metric RU = %q", got)
	}
	if got := i18n.FormatHeight(178, i18n.UnitsImperial, "en"); got != `5'10"` {
		t.Fatalf("FormatHeight imperial EN = %q", got)
	}
	if got := i18n.FormatHeight(178, i18n.UnitsImperial, "ru"); got != "5 фт 10 д." {
		t.Fatalf("FormatHeight imperial RU = %q", got)
	}
	if got := i18n.FormatHeight(182.88, i18n.UnitsImperial, "en"); got != `6'0"` {
		t.Fatalf("FormatHeight 6ft carry = %q", got)
	}
	if got := i18n.FormatHeight(-5, i18n.UnitsImperial, "en"); got != `0'0"` {
		t.Fatalf("FormatHeight negative = %q", got)
	}

	// Weight
	if got := i18n.FormatWeight(74, i18n.UnitsMetric, "en"); got != "74 kg" {
		t.Fatalf("FormatWeight metric EN = %q", got)
	}
	if got := i18n.FormatWeight(74, i18n.UnitsMetric, "ru"); got != "74 кг" {
		t.Fatalf("FormatWeight metric RU = %q", got)
	}
	if got := i18n.FormatWeight(74, i18n.UnitsImperial, "en"); got != "163 lb" {
		t.Fatalf("FormatWeight imperial EN = %q", got)
	}
	if got := i18n.FormatWeight(74, i18n.UnitsImperial, "ru"); got != "163 фунта" {
		t.Fatalf("FormatWeight imperial RU = %q", got)
	}
	if got := i18n.FormatWeight(-1, i18n.UnitsMetric, "en"); got != "0 kg" {
		t.Fatalf("FormatWeight negative = %q", got)
	}

	// Temperature (including negative & freezing)
	if got := i18n.FormatTemp(22, i18n.UnitsMetric, "en"); got != "22°C" {
		t.Fatalf("FormatTemp metric = %q", got)
	}
	if got := i18n.FormatTemp(22, i18n.UnitsImperial, "en"); got != "72°F" {
		t.Fatalf("FormatTemp imperial = %q", got)
	}
	if got := i18n.FormatTemp(-10, i18n.UnitsMetric, "ru"); got != "-10°C" {
		t.Fatalf("FormatTemp neg metric = %q", got)
	}
	if got := i18n.FormatTemp(-40, i18n.UnitsImperial, "ru"); got != "-40°F" {
		t.Fatalf("FormatTemp -40 imperial = %q", got)
	}
	if got := i18n.FormatTemp(math.Inf(1), i18n.UnitsMetric, "en"); got != "0°C" {
		t.Fatalf("FormatTemp inf = %q", got)
	}

	// Speed
	if got := i18n.FormatSpeed(110, i18n.UnitsMetric, "en"); got != "110 km/h" {
		t.Fatalf("FormatSpeed metric EN = %q", got)
	}
	if got := i18n.FormatSpeed(110, i18n.UnitsMetric, "ru"); got != "110 км/ч" {
		t.Fatalf("FormatSpeed metric RU = %q", got)
	}
	if got := i18n.FormatSpeed(110, i18n.UnitsImperial, "en"); got != "68 mph" {
		t.Fatalf("FormatSpeed imperial EN = %q", got)
	}
	if got := i18n.FormatSpeed(110, i18n.UnitsImperial, "ru"); got != "68 миль/ч" {
		t.Fatalf("FormatSpeed imperial RU = %q", got)
	}
	if got := i18n.FormatSpeed(-3, i18n.UnitsImperial, "en"); got != "0 mph" {
		t.Fatalf("FormatSpeed negative = %q", got)
	}
}
