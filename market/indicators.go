package market

import (
	"math"
)

func CalculateMA(closes []float64, period int) float64 {
	if len(closes) < period || period == 0 {
		return 0
	}

	var sum float64
	start := len(closes) - period
	for i := start; i < len(closes); i++ {
		sum += closes[i]
	}
	return sum / float64(period)
}

func CalculateRSI(closes []float64, period int) float64 {
	if len(closes) < period+1 || period == 0 {
		return 50
	}

	var gains, losses float64
	for i := len(closes) - period; i < len(closes); i++ {
		change := closes[i] - closes[i-1]
		if change > 0 {
			gains += change
		} else {
			losses += -change
		}
	}

	if losses == 0 {
		return 100
	}
	if gains == 0 {
		return 0
	}

	rs := gains / losses
	return 100 - (100 / (1 + rs))
}

func CalculateEMA(data []float64, period int) float64 {
	if len(data) < period || period == 0 {
		return 0
	}

	multiplier := 2.0 / (float64(period) + 1)
	ema := data[0]
	for i := 1; i < len(data); i++ {
		ema = data[i]*multiplier + ema*(1-multiplier)
	}
	return ema
}

func CalculateMACD(closes []float64) (macd, signal, hist float64) {
	if len(closes) < 26 {
		return 0, 0, 0
	}

	ema12 := CalculateEMA(closes, 12)
	ema26 := CalculateEMA(closes, 26)
	macd = ema12 - ema26

	if len(closes) >= 35 {
		last9MACD := make([]float64, 0, 9)
		for i := len(closes) - 9; i < len(closes); i++ {
			if i >= 25 {
				ema12_local := CalculateEMA(closes[:i+1], 12)
				ema26_local := CalculateEMA(closes[:i+1], 26)
				last9MACD = append(last9MACD, ema12_local-ema26_local)
			}
		}
		if len(last9MACD) == 9 {
			signal = CalculateEMA(last9MACD, 9)
		}
	}

	hist = macd - signal
	return macd, signal, hist
}

func CalculateBB(closes []float64, period int, stdDev float64) (upper, middle, lower float64) {
	if len(closes) < period || period == 0 {
		return 0, 0, 0
	}

	middle = CalculateMA(closes, period)
	if middle == 0 {
		return 0, 0, 0
	}

	start := len(closes) - period
	variance := 0.0
	for i := start; i < len(closes); i++ {
		diff := closes[i] - middle
		variance += diff * diff
	}
	variance /= float64(period)
	stdDeviation := math.Sqrt(variance)

	upper = middle + stdDev*stdDeviation
	lower = middle - stdDev*stdDeviation

	return upper, middle, lower
}

func CalculateAllIndicators(closes []float64) *Indicator {
	if len(closes) < 60 {
		return nil
	}

	ma5 := CalculateMA(closes, 5)
	ma20 := CalculateMA(closes, 20)
	ma60 := CalculateMA(closes, 60)
	rsi := CalculateRSI(closes, 14)
	macd, signal, hist := CalculateMACD(closes)
	upper, middle, lower := CalculateBB(closes, 20, 2.0)

	return &Indicator{
		MA5:        ma5,
		MA20:       ma20,
		MA60:       ma60,
		RSI:        rsi,
		MACD:       macd,
		MACDSignal: signal,
		MACDHist:   hist,
		BBUpper:    upper,
		BBMiddle:   middle,
		BBLower:    lower,
	}
}
