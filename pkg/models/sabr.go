package models

import (
	"math"

	"github.com/quant/go-volsurf/pkg/types"
)

// SABRParams holds parameters for the SABR (Stochastic Alpha Beta Rho) model.
//
// The SABR model describes the dynamics of the forward rate and its volatility:
// dF = sigma * F^beta * dW1
// d(sigma) = alpha * sigma * dW2
// with correlation rho between W1 and W2.
type SABRParams struct {
	// Alpha is the volatility of volatility
	Alpha float64

	// Beta is the elasticity (0 <= beta <= 1)
	// beta = 0: normal model
	// beta = 1: lognormal model
	Beta float64

	// Rho is the correlation between forward and volatility (-1 < rho < 1)
	Rho float64

	// Nu is the vol-of-vol (alternative parameterization to alpha)
	// Often denoted as "v" or "volvol"
	Nu float64
}

// Validate checks if SABR parameters are within valid bounds.
func (p SABRParams) Validate() error {
	if p.Alpha <= 0 {
		return ErrInvalidParameters
	}
	if p.Beta < 0 || p.Beta > 1 {
		return ErrInvalidParameters
	}
	if p.Rho <= -1 || p.Rho >= 1 {
		return ErrInvalidParameters
	}
	if p.Nu < 0 {
		return ErrInvalidParameters
	}
	return nil
}

// SABRSurface implements VolEngine for the SABR model.
type SABRSurface struct {
	params map[float64]SABRParams // Params keyed by expiry (years)
	config VolEngineConfig
}

// NewSABRSurface creates a new SABR surface.
func NewSABRSurface() *SABRSurface {
	return &SABRSurface{
		params: make(map[float64]SABRParams),
		config: DefaultVolEngineConfig(),
	}
}

// SetParams sets SABR parameters for a specific expiry.
func (s *SABRSurface) SetParams(expiry float64, params SABRParams) error {
	if err := params.Validate(); err != nil {
		return err
	}
	s.params[expiry] = params
	return nil
}

// GetParams returns SABR parameters for a given expiry.
func (s *SABRSurface) GetParams(expiry float64) (SABRParams, bool) {
	params, ok := s.params[expiry]
	return params, ok
}

// impliedVolHagan computes implied volatility using Hagan's asymptotic formula.
// This is the standard approximation for SABR implied vol.
//
// Reference: Hagan et al., "Managing Smile Risk", Wilmott Magazine, 2002
func (p SABRParams) impliedVolHagan(F, K, T float64) float64 {
	// Edge case: ATM
	if math.Abs(K-F) < 1e-10 {
		return p.atmVol(F, T)
	}

	// Log-moneyness
	z := (p.Nu / p.Alpha) * (math.Pow(F, 1-p.Beta) - math.Pow(K, 1-p.Beta)) / (1 - p.Beta)
	x := math.Log(F / K)

	// Hagan's formula approximation
	// sigma_B = alpha / (F^(1-beta) * (1 + ...))
	// (simplified - full formula has more terms)

	val := p.Alpha / (math.Pow(F, 1-p.Beta) * (1 + (1-p.Beta)*(1-p.Beta)/24*p.Alpha*p.Alpha/math.Pow(F, 2-2*p.Beta)*T +
		p.Rho*p.Beta*p.Nu*p.Alpha/(4*math.Pow(F, 1-p.Beta))*T +
		(2-3*p.Rho*p.Rho)/24*p.Nu*p.Nu*T))

	// Adjust for smile
	if math.Abs(x) > 1e-10 {
		sqrtOneMinus2RhoZ := math.Sqrt(1 - 2*p.Rho*z + z*z)
		impliedVol := val * z / (x * sqrtOneMinus2RhoZ)
		return impliedVol
	}

	return val
}

// atmVol computes ATM volatility using Hagan's formula.
func (p SABRParams) atmVol(F, T float64) float64 {
	// ATM volatility simplified formula
	alpha := p.Alpha
	beta := p.Beta
	rho := p.Rho
	nu := p.Nu

	// Hagan's ATM formula
	Fbeta := math.Pow(F, 1-beta)

	term1 := alpha / Fbeta
	term2 := 1 + (beta*(beta-1)*alpha*alpha/(24*Fbeta*Fbeta)+rho*beta*nu*alpha/(4*Fbeta)+(2-3*rho*rho)*nu*nu/24)*T

	return term1 * term2
}

// ImpliedVol computes the SABR implied volatility.
func (p SABRParams) ImpliedVol(F, K, T float64) (float64, error) {
	if T <= 0 {
		return 0, ErrInvalidExpiry
	}
	if F <= 0 || K <= 0 {
		return 0, ErrInvalidParameters
	}

	return p.impliedVolHagan(F, K, T), nil
}

// Solve returns the SABR-implied volatility for the given market data.
func (s *SABRSurface) Solve(data types.MarketData) (float64, error) {
	T := data.TimeToExpiry()

	params, ok := s.params[T]
	if !ok {
		return 0, ErrCalibrationFailed
	}

	return params.ImpliedVol(data.Underlying, data.Strike, T)
}

// SolveBatch processes multiple data points.
func (s *SABRSurface) SolveBatch(data []types.MarketData) []types.VolResult {
	results := make([]types.VolResult, len(data))
	for i, d := range data {
		iv, err := s.Solve(d)
		results[i] = types.VolResult{
			ID:         d.ID,
			ImpliedVol: iv,
			Error:      err,
		}
	}
	return results
}

// SABRCalibrator calibrates SABR parameters from market quotes.
type SABRCalibrator struct {
	config VolEngineConfig
}

// NewSABRCalibrator creates a new SABR calibrator.
func NewSABRCalibrator() *SABRCalibrator {
	return &SABRCalibrator{
		config: DefaultVolEngineConfig(),
	}
}

// Calibrate fits SABR parameters to market implied volatilities.
//
// The calibration typically:
// 1. Fixes beta based on market conventions (often 0.5 for rates)
// 2. Fits alpha, rho, nu to minimize squared error vs market vols
func (c *SABRCalibrator) Calibrate(quotes []types.Quote, beta float64) (SABRParams, error) {
	// Placeholder - full implementation uses optimization
	// to minimize:
	// sum (sigma_SABR(F, K_i, T) - sigma_market_i)^2
	//
	// Constraints:
	// - alpha > 0
	// - 0 <= beta <= 1
	// - |rho| < 1
	// - nu > 0

	return SABRParams{Beta: beta}, ErrCalibrationFailed
}
