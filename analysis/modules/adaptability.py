import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
from .utils import get_output_path

def run_adaptability_analysis():
    print("\n============================================================")
    print(" EXPERIMENT B REPORT: ADAPTABILITY (RANK SHIFT)")
    print("============================================================")
    print("Hypothesis: Kendall's Tau should be < 0.6 (Low correlation implies high adaptability).\n")
    
    csv_path = get_output_path("results_adaptability.csv")
    try:
        df = pd.read_csv(csv_path)
    except FileNotFoundError:
        print(f"Error: {csv_path} not found.")
        return

    # Statistics
    score_cols = [c for c in df.columns if c.startswith("Score_")]
    clean_names = [c.replace("Score_model_", "").title() for c in score_cols]
    df_scores = df[score_cols]
    df_scores.columns = clean_names
    
    # Use 'numeric_only=True' to suppress potential future warnings if any non-numeric slipped in
    corr_matrix = df_scores.corr(method='kendall')

    print(f"\n{'MODEL PAIR':<30} | {'TAU':<10} | {'VERDICT'}")
    print("-" * 60)
    
    general_col = "General"
    if general_col in corr_matrix.columns:
        for other in corr_matrix.columns:
            if other == general_col: continue
            tau = corr_matrix.loc[general_col, other]
            verdict = "PASS (Distinct)" if tau < 0.6 else "FAIL (Similar)"
            print(f"{f'General vs {other}':<30} | {tau:<10.4f} | {verdict}")
    
    # Visualization: Heatmap
    plt.figure(figsize=(10, 8))
    sns.heatmap(corr_matrix, annot=True, cmap="coolwarm", vmin=-1, vmax=1, fmt=".2f")
    plt.title("Adaptability: Correlation Matrix (Kendall's Tau)\nLow correlation = High Clinical Specificity")
    plt.tight_layout()
    plt.savefig(get_output_path("graph_adaptability_heatmap.png"))
    plt.close()
    
    # Visualization: Slopegraph
    subset = df.sample(50)
    long_df = pd.melt(subset, id_vars=['PatientID', 'Archetype'], 
                      value_vars=score_cols,
                      var_name='Model', value_name='Score')
    long_df['Model'] = long_df['Model'].str.replace('Score_model_', '').str.title()

    plt.figure(figsize=(12, 6))
    sns.lineplot(data=long_df, x='Model', y='Score', hue='Archetype', units='PatientID', estimator=None, alpha=0.3, lw=1)
    plt.title("Patient Rank Shifting across All Clinical Models (n=50)")
    plt.ylabel("Wellness Score")
    plt.xticks(rotation=15)
    plt.tight_layout()
    plt.savefig(get_output_path("graph_adaptability_slope.png"))
    plt.close()
    
    print(f"\n[Artifacts Generated]")
    print(f" - Correlation Heatmap: {get_output_path('graph_adaptability_heatmap.png')}")
    print(f" - Slopegraph: {get_output_path('graph_adaptability_slope.png')}")
    
    # Calculate Summary Verdict
    # If ANY pair has high correlation (fail), the whole test is flagged
    failures = []
    if general_col in corr_matrix.columns:
        for other in corr_matrix.columns:
            if other == general_col: continue
            tau = corr_matrix.loc[general_col, other]
            if tau >= 0.6:
                failures.append(f"General vs {other} (Tau={tau:.2f})")

    return {
        "success": len(failures) == 0,
        "failures": failures
    }
