# Research: Dynamic Composite Wellness Scores

**Primary Objective**: To develop and validate a computational framework for generating dynamic composite wellness scores from heterogeneous health data that remains mathematically robust in high-sparsity real-world clinical settings.

This repository contains the full implementation of the **Triangulated Health Index**, a novel scoring algorithm designed to handle incomplete data while adapting to specific clinical policies.

---

## 🛠️ Installation

### Prerequisites
*   **Go 1.23+**: Required to run the simulation engine. [Download Go](https://go.dev/dl/)
*   **Python 3.x**: Required to run the analysis pipeline.
*   **Python Libraries**:
    ```bash
    pip install pandas scipy seaborn matplotlib scikit-learn
    ```

### Cloning the Repository
```bash
git clone https://github.com/vision2030/wellness.git
cd wellness
```

---

## 🏗️ System Architecture

To isolate algorithmic performance from legacy database constraints, the system implements a **Three-Layer Abstraction Model**. This ensures reproducibility and allows for precise manipulation of Clinical Policies.

### 1. The Semantic Layer
**Role:** Translation Interface
Maps heterogeneous raw inputs (e.g., continuous BMI values, categorical Likert scales) into a unified integer-based "Risk Currency" ($P$).
*   **Implementation:**
    *   `data/rule.json`: Defines the metrics and their properties (e.g., "Systolic BP").
    *   `data/point_values.json`: Defines the function $f(x) \rightarrow P$ (e.g., $140 \text{mmHg} \rightarrow 50 \text{ points}$).

### 2. The Policy Layer
**Role:** Configuration
A configuration-driven layer that defines the Domain Weighting Coefficients ($W_d$) and feature sets, effectively separating clinical logic from application code.
*   **Implementation:**
    *   `data/models.json`: Contains the definitions for the 6 Clinical Models (e.g., "Metabolic Focus", "Mental Health Focus"), defining which domains matter most for that specific lens.

### 3. The Inference Layer
**Role:** Execution
A deterministic scoring engine that executes the **Dynamic Normalization** logic. It calculates the Theoretical Ranges based *only* on observed data and projects the patient's risk onto a standardized axis.
*   **Implementation:**
    *   `pkg/algorithm/scoring.go`: Core logic for `ScoreRaw`, `ScoreNorm`, and the final aggregation.
    *   `pkg/algorithm/normalization.go`: Helper functions for subspace projection.

---

## 🔬 Experimental Design

To validate the algorithm, we conduct three distinct experiments using generated synthetic cohorts.

### 1. Robustness (Experiment A)
**Goal:** Quantify the stability of the Dynamic Normalization algorithm when subjected to aggressive data loss.
- **Hypothesis**: The Index will maintain a Pearson correlation coefficient of **r > 0.85** at **50% data missingness** (Sparsity).
- **Procedure**: We simulate "knockout" scenarios where random subsets of patient data are deleted (0% to 90% loss) and compare the resulting scores against the "True Score".

### 2. Adaptability (Experiment B)
**Goal:** Validate the utility of the Policy-Mechanism Abstraction Layer in re-stratifying patient risk.
- **Hypothesis**: Applying distinct Model Policies (e.g., *Physical Focus* vs. *Mental Focus*) to the same cohort will result in statistically significant rank shifts (**Kendall’s τ < 0.6**).
- **Procedure**: We re-score the same patient population using 5 different clinical weight configurations and measure how much the patient rankings change.

### 3. Confidence Validation (Experiment C)
**Goal:** Validate the internal "Confidence Score" as a reliable predictor of scoring error.
- **Hypothesis**: The Confidence Score will share a strong negative correlation (**r < -0.6**) with the Absolute Error.
- **Procedure**: We analyze the relationship between the algorithm's report confidence and the actual error observed in the Robustness experiment.

---

## 📂 Repository Structure

The project is split into a **Simulation Layer (Go)** for high-performance data generation and scoring, and an **Analysis Layer (Python)** for statistical validation.

```text
wellness/
├── cmd/                  # Entry point for the Go Simulation
├── internal/             # Core application code
│   ├── generator/        # Synthetic patient generation (Archetypes)
│   ├── orchestrator/     # Experiment workflow manager
│   └── simulation/       # Experiment execution logic
├── pkg/algorithm/        # [Inference Layer] Core Scoring & Normalization
├── data/                 # [Semantic & Policy Layers] JSON Configuration
├── analysis/             # Python framework for statistical validation
│   ├── modules/          # Experiment-specific analysis logic
│   └── output/           # Artifacts (CSV results and Graphs)
```

---

## 🚀 How to Run

### Step 1: Run the Simulation (Go)
This command generates a synthetic cohort of 1,000 patients, applies the scoring algorithm under various experimental conditions, and exports raw results to CSV.

```powershell
go run cmd/main.go
```

**What happens:**
- **Generation**: Creates 1,000 patients based on weighted archetypes.
- **Exp A**: Robustness Simulation (0-90% data loss).
- **Exp B**: Adaptability Simulation (6 Clinical Models).
- **Exp C**: Confidence Validation.

### Step 2: Run the Analysis (Python)
This command reads the CSVs generated by Go, calculates statistical metrics, generates visualization artifacts, and prints the final research report.

```powershell
python analysis/run_analysis.py
```

---

## 📊 Interpreting the Output

The Python analysis script outputs a **Dynamic Research Report** to the terminal. Here is how to read it:

### Experiment A: Robustness
Look for the **Decay Curve**.
- **PASS**: Correlation `r > 0.85` is maintained up to 50% data loss.
- **Artifact**: `analysis/output/graph_robustness_decay.png` (Visualizes the point of failure).

### Experiment B: Adaptability
Look for **Rank Shifts**.
- **PASS**: Kendall's Tau `τ < 0.6` implies the model *successfully* re-ordered patients based on the new clinical priority. High correlation (e.g., 0.9) means the policy change had little effect.
- **Artifact**: `analysis/output/graph_adaptability_slope.png` (Slopegraph showing individual patient movement).

### Experiment C: Confidence
Look for **Error Prediction**.
- **PASS**: Correlation `r < -0.6`. This confirms that *Low Confidence* strongly predicts *High Error*.
- **Artifact**: `analysis/output/graph_confidence_error.png`.
