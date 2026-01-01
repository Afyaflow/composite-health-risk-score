package generator

import (
	"afyaflow-research/pkg/types"
	"fmt"
	"math/rand"
)

// GenerateCohort creates N patients based on the 3 core Archetypes using a specific random source
func GenerateCohort(n int, rng *rand.Rand) []types.PatientProfile {
	cohort := []types.PatientProfile{}

	for i := 0; i < n; i++ {
		r := rng.Float64()
		var p types.PatientProfile

		if r < 0.33 {
			p = createHealthy(fmt.Sprintf("P-%d", i), rng)
		} else if r < 0.66 {
			p = createMetabolicRisk(fmt.Sprintf("P-%d", i), rng)
		} else {
			p = createPsychosocialRisk(fmt.Sprintf("P-%d", i), rng)
		}
		cohort = append(cohort, p)
	}
	return cohort
}

// --- Helpers ---
func d(min, max float64, rng *rand.Rand) float64 { return min + rng.Float64()*(max-min) }
func pick(options ...string) string              { return options[rand.Intn(len(options))] }

// --- Archetype Builders ---

func createHealthy(id string, rng *rand.Rand) types.PatientProfile {
	return types.PatientProfile{
		ID:        id,
		Archetype: "Healthy",
		Metrics: map[string]float64{
			// Physical
			"bmi":               d(19.0, 24.5, rng),
			"systolic_bp":       d(110, 120, rng),
			"diastolic_bp":      d(70, 80, rng),
			"hba1c":             d(4.5, 5.6, rng),
			"cholesterol_total": d(150, 190, rng),
			"ldl":               d(70, 99, rng),
			"hdl":               d(60, 80, rng),
			"triglycerides":     d(80, 140, rng),
			"egfr":              d(90, 120, rng),
			"sleep_hours":       d(7, 9, rng),

			// Mental
			"phq9":       d(0, 3, rng),  // Minimal
			"gad7":       d(0, 3, rng),  // Minimal
			"pss_stress": d(5, 12, rng), // Low
		},
		Categorical: map[string]string{
			"diagnosis_diabetes":    "No",
			"diagnosis_htn":         "No",
			"diagnosis_respiratory": "No",

			"sleep_quality":     "Good",
			"smoking":           "Never",
			"alcohol":           "None",
			"substance_use":     "None",
			"physical_activity": "High",
			"diet_quality":      "High",
			"fruit_veg":         "5+",

			"mammogram":       "Up-to-date",
			"colonoscopy":     "Up-to-date",
			"cervical_screen": "Up-to-date",
			"vaccines":        "Up-to-date",
			"dental_visit":    "Yes",

			"social_support":    "Strong",
			"isolation_risk":    "Low",
			"housing_stability": "Stable",
			"food_security":     "Secure",
			"transportation":    "Reliable",
			"education":         "High",
		},
	}
}

func createMetabolicRisk(id string, rng *rand.Rand) types.PatientProfile {
	// 50% chance of Diabetes diagnosis if HbA1c is high
	hasDiabetes := "No"
	hba1c := d(6.0, 8.5, rng)
	if hba1c > 6.5 && rng.Float64() > 0.3 {
		hasDiabetes = "Yes"
	}

	return types.PatientProfile{
		ID:        id,
		Archetype: "Metabolic",
		Metrics: map[string]float64{
			// Physical
			"bmi":               d(29.0, 38.0, rng), // Overweight/Obese
			"systolic_bp":       d(135, 160, rng),   // Stage 1/2 HTN
			"diastolic_bp":      d(85, 100, rng),
			"hba1c":             hba1c,
			"cholesterol_total": d(210, 260, rng),
			"ldl":               d(140, 190, rng),
			"hdl":               d(30, 45, rng), // Low
			"triglycerides":     d(180, 300, rng),
			"egfr":              d(50, 80, rng), // Mildly/Mod decreased
			"sleep_hours":       d(5, 7, rng),

			// Mental (Comorbidities common)
			"phq9":       d(4, 9, rng), // Mild
			"gad7":       d(3, 8, rng),
			"pss_stress": d(15, 25, rng), // Moderate
		},
		Categorical: map[string]string{
			"diagnosis_diabetes":    hasDiabetes,
			"diagnosis_htn":         "Yes",
			"diagnosis_respiratory": pick("No", "Yes"),

			"sleep_quality":     pick("Fair", "Poor"),
			"smoking":           pick("Former >5y", "Never"),
			"alcohol":           pick("Moderate", "None"),
			"substance_use":     "None",
			"physical_activity": "Low",
			"diet_quality":      "Low",
			"fruit_veg":         "<3",

			"mammogram":       pick("Up-to-date", "Overdue"),
			"colonoscopy":     pick("Up-to-date", "Overdue"),
			"cervical_screen": "Up-to-date",
			"vaccines":        "Up-to-date",
			"dental_visit":    "No",

			"social_support":    "Moderate",
			"isolation_risk":    "Low",
			"housing_stability": "Stable",
			"food_security":     "Secure",
			"transportation":    "Reliable",
			"education":         "High",
		},
	}
}

