package util

import "math"

func Round2(value float64) float64 {
	return math.Round(value*100) / 100
}

func Round(value float64, decimals int) float64 {
	shift := math.Pow10(decimals)
	return math.Round(value*shift) / shift
}

func MaxFloat64(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func MinFloat64(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
