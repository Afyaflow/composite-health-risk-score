package types

// PatientProfile represents a single patient's data snapshot at a specific time.
// It separates numeric metrics (which can be ranged) from categorical data.
type PatientProfile struct {
	ID          string             `json:"id"`
	Archetype   string             `json:"archetype"`   // For research tracking (e.g. "Metabolic Risk")
	Metrics     map[string]float64 `json:"metrics"`     // Numeric values (BMI, PHQ9)
	Categorical map[string]string  `json:"categorical"` // String values (Smoking Status)
}
