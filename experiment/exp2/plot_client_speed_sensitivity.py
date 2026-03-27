# %%
# ── CDF: Client speed sensitivity — 10 vs 15 vs 20 m/s ──────────────────────
# Config: num_nodes=10, λ=0.2, cache_size=40 GB, cache_type=pop, delay=0.5, lead_time=100
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.lines import Line2D
import matplotlib as mpl

mpl.rcParams['font.family'] = 'Linux Libertine'
mpl.rcParams['font.size'] = 20

root_dir  = '../../results/exp2/'
base_dir  = f'{root_dir}/10nodes'
speeds    = [10, 15, 20]
speed_colors = {s: f'C{i}' for i, s in enumerate(speeds)}
speed_labels = {s: f'{s} m/s' for s in speeds}

def path_for_speed(speed):
    return f'{base_dir}/lam0.2_{speed}mps_40GB_lru_delay0.5'

# ── Figure 1: CDF (one line per speed) ──────────────────────────────────────
fig, ax = plt.subplots(figsize=(6, 4))

for speed in speeds:
    df = pd.read_csv(f'{path_for_speed(speed)}/output.txt')
    df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
    x = np.sort(df['edge_frac'].dropna())
    y = np.arange(1, len(x) + 1) / len(x)
    ax.plot(x, y, color=speed_colors[speed], label=speed_labels[speed])

ax.set_xlim(0, 1)
ax.set_xticks(np.arange(0, 1.1, 0.2))
ax.set_xticklabels((100 * np.arange(0, 1.1, 0.2)).astype(int))
ax.set_xlabel('Edge delivery (%)')
ax.set_ylabel('User CDF')
# ax.legend(title='Client speed')
ax.grid(True, alpha=0.3)
fig.tight_layout()
fig.savefig(f'{base_dir}/cv-client_speed_delivery_cdf.pdf', bbox_inches='tight')
plt.show()

# %%
# ── Figure 2: Edge delivery fraction boxplot by speed ───────────────────────
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.patches import Patch

fig, ax = plt.subplots(figsize=(6, 4))

for s_idx, speed in enumerate(speeds):
    df = pd.read_csv(f'{path_for_speed(speed)}/output.txt')
    df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
    vals = 100 * df['edge_frac'].dropna().values
    c = speed_colors[speed]
    ax.boxplot(
        vals, positions=[s_idx], widths=0.5,
        patch_artist=True,
        boxprops=dict(facecolor='white', edgecolor=c, linewidth=2),
        medianprops=dict(color=c, linewidth=2),
        whiskerprops=dict(color=c, linewidth=1.5),
        capprops=dict(color=c, linewidth=1.5),
        flierprops=dict(markeredgecolor=c, marker='o', markersize=3),
    )

ax.set_xticks(range(len(speeds)))
ax.set_xticklabels([speed_labels[s] for s in speeds])
ax.set_xlabel('Client speed')
ax.set_ylabel('Edge delivery fraction (%)')
ax.grid(True, axis='y', alpha=0.3)
fig.tight_layout()
fig.savefig(f'{base_dir}/client_speed_edge_delivery_boxplot.png', bbox_inches='tight')
plt.show()

# %%
# ── Figure 3: Per-source boxplots grouped by source, colored by speed ────────
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.patches import Patch

nodes         = list(range(1, 11))
sources       = ['bytesFromCloud', 'bytesFromPeer', 'bytesFromCache']
source_labels = ['Cloud', 'Peer', 'Local Cache'] 

n_sources = len(sources)
n_speeds  = len(speeds)
group_width = 0.8
box_width   = group_width / n_speeds

fig, ax = plt.subplots(figsize=(6, 4))

