# %%
# ── CDF: mmWave last-mile channel capacity — client speed sensitivity ─────────
# Config: num_nodes=10, λ=0.2, cache_size=40 GB, cache_type=lru, delay=0.5, lead_time=100
# Data source: output.txt.edge (client, edgenode, timestamp, bytes)
#   → each row = bytes transferred over the mmWave last-mile channel to that client
#   → group by client, sum bytes → total mmWave capacity utilised per user
#   → join with output.txt for cloud bytes → compute mmwave_frac
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.lines import Line2D

root_dir = '../../results/exp2/'
base_dir = f'{root_dir}/10nodes'
speeds   = [10, 15, 20]
speed_colors = {s: f'C{i}' for i, s in enumerate(speeds)}
speed_labels = {s: f'{s} m/s' for s in speeds}

def path_for_speed(speed):
    return f'{base_dir}/lam0.2_{speed}mps_40GB_lru_delay0.5'

def load_mmwave_frac(speed):
    """
    Sum mmWave last-mile bytes per client from output.txt.edge, join with cloud
    bytes from output.txt, and return the per-user mmWave channel fraction series.
    """
    mmwave_df = pd.read_csv(f'{path_for_speed(speed)}/output.txt.edge')
    mmwave_per_user = mmwave_df.groupby('client')['bytes'].sum().rename('mmwaveBytes')

    summary_df = pd.read_csv(f'{path_for_speed(speed)}/output.txt').set_index('client')

    merged = summary_df.join(mmwave_per_user, how='left')
    merged['mmwaveBytes'] = merged['mmwaveBytes'].fillna(0)

    total = merged['receivedBytesCloud'] + merged['mmwaveBytes']
    mmwave_frac = (merged['mmwaveBytes'] / total).replace([np.inf, -np.inf], np.nan).dropna()
    return mmwave_frac

# ── Figure 1: CDF (one line per speed) ───────────────────────────────────────
fig, ax = plt.subplots(figsize=(6, 4))

for speed in speeds:
    mmwave_frac = load_mmwave_frac(speed)
    x = np.sort(mmwave_frac)
    y = np.arange(1, len(x) + 1) / len(x)
    ax.plot(x, y, color=speed_colors[speed], label=speed_labels[speed])

ax.set_xlim(0, 1)
ax.set_xticks(np.arange(0, 1.1, 0.2))
ax.set_xticklabels((100 * np.arange(0, 1.1, 0.2)).astype(int))
ax.set_xlabel('mmWave last-mile delivery (%)')
ax.set_ylabel('User CDF')
ax.legend(title='Client speed', fontsize=8)
ax.grid(True, alpha=0.3)

fig.suptitle('mmWave last-mile channel capacity CDF — client speed sensitivity\n'
             '(10 nodes, λ=0.2, 40 GB, lru, delay=0.5, lead=100 s)')
fig.tight_layout()
fig.savefig(f'{base_dir}/mmwave_speed_cdf.png', bbox_inches='tight')
plt.show()

# %%
# ── Figure 2: Sanity check — mmWave sum vs output.txt edge bytes ──────────────
# Scatter: mmwaveBytes (summed from .edge) vs receivedBytesEdge (output.txt)
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt

fig, axes = plt.subplots(1, len(speeds), figsize=(14, 4), sharey=False)

for ax, speed in zip(axes, speeds):
    mmwave_df = pd.read_csv(f'{path_for_speed(speed)}/output.txt.edge')
    mmwave_per_user = mmwave_df.groupby('client')['bytes'].sum().rename('mmwaveBytes')
    summary_df = pd.read_csv(f'{path_for_speed(speed)}/output.txt').set_index('client')
    merged = summary_df.join(mmwave_per_user, how='left').fillna(0)

    ax.scatter(merged['receivedBytesEdge'] / 1e9,
               merged['mmwaveBytes'] / 1e9,
               alpha=0.5, s=15, color=speed_colors[speed])
    lim = max(merged['receivedBytesEdge'].max(), merged['mmwaveBytes'].max()) / 1e9
    ax.plot([0, lim], [0, lim], 'k--', linewidth=0.8, label='y=x')
    ax.set_xlabel('receivedBytesEdge (GB)')
    ax.set_ylabel('mmwaveBytes from .edge (GB)')
    ax.set_title(speed_labels[speed])
    ax.legend(fontsize=7)
    ax.grid(True, alpha=0.3)

fig.suptitle('Sanity check: receivedBytesEdge vs mmWave bytes summed from .edge\n'
             '(10 nodes, λ=0.2, 40 GB, lru, delay=0.5, lead=100 s)')
fig.tight_layout()
fig.savefig(f'{base_dir}/mmwave_sanity_check.png', bbox_inches='tight')
plt.show()

# %%
