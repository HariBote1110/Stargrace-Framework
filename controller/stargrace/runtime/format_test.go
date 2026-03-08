package runtime

import "testing"

func TestFormatValueWithUnitRounded(t *testing.T) {
	got := FormatValueWithUnit(42.01, "%")
	if got != "42%" {
		t.Fatalf("unexpected formatted value: %s", got)
	}
}

func TestFormatValueWithUnitDecimal(t *testing.T) {
	got := FormatValueWithUnit(42.27, "MB")
	if got != "42.3MB" {
		t.Fatalf("unexpected formatted value: %s", got)
	}
}

func TestFormatValueWithUnitTrimsUnit(t *testing.T) {
	got := FormatValueWithUnit(8, "  ms ")
	if got != "8ms" {
		t.Fatalf("unexpected formatted value: %s", got)
	}
}