for s_idx, speed in enumerate(speeds):
    c = speed_colors[speed]
    for src_idx, src in enumerate(sources):
        node_vals = []
        for i in nodes:
            df_n = pd.read_csv(f'{path_for_speed(speed)}/node{i}_stats.csv')
            node_total = sum(df_n[s].iloc[0] for s in sources)
            node_vals.append(100 * df_n[src].iloc[0] / node_total if node_total > 0 else 0)
        offset = (s_idx - (n_speeds - 1) / 2) * box_width
        pos = src_idx + offset
        ax.boxplot(
            node_vals, positions=[pos], widths=box_width * 0.9,
            patch_artist=True,
            boxprops=dict(facecolor='white', edgecolor=c, linewidth=2),
            medianprops=dict(color=c, linewidth=2),
            whiskerprops=dict(color=c, linewidth=1.5),
            capprops=dict(color=c, linewidth=1.5),
            flierprops=dict(markeredgecolor=c, marker='o', markersize=4),
        )

ax.set_xticks(range(n_sources))
ax.set_xticklabels(source_labels)
ax.set_xlabel('Source')
ax.set_ylabel('% of total bytes')
ax.grid(True, axis='y', alpha=0.3)
ax.set_ylim(0, 100)

legend_handles = [Patch(facecolor='white', edgecolor=speed_colors[s], linewidth=2,
                        label=speed_labels[s]) for s in speeds]
leg = ax.legend(handles=legend_handles, title='Client speed',
                loc='upper center', bbox_to_anchor=(0.45, 1.5),
                ncol=n_speeds, frameon=True, columnspacing=0.8)
fig.tight_layout()
fig.subplots_adjust(top=0.82)
plt.show()
fig.savefig(f'{base_dir}/cv-client_speed_source_distribution.pdf', bbox_inches='tight')

# %%
# ── Figure 4: % of users with any edge delivery by speed ────────────────────
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt

threshold = 0.0

fig, ax = plt.subplots(figsize=(6, 4))

pcts = []
for speed in speeds:
    df = pd.read_csv(f'{path_for_speed(speed)}/output.txt')
    df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
    pcts.append(100 * (df['edge_frac'] > threshold).sum() / len(df))

bars = ax.bar(range(len(speeds)), pcts, width=0.5,
              color=[speed_colors[s] for s in speeds],
              edgecolor='black', linewidth=0.8)
ax.set_xticks(range(len(speeds)))
ax.set_xticklabels([speed_labels[s] for s in speeds])
ax.set_xlabel('Client speed')
ax.set_ylabel(f'Users with edge delivery > {threshold} (%)')
ax.set_ylim(0, 100)
ax.grid(True, axis='y', alpha=0.3)
fig.tight_layout()
fig.savefig(f'{base_dir}/client_speed_edge_served_users.png', bbox_inches='tight')
plt.show()

# %%
# ── Figure 5: Utility CDF — usefulSegCount, uselessSegCount, usefulBytes ────
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.lines import Line2D

metric_styles = {
    'usefulSegCount':  '-',
    'uselessSegCount': '--',
    # 'usefulBytes':     ':',
}
metric_labels = {
    'usefulSegCount':  'Useful segs',
    'uselessSegCount': 'Useless segs',
    # 'usefulBytes':     'Useful bytes',
}

fig, ax = plt.subplots(figsize=(7, 4))

for speed in speeds:
    util = pd.read_csv(f'{path_for_speed(speed)}/output.txt.utility')
    per_client = util.groupby('client')[list(metric_styles)].sum()
    color = speed_colors[speed]
    for metric, ls in metric_styles.items():
        x = np.sort(per_client[metric].values)
        y = np.arange(1, len(x) + 1) / len(x)
        ax.plot(x, y, color=color, linestyle=ls, linewidth=1.5)

speed_handles = [
    Line2D([0], [0], color=speed_colors[s], linewidth=2, label=speed_labels[s])
    for s in speeds
]
metric_handles = [
    Line2D([0], [0], color='black', linestyle=ls, linewidth=2, label=metric_labels[m])
    for m, ls in metric_styles.items()
]

legend1 = ax.legend(handles=speed_handles, title='Client speed',
                    loc='lower right')
ax.add_artist(legend1)
ax.legend(handles=metric_handles, title='Metric',
          loc='center right')

ax.set_xlabel('Value')
ax.set_ylabel('Client CDF')
ax.grid(True, alpha=0.3)
fig.tight_layout()
fig.savefig(f'{base_dir}/client_speed_utility_cdf.png', bbox_inches='tight')
plt.show()

# %%
