package models

import (
	"math"

	"github.com/quant/go-volsurf/pkg/types"
)

// SVIParams holds the parameters for the SVI (Stochastic Volatility Inspired) model.
// The raw SVI parameterization is:
//
//	w(k) = a + b * (rho*(k-m) + sqrt((k-m)^2 + sigma^2))
//
// where k = log(K/F) is log-moneyness and w = sigma^2 * T istotal variance.
type SVIParams struct {
	// A is the vertical shift
	A float64

	// B is the slope (must be > 0)
	B float64

	// Rho is the correlation (-1 < rho < 1)
	Rho float64

	// Sigma controls the curvature at the money (must be > 0)
	Sigma float64

	// M is the location of the minimum
	M float64
}

// Validate checks if SVI parameters are within valid bounds.
func (p SVIParams) Validate() error {
	if p.B <= 0 {
		return ErrInvalidParameters
	}
	if p.Sigma <= 0 {
		return ErrInvalidParameters
	}
	if p.Rho <= -1 || p.Rho >= 1 {
		return ErrInvalidParameters
	}
	return nil
}

// TotalVariance computes total variance w(k) = T * sigma^2 for a given log-moneyness.
// This is the core SVI formula.
func (p SVIParams) TotalVariance(k float64) float64 {
	inner := k - p.M
	return p.A + p.B*(p.Rho*inner+math.Sqrt(inner*inner+p.Sigma*p.Sigma))
}

// Volatility computes the implied volatility sigma for a given log-moneyness and time to expiry.
// sigma = sqrt(w(k) / T)
func (p SVIParams) Volatility(k, T float64) (float64, error) {
	if T <= 0 {
		return 0, ErrInvalidExpiry
	}

	w := p.TotalVariance(k)
	if w < 0 {
		return 0, ErrInvalidParameters
	}

	return math.Sqrt(w / T), nil
}

// SVISurface implements VolEngine for SVI model.
// Unlike BSEngine which calculates IV from option prices,
// SVISurface generates volatilities from a parametric surface.
type SVISurface struct {
	params map[float64]SVIParams // Params keyed by expiry (years)
	config VolEngineConfig
}

// NewSVISurface creates a new SVI surface with no initial parameters.
// Use Calibrate() or SetParams() to add parameters.
func NewSVISurface() *SVISurface {
	return &SVISurface{
		params: make(map[float64]SVIParams),
		config: DefaultVolEngineConfig(),
	}
}

// SetParams sets SVI parameters for a specific expiry.
// This is useful when parameters come from external calibration.
func (s *SVISurface) SetParams(expiry float64, params SVIParams) error {
	if err := params.Validate(); err != nil {
		return err
	}
	s.params[expiry] = params
	return nil
}

// GetParams returns SVI parameters for a given expiry.
func (s *SVISurface) GetParams(expiry float64) (SVIParams, bool) {
	params, ok := s.params[expiry]
	return params, ok
}

// Solve returns the SVI-implied volatility for the given market data.
// Note: This assumes SVI parameters have been calibrated for the expiry.
// For calibration from market quotes, use the Calibrate method.
func (s *SVISurface) Solve(data types.MarketData) (float64, error) {
	T := data.TimeToExpiry()
	params, ok := s.params[T]
	if !ok {
		return 0, ErrCalibrationFailed
	}

	// Compute log-moneyness k = log(K/F)
	// Using underlying as forward for simplicity
	k := math.Log(data.Strike / data.Underlying)

	return params.Volatility(k, T)
}

// SolveBatch processes multiple data points.
func (s *SVISurface) SolveBatch(data []types.MarketData) []types.VolResult {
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

// SVICalibrator calibrates SVI parameters from market quotes.
type SVICalibrator struct {
	config VolEngineConfig
}

// NewSVICalibrator creates a new SVI calibrator.
func NewSVICalibrator() *SVICalibrator {
	return &SVICalibrator{
		config: DefaultVolEngineConfig(),
	}
}

// Calibrate fits SVI parameters to a set of options for a single expiry.
// This uses Levenberg-Marquardt or similar optimization.
//
// _quotes: slice of (strike, expiry, vol) points
// Returns calibrated parameters or error.
func (c *SVICalibrator) Calibrate(quotes []types.Quote) (SVIParams, error) {
	// This is a placeholder - full implementation would use
	// gonum optimize package for Levenberg-Marquardt
	//
	// The objective minimizes sum of squared differences
	// between SVI-implied vols and market vols
	//
	// Constraints:
	// - b > 0
	// - sigma > 0
	// - |rho| < 1
	// -蝴蝶套利条件

	return SVIParams{}, ErrCalibrationFailed
}
