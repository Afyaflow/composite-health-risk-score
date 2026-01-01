package algorithm

import (
	"math"
)

// Normalize calculates the domain score based on the dynamic subspace range.
// Formula: -50 + ((Raw - Min) / (Max - Min)) * 100
// This projects the score onto a continuous [-50, +50] scale.
func Normalize(rawScore, minPoints, maxPoints float64) float64 {
	rangeSpan := maxPoints - minPoints
	if rangeSpan > 0 {
		return -50 + ((rawScore - minPoints) / rangeSpan * 100)
	}
	// Fallback if range is 0 (e.g., no data present or single point rule without range)
	// Returning 0 represents a "neutral" risk in the absence of variance.
	return 0
}

// Clamp ensures the final score stays within the logical bounds of 0-100.
func Clamp(score, min, max float64) float64 {
	return math.Max(min, math.Min(max, score))
}
