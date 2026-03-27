// Package types defines the core data structures for volatility surface calculations.
// These structures are designed to be cache-friendly (flat, no pointers where possible)
// and efficient for concurrent processing.
package types

import "time"

// OptionType distinguishes between Call and Put options.
type OptionType int

const (
	Call OptionType = iota
	Put
)

// String returns a human-readable representation of the OptionType.
func (o OptionType) String() string {
	if o == Call {
		return "Call"
	}
	return "Put"
}

// MarketData represents a single option quote from an external data source (API/DB).
// This structure is optimized for cache locality - all fields are value types.
type MarketData struct {
	// ID is a unique identifier for tracking results back to source data
	ID string

	// Underlying is the current price of the underlying asset
	Underlying float64

	// Strike is the option strike price
	Strike float64

	// Expiry is the option expiration date/time
	Expiry time.Time

	// Price is the market price of the option
	Price float64

	// RiskFreeRate is the risk-free interest rate (annualized)
	RiskFreeRate float64

	// Type indicates whether this is a Call or Put option
	Type OptionType

	// ValuationDate is "as of" date for calculations (defaults to time.Now() if zero)
	ValuationDate time.Time
}

// TimeToExpiry calculates years to expiration from thevaluation date.
// If ValuationDate is zero, uses current time.
func (m MarketData) TimeToExpiry() float64 {
	valDate := m.ValuationDate
	if valDate.IsZero() {
		valDate = time.Now()
	}

	duration := m.Expiry.Sub(valDate)
	return duration.Hours() / (365.25 * 24.0)
}

// VolResult is the output of the volatility calculation pipeline.
// Each result maps back to a MarketData input via ID.
type VolResult struct {
	// ID matches the input MarketData.ID
	ID string

	// ImpliedVol is the calculated implied volatility
	ImpliedVol float64

	// Error contains any error from the calculation
	Error error
}

// Quote represents a calibrated volatility point on a surface.
// This is used for surface fittingand interpolation.
type Quote struct {
	Strike float64
	Expiry float64 // Years to expiry
	Vol    float64 // Implied volatility
}

// SurfaceConfig holds configuration for volatility surface construction.
type SurfaceConfig struct {
	// MinVol and MaxVol bound the volatility search space
	MinVol float64
	MaxVol float64

	// Tolerance for numerical convergence
	Tolerance float64

	// MaxIterlimits root-finding iterations
	MaxIter int
}

// DefaultSurfaceConfig provides sensible defaults for surface construction.
var DefaultSurfaceConfig = SurfaceConfig{
	MinVol:    0.0001, // 0.01% minimum volatility
	MaxVol:    5.0,    // 500% maximum volatility
	Tolerance: 1e-8,
	MaxIter:   100,
}
