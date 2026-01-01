package types

// --- Configuration Types (The Policy) ---

type ScoringModel struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	DomainWeights map[string]float64 `json:"domain_weights"` // e.g. "physical": 0.35
}

type MetricDefinition struct {
	ID          string  `json:"id"`        // e.g. "bmi"
	DomainID    string  `json:"domain_id"` // e.g. "physical"
	Name        string  `json:"name"`
	MinPoints   float64 `json:"min_points"` // Theoretical Min (e.g. -30 for BMI)
	MaxPoints   float64 `json:"max_points"` // Theoretical Max (e.g. +15 for BMI)
	IsMandatory bool    `json:"is_mandatory"`
}

type PointRule struct {
	MetricID  string   `json:"metric_id"`
	Condition string   `json:"condition"` // "RANGE", "EQUALS"
	MinValue  *float64 `json:"min_value,omitempty"`
	MaxValue  *float64 `json:"max_value,omitempty"`
	TextValue *string  `json:"text_value,omitempty"`
	Points    float64  `json:"points"`
}

// --- Patient Data Types ---

// (PatientProfile moved to patient.go)

// --- Output Types ---

type DomainScore struct {
	DomainID      string  `json:"domain_id"`
	RawScore      float64 `json:"raw_score"`
	Normalized    float64 `json:"normalized"` // -50 to +50
	WeightedScore float64 `json:"weighted_score"`
	Confidence    float64 `json:"confidence"`
}

type HealthScore struct {
	TotalScore      float64       `json:"total_score"`      // 0-100
	ConfidenceScore float64       `json:"confidence_score"` // 0-100%
	DomainBreakdown []DomainScore `json:"domain_breakdown"`
}
