# Example: Recording Measurements and Analysis

This example demonstrates how to record process measurements and perform statistical analysis using the SDK.

## Recording Measurements

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/your-org/iso13053/internal/application/dto"
	"github.com/your-org/iso13053/internal/application/usecase"
	"github.com/your-org/iso13053/internal/infrastructure/eventbus"
	"github.com/your-org/iso13053/internal/infrastructure/persistence"
	"github.com/your-org/iso13053/internal/infrastructure/metrics"
)

func main() {
	// Setup dependencies
	projectRepo := persistence.NewInMemoryProjectRepository()
	queryRepo := persistence.NewInMemoryProjectQueryRepository()
	eventBus := eventbus.NewInMemoryEventBus()
	metrics := metrics.NewMetricsRegistry()

	projectService := usecase.NewProjectService(projectRepo, queryRepo, eventBus)

	projectID := "project-id-here"

	// Record response time measurements
	for i := 0; i < 30; i++ {
		start := time.Now()

		// Simulate response time (random between 18-32 hours)
		responseTime := 18.0 + float64(i%14) + rand.Float64()*2.0

		measurement := dto.RecordMeasurementRequest{
			ProjectID:    projectID,
			Characteristic: "Response Time",
			Value:         responseTime,
			UOM:           "hours",
			Notes:         fmt.Sprintf("Measurement #%d", i+1),
			CollectedBy:   "analyst-1",
		}

		// Record measurement (would call measurement service)
		_, err := recordMeasurement(measurement)
		if err != nil {
			fmt.Printf("Error recording measurement: %v\n", err)
			continue
		}

		// Track latency metrics
		latency := time.Since(start)
		metrics.RecordLatency("measurement_recording", latency)
		metrics.Inc("measurements_recorded", 1)

		fmt.Printf("Recorded measurement: %.2f hours\n", responseTime)
	}

	fmt.Println("\n✓ All measurements recorded")

	// Print metrics snapshot
	metrics.PrintMetrics()
}

func recordMeasurement(req dto.RecordMeasurementRequest) (dto.MeasurementResponse, error) {
	// This would integrate with MeasurementService when implemented
	// For now, simulate response
	return dto.MeasurementResponse{
		ID:            "measurement-id",
		ProjectID:     req.ProjectID,
		Characteristic: req.Characteristic,
		Value:         req.Value,
		UOM:           req.UOM,
		CollectedAt:   time.Now(),
		CollectedBy:   req.CollectedBy,
		Notes:         req.Notes,
		Validated:     false,
	}, nil
}
```

## Statistical Analysis

```go
// After collecting measurements, perform analysis
measurements := []float64{
	20.5, 18.2, 24.1, 19.8, 22.3,
	21.7, 20.9, 23.5, 18.9, 21.1,
	// ... more measurements
}

// Calculate statistics
stats := calculateStatistics(measurements)

fmt.Printf("Response Time Statistics:\n")
fmt.Printf("  Count:          %d\n", stats.Count)
fmt.Printf("  Mean:           %.2f hours\n", stats.Mean)
fmt.Printf("  Median:         %.2f hours\n", stats.Median)
fmt.Printf("  Std Dev:        %.2f hours\n", stats.StandardDeviation)
fmt.Printf("  Min:            %.2f hours\n", stats.Min)
fmt.Printf("  Max:            %.2f hours\n", stats.Max)
fmt.Printf("  Range:          %.2f hours\n", stats.Range)

// Calculate process capability
upperSpec := 24.0
lowerSpec := 0.0
standardDeviation := stats.StandardDeviation
mean := stats.Mean

cp := (upperSpec - lowerSpec) / (6 * standardDeviation)
cpk := min((upperSpec - mean)/(3*standardDeviation),
	       (mean - lowerSpec)/(3*standardDeviation))

fmt.Printf("\nProcess Capability:\n")
fmt.Printf("  Cp:             %.2f\n", cp)
fmt.Printf("  Cpk:            %.2f\n", cpk)

// Determine sigma level
sigma := 3 * cpk
ppm := calculatePPM(sigma)
yield := (1 - ppm/1000000) * 100

fmt.Printf("  Sigma Level:    %.1f\n", sigma)
fmt.Printf("  PPM:            %.0f\n", ppm)
fmt.Printf("  Yield:          %.2f%%\n", yield)

// Assess capability
if cpk >= 2.0 {
	fmt.Println("  Status:         World Class (>6σ)")
} else if cpk >= 1.5 {
	fmt.Println("  Status:         Six Sigma (6σ)")
} else if cpk >= 1.33 {
	fmt.Println("  Status:         Capable (4-5σ)")
} else if cpk >= 1.0 {
	fmt.Println("  Status:         Marginally Capable (3σ)")
} else {
	fmt.Println("  Status:         Not Capable (<3σ)")
}
```

## Normality Testing

```go
// Test if data follows normal distribution
isNormal := testNormality(measurements)

if isNormal {
	fmt.Println("✓ Data follows normal distribution - can use standard capability analysis")
} else {
	fmt.Println("⚠ Data does not follow normal distribution - consider transformation or non-parametric methods")
}
```

## Control Charts

```go
// Generate control chart data
type ControlChartPoint struct {
	Sample      int
	Value       float64
	IsOutlier  bool
	UpperLimit float64
	LowerLimit float64
	Mean        float64
}

