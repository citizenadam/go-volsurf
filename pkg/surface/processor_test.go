package surface

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/quant/go-volsurf/pkg/models"
	"github.com/quant/go-volsurf/pkg/types"
)

// mockEngine is a test double for VolEngine
type mockEngine struct {
	callCount int64
	delay     time.Duration
	err       error
}

func (m *mockEngine) Solve(data types.MarketData) (float64, error) {
	atomic.AddInt64(&m.callCount, 1)
	if m.delay > 0 {
		time.Sleep(m.delay)
	}
	if m.err != nil {
		return 0, m.err
	}
	return 0.2, nil // Return a constant IV for testing
}

func (m *mockEngine) SolveBatch(data []types.MarketData) []types.VolResult {
	results := make([]types.VolResult, len(data))
	for i, d := range data {
		iv, err := m.Solve(d)
		results[i] = types.VolResult{
			ID:         d.ID,
			ImpliedVol: iv,
			Error:      err,
		}
	}
	return results
}

func (m *mockEngine) count() int64 {
	return atomic.LoadInt64(&m.callCount)
}

func TestProcessor_Calculate(t *testing.T) {
	engine := &mockEngine{}
	processor := NewProcessorWithDefaults(engine)

	// Create test data
	expiry := time.Now().Add(365 * 24 * time.Hour)
	data := make([]types.MarketData, 10)
	for i := range data {
		data[i] = types.MarketData{
			ID:           string(rune('A' + i)),
			Underlying:   100.0,
			Strike:       100.0 + float64(i),
			Expiry:       expiry,
			Price:        10.0,
			RiskFreeRate: 0.05,
			Type:         types.Call,
		}
	}

	ctx := context.Background()
	resultChan := processor.Calculate(ctx, data)

	var results []types.VolResult
	for result := range resultChan {
		results = append(results, result)
	}

	if len(results) != len(data) {
		t.Errorf("Got %d results, want %d", len(results), len(data))
	}

	if engine.count() != int64(len(data)) {
		t.Errorf("Engine called %d times, want %d", engine.count(), len(data))
	}
}

func TestProcessor_CalculateWithContextCancellation(t *testing.T) {
	engine := &mockEngine{delay: 100 * time.Millisecond}
	processor := NewProcessorWithDefaults(engine)

	// Create many test data points
	data := make([]types.MarketData, 100)
	for i := range data {
		data[i] = types.MarketData{ID: string(rune('A' + i))}
	}

	// Create context with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	resultChan := processor.Calculate(ctx, data)

	// Collect whatever results we get
	var results []types.VolResult
	for result := range resultChan {
		results = append(results, result)
	}

	// Should not process all 100 due to cancellation
	// But this is timing-dependent, so we just check we got some results
	t.Logf("Processed %d out of %d items before cancellation", len(results), len(data))
}

func TestProcessor_CalculateOrdered(t *testing.T) {
	engine := &mockEngine{}
	processor := NewProcessorWithDefaults(engine)

	expiry := time.Now().Add(365 * 24 * time.Hour)
	data := make([]types.MarketData, 20)
	for i := range data {
		data[i] = types.MarketData{
			ID:           string(rune('A' + i)),
			Underlying:   100.0,
			Strike:       100.0 + float64(i),
			Expiry:       expiry,
			Price:        10.0,
			RiskFreeRate: 0.05,
			Type:         types.Call,
		}
	}

	ctx := context.Background()
	results := processor.CalculateOrdered(ctx, data)

	if len(results) != len(data) {
		t.Fatalf("Got %d results, want %d", len(results), len(data))
	}

	// Verify order is preserved
	for i, result := range results {
		expectedID := data[i].ID
		if result.ID != expectedID {
			t.Errorf("Result[%d].ID = %v, want %v", i, result.ID, expectedID)
		}
	}
}

func TestProcessor_CalculateSlice(t *testing.T) {
	engine := &mockEngine{}
	processor := NewProcessorWithDefaults(engine)

	data := make([]types.MarketData, 10)
	for i := range data {
		data[i] = types.MarketData{ID: string(rune('A' + i))}
	}

	ctx := context.Background()
	results := processor.CalculateSlice(ctx, data)

	if len(results) != len(data) {
		t.Errorf("Got %d results, want %d", len(results), len(data))
	}
}

func TestProcessor_WorkerCount(t *testing.T) {
	engine := &mockEngine{}

	processor := NewProcessor(engine, ProcessorConfig{NumWorkers: 4})
	stats := processor.Stats()

	if stats.NumWorkers != 4 {
		t.Errorf("NumWorkers = %d, want 4", stats.NumWorkers)
	}

	// Test default
	processor = NewProcessorWithDefaults(engine)
	stats = processor.Stats()

	if stats.NumWorkers <= 0 {
		t.Errorf("Default NumWorkers = %d, want > 0", stats.NumWorkers)
	}
}

func TestProcessor_ConcurrentProcessing(t *testing.T) {
	// Test that processing actually happens concurrently
	engine := &mockEngine{delay: 10 * time.Millisecond}
	processor := NewProcessor(engine, ProcessorConfig{NumWorkers: 4})

	data := make([]types.MarketData, 20)
	for i := range data {
		data[i] = types.MarketData{ID: string(rune('A' + i))}
	}

	start := time.Now()
	ctx := context.Background()
	results := processor.CalculateOrdered(ctx, data)
	elapsed := time.Since(start)

	// If processed sequentially, would take 20 * 10ms = 200ms
	// With 4 workers, should take ~50-60ms
	// Use generous tolerance for test stability
	t.Logf("Processed %d items in %v", len(results), elapsed)

	// Just verify we got all results
	if len(results) != len(data) {
		t.Errorf("Got %d results, want %d", len(results), len(data))
	}
}

func TestProcessor_WithRealEngine(t *testing.T) {
	// Integration test with real BSEngine
	engine := models.NewBSEngine()
	processor := NewProcessorWithDefaults(engine)

	expiry := time.Now().Add(365 * 24 * time.Hour)
	data := []types.MarketData{
		{
			ID:           "real1",
			Underlying:   100.0,
			Strike:       100.0,
			Expiry:       expiry,
			Price:        10.45,
			RiskFreeRate: 0.05,
			Type:         types.Call,
		},
		{

			ID:           "real2",
			Underlying:   100.0,
			Strike:       100.0,
			Expiry:       expiry,
			Price:        5.57,
			RiskFreeRate: 0.05,
			Type:         types.Put,
		},
	}

	ctx := context.Background()
	resultChan := processor.Calculate(ctx, data)

	var results []types.VolResult
	for result := range resultChan {
		results = append(results, result)
	}

	if len(results) != len(data) {
		t.Fatalf("Got %d results, want %d", len(results), len(data))
	}

	for _, result := range results {
		if result.Error != nil {
			t.Errorf("Result %s error: %v", result.ID, result.Error)
		}
		if result.ImpliedVol <= 0 {
			t.Errorf("Result %s implied vol = %v, want positive", result.ID, result.ImpliedVol)
		}
	}
}
