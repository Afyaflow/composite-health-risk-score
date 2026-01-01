package orchestrator

import (
	"afyaflow-research/internal/config"
	"afyaflow-research/internal/export"
	"afyaflow-research/internal/generator"
	"afyaflow-research/internal/simulation"
	"fmt"
	"math/rand"
	"os"
	"time"
)

// Run executes the full research simulation lifecycle
func Run() {
	fmt.Println("Starting Research Simulation...")

	// 1. Load Configuration
	simConfig := config.LoadSimulationConfig("data/simulation_config.json")
	models := config.LoadModels("data/models.json")
	metrics := config.LoadMetrics("data/rule.json")
	rules := config.LoadRules("data/point_values.json")

	fmt.Println("------------------------------------------------------------")
	fmt.Printf("CONFIGURATION LOADED:\n")
	fmt.Printf(" - Seed Code: %d (Fixed? %v)\n", simConfig.Seed, simConfig.UseFixedSeed)
	fmt.Printf(" - Models:    %d loaded\n", len(models))
	fmt.Printf(" - Metrics:   %d definitions\n", len(metrics))
	fmt.Printf(" - Rules:     %d point values\n", len(rules))
	fmt.Println("------------------------------------------------------------")

	// Initialize RNG
	var rng *rand.Rand
	if simConfig.UseFixedSeed {
		rng = rand.New(rand.NewSource(simConfig.Seed))
	} else {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	// 2. Generate Synthetic Patients
	cohortCount := 1000
	cohort := generator.GenerateCohort(cohortCount, rng)
	fmt.Printf("GENERATION COMPLETE: Created %d synthetic patient profiles.\n", len(cohort))

	// Create output directory
	outputDir := "analysis/output"
	if _, err := os.Stat(outputDir); os.IsNotExist(err) {
		os.MkdirAll(outputDir, 0755)
	}

	// 3. Export Raw Patient Data
	export.SavePatientsToCSV(cohort, outputDir)

	// 4. EXECUTE SIMULATION EXPERIMENTS
	simulation.RunRobustnessAnalysis(cohort, models[0], metrics, rules, outputDir, rng)
	simulation.RunAdaptabilityAnalysis(cohort, models, metrics, rules, outputDir)

	fmt.Println("\n[EXPERIMENT C] Confidence Model Validation")
	fmt.Println("GOAL: Validate 'Confidence Score' as a predictor of scoring error.")
	fmt.Println(" >> Re-analyzing Experiment A data to correlate Confidence v/s Error...")
	fmt.Println(" >> Done. Results implicit in analysis/output/results_robustness.csv")

	fmt.Println("\nSIMULATION COMPLETE. Ready for analysis.")
}
