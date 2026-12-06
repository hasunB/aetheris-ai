CREATE TABLE IF NOT EXISTS settings (
    id UUID PRIMARY KEY,
    snr_window_size INTEGER NOT NULL,
    rate_of_degradation_window_size INTEGER NOT NULL,
    average_seeing_window_size INTEGER NOT NULL,
    critical_seeing_threshold DOUBLE PRECISION NOT NULL,
    warning_seeing_threshold DOUBLE PRECISION NOT NULL,
    critical_voltage_threshold DOUBLE PRECISION NOT NULL,
    warning_voltage_threshold DOUBLE PRECISION NOT NULL,
    wavelength_for_fried_parameters DOUBLE PRECISION NOT NULL,
    temperature_scale VARCHAR(255) NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    edge_id UUID NOT NULL
);
