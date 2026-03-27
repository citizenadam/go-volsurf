package models

import "errors"

var (
	// ErrArbitrageViolation is returned when option price violates no-arbitrage bounds
	ErrArbitrageViolation = errors.New("option price violates no-arbitrage bounds")

	// ErrInvalidExpiry is returned when time to expiry is zero or negative
	ErrInvalidExpiry = errors.New("invalid time to expiry")

	// ErrCalibrationFailed is returned when model calibration fails
	ErrCalibrationFailed = errors.New("model calibration failed")

	// ErrInvalidParameters is returned when model parameters are invalid
	ErrInvalidParameters = errors.New("invalid model parameters")
)
