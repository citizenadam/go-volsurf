// Package roots provides root-finding algorithms for numerical computations.
// Brent's method is preferred for implied volatility calculation as it combines
// the reliability of bisection with the speed of the secant method.
package roots

import (
	"errors"
	"math"
)

var (
	// ErrNoConvergence is returned when root-finding fails to converge
	ErrNoConvergence = errors.New("root-finding failed to converge")

	// ErrNotBracketed is returned when the root is not bracketed by the interval
	ErrNotBracketed = errors.New("root is not bracketed by the interval")

	// ErrMaxIterations is returned when max iterations exceeded
	ErrMaxIterations = errors.New("maximum iterations exceeded")
)

// Brent finds a root of function f in the interval [a, b] using Brent's method.
// The root must be bracketed: f(a) and f(b) must have opposite signs.
//
// Brent's method combines:
// - Bisection: guaranteed convergence, slow
// - Secant method: fast convergence
// - Inverse quadratic interpolation: fastest when applicable
//
// This makes it ideal for finding implied volatilities where:
// - No derivative is available
// - Convergence must be guaranteed
// - Speed matters for high-throughput calculations
//
// Parameters:
//   - f: the function to find root of
//   - a, b: interval that brackets the root (f(a) * f(b) < 0)
//   - tol: tolerance for convergence (e.g., 1e-8)
//   - maxIter: maximum iterations (0 uses default of 100)
//
// Returns the root x where |f(x)| < tol
func Brent(f func(float64) float64, a, b, tol float64, maxIter int) (float64, error) {
	if maxIter <= 0 {
		maxIter = 100
	}

	fa := f(a)
	fb := f(b)

	// Check if root is bracketed
	if fa*fb > 0 {
		return 0, ErrNotBracketed
	}

	// If already at root, return early
	if math.Abs(fa) < tol {
		return a, nil
	}
	if math.Abs(fb) < tol {
		return b, nil
	}

	// Rename to align with Brent's algorithm convention
	// b is always the best approximation
	if math.Abs(fa) < math.Abs(fb) {
		a, b = b, a
		fa, fb = fb, fa
	}

	c := a
	fc := fa
	d := a // Previous c, used for interpolation conditions
	mflag := true
	var s, fs float64

	for i := 0; i < maxIter; i++ {
		// Check convergence
		if math.Abs(fb) < tol {
			return b, nil
		}

		// Convergence check using interval size
		if math.Abs(b-a) < tol {
			return b, nil
		}

		// Try inverse quadratic interpolation
		if fa != fc && fb != fc {
			// Inverse quadratic interpolation
			s = a*fb*fc/((fa-fb)*(fa-fc)) +
				b*fa*fc/((fb-fa)*(fb-fc)) +
				c*fa*fb/((fc-fa)*(fc-fb))
		} else {
			// Secant method
			s = b - fb*(b-a)/(fb-fa)
		}

		// Conditions for accepting s
		// s must be between b and (3*a+b)/4 for bisection backup
		temp := (3*a + b) / 2.0

		cond1 := (s < temp && s > b) || (s > temp && s < b)
		cond2 := mflag && math.Abs(s-b) >= math.Abs(b-c)/2.0
		cond3 := !mflag && math.Abs(s-b) >= math.Abs(c-d)/2.0

		if !(cond1 && !cond2 && !cond3) {
			// Bisection
			s = (a + b) / 2.0
			mflag = true
		} else {
			mflag = false
		}

		fs = f(s)

		if math.IsNaN(fs) || math.IsInf(fs, 0) {
			// Fall back to bisection
			s = (a + b) / 2.0
			fs = f(s)
		}

		// Update d for next iteration's condition
		d = c
		c = b
		fc = fb

		if fa*fs < 0 {
			b = s
			fb = fs
		} else {
			a = s
			fa = fs
		}

		// Ensure b is best approximation
		if math.Abs(fa) < math.Abs(fb) {
			a, b = b, a
			fa, fb = fb, fa
		}
	}

	return b, ErrMaxIterations
}
