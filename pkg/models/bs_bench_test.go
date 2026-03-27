package models

import (
	"testing"
	"time"

	"github.com/quant/go-volsurf/pkg/types"
)

func BenchmarkBSEngine_Solve(b *testing.B) {
	engine := NewBSEngine()
	expiry := time.Now().Add(365 * 24 * time.Hour)

	data := types.MarketData{
		ID:           "bench",
		Underlying:   100.0,
		Strike:       100.0,
		Expiry:       expiry,
		Price:        10.45,
		RiskFreeRate: 0.05,
		Type:         types.Call,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = engine.Solve(data)
	}
}

func BenchmarkBSEngine_SolveBatch(b *testing.B) {
	engine := NewBSEngine()
	expiry := time.Now().Add(365 * 24 * time.Hour)

	data := make([]types.MarketData, 100)
	for i := range data {
		data[i] = types.MarketData{
			ID:           string(rune(i)),
			Underlying:   100.0 + float64(i%10),
			Strike:       100.0,
			Expiry:       expiry,
			Price:        10.0 + float64(i%5),
			RiskFreeRate: 0.05,
			Type:         types.Call,
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = engine.SolveBatch(data)
	}
}

func BenchmarkBSEngine_SolveParallel(b *testing.B) {
	engine := NewBSEngine()
	expiry := time.Now().Add(365 * 24 * time.Hour)

	data := types.MarketData{
		ID:           "bench",
		Underlying:   100.0,
		Strike:       100.0,
		Expiry:       expiry,
		Price:        10.45,
		RiskFreeRate: 0.05,
		Type:         types.Call,
	}

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = engine.Solve(data)
		}
	})
}
