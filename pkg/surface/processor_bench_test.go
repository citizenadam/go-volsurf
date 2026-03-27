package surface

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/quant/go-volsurf/pkg/models"
	"github.com/quant/go-volsurf/pkg/types"
)

func BenchmarkProcessor_Calculate(b *testing.B) {
	engine := models.NewBSEngine()
	processor := NewProcessorWithDefaults(engine)

	expiry := time.Now().Add(365 * 24 * time.Hour)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := make([]types.MarketData, 100)
		for j := range data {
			data[j] = types.MarketData{
				ID:           "bench",
				Underlying:   100.0,
				Strike:       95.0 + float64(j%10),
				Expiry:       expiry,
				Price:        10.0,
				RiskFreeRate: 0.05,
				Type:         types.Call,
			}
		}

		ctx := context.Background()
		resultChan := processor.Calculate(ctx, data)
		for range resultChan {
			// Drain results
		}
	}
}

func BenchmarkProcessor_CalculateOrdered(b *testing.B) {
	engine := models.NewBSEngine()
	processor := NewProcessorWithDefaults(engine)

	expiry := time.Now().Add(365 * 24 * time.Hour)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := make([]types.MarketData, 100)
		for j := range data {
			data[j] = types.MarketData{
				ID:           "bench",
				Underlying:   100.0,
				Strike:       95.0 + float64(j%10),
				Expiry:       expiry,
				Price:        10.0,
				RiskFreeRate: 0.05,
				Type:         types.Call,
			}
		}

		ctx := context.Background()
		_ = processor.CalculateOrdered(ctx, data)
	}
}

func BenchmarkProcessor_WorkerScaling(b *testing.B) {
	expiry := time.Now().Add(365 * 24 * time.Hour)

	for workers := 1; workers <= runtime.NumCPU()*2; workers *= 2 {
		b.Run("Workers/"+string(rune('0'+workers)), func(b *testing.B) {
			engine := models.NewBSEngine()
			processor := NewProcessor(engine, ProcessorConfig{NumWorkers: workers})

			data := make([]types.MarketData, 1000)
			for j := range data {
				data[j] = types.MarketData{
					ID:           "bench",
					Underlying:   100.0,
					Strike:       95.0 + float64(j%10),
					Expiry:       expiry,
					Price:        10.0,
					RiskFreeRate: 0.05,
					Type:         types.Call,
				}
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ctx := context.Background()
				_ = processor.CalculateOrdered(ctx, data)
			}
		})
	}
}

func BenchmarkProcessor_VsSequential(b *testing.B) {
	expiry := time.Now().Add(365 * 24 * time.Hour)

	data := make([]types.MarketData, 500)
	for j := range data {
		data[j] = types.MarketData{
			ID:           "bench",
			Underlying:   100.0,
			Strike:       95.0 + float64(j%10),
			Expiry:       expiry,
			Price:        10.0,
			RiskFreeRate: 0.05,
			Type:         types.Call,
		}
	}

	b.Run("Parallel", func(b *testing.B) {
		engine := models.NewBSEngine()
		processor := NewProcessorWithDefaults(engine)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			ctx := context.Background()
			_ = processor.CalculateOrdered(ctx, data)
		}
	})

	b.Run("Sequential", func(b *testing.B) {
		engine := models.NewBSEngine()

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = engine.SolveBatch(data)
		}
	})
}
