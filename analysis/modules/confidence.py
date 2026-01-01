import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
from scipy.stats import pearsonr
from .utils import get_output_path

def run_confidence_analysis():
    print("\n============================================================")
    print(" EXPERIMENT C REPORT: CONFIDENCE MODEL VALIDATION")
    print("============================================================")
    print("Hypothesis: The Confidence Score will share a strong negative correlation (r < -0.6) with the Absolute Error.\n")
    
    csv_path = get_output_path("results_robustness.csv")
    try:
        df = pd.read_csv(csv_path)
    except FileNotFoundError:
        return

    df['AbsError'] = (df['TrueScore'] - df['SparseScore']).abs()
    
    # Bucket Confidence Scores
    df['ConfBucket'] = pd.cut(df['Confidence'], bins=[0, 25, 50, 75, 100], labels=['0-25%', '25-50%', '50-75%', '75-100%'])
    
    # Filter observed=True to handle unused categories
    grouped = df.groupby('ConfBucket', observed=True)['AbsError'].agg(['mean', 'std', 'count'])
    
    print(f"{'CONFIDENCE LEVEL':<20} | {'MEAN ERROR (Pts)':<20} | {'SAMPLE SIZE'}")
    print("-" * 65)
    for idx, row in grouped.iterrows():
        print(f"{idx:<20} | {row['mean']:<20.2f} | {row['count']}")
        
    # Visualization: Residuals vs Confidence
    plt.figure(figsize=(8, 6))
    sns.scatterplot(data=df, x='Confidence', y='AbsError', alpha=0.3)
    # Fit line
    sns.regplot(data=df, x='Confidence', y='AbsError', scatter=False, color='red')
    
    # Correlation
    if len(df) > 1:
        corr_conf, _ = pearsonr(df['Confidence'], df['AbsError'])
    else:
        corr_conf = 0.0
    
    plt.title(f"Diagnostic: Does Confidence Predict Error?\nPearson r = {corr_conf:.2f} (Target: Negative)")
    plt.xlabel("Algorithm Confidence Score (%)")
    plt.ylabel("Absolute Error (|True - Sparse|)")
    plt.tight_layout()
    plt.savefig(get_output_path("graph_confidence_error.png"))
    plt.close()
    
    print(f"\n[Artifacts Generated]")
    print(f" - Confidence Analysis: {get_output_path('graph_confidence_error.png')}")
    print(f" - Correlation (Conf vs Err): {corr_conf:.4f} (Strong negative is good)")
    
    return {
        "correlation": corr_conf,
        "success": corr_conf < -0.6 # Threshold for "meaningful" negative correlation
    }
