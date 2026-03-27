package models

import (
	"github.com/quant/go-volsurf/pkg/pricing"
	"github.com/quant/go-volsurf/pkg/roots"
	"github.com/quant/go-volsurf/pkg/types"
)

// BSEngine implements VolEngine using Black-Scholes model with Brent's method.
// This is the standard approach for calculating implied volatility from option prices.
//
// Thread-safe: Multiple goroutines can call Solve concurrently.
type BSEngine struct {
	config VolEngineConfig
}

// NewBSEngine creates a new Black-Scholes volatility engine with default configuration.
func NewBSEngine() *BSEngine {
	return &BSEngine{
		config: DefaultVolEngineConfig(),
	}
}

// NewBSEngineWithConfig creates a new Black-Scholes volatility engine with custom configuration.
func NewBSEngineWithConfig(config VolEngineConfig) *BSEngine {
	return &BSEngine{
		config: config,
	}
}

// Solve calculates implied volatility for a single option using Brent's method.
//
// The algorithm:
// 1. Check for arbitrage (price < intrinsic value) - return error immediately
// 2. Use Brent's method to find sigma where: BS(S, K, T, r, sigma) - marketPrice = 0
//
// This is the "fast path" optimization mentioned in the design - we skip expensive
// numerical methods if the price is clearly invalid.
func (e *BSEngine) Solve(data types.MarketData) (float64, error) {
	T := data.TimeToExpiry()

	// Fast path: check for arbitrage violation
	if pricing.IsArbitrage(data.Underlying, data.Strike, data.Price, data.Type == types.Call) {
		return 0, ErrArbitrageViolation
	}

	// Fast path: check for zero or negative expiry
	if T <= 0 {
		return 0, ErrInvalidExpiry
	}

	// Objective function: find sigma such that BS price= market price
	objective := func(sigma float64) float64 {
		return pricing.BlackScholes(
			data.Underlying,
			data.Strike,
			T,
			data.RiskFreeRate,
			sigma,
			data.Type == types.Call,
		) - data.Price
	}

	// Use Brent's method to find the root
	vol, err := roots.Brent(objective, e.config.MinVol, e.config.MaxVol, e.config.Tolerance, e.config.MaxIter)
	if err != nil {
		return 0, err
	}

	return vol, nil
}

// SolveBatch calculates implied volatilities for multiple options.
// For BSEngine, this processes each data point sequentially.
// For concurrent processing, use the SurfaceProcessor which wraps this with worker pools.
func (e *BSEngine) SolveBatch(data []types.MarketData) []types.VolResult {
	results := make([]types.VolResult, len(data))
	for i, d := range data {
		iv, err := e.Solve(d)
		results[i] = types.VolResult{
			ID:         d.ID,
			ImpliedVol: iv,
			Error:      err,
		}
	}
	return results
}

// SetConfig updates the engine configuration.
func (e *BSEngine) SetConfig(config VolEngineConfig) {
	e.config = config
}

// GetConfig returns the current configuration.
func (e *BSEngine) GetConfig() VolEngineConfig {
	return e.config
}
