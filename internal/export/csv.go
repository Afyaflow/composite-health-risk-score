package export

import (
	"afyaflow-research/pkg/types"
	"encoding/csv"
	"fmt"
	"os"
)

// SavePatientsToCSV exports the cohort to a detailed CSV file
func SavePatientsToCSV(cohort []types.PatientProfile, outputDir string) {
	fileRaw, _ := os.Create(fmt.Sprintf("%s/synthetic_patients.csv", outputDir))
	defer fileRaw.Close()
	writerRaw := csv.NewWriter(fileRaw)

	// Define Header based on known keys
	header := []string{
		"PatientID", "Archetype",
		// Physical
		"BMI", "SystolicBP", "DiastolicBP", "HbA1c", "Cholesterol", "LDL", "HDL", "Triglycerides", "eGFR",
		"Dx_Diabetes", "Dx_HTN", "Dx_Resp",
		// Mental
		"PHQ9", "GAD7", "Stress", "Sleep",
		// Lifestyle
		"Smoking", "Alcohol", "Substance", "Activity", "Diet", "Veg",
		// Preventive
		"Mammo", "Colon", "Cervical", "Vax", "Dental",
		// Social
		"Support", "Isolation", "Housing", "Food", "Transport", "Edu",
	}
	writerRaw.Write(header)

	for _, p := range cohort {
		writerRaw.Write([]string{
			p.ID,
			p.Archetype,
			// Physical
			fmt.Sprintf("%.1f", p.Metrics["bmi"]),
			fmt.Sprintf("%.0f", p.Metrics["systolic_bp"]),
			fmt.Sprintf("%.0f", p.Metrics["diastolic_bp"]),
			fmt.Sprintf("%.1f", p.Metrics["hba1c"]),
			fmt.Sprintf("%.0f", p.Metrics["cholesterol_total"]),
			fmt.Sprintf("%.0f", p.Metrics["ldl"]),
			fmt.Sprintf("%.0f", p.Metrics["hdl"]),
			fmt.Sprintf("%.0f", p.Metrics["triglycerides"]),
			fmt.Sprintf("%.0f", p.Metrics["egfr"]),
			p.Categorical["diagnosis_diabetes"],
			p.Categorical["diagnosis_htn"],
			p.Categorical["diagnosis_respiratory"],
			// Mental
			fmt.Sprintf("%.0f", p.Metrics["phq9"]),
			fmt.Sprintf("%.0f", p.Metrics["gad7"]),
			fmt.Sprintf("%.0f", p.Metrics["pss_stress"]),
			p.Categorical["sleep_quality"],
			// Lifestyle
			p.Categorical["smoking"],
			p.Categorical["alcohol"],
			p.Categorical["substance_use"],
			p.Categorical["physical_activity"],
			p.Categorical["diet_quality"],
			p.Categorical["fruit_veg"],
			// Preventive
			p.Categorical["mammogram"],
			p.Categorical["colonoscopy"],
			p.Categorical["cervical_screen"],
			p.Categorical["vaccines"],
			p.Categorical["dental_visit"],
			// Social
			p.Categorical["social_support"],
			p.Categorical["isolation_risk"],
			p.Categorical["housing_stability"],
			p.Categorical["food_security"],
			p.Categorical["transportation"],
			p.Categorical["education"],
		})
	}
	writerRaw.Flush()
	fmt.Printf("DATA EXPORT: Saved raw patient data to %s/synthetic_patients.csv\n", outputDir)
}
