"""
SCRIPT CONTEXT & RATIONALE:
"While distinct clinical models successfully re-stratified risk for patients with discordant comorbidities 
(e.g., high physical / low mental wellness), the overall rank correlation remained moderate ($\tau \approx 0.7$) 
due to the high prevalence of universally healthy and universally unhealthy archetypes in the synthetic cohort."

This script visualizes these specific rank shifts on a case-by-case basis to demonstrate the 
utility of the abstraction layer, which aggregate statistics might obscure.
"""

import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
from .utils import get_output_path

import json

def run_case_study_analysis():
    print("\n============================================================")
    print(" CASE STUDY: INDIVIDUAL RANK SHIFTS")
    print("============================================================")
    print("Goal: Visualize how specific patients change scores across models.\n")

    # Load Configuration for Seed
    config_path = "data/simulation_config.json"
    seed = 42
    try:
        with open(config_path, 'r') as f:
            config = json.load(f)
            if config.get('use_fixed_seed', False):
                seed = config.get('seed', 42)
                print(f" >> Using Fixed Seed for Sampling: {seed}")
    except FileNotFoundError:
        print(" >> Warning: simulation_config.json not found, using default seed 42")

    csv_path = get_output_path("results_adaptability.csv")
    try:
        df = pd.read_csv(csv_path)
    except FileNotFoundError:
        print(f"Error: {csv_path} not found.")
        return {}

    # 1. Select 5 patients at random (Deterministic)
    subset = df.sample(n=5, random_state=seed)

    # 2. Print Table for Paper (Console Output)
    print("Sample Patient Trace (Physical vs Mental):")
    print(subset[['PatientID', 'Archetype', 'Score_model_physical', 'Score_model_mental']].to_string(index=False))

    # 3. Calculate Metrics
    subset['Shift'] = (subset['Score_model_physical'] - subset['Score_model_mental']).abs()
    avg_shift = subset['Shift'].mean()
    max_shift = subset['Shift'].max()
    
    # 4. Prepare Data for Slopegraph
    plot_data = subset.melt(
        id_vars=['PatientID', 'Archetype'], 
        value_vars=['Score_model_physical', 'Score_model_mental'],
        var_name='Model', 
        value_name='Score'
    )
    
    plot_data['Model'] = plot_data['Model'].replace({
        'Score_model_physical': 'Physical Model',
        'Score_model_mental': 'Mental Health Model'
    })

    # 5. Generate Slopegraph
    plt.figure(figsize=(10, 8))
    
    sns.lineplot(
        data=plot_data, 
        x='Model', 
        y='Score', 
        hue='Archetype', 
        style='PatientID', 
        markers=True, 
        dashes=False,
        linewidth=2.5,
        palette={'Healthy': 'green', 'Metabolic': 'red', 'Psychosocial': 'blue', 'Mixed': 'orange', 'Elderly': 'purple'} # Extended palette
    )

    # Add text labels
    for i, row in subset.iterrows():
        plt.text(x=0, y=row['Score_model_physical'], s=f"{row['Archetype']} ({row['Score_model_physical']:.0f})", 
                 color='black', ha='right', va='center', fontweight='bold', fontsize=9)
        plt.text(x=1, y=row['Score_model_mental'], s=f"{row['Archetype']} ({row['Score_model_mental']:.0f})", 
                 color='black', ha='left', va='center', fontweight='bold', fontsize=9)

    plt.title('Case Study: Rank Shifts (Physical vs Mental)', fontsize=14, fontweight='bold')
    plt.ylabel('Wellness Score (0-100)')
    plt.grid(True, axis='y', linestyle='--', alpha=0.5)
    plt.ylim(0, 100)
    plt.legend(bbox_to_anchor=(1.05, 1), loc='upper left') 
    
    output_path = get_output_path('graph_case_study_slope.png')
    plt.savefig(output_path, dpi=300, bbox_inches='tight')
    plt.close()
    
    print(f"\n[Artifacts Generated]")
    print(f" - Case Study Graph: {output_path}")
    
    return {
        "avg_shift": avg_shift,
        "max_shift": max_shift,
        "n": 5
    }