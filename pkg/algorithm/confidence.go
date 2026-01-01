package algorithm

import "afyaflow-research/pkg/types"

// CalculateConfidence implements the "Variance-Weighted Uncertainty" logic
// CalculateConfidence implements the "Variance-Weighted Uncertainty" logic.
// Rather than a simple "Percent Complete" (which treats specific Gravity and Mood equally),
// this algorithm weights the confidence based on the *theoretical variance* of the observed data.
// A metric with a range of 0-5 contributes less confidence than a metric with range 0-100.
func CalculateConfidence(patient types.PatientProfile, model types.ScoringModel, metrics []types.MetricDefinition) float64 {

	totalVariance := 0.0
	observedVariance := 0.0

	// Group metrics by domain for easier processing
	metricsMap := groupMetricsByDomain(metrics)

	// Iterate through all domains defined in the policy
	for domainID, weight := range model.DomainWeights {
		domainMetrics := metricsMap[domainID]

		for _, metric := range domainMetrics {
			// Calculate the theoretical span (Max - Min) for this metric
			span := metric.MaxPoints - metric.MinPoints

			// Add to Denominator (Total Possible Variance of the System)
			totalVariance += (span * weight)

			// Check if Patient has data (either numeric or categorical) for this metric
			_, hasNumeric := patient.Metrics[metric.ID]
			_, hasCat := patient.Categorical[metric.ID]

			if hasNumeric || hasCat {
				// Add to Numerator (Observed Variance)
				observedVariance += (span * weight)
			}
		}
	}

	// Avoid division by zero
	if totalVariance == 0 {
		return 0
	}

	// Return percentage: What % of the total risk model's variance did we observe?
	return (observedVariance / totalVariance) * 100.0
}
