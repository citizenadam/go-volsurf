package roots

import (
	"math"
	"testing"
)

func TestBrent(t *testing.T) {
	tests := []struct {
		name      string
		f         func(float64) float64
		a, b      float64
		want      float64
		tolerance float64
		wantErr   bool
	}{
		{
			name:      "quadratic root",
			f:         func(x float64) float64 { return x*x - 4 },
			a:         0,
			b:         3,
			want:      2.0,
			tolerance: 1e-8,
		},
		{
			name:      "cubic root",
			f:         func(x float64) float64 { return x*x*x - 8 },
			a:         0,
			b:         3,
			want:      2.0,
			tolerance: 1e-8,
		},
		{
			name:      "sin function",
			f:         math.Sin,
			a:         2,
			b:         4,
			want:      math.Pi,
			tolerance: 1e-8,
		},
		{
			name:      "exponential",
			f:         func(x float64) float64 { return math.Exp(x) - 1 },
			a:         -1,
			b:         1,
			want:      0.0,
			tolerance: 1e-8,
		},
		{
			name:      "linear function",
			f:         func(x float64) float64 { return 3*x - 6 },
			a:         0,
			b:         5,
			want:      2.0,
			tolerance: 1e-8,
		},
		{
			name:    "not bracketed",
			f:       func(x float64) float64 { return x*x + 1 },
			a:       0,
			b:       1,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Brent(tt.f, tt.a, tt.b, tt.tolerance, 100)

			if tt.wantErr {
				if err == nil {
					t.Error("Brent() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Brent() error = %v", err)
			}

			if math.Abs(got-tt.want) > tt.tolerance {
				t.Errorf("Brent() = %v, want %v (tolerance %v)", got, tt.want, tt.tolerance)
			}
		})
	}
}

func TestBrentImpliedVolContext(t *testing.T) {
	// Simulate finding implied volatility
	// Given: Call option with S=100, K=100, T=1, r=0.05
	// Market price corresponds to sigma = 0.2
	S, K, T, r, trueSigma := 100.0, 100.0, 1.0, 0.05, 0.2

	// Black-Scholes price at true sigma
	d1 := (math.Log(S/K) + (r+trueSigma*trueSigma/2)*T) / (trueSigma * math.Sqrt(T))
	d2 := d1 - trueSigma*math.Sqrt(T)
	marketPrice := S*math.Pow(math.E, -r*T)*0.5*(1+math.Erf(d2/math.Sqrt(2))) -
		S*math.Pow(math.E, -r*T)*0.5*(1+math.Erf(d1/math.Sqrt(2)))

	// Actually use standard BS formula
	d1 = (math.Log(S/K) + (r+trueSigma*trueSigma/2)*T) / (trueSigma * math.Sqrt(T))
	d2 = d1 - trueSigma*math.Sqrt(T)
	normalCDF := func(x float64) float64 {
		return 0.5 * (1 + math.Erf(x/math.Sqrt(2)))
	}
	marketPrice = S*normalCDF(d1) - K*math.Exp(-r*T)*normalCDF(d2)

	// Objective: find sigma where BS price = market price
	objective := func(sigma float64) float64 {
		d1 := (math.Log(S/K) + (r+sigma*sigma/2)*T) / (sigma * math.Sqrt(T))
		d2 := d1 - sigma*math.Sqrt(T)
		return S*normalCDF(d1) - K*math.Exp(-r*T)*normalCDF(d2) - marketPrice
	}

	// Find root
	impliedVol, err := Brent(objective, 0.001, 5.0, 1e-8, 100)
	if err != nil {
		t.Fatalf("Brent() error = %v", err)
	}

	if math.Abs(impliedVol-trueSigma) > 1e-6 {
		t.Errorf("Implied vol = %v, want %v", impliedVol, trueSigma)
	}
}

func TestBrentConvergence(t *testing.T) {
	// Test that Brent converges with fewer iterations
	f := func(x float64) float64 { return x*x - 2 }

	root, err := Brent(f, 0, 2, 1e-10, 10)
	if err != nil {
		t.Fatalf("Brent() error = %v", err)
	}

	if math.Abs(root-math.Sqrt(2)) > 1e-10 {
		t.Errorf("Brent() = %v, want sqrt(2) ≈ %v", root, math.Sqrt(2))
	}
}

func TestBrentEdgeCases(t *testing.T) {
	t.Run("root at endpoint", func(t *testing.T) {
		f := func(x float64) float64 { return x }
		root, err := Brent(f, 0, 1, 1e-8, 100)
		if err != nil {
			t.Fatalf("Brent() error = %v", err)
		}
		if math.Abs(root) > 1e-8 {
			t.Errorf("Brent() = %v, want 0", root)
		}
	})

	t.Run("root near endpoint", func(t *testing.T) {
		f := func(x float64) float64 { return x - 0.001 }
		root, err := Brent(f, -1, 1, 1e-8, 100)
		if err != nil {
			t.Fatalf("Brent() error = %v", err)
		}
		if math.Abs(root-0.001) > 1e-6 {
			t.Errorf("Brent() = %v, want 0.001", root)
		}
	})
}
