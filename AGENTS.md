# AGENTS.md - go-volsurf

A Go library for creating and manipulating volatility surfaces from options data. This file provides essential context for agentic coding agents working in this repository.

---

## Build / Lint / Test Commands

### Build
```bash
go build ./...
go build -o bin/volsurf ./cmd/volsurf
```

### Lint
```bash
go fmt ./...
go vet ./...
golangci-lint run
```

### Test
```bash
# Run all tests
go test ./... -v

# Run tests in specific package
go test ./pkg/surface -v

# Run a single test by name
go test -run TestBrentRootFinder ./pkg/roots/

# Run a single test file
go test -run TestSVICalibration ./pkg/models/svi/

# Run with coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

---

## Project Structure

```
go-volsurf/
├── pkg/
│   ├── pricing/       # Black-Scholes and option pricing
│   ├── roots/         # Root-finding algorithms (Brent's method)
│   ├── models/        # SVI, SABR, and interpolation models
│   ├── surface/       # Volatility surface construction
│   └── validation/    # Arbitrage-free checks
├── cmd/
│   └── volsurf/       # CLI examples and REPL
├── internal/          # Private implementation details
└── go.mod
```

---

## Domain Context

A volatility surface σ(K, T) maps strike prices K and tenors T to implied volatilities. The implementation must prevent:

- **Vertical Arbitrage**: Calendar spreads must have non-negative value (volatility cannot decrease too rapidly over time)
- **Horizontal Arbitrage**: Butterfly spreads must have non-negative value (PDF derived from surface must be non-negative)

### Core Types

```go
type Quote struct {
	Strike float64
	Expiry float64
	Price  float64
	IsCall bool
}

type VolSurface interface {
	GetVol(strike, expiry float64) (float64, error)
	Calibrate(quotes []Quote) error
}

type SVIRawParams struct {
	A, B, Rho, Phi, M float64
}
```

---

## Code Style Guidelines

### Go Conventions
- Follow standard Go formatting (`gofmt`, `goimports`)
- Use meaningful variable names even in numerical code (`strike`, `expiry` not `x`, `t`)
- Add godoc comments to all exported functions and types
- Group imports: standardlibrary, external packages, local packages

### Imports Example
```go
import (
	"math"
	"gonum.org/v1/gonum/optimize"
	"github.com/org/go-volsurf/pkg/roots"
)
```

### Floating Point Handling
- Never use `==` for float comparisons; use tolerance-based equality
- Use `math.Abs(expected-actual) < tolerance` for comparisons
- Constants: `epsilon = 1e-10`, `volMin = 0.00001`, `volMax = 5.0`

### Error Handling
- Return errors for invalid parameters, failed calibration, arbitrage violations
- Wrap errors with context: `fmt.Errorf("calibrating SVI: %w", err)`
- Use sentinel errors: `ErrNoConvergence`, `ErrArbitrageViolation`

### Numerical Stability
- Brent's method preferred over Newton-Raphson (no derivative needed, guaranteed convergence)
- Volatility bounds: [0.00001, 5.0] (0.001% to 500%)
- Max iterations: 100 for root-finding, 1000 for optimization

### Naming Conventions
- Interfaces: `VolSurface`, `Interpolator`
- Implementations: `SVISurface`, `CubicSplineSurface`
- Parameters: match standard literature (`A`, `B`, `Rho`, `Phi`, `M` for SVI)

---

## Testing Guidelines

- Place tests in same package (`foo_test.go`)
- Use table-driven tests for numerical validation across cases
- Test both happy path and edge cases (deep OTM, extreme tenors)

```go
func TestBrentRootFinder(t *testing.T) {
	tests := []struct {
		name       string
		f          func(float64) float64
		a, b, want float64
	}{
		{"quadratic", func(x float64) float64 { return x*x - 4 }, 0, 3, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Brent(tt.f, tt.a, tt.b, 1e-8)
			if err != nil {
				t.Fatalf("Brent() error = %v", err)
			}
			if math.Abs(got-tt.want) > 1e-8 {
				t.Errorf("Brent() = %v, want %v", got, tt.want)
			}
		})
	}
}
```

---

## Key Implementation Notes

### Brent's Method (Root-Finding)
Preferred for implied volatility calculation:
- Combines bisection safety with secant speed
- No Vega derivative required
- Guaranteed convergence if root is bracketed

### SVI Formula
```go
func (s *SVIRawParams) Calculate(k float64) float64 {
	return s.A + s.B*(s.Rho*(k-s.M) + 
		math.Sqrt(math.Pow(k-s.M, 2)+math.Pow(s.Phi, 2)))
}
```

### Implied Vol Calculation Pattern
```go
func CalculateImpliedVol(targetPrice, S, K, T, r float64, isCall bool) (float64, error) {
	f := func(sigma float64) float64 {
		return BlackScholes(S, K, T, r, sigma, isCall) - targetPrice
	}
	return Brent(f, 0.00001, 5.0, 1e-8)
}
```

---

## Performance & Concurrency Patterns

Volatility surface calculation is a "pleasantly parallel" problem—hundreds of independent root-finding operations. Use concurrency to maximize throughput.

### Worker Pool Pattern
Don't spawn a goroutine per strike; use afixed worker pool to control CPU utilization:

```go
type VolJob struct {
    Strike, Expiry, MarketPrice float64
    IsCall                      bool
}