points := generateControlChart(measurements, 30)

fmt.Println("\nControl Chart (Last 10 samples):")
for i := max(0, len(points)-10); i < len(points); i++ {
	p := points[i]
	marker := "●"
	if p.IsOutlier {
		marker = "✗"
	}
	fmt.Printf("  Sample %2d: %s %.2f (UCL: %.2f, LCL: %.2f, Mean: %.2f)\n",
		p.Sample, marker, p.Value, p.UpperLimit, p.LowerLimit, p.Mean)
}
```

## Error Analysis

```go
// Analyze defect types
defectTypes := map[string]int{
	"Late Response":     5,
	"Incomplete":        3,
	"Incorrect Response": 2,
	"No Response":       1,
}

fmt.Println("\nDefect Analysis:")
totalDefects := 0
for defectType, count := range defectTypes {
	fmt.Printf("  • %s: %d\n", defectType, count)
	totalDefects += count
}

// Calculate DPMO
totalOpportunities := 30 // number of measurements
opportunitiesPerUnit := 1

dpmo := (float64(totalDefects) / float64(totalOpportunities*opportunitiesPerUnit)) * 1000000
fmt.Printf("\nTotal Defects: %d\n", totalDefects)
fmt.Printf("DPMO: %.0f\n", dpmo)

// Calculate PPM (one-sided - for late responses only)
lateResponses := defectTypes["Late Response"]
ppm := (float64(lateResponses) / float64(totalOpportunities)) * 1000000
fmt.Printf("PPM (Late Only): %.0f\n", ppm)
```

## Improvement Actions

```go
// Based on analysis, recommend improvements
improvements := []string{}

if cpk < 1.33 {
	improvements = append(improvements, "Reduce process variation through standardization")
}

if stats.Mean > 22.0 {
	improvements = append(improvements, "Implement automation to reduce response time")
}

if defectTypes["Late Response"] > 2 {
	improvements = append(improvements, "Implement SLA monitoring and escalation")
}

if len(improvements) > 0 {
	fmt.Println("\nRecommended Improvements:")
	for i, improvement := range improvements {
		fmt.Printf("  %d. %s\n", i+1, improvement)
	}
} else {
	fmt.Println("\n✓ Process is performing well - no immediate improvements needed")
}
```

## Helper Functions

```go
func calculateStatistics(data []float64) Statistics {
	n := len(data)
	if n == 0 {
		return Statistics{}
	}

	sort.Float64s(data)

	stats := Statistics{
		Count: float64(n),
		Min:   data[0],
		Max:   data[n-1],
	}

	// Calculate sum
	sum := 0.0
	for _, v := range data {
		sum += v
	}

	// Calculate mean
	stats.Mean = sum / float64(n)

	// Calculate median
	if n%2 == 0 {
		stats.Median = (data[n/2-1] + data[n/2]) / 2
	} else {
		stats.Median = data[n/2]
	}

	// Calculate variance and standard deviation
	varianceSum := 0.0
	for _, v := range data {
		diff := v - stats.Mean
		varianceSum += diff * diff
	}
	stats.Variance = varianceSum / float64(n)
	stats.StandardDeviation = math.Sqrt(stats.Variance)
	stats.Range = stats.Max - stats.Min

	return stats
}

func calculatePPM(sigma float64) float64 {
	// Simplified PPM calculation from sigma
	// In production, use proper normal CDF
	sigma = math.Abs(sigma)
	switch {
	case sigma < 2:
		return 308538
	case sigma < 2.5:
		return 158655
	case sigma < 3:
		return 66807
	case sigma < 3.5:
		return 22750
	case sigma < 4:
		return 6210
	case sigma < 4.5:
		return 1350
	case sigma < 5:
		return 233
	case sigma < 5.5:
		return 32
	case sigma < 6:
		return 3.4
	default:
		return 0
	}
}

func testNormality(data []float64) bool {
	// Simplified normality test
	// In production, use Shapiro-Wilk or Anderson-Darling test
	if len(data) < 30 {
		return false // Not enough data
	}

	// Check skewness and kurtosis
	stats := calculateStatistics(data)
	skewness := calculateSkewness(data, stats.Mean, stats.StandardDeviation)

	// Consider normal if |skewness| < 1.0
	return math.Abs(skewness) < 1.0
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
```

## CLI Usage

```bash
# Record measurement (when MeasurementService is implemented)
./iso13053 measurement record \
  --project-id <project-id> \
  --characteristic "Response Time" \
  --value 24.5 \
  --uom hours \
  --notes "Ticket #12345"

# List measurements for a project
./iso13053 measurement list <project-id>

# Calculate capability
./iso13053 analysis capability \
  --project-id <project-id> \
  --characteristic "Response Time" \
  --lower-spec 0 \
  --upper-spec 24
```

## Next Steps

After analyzing measurements:

1. **Identify Root Causes**: Use cause-and-effect analysis to find why variation occurs
2. **Design Experiments**: Test hypotheses using DOE
3. **Implement Solutions**: Apply selected improvements
4. **Verify Results**: Re-measure to confirm improvement
5. **Control Process**: Implement ongoing monitoring

See other examples for:
- [Project Creation](./project-creation.md)
- [DMAIC Phase Management](./dmaic-management.md)
- [Statistical Tools](./statistical-tools.md)
