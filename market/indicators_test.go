package market

import (
	"math"
	"testing"
)

func TestCalculateMA(t *testing.T) {
	tests := []struct {
		name     string
		closes   []float64
		period   int
		expected float64
	}{
		{
			name:     "MA5 - simple case",
			closes:   []float64{10, 11, 12, 13, 14, 15},
			period:   5,
			expected: 13,
		},
		{
			name:     "MA3",
			closes:   []float64{1, 2, 3, 4, 5},
			period:   3,
			expected: 4,
		},
		{
			name:     "Not enough data",
			closes:   []float64{1, 2},
			period:   5,
			expected: 0,
		},
		{
			name:     "Zero period",
			closes:   []float64{1, 2, 3},
			period:   0,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateMA(tt.closes, tt.period)
			if result != tt.expected {
				t.Errorf("CalculateMA() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCalculateRSI(t *testing.T) {
	tests := []struct {
		name     string
		closes   []float64
		period   int
		min      float64
		max      float64
	}{
		{
			name:   "RSI14 - normal case",
			closes: generateTestData(50),
			period: 14,
			min:    0,
			max:    100,
		},
		{
			name:   "Not enough data",
			closes: []float64{1, 2},
			period: 14,
			min:    50,
			max:    50,
		},
		{
			name:   "RSI6 - short period",
			closes: generateTestData(20),
			period: 6,
			min:    0,
			max:    100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateRSI(tt.closes, tt.period)
			if result < tt.min || result > tt.max {
				t.Errorf("CalculateRSI() = %v, want between %v and %v", result, tt.min, tt.max)
			}
		})
	}
}

func TestCalculateMACD(t *testing.T) {
	tests := []struct {
		name  string
		closes []float64
	}{
		{
			name:  "Normal case",
			closes: generateTestData(50),
		},
		{
			name:  "Short data",
			closes: []float64{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			macd, signal, hist := CalculateMACD(tt.closes)
			
			if len(tt.closes) < 26 {
				if macd != 0 || signal != 0 || hist != 0 {
					t.Errorf("Expected zeros for short data, got macd=%v, signal=%v, hist=%v", macd, signal, hist)
				}
			} else {
				if hist != macd-signal {
					t.Errorf("Histogram should equal MACD - Signal, got macd=%v, signal=%v, hist=%v", macd, signal, hist)
				}
			}
		})
	}
}

func TestCalculateBB(t *testing.T) {
	tests := []struct {
		name   string
		closes []float64
		period int
		stdDev float64
	}{
		{
			name:   "Normal case",
			closes: generateTestData(30),
			period: 20,
			stdDev: 2.0,
		},
		{
			name:   "Not enough data",
			closes: []float64{1, 2, 3},
			period: 20,
			stdDev: 2.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upper, middle, lower := CalculateBB(tt.closes, tt.period, tt.stdDev)
			
			if len(tt.closes) < tt.period {
				if upper != 0 || middle != 0 || lower != 0 {
					t.Errorf("Expected zeros for insufficient data")
				}
			} else {
				if upper <= middle || lower >= middle {
					t.Errorf("Invalid Bollinger Bands: upper=%v, middle=%v, lower=%v", upper, middle, lower)
				}
				
				expectedRange := (upper - lower) / 2
				expectedDiff := (upper - middle)
				if math.Abs(expectedDiff-expectedRange) > 0.01 {
					t.Errorf("Bollinger Bands should be symmetric around middle")
				}
			}
		})
	}
}

func TestCalculateAllIndicators(t *testing.T) {
	tests := []struct {
		name   string
		closes []float64
	}{
		{
			name:   "Sufficient data",
			closes: generateTestData(100),
		},
		{
			name:   "Insufficient data",
			closes: generateTestData(30),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			indicators := CalculateAllIndicators(tt.closes)
			
			if len(tt.closes) < 60 {
				if indicators != nil {
					t.Errorf("Expected nil for insufficient data")
				}
			} else {
				if indicators == nil {
					t.Errorf("Expected indicators for sufficient data")
				} else {
					if indicators.RSI < 0 || indicators.RSI > 100 {
						t.Errorf("RSI should be between 0 and 100, got %v", indicators.RSI)
					}
				}
			}
		})
	}
}

func generateTestData(count int) []float64 {
	data := make([]float64, count)
	for i := 0; i < count; i++ {
		data[i] = float64(10 + i%10) + float64(i%3)/10.0
	}
	return data
}
