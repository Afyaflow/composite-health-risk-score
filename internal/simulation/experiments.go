package simulation

import (
	"afyaflow-research/internal/generator"
	"afyaflow-research/pkg/algorithm"
	"afyaflow-research/pkg/types"
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
)

// RunRobustnessAnalysis executes Experiment A
func RunRobustnessAnalysis(cohort []types.PatientProfile, model types.ScoringModel, metrics []types.MetricDefinition, rules []types.PointRule, outputDir string, rng *rand.Rand) {
	fmt.Println("\n[EXPERIMENT A] Sensitivity Analysis (Robustness)")
	fmt.Println("GOAL: Measure score stability against missing data (Sparseness).")

	fileRob, _ := os.Create(fmt.Sprintf("%s/results_robustness.csv", outputDir))
	defer fileRob.Close()
	writerRob := csv.NewWriter(fileRob)
	defer writerRob.Flush()

	writerRob.Write([]string{"PatientID", "Archetype", "KnockoutRate", "TrueScore", "SparseScore", "Confidence"})

	// Granular Knockout Rates: 0% to 90% in 10% increments
	knockoutRates := []float64{0.0, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9}

	fmt.Printf(" >> Simulating %d scenarios per patient (Rates: 0%% - 90%%)...\n", len(knockoutRates))

	for _, p := range cohort {
		// Calculate True Score (100% Data)
		trueResult := algorithm.CalculateScore(p, model, metrics, rules)

		for _, rate := range knockoutRates {
			// Create Sparse Patient
			sparseP := generator.KnockoutData(p, rate, rng)

			// Calculate Sparse Score
			sparseResult := algorithm.CalculateScore(sparseP, model, metrics, rules)

			// Log to CSV
			writerRob.Write([]string{
				p.ID,
				p.Archetype,
				fmt.Sprintf("%.2f", rate),
				fmt.Sprintf("%.2f", trueResult.TotalScore),
				fmt.Sprintf("%.2f", sparseResult.TotalScore),
				fmt.Sprintf("%.2f", sparseResult.ConfidenceScore),
			})
		}
	}
	fmt.Printf(" >> Done. Results saved to %s/results_robustness.csv\n", outputDir)
}

// RunAdaptabilityAnalysis executes Experiment B
func RunAdaptabilityAnalysis(cohort []types.PatientProfile, models []types.ScoringModel, metrics []types.MetricDefinition, rules []types.PointRule, outputDir string) {
	fmt.Println("\n[EXPERIMENT B] Adaptability Analysis (Rank Shift)")
	fmt.Println("GOAL: Verify that changing the Clinical Policy re-prioritizes patients.")

	fileAdapt, _ := os.Create(fmt.Sprintf("%s/results_adaptability.csv", outputDir))
	defer fileAdapt.Close()
	writerAdapt := csv.NewWriter(fileAdapt)
	defer writerAdapt.Flush()

	// Dynamic Header based on Models
	headerAdapt := []string{"PatientID", "Archetype"}
	for _, m := range models {
		headerAdapt = append(headerAdapt, fmt.Sprintf("Score_%s", m.ID))
	}
	writerAdapt.Write(headerAdapt)

	fmt.Printf(" >> Comparing %d Models...\n", len(models))

	for _, p := range cohort {
		row := []string{p.ID, p.Archetype}
		for _, m := range models {
			res := algorithm.CalculateScore(p, m, metrics, rules)
			// Ensure 2 decimal places clearly
			row = append(row, fmt.Sprintf("%.2f", res.TotalScore))
		}
		writerAdapt.Write(row)
	}

	fmt.Printf(" >> Done. Results saved to %s/results_adaptability.csv\n", outputDir)
}
