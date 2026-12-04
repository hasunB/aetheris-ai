package shared

import "aetheris-cloud-go/internal/domain/enums/shared"

type Settings struct {
	ID                           string                  `json:"id"`
	SnrWindowSize                int                     `json:"snr_window_size"`
	RateOfDegradationWindowSize  int                     `json:"rate_of_degradation_window_size"`
	AverageSeeingWindowSize      int                     `json:"average_seeing_window_size"`
	CriticalSeeingThreshold      float64                 `json:"critical_seeing_threshold"`
	WarningSeeingThreshold       float64                 `json:"warning_seeing_threshold"`
	CriticalVoltageThreshold     float64                 `json:"critical_voltage_threshold"`
	WarningVoltageThreshold      float64                 `json:"warning_voltage_threshold"`
	WavelengthForFriedParameters float64                 `json:"wavelength_for_fried_parameters"`
	TemperatureScale             shared.TemperatureScale `json:"temperature_scale"`
	UserID                       string                  `json:"user_id"`
	EdgeID                       string                  `json:"edge_id"`     
}
