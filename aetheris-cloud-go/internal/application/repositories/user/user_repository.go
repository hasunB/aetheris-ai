package repository

import (
	models "aetheris-cloud-go/internal/domain/models/user"
	"aetheris-cloud-go/internal/infrastructure/config"
	"context"
	// "fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateUser(pool *pgxpool.Pool, user *models.User, cfg *config.EnvConfig) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO users (first_name, last_name, email, password, avatar, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, first_name, last_name, email, password, avatar, status, created_at, updated_at
	`

	var createdUser models.User
	err = tx.QueryRow(ctx, query, user.FirstName, user.LastName, user.Email, user.Password, user.Avatar, user.AccountStatus).Scan(
		&createdUser.ID,
		&createdUser.FirstName,
		&createdUser.LastName,
		&createdUser.Email,
		&createdUser.Password,
		&createdUser.Avatar,
		&createdUser.AccountStatus,
		&createdUser.CreatedAt,
		&createdUser.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	settingsQuery := `
		INSERT INTO settings (
			id,
			snr_window_size,
			rate_of_degradation_window_size,
			average_seeing_window_size,
			critical_seeing_threshold,
			warning_seeing_threshold,
			critical_voltage_threshold,
			warning_voltage_threshold,
			wavelength_for_fried_parameters,
			temperature_scale,
			user_id,
			edge_id
		)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, gen_random_uuid())
	`
	_, err = tx.Exec(
		ctx,
		settingsQuery,
		cfg.SNRWindowSize,
		cfg.RateOfDegradationWindowSize,
		cfg.AverageSeeingWindowSize,
		cfg.CriticalSeeingThreshold,
		cfg.WarningSeeingThreshold,
		cfg.CriticalVoltageThreshold,
		cfg.WarningVoltageThreshold,
		float64(cfg.WavelengthForFriedParameters),
		cfg.TemperatureScale,
		createdUser.ID,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &createdUser, nil
}

func GetUserByEmail(pool *pgxpool.Pool, email string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	query := `
	SELECT id, email, password, created_at, updated_at
	FROM users
	WHERE email = $1
	`
	
	var user models.User
	err := pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.Password,
		&user.Avatar,
		&user.AccountStatus,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func GetUserByID(pool *pgxpool.Pool, id string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	query := `
	SELECT id, email, password, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user models.User
	err := pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.Password,
		&user.Avatar,
		&user.AccountStatus,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	
	return &user, nil
}