package pricing

import (
	"math"
	"testing"
)

func TestNormalCDF(t *testing.T) {
	tests := []struct {
		name string
		x    float64
		want float64
	}{
		{"zero", 0, 0.5},
		{"positive", 1.0, 0.841344746},
		{"negative", -1.0, 0.158655254},
		{"large positive", 3.0, 0.998650102},
		{"large negative", -3.0, 0.001349898},
	}

	tolerance := 1e-6

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalCDF(tt.x)
			if math.Abs(got-tt.want) > tolerance {
				t.Errorf("NormalCDF(%v) = %v, want %v", tt.x, got, tt.want)
			}
		})
	}
}

func TestBlackScholes(t *testing.T) {
	tests := []struct {
		name              string
		S, K, T, r, sigma float64
		isCall            bool
		// Approximate expected values
		wantRange [2]float64
	}{
		{
			name:      "ATM call",
			S:         100.0,
			K:         100.0,
			T:         1.0,
			r:         0.05,
			sigma:     0.2,
			isCall:    true,
			wantRange: [2]float64{10.0, 11.0},
		},
		{
			name:      "ATM put",
			S:         100.0,
			K:         100.0,
			T:         1.0,
			r:         0.05,
			sigma:     0.2,
			isCall:    false,
			wantRange: [2]float64{5.0, 6.0},
		},
		{
			name:      "ITM call",
			S:         110.0,
			K:         100.0,
			T:         1.0,
			r:         0.05,
			sigma:     0.2,
			isCall:    true,
			wantRange: [2]float64{16.0, 18.0},
		},
		{
			name:      "OTM call",
			S:         90.0,
			K:         100.0,
			T:         1.0,
			r:         0.05,
			sigma:     0.2,
			isCall:    true,
			wantRange: [2]float64{2.0, 7.0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BlackScholes(tt.S, tt.K, tt.T, tt.r, tt.sigma, tt.isCall)

			if got < tt.wantRange[0] || got > tt.wantRange[1] {
				t.Errorf("BlackScholes() = %v, want range [%v, %v]", got, tt.wantRange[0], tt.wantRange[1])
			}
		})
	}
}

func TestBlackScholesPutCallParity(t *testing.T) {
	// Put-call parity: C - P = S - K*exp(-rT)
	S, K, T, r, sigma := 100.0, 100.0, 1.0, 0.05, 0.2

	call := BlackScholes(S, K, T, r, sigma, true)
	put := BlackScholes(S, K, T, r, sigma, false)

	parity := call - put
	expected := S - K*math.Exp(-r*T)

	tolerance := 1e-6
	if math.Abs(parity-expected) > tolerance {
		t.Errorf("Put-call parity violation: C-P = %v, S-K*exp(-rT) = %v", parity, expected)
	}
}

func TestBlackScholesEdgeCases(t *testing.T) {
	t.Run("zero underlying", func(t *testing.T) {
		price := BlackScholes(0, 100, 1, 0.05, 0.2, true)
		if price != 0 {
			t.Errorf("BlackScholes(0, ...) = %v, want 0", price)
		}
	})

	t.Run("zero strike", func(t *testing.T) {
		// Call with K=0 should be worth S
		callPrice := BlackScholes(100, 0, 1, 0.05, 0.2, true)
		if callPrice != 100 {
			t.Errorf("BlackScholes call K=0 = %v, want S=100", callPrice)
		}

		// Put with K=0 should be worthless
		putPrice := BlackScholes(100, 0, 1, 0.05, 0.2, false)
		if putPrice != 0 {
			t.Errorf("BlackScholes put K=0 = %v, want 0", putPrice)
		}
	})

	t.Run("zero expiry", func(t *testing.T) {
		// At expiry, option worth intrinsic value
		callITM := BlackScholes(110, 100, 0, 0.05, 0.2, true)
		if callITM != 10 {
			t.Errorf("BlackScholes call at expiry = %v, want 10", callITM)
		}

		callOTM := BlackScholes(90, 100, 0, 0.05, 0.2, true)
		if callOTM != 0 {
			t.Errorf("BlackScholes OTM call at expiry = %v, want 0", callOTM)
		}
	})

	t.Run("zero volatility", func(t *testing.T) {
		// With zero vol, call worth S - K*exp(-rT) if positive
		call := BlackScholes(110, 100, 1, 0.05, 0, true)
		expected := math.Max(0, 110-100*math.Exp(-0.05))
		if math.Abs(call-expected) > 1e-6 {
			t.Errorf("BlackScholes call sigma=0 = %v, want %v", call, expected)
		}
	})
}

func TestBlackScholesVega(t *testing.T) {
	S, K, T, r, sigma := 100.0, 100.0, 1.0, 0.05, 0.2

	vega := BlackScholesVega(S, K, T, r, sigma)

	// Vega shouldbe positive for ATM options
	if vega <= 0 {
		t.Errorf("Vega = %v, should be positive", vega)
	}

	// Vega should be roughly 0.4 * S * sqrt(T) for ATM
	// Actual vega is approximately 37.5 for these parameters
	if vega < 30 || vega > 45 {
		t.Errorf("Vega = %v, expected range [30, 45]", vega)
	}
}

func TestBlackScholesDelta(t *testing.T) {
	S, K, T, r, sigma := 100.0, 100.0, 1.0, 0.05, 0.2

	callDelta := BlackScholesDelta(S, K, T, r, sigma, true)
	putDelta := BlackScholesDelta(S, K, T, r, sigma, false)

	// ATM call delta should be around 0.5-0.6
	if callDelta < 0.4 || callDelta > 0.7 {
		t.Errorf("ATM call delta = %v, expected around 0.5-0.6", callDelta)
	}

	// Put delta should be call delta - 1
	if math.Abs(putDelta-(callDelta-1)) > 1e-6 {
		t.Errorf("Put delta = %v, expected %v", putDelta, callDelta-1)
	}
}

func TestIntrinsicValue(t *testing.T) {
	tests := []struct {
		name   string
		S, K   float64
		isCall bool
		want   float64
	}{
		{"ITM call", 110, 100, true, 10},
		{"OTM call", 90, 100, true, 0},
		{"ATM call", 100, 100, true, 0},
		{"ITM put", 90, 100, false, 10},
		{"OTM put", 110, 100, false, 0},
		{"ATM put", 100, 100, false, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IntrinsicValue(tt.S, tt.K, tt.isCall)
			if got != tt.want {
				t.Errorf("IntrinsicValue() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsArbitrage(t *testing.T) {
	// Price below intrinsic value = arbitrage
	if !IsArbitrage(100, 90, 5, true) { // Call ITM, intrinsic = 10, price = 5
		t.Error("Expected arbitrage for call price below intrinsic")
	}

	// Price above intrinsic = noarbitrage
	if IsArbitrage(100, 90, 15, true) {
		t.Error("Expected no arbitrage for call price above intrinsic")
	}

	// OTM call with any positive price = no arbitrage
	if IsArbitrage(90, 100, 1, true) {
		t.Error("Expected no arbitrage for OTM call")
	}
}
