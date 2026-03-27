// Package models defines volatility calculation engines.
// Each model implements the VolEngine interface for finding implied volatility.
package models

import "github.com/quant/go-volsurf/pkg/types"

// VolEngine defines the interface for implied volatility calculation.
// Different pricing models (Black-Scholes, SABR, Heston, etc.) implement this interface.
//
// The interface is intentionally simple to allow easy composition and testing.
// For high-throughput applications, prefer passing raw floats rather than structs.
type VolEngine interface {
	// Solve calculates the implied volatility for a single market data point.
	// Returns the volatility or an error if calculation fails.
	Solve(data types.MarketData) (float64, error)

	// SolveBatch calculates implied volatilities for multiple data points concurrently.
	// This is optimized forbatch processing and should be preferred when processing
	// multiple quotes at once.
	// Implementations may use goroutines internally for parallelism.
	SolveBatch(data []types.MarketData) []types.VolResult
}

// VolEngineConfig holds common configuration for volatility engines.
type VolEngineConfig struct {
	// MinVol and MaxVol bound the volatility search space
	MinVol float64
	MaxVol float64

	// Tolerance for root-finding convergence
	Tolerance float64

	// MaxIter limits root-finding iterations
	MaxIter int
}

// DefaultVolEngineConfig provides sensible defaults.
func DefaultVolEngineConfig() VolEngineConfig {
	return VolEngineConfig{
		MinVol:    0.0001, //0.01% minimum
		MaxVol:    5.0,    // 500% maximum
		Tolerance: 1e-8,
		MaxIter:   100,
	}
}
