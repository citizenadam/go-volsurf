package models

import (
	"math"
	"testing"
	"time"

	"github.com/quant/go-volsurf/pkg/types"
)

func TestBSEngine_Solve(t *testing.T) {
	engine := NewBSEngine()

	// Create test data for ATM call option
	expiry := time.Now().Add(365 * 24 * time.Hour) // 1 year

	tests := []struct {
		name      string
		data      types.MarketData
		wantRange [2]float64 // Expected IV range
		wantErr   bool
	}{
		{
			name: "ATM call",
			data: types.MarketData{
				ID:           "test1",
				Underlying:   100.0,
				Strike:       100.0,
				Expiry:       expiry,
				Price:        10.45, // Approximate BS price with sigma=0.2
				RiskFreeRate: 0.05,
				Type:         types.Call,
			},
			wantRange: [2]float64{0.18, 0.22},
		},
		{
			name: "OTM call",
			data: types.MarketData{
				ID:           "test2",
				Underlying:   100.0,
				Strike:       110.0,
				Expiry:       expiry,
				Price:        3.5,
				RiskFreeRate: 0.05,
				Type:         types.Call,
			},
			wantRange: [2]float64{0.10, 0.30},
		},
		{
			name: "ITM put",
			data: types.MarketData{
				ID:           "test3",
				Underlying:   100.0,
				Strike:       110.0,
				Expiry:       expiry,
				Price:        12.0,
				RiskFreeRate: 0.05,
				Type:         types.Put,
			},
			wantRange: [2]float64{0.18, 0.25},
		},
		{
			name: "arbitrage violation",
			data: types.MarketData{
				ID:           "test4",
				Underlying:   100.0,
				Strike:       90.0,
				Expiry:       expiry,
				Price:        5.0, // Below intrinsic value of 10
				RiskFreeRate: 0.05,
				Type:         types.Call,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iv, err := engine.Solve(tt.data)

			if tt.wantErr {
				if err == nil {
					t.Error("BSEngine.Solve() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("BSEngine.Solve() error = %v", err)
			}

			if iv < tt.wantRange[0] || iv > tt.wantRange[1] {
				t.Errorf("BSEngine.Solve() IV = %v, want range [%v, %v]", iv, tt.wantRange[0], tt.wantRange[1])
			}
		})
	}
}

func TestBSEngine_SolveBatch(t *testing.T) {
	engine := NewBSEngine()

	expiry := time.Now().Add(365 * 24 * time.Hour)

	data := []types.MarketData{
		{
			ID:           "batch1",
			Underlying:   100.0,
			Strike:       100.0,
			Expiry:       expiry,
			Price:        10.45,
			RiskFreeRate: 0.05,
			Type:         types.Call,
		},
		{
			ID:           "batch2",
			Underlying:   100.0,
			Strike:       100.0,
			Expiry:       expiry,
			Price:        5.57,
			RiskFreeRate: 0.05,
			Type:         types.Put,
		},
	}

	results := engine.SolveBatch(data)

	if len(results) != len(data) {
		t.Fatalf("SolveBatch returned %d results, want %d", len(results), len(data))
	}

	for i, result := range results {
		if result.ID != data[i].ID {
			t.Errorf("Result ID mismatch: got %v, want %v", result.ID, data[i].ID)
		}
		if result.Error != nil {
			t.Errorf("Result %d error: %v", i, result.Error)
		}
		if result.ImpliedVol <= 0 {
			t.Errorf("Result %d implied vol = %v, want positive", i, result.ImpliedVol)
		}
	}
}

func TestBSEngine_KnownValues(t *testing.T) {
	engine := NewBSEngine()

	// Test with a known option price
	// For S=100, K=100, T=1, r=0.05, sigma=0.25
	// BS call price ≈ 12.34
	expiry := time.Now().Add(365 * 24 * time.Hour)

	data := types.MarketData{
		ID:           "known",
		Underlying:   100.0,
		Strike:       100.0,
		Expiry:       expiry,
		Price:        12.34,
		RiskFreeRate: 0.05,
		Type:         types.Call,
	}

	iv, err := engine.Solve(data)
	if err != nil {
		t.Fatalf("Solve() error = %v", err)
	}

	expected := 0.25
	tolerance := 0.01

	if math.Abs(iv-expected) > tolerance {
		t.Errorf("Implied vol = %v, want approx %v (tolerance %v)", iv, expected, tolerance)
	}
}

func TestBSEngineConfig(t *testing.T) {
	customConfig := VolEngineConfig{
		MinVol:    0.01,
		MaxVol:    2.0,
		Tolerance: 1e-6,
		MaxIter:   50,
	}

	engine := NewBSEngineWithConfig(customConfig)
	config := engine.GetConfig()

	if config.MinVol != customConfig.MinVol {
		t.Errorf("MinVol = %v, want %v", config.MinVol, customConfig.MinVol)
	}
	if config.MaxVol != customConfig.MaxVol {
		t.Errorf("MaxVol = %v, want %v", config.MaxVol, customConfig.MaxVol)
	}
}

func TestVolEngineConfig_Default(t *testing.T) {
	config := DefaultVolEngineConfig()

	if config.MinVol <= 0 {
		t.Error("Default MinVol should be positive")
	}
	if config.MaxVol <= config.MinVol {
		t.Error("Default MaxVol should be greater than MinVol")
	}
	if config.Tolerance <= 0 {
		t.Error("Default Tolerance should be positive")
	}
	if config.MaxIter <= 0 {
		t.Error("Default MaxIter should be positive")
	}
}