type VolResult struct {
    IV    float64
    Error error
}

func VolWorker(jobs <-chan VolJob, results chan<- VolResult, S, r float64) {
    for j := range jobs {
        iv, err := CalculateImpliedVol(j.MarketPrice, S, j.Strike, j.Expiry, r, j.IsCall)
        results <- VolResult{IV: iv, Error: err}
    }
}
```

### Parallel Surface Construction
Use `sync.WaitGroup` with `runtime.NumCPU()` workers for batch processing:

```go
func ParallelSurface(quotes []Quote, S, r float64) []VolResult {
    numWorkers := runtime.NumCPU()
    jobs := make(chan Quote, len(quotes))
    results := make([]VolResult, len(quotes))
    var wg sync.WaitGroup

    for w := 0; w < numWorkers; w++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            for q := range jobs {
                iv, err := CalculateImpliedVol(q.Price, S, q.Strike, q.Expiry, r, q.IsCall)
                results[idx] = VolResult{IV: iv, Error: err}
            }
        }(w)
    }
    // Feed jobs, close channel, wait: close(jobs); wg.Wait()
    return results
}
```

### Zero-Copy Guidelines
GC is the bottleneck in high-performance numerical code:

- **Avoid `interface{}`** in hot paths—causes heap allocation via escape analysis
- **Use concrete types** (`float64`) everywhere in inner loops
- **Pre-allocate slices**: `make([]float64, 0, len(quotes))` to avoid dynamic resizing
- **Reuse objects**: Use `sync.Pool` for large matrices or workspace arrays
- **Inline small functions**: Keep Black-Scholes and math helpers simple for compiler inlining

### Data Locality
- Store surface data in flat `[]float64` slices, not maps or pointer slices
- Keep data contiguous for L1/L2 cache efficiency
- Enable bounds check elimination byaccessing slices in provably-safe patterns

### Concurrency Safety
| Optimization | Impact | Risk |
|-------------|--------|------|
| Worker goroutines | High | Race conditions on shared maps—use index-based slice writes |
| Lock-free results | High | Use channels or pre-indexed slice positions, avoid `sync.Mutex` in hot paths |
| `sync.Pool` reuse | Medium | Must reset pooled objects before reuse |

### Handling NaN in Parallel Code
When running in parallel, a single `NaN` from failed integration can propagate:
- Always validate results before writing to shared state
- Use `math.IsNaN()` checks at worker boundaries
- Log and skip invalid calibrations rather than contaminating results

---

## Profiling

Don't guess bottlenecks—profile:

```bash
# CPU profiling
go test -cpuprofile cpu.prof -bench .
go tool pprof -http=:8080 cpu.prof

# Memory profiling
go test -memprofile mem.prof -bench .
go tool pprof -http=:8080 mem.prof
```

Common hot spots: `math.Exp`, `math.Log`, unexpected heap allocations from closures.

---

## External Dependencies
- `gonum.org/v1/gonum` - optimization, matrix operations
- Standard `math` package for core calculations

## References
- QuantLib C++ implementation (reference architecture)
- Columbia University Financial Engineering - volatility surface lectures