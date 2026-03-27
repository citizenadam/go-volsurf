// Package surface provides concurrent volatility surface processing.
// The SurfaceProcessor uses a worker pool pattern for high-throughput
// implied volatility calculations across hundreds or thousands of options.
package surface

import (
	"context"
	"runtime"
	"sync"

	"github.com/quant/go-volsurf/pkg/models"
	"github.com/quant/go-volsurf/pkg/types"
)

// Processor handles concurrent calculation of implied volatilities.
// It uses a worker pool pattern to maximize throughput while controlling
// CPU utilization.
type Processor struct {
	engine     models.VolEngine
	numWorkers int
}

// ProcessorConfig holds configuration for the surface processor.
type ProcessorConfig struct {
	// NumWorkers is the number of concurrent workers
	// If 0, defaults to runtime.NumCPU()
	NumWorkers int
}

// NewProcessor creates a new surface processor with the given volatility engine.
func NewProcessor(engine models.VolEngine, config ProcessorConfig) *Processor {
	numWorkers := config.NumWorkers
	if numWorkers <= 0 {
		numWorkers = runtime.NumCPU()
	}

	return &Processor{
		engine:     engine,
		numWorkers: numWorkers,
	}
}

// NewProcessorWithDefaults creates a processor with sensible defaults.
func NewProcessorWithDefaults(engine models.VolEngine) *Processor {
	return NewProcessor(engine, ProcessorConfig{
		NumWorkers: runtime.NumCPU(),
	})
}

// Calculate processes market data concurrently and returns results as they complete.
//
// The worker pool pattern provides:
// - Controlled concurrency (no goroutine explosion)
// - Context cancellation support
// - Cache-friendly batch processing
//
// Usage:
//
//	results := processor.Calculate(ctx, marketData)
//	for result := range results {
//		// Process result
//		if result.Error != nil {
//			// Handle error
//		}
//		fmt.Printf("ID: %s, IV: %.4f\n", result.ID, result.ImpliedVol)
//	}
func (p *Processor) Calculate(ctx context.Context, input []types.MarketData) <-chan types.VolResult {
	jobs := make(chan types.MarketData, len(input))
	results := make(chan types.VolResult, len(input))

	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < p.numWorkers; i++ {
		wg.Add(1)
		go p.worker(ctx, &wg, jobs, results)
	}

	// Feed jobs in a separate goroutine
	go func() {
		defer close(jobs)
		for _, data := range input {
			select {
			case <-ctx.Done():
				return
			case jobs <- data:
			}
		}
	}()

	// Close results when all workers complete
	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

// worker processes jobs from the jobs channel and sends results.
func (p *Processor) worker(ctx context.Context, wg *sync.WaitGroup, jobs <-chan types.MarketData, results chan<- types.VolResult) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}
			iv, err := p.engine.Solve(job)
			results <- types.VolResult{
				ID:         job.ID,
				ImpliedVol: iv,
				Error:      err,
			}
		}
	}
}

// CalculateSlice processes market data and returns results as a slice.
// This is a convenience method for cases where streaming isn't needed.
//
// Note: This blocks until all calculations complete. Use Calculate for
// streaming results as they become available.
func (p *Processor) CalculateSlice(ctx context.Context, input []types.MarketData) []types.VolResult {
	results := make([]types.VolResult, len(input))
	resultChan := p.Calculate(ctx, input)

	// Collect results - note: order not guaranteed
	idx := 0
	for result := range resultChan {
		results[idx] = result
		idx++
	}

	return results[:idx]
}

// CalculateOrdered processes market data and preserves order.
// Results[i] corresponds to Input[i].
//
// This uses index-based writes to avoid mutex contention on shared state.
func (p *Processor) CalculateOrdered(ctx context.Context, input []types.MarketData) []types.VolResult {
	results := make([]types.VolResult, len(input))

	// Use a WaitGroup to track completion
	var wg sync.WaitGroup
	wg.Add(len(input))

	// Process each item concurrently, writing to specific index
	for i, data := range input {
		go func(idx int, d types.MarketData) {
			defer wg.Done()

			select {
			case <-ctx.Done():
				results[idx] = types.VolResult{
					ID:    d.ID,
					Error: ctx.Err(),
				}
				return
			default:
				iv, err := p.engine.Solve(d)
				results[idx] = types.VolResult{
					ID:         d.ID,
					ImpliedVol: iv,
					Error:      err,
				}
			}
		}(i, data)
	}

	wg.Wait()
	return results
}

// Stats returns processor statistics.
func (p *Processor) Stats() ProcessorStats {
	return ProcessorStats{
		NumWorkers: p.numWorkers,
	}
}

// ProcessorStats holds processor statistics.
type ProcessorStats struct {
	NumWorkers int
}
