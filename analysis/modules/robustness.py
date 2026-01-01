import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
from scipy.stats import pearsonr
from sklearn.metrics import mean_absolute_error
from .utils import interpret_r, get_output_path

def run_sensitivity_analysis():
    print("\n============================================================")
    print(" EXPERIMENT A REPORT: ROBUSTNESS (SENSITIVITY)")
    print("============================================================")
    print("Hypothesis: Score correlation should remain > 0.85 up to 50% missing data.\n")
    
    csv_path = get_output_path("results_robustness.csv")
    try:
        df = pd.read_csv(csv_path)
    except FileNotFoundError:
        print(f"Error: {csv_path} not found. Run the Go simulation first.")
        return

    df = df.dropna()
    
    # Analyze per Knockout Rate
    rates = df['KnockoutRate'].unique()
    rates.sort()
    
    performance_metrics = []

    print(f"{'MISSING DATA':<15} | {'CORRELATION (r)':<20} | {'ERROR (MAE)':<15} | {'CONCLUSION'}")
    print("-" * 75)

    for rate in rates:
        subset = df[df['KnockoutRate'] == rate]
        if len(subset) < 2: continue # distinct check

        r, _ = pearsonr(subset['TrueScore'], subset['SparseScore'])
        mae = mean_absolute_error(subset['TrueScore'], subset['SparseScore'])
        
        conclusion = interpret_r(r)
        print(f"{int(rate*100):<2}% {'Data Lost':<11} | {r:<20.4f} | {mae:<15.4f} | {conclusion}")
        
        performance_metrics.append({"Rate": f"{int(rate*100)}%", "Pearson": r, "MAE": mae})

    # 1. Plot Performance Decay
    perf_df = pd.DataFrame(performance_metrics)
    
    fig, ax1 = plt.subplots(figsize=(8, 5))

    color = 'tab:blue'
    ax1.set_xlabel('Knockout Rate (Missing Data %)')
    ax1.set_ylabel('Robustness (Pearson r)', color=color)
    ax1.plot(perf_df['Rate'], perf_df['Pearson'], color=color, marker='o', lw=2)
    ax1.tick_params(axis='y', labelcolor=color)
    ax1.axhline(y=0.85, color='gray', linestyle='--', alpha=0.5, label='Target (0.85)')

    ax2 = ax1.twinx()  # instantiate a second axes that shares the same x-axis
    color = 'tab:red'
    ax2.set_ylabel('Error (MAE)', color=color)
    ax2.plot(perf_df['Rate'], perf_df['MAE'], color=color, marker='x', linestyle=':', lw=2)
    ax2.tick_params(axis='y', labelcolor=color)

    plt.title("Algorithm Performance Decay by Sparsity")
    fig.tight_layout()
    plt.savefig(get_output_path("graph_robustness_decay.png"))
    plt.close() # Free memory
    
    # 2. Detailed Scatter Plot (Facet by Rate)
    # Define a custom color palette that handles the continuous 'Confidence' variable
    g = sns.FacetGrid(df, col="KnockoutRate", col_wrap=3, height=4)
    g.map_dataframe(sns.scatterplot, x="TrueScore", y="SparseScore", hue="Confidence", palette="viridis", alpha=0.6)
    
    # Add diagonal line to each plot
    def plot_unity(x, **kwargs):
        plt.plot([0, 100], [0, 100], 'r--', lw=1)
    g.map(plot_unity, "TrueScore")
    
    g.add_legend()
    g.set_axis_labels("True Score", "Sparse Score")
    g.fig.suptitle("Robustness across Sparsity Levels", y=1.02)
    plt.savefig(get_output_path("graph_robustness_facet.png"))
    plt.close()

    print(f"\n[Artifacts Generated]")
    print(f" - Decay Log: {get_output_path('graph_robustness_decay.png')}")
    print(f" - Facet Plot: {get_output_path('graph_robustness_facet.png')}")

    # Determine Breaking Point for Summary
    breaking_point = "> 90%"
    for m in performance_metrics:
        if m['Pearson'] < 0.90:
            breaking_point = m['Rate']
            break
            
    return {
        "max_robust_rate": breaking_point,
        "success": True if breaking_point != "0%" else False,
        "metrics": performance_metrics
    }
