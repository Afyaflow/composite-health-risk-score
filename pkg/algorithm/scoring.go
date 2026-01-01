package algorithm

import (
	"afyaflow-research/pkg/types"
)

// CalculateScore is the main entry point for the Triangulated Index
func CalculateScore(patient types.PatientProfile, model types.ScoringModel, metrics []types.MetricDefinition, rules []types.PointRule) types.HealthScore {

	domainScores := []types.DomainScore{}
	totalWeightedScore := 0.0

	// Group rules and metrics for easier access
	rulesMap := groupRulesByMetric(rules)
	metricsMap := groupMetricsByDomain(metrics)

	// 1. Calculate Score per Domain
	for domainID, weight := range model.DomainWeights {
		domainMetrics := metricsMap[domainID]

		rawScore := 0.0
		currentMin := 0.0
		currentMax := 0.0

		// Iterate through all metrics defined for this domain
		for _, metric := range domainMetrics {
			// Check if patient has data for this metric
			hasData := false
			points := 0.0

			// Check Numeric Data
			if val, ok := patient.Metrics[metric.ID]; ok {
				hasData = true
				points = evaluateNumericRule(val, rulesMap[metric.ID])
			} else if val, ok := patient.Categorical[metric.ID]; ok {
				// Check Categorical Data
				hasData = true
				points = evaluateCategoricalRule(val, rulesMap[metric.ID])
			}

			// DYNAMIC NORMALIZATION LOGIC:
			// "Dynamic Subspace Projection": Only add to Theoretical Min/Max range if data exists for this patient.
			// This ensures we don't penalize for missing labs by assuming a "bad" default,
			// nor reward with a "good" default. The denominator scales to match the available evidence.
			if hasData {
				rawScore += points
				currentMin += metric.MinPoints
				currentMax += metric.MaxPoints
			}
		}

		// Normalize Domain Score to [-50, +50] using the helper in normalization.go
		normalized := Normalize(rawScore, currentMin, currentMax)

		// Apply Weight
		weighted := normalized * weight
		totalWeightedScore += weighted

		domainScores = append(domainScores, types.DomainScore{
			DomainID:      domainID,
			RawScore:      rawScore,
			Normalized:    normalized,
			WeightedScore: weighted,
		})
	}

	// 2. Final Scaling [-50, +50] -> [0, 100]
	// Global Min is -50 (if all domains are -50), Global Max is +50
	// Formula: ((Total + 50) / 100) * 100  => Total + 50
	finalScore := totalWeightedScore + 50.0

	// Clamp to 0-100 just in case of floating point errors
	finalScore = Clamp(finalScore, 0, 100)

	// 3. Calculate Confidence
	confidence := CalculateConfidence(patient, model, metrics)

	return types.HealthScore{
		TotalScore:      finalScore,
		ConfidenceScore: confidence,
		DomainBreakdown: domainScores,
	}
}

// --- Helper Functions ---

func evaluateNumericRule(value float64, rules []types.PointRule) float64 {
	for _, r := range rules {
		if r.Condition == "RANGE" && r.MinValue != nil && r.MaxValue != nil {
			if value >= *r.MinValue && value <= *r.MaxValue {
				return r.Points
			}
		}
	}
	return 0 // Default if no rule matches
}

func evaluateCategoricalRule(value string, rules []types.PointRule) float64 {
	for _, r := range rules {
		if r.Condition == "EQUALS" && r.TextValue != nil {
			if value == *r.TextValue {
				return r.Points
			}
		}
	}
	return 0
}

func groupRulesByMetric(rules []types.PointRule) map[string][]types.PointRule {
	m := make(map[string][]types.PointRule)
	for _, r := range rules {
		m[r.MetricID] = append(m[r.MetricID], r)
	}
	return m
}

func groupMetricsByDomain(metrics []types.MetricDefinition) map[string][]types.MetricDefinition {
	m := make(map[string][]types.MetricDefinition)
	for _, met := range metrics {
		m[met.DomainID] = append(m[met.DomainID], met)
	}
	return m
}
