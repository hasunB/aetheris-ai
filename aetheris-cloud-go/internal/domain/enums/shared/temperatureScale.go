package shared

import (
	"fmt"
	"strings"
)

type TemperatureScale string

const (
	TemperatureScaleCelsius    TemperatureScale = "CELSIUS"
	TemperatureScaleFahrenheit TemperatureScale = "FAHRENHEIT"
)

func (t TemperatureScale) IsValid() bool {
	switch t {
	case TemperatureScaleCelsius, TemperatureScaleFahrenheit:
		return true
	default:
		return false
	}
}

func ParseTemperatureScale(s string) (TemperatureScale, error) {
	scale := TemperatureScale(strings.ToUpper(strings.TrimSpace(s)))
	if !scale.IsValid() {
		return "", fmt.Errorf("invalid temperature scale: %q", s)
	}
	return scale, nil
}