package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type EnvConfig struct {
	DatabaseURL 					string
	Port        					string
	JWTSecret   					string
	SNRWindowSize 					int
	RateOfDegradationWindowSize 	int
	AverageSeeingWindowSize 		int
	CriticalSeeingThreshold 		float64
	WarningSeeingThreshold 			float64
	CriticalVoltageThreshold 		float64
	WarningVoltageThreshold 		float64
	WavelengthForFriedParameters 	int
	TemperatureScale         		string
}

func Load() (*EnvConfig, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	var l envLoader
	config := &EnvConfig{
		DatabaseURL:                  os.Getenv("DATABASE_URL"),
		Port:                         l.str("PORT", "8080"),
		JWTSecret:                    os.Getenv("JWT_SECRET"),
		SNRWindowSize:                l.int("SNR_WINDOW_SIZE", 60),
		RateOfDegradationWindowSize:  l.int("RATE_OF_DEGRADATION_WINDOW_SIZE", 60),
		AverageSeeingWindowSize:      l.int("AVERAGE_SEEING_WINDOW_SIZE", 5),
		CriticalSeeingThreshold:      l.float("CRITICAL_SEEING_LINE_THRESHOLD", 1.5),
		WarningSeeingThreshold:       l.float("WARNING_SEEING_LINE_THRESHOLD", 3.0),
		CriticalVoltageThreshold:     l.float("CRITICAL_VOLTAGE_LINE_THRESHOLD", 1.5),
		WarningVoltageThreshold:      l.float("WARNING_VOLTAGE_LINE_THRESHOLD", 3.0),
		WavelengthForFriedParameters: l.int("WAVELENGTH_FOR_FRIED_PARAMETER", 500),
		TemperatureScale:             l.str("TEMPERATURE_SCALE", "CELSIUS"),
	}
	if l.err != nil {
		return nil, l.err
	}

	return config, nil
}

type envLoader struct {
	err error
}

func (l *envLoader) str(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func (l *envLoader) int(key string, defaultVal int) int {
	return parseEnv(l, key, defaultVal, strconv.Atoi)
}

func (l *envLoader) float(key string, defaultVal float64) float64 {
	return parseEnv(l, key, defaultVal, func(s string) (float64, error) {
		return strconv.ParseFloat(s, 64)
	})
}

func parseEnv[T any](l *envLoader, key string, defaultVal T, parse func(string) (T, error)) T {
	if l.err != nil {
		return defaultVal
	}
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	parsed, err := parse(val)
	if err != nil {
		l.err = fmt.Errorf("invalid %s: %w", key, err)
		return defaultVal
	}
	return parsed
}