func createPsychosocialRisk(id string, rng *rand.Rand) types.PatientProfile {
	return types.PatientProfile{
		ID:        id,
		Archetype: "Psychosocial",
		Metrics: map[string]float64{
			// Physical (Stress impact)
			"bmi":               d(18.5, 28.0, rng), // Normal to overweight
			"systolic_bp":       d(125, 140, rng),   // Elevated/Stage 1
			"diastolic_bp":      d(75, 90, rng),
			"hba1c":             d(5.4, 6.0, rng), // Pre-diabetic risk
			"cholesterol_total": d(180, 220, rng),
			"ldl":               d(100, 140, rng),
			"hdl":               d(40, 60, rng),
			"triglycerides":     d(120, 180, rng),
			"egfr":              d(80, 110, rng),
			"sleep_hours":       d(4, 6, rng),

			// Mental (Acute)
			"phq9":       d(15, 24, rng), // Mod-Severe Depression
			"gad7":       d(12, 20, rng), // Severe Anxiety
			"pss_stress": d(28, 38, rng), // High Stress
		},
		Categorical: map[string]string{
			"diagnosis_diabetes":    "No",
			"diagnosis_htn":         "No",
			"diagnosis_respiratory": "No",

			"sleep_quality":     "Poor",
			"smoking":           "Current",
			"alcohol":           pick("High", "Moderate"),
			"substance_use":     pick("Current", "Past"),
			"physical_activity": "Low",
			"diet_quality":      "Moderate",
			"fruit_veg":         "3-4",

			"mammogram":       "Overdue",
			"colonoscopy":     "Overdue",
			"cervical_screen": "Overdue",
			"vaccines":        "Not Up-to-date",
			"dental_visit":    "No",

			"social_support":    "Weak",
			"isolation_risk":    "High",
			"housing_stability": pick("Unstable", "Stable"),
			"food_security":     pick("Insecure", "Secure"),
			"transportation":    "Unreliable",
			"education":         pick("Low", "Unemployed"),
		},
	}
}

// KnockoutData removes a percentage of fields randomly
func KnockoutData(p types.PatientProfile, rate float64, rng *rand.Rand) types.PatientProfile {
	// 1. Deep Copy the Struct manually because Maps are reference types
	newP := types.PatientProfile{
		ID:        p.ID,
		Archetype: p.Archetype,
		// Copy other potential fields if any, but currently only ID/Archetype/Maps matter
		Metrics:     make(map[string]float64),
		Categorical: make(map[string]string),
	}

	for k, v := range p.Metrics {
		newP.Metrics[k] = v
	}
	for k, v := range p.Categorical {
		newP.Categorical[k] = v
	}

	// 2. Randomly remove fields (Simulate missing data)
	// We iterate keys to decide removal.
	// Note: We should probably target specific fields or "all fields" with probability 'rate'
	// The previous implementation hardcoded 3 fields. Let's make it generic or stick to the 3?
	// The prompt implies "missing data" generaly. Let's stick to the 3 key text fields for now to match verified logic
	// OR better: iterate all numeric metrics and knock them out?
	// The original logic was: BMI, BP, Sleep. Let's stick to that for parity, but CORRECTLY.

	if rng.Float64() < rate {
		delete(newP.Metrics, "bmi")
	}
	if rng.Float64() < rate {
		delete(newP.Metrics, "systolic_bp")
		delete(newP.Metrics, "diastolic_bp") // Usually disappear together
	}
	if rng.Float64() < rate {
		delete(newP.Metrics, "sleep_hours")
	}

	// Optional: add more knockout targets to make "rate" more effective across 33 variables?
	// If we only knock out 3 variables, then 90% knockout rate only affects those 3.
	// Let's iterate ALL metrics to truly test robustness.

	for k := range newP.Metrics {
		if rng.Float64() < rate {
			delete(newP.Metrics, k)
		}
	}

	return newP
}
