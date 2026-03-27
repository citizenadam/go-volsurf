// Package pricing provides option pricing models.
// Black-Scholes is the foundation for calculating theoretical option prices
// which is then inverted to find implied volatility.
package pricing

import (
	"math"
)

const (
	// Small value used to handle edge cases in division/normal CDF
	epsilon = 1e-10
)

// NormalCDF computes the cumulative distribution function for a standard normal distribution.
// This uses an approximationalgorithm for performance (Abramowitz and Stegun).
//
// For high-throughput applications, consider using faster approximations
// or SIMD-optimized implementations.
func NormalCDF(x float64) float64 {
	// Constants for the approximation
	const (
		a1 = 0.254829592
		a2 = -0.284496736
		a3 = 1.421413741
		a4 = -1.453152027
		a5 = 1.061405429
		p  = 0.3275911
	)

	// Save the sign of x
	sign := 1.0
	if x < 0 {
		sign = -1.0
	}
	x = math.Abs(x) / math.Sqrt2

	// Approximation using Abramowitz and Stegun formula 7.1.26
	t := 1.0 / (1.0 + p*x)
	y := 1.0 - (((((a5*t+a4)*t)+a3)*t+a2)*t+a1)*t*math.Exp(-x*x)

	return 0.5 * (1.0 + sign*y)
}

// NormalPDF computes the probability density function for a standard normal.
func NormalPDF(x float64) float64 {
	return math.Exp(-x*x/2.0) / math.Sqrt(2.0*math.Pi)
}

// BlackScholes calculates the theoretical price of a European option.
//
// Parameters:
//   - S: underlying asset price
//   - K: strike price
//   - T: time to expiration in years
//   - r: risk-free interest rate (annualized)
//   - sigma: volatility (annualized)
//   - isCall: true for call option, false for put
//
// Returns the option price.
func BlackScholes(S, K, T, r, sigma float64, isCall bool) float64 {
	// Handle edge cases
	if S <= epsilon {
		return 0.0
	}
	if K <= epsilon {
		if isCall {
			return S
		}
		return 0.0
	}
	if T <= epsilon {
		// At expiration, return intrinsic value
		if isCall {
			return math.Max(0.0, S-K)
		}
		return math.Max(0.0, K-S)
	}
	if sigma <= epsilon {
		// Zero volatility: option worth intrinsic value
		if isCall {
			return math.Max(0.0, S-math.Exp(-r*T)*K)
		}
		return math.Max(0.0, math.Exp(-r*T)*K-S)
	}

	d1 := (math.Log(S/K) + (r+sigma*sigma/2.0)*T) / (sigma * math.Sqrt(T))
	d2 := d1 - sigma*math.Sqrt(T)

	discount := math.Exp(-r * T)

	if isCall {
		return S*NormalCDF(d1) - K*discount*NormalCDF(d2)
	}
	return K*discount*NormalCDF(-d2) - S*NormalCDF(-d1)
}

// BlackScholesDelta calculates the option delta (sensitivity to underlying price).
func BlackScholesDelta(S, K, T, r, sigma float64, isCall bool) float64 {
	if T <= epsilon || sigma <= epsilon {
		if isCall {
			if S > K {
				return 1.0
			}
			return 0.0
		}
		if S < K {
			return -1.0
		}
		return 0.0
	}

	d1 := (math.Log(S/K) + (r+sigma*sigma/2.0)*T) / (sigma * math.Sqrt(T))

	if isCall {
		return NormalCDF(d1)
	}
	return NormalCDF(d1) - 1.0
}

// BlackScholesVega calculates the option vega (sensitivity to volatility).
// Vega is the same for calls and puts.
func BlackScholesVega(S, K, T, r, sigma float64) float64 {
	if T <= epsilon || sigma <= epsilon || S <= epsilon {
		return 0.0
	}

	d1 := (math.Log(S/K) + (r+sigma*sigma/2.0)*T) / (sigma * math.Sqrt(T))
	return S * NormalPDF(d1) * math.Sqrt(T)
}

// IntrinsicValue returns the intrinsic value of an option.
// For calls: max(0, S - K)
// For puts: max(0, K - S)
func IntrinsicValue(S, K float64, isCall bool) float64 {
	if isCall {
		return math.Max(0.0, S-K)
	}
	return math.Max(0.0, K-S)
}

// IsArbitrage returns true if the option price violates no-arbitrage bounds.
// An option price below intrinsic value indicates an arbitrage opportunity.
func IsArbitrage(S, K, price float64, isCall bool) bool {
	intrinsic := IntrinsicValue(S, K, isCall)
	return price < intrinsic-epsilon
}
