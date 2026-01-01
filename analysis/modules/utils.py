import os
import seaborn as sns
import matplotlib.pyplot as plt

# Configuration
OUTPUT_DIR = "analysis/output"

def setup_plotting_style():
    """Sets the global seaborn style."""
    sns.set_theme(style="whitegrid")
    # Ensure output directory exists
    if not os.path.exists(OUTPUT_DIR):
        os.makedirs(OUTPUT_DIR)

def interpret_r(r):
    """Returns a string verdict for a given correlation coefficient r."""
    if r > 0.90: return "EXCELLENT (Robust)"
    if r > 0.80: return "GOOD (Stable)"
    if r > 0.60: return "ACCEPTABLE (Caution)"
    return "POOR (Unreliable)"

def get_output_path(filename):
    """Returns absolute path for an output artifact."""
    return f"{OUTPUT_DIR}/{filename}"
