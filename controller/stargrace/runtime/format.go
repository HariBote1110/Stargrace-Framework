package runtime

import (
	"fmt"
	"math"
	"strings"
)

func FormatValueWithUnit(value float64, unit string) string {
	trimmedUnit := strings.TrimSpace(unit)
	rounded := math.Round(value)
	if math.Abs(value-rounded) < 0.05 {
		return fmt.Sprintf("%.0f%s", rounded, trimmedUnit)
	}

	return fmt.Sprintf("%.1f%s", value, trimmedUnit)
}
