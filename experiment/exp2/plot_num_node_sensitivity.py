# %%
# ── CDF: Num-node sensitivity — 5 nodes vs 10 nodes ─────────────────────────
# Config: λ=0.2, speed=15 m/s, cache_size=40 GB, cache_type=lru, delay=0.5
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.lines import Line2D
import matplotlib as mpl

mpl.rcParams['font.family'] = 'Linux Libertine'
mpl.rcParams['font.size'] = 20

root_dir   = '../../results/exp2/'
exp_suffix = 'lam0.2_15mps_40GB_lru_delay0.5'
configs    = [5, 10]
node_colors = {n: f'C{i}' for i, n in enumerate(configs)}
node_labels = {n: f'{n} sites' for n in configs}
node_counts = {5: list(range(1, 6)), 10: list(range(1, 11))}

def path_for_nodes(n):
    return f'{root_dir}/{n}nodes/{exp_suffix}'

# ── Figure 1: CDF (one line per node count) ──────────────────────────────────
fig, ax = plt.subplots(figsize=(6, 4))

for n in configs:
    df = pd.read_csv(f'{path_for_nodes(n)}/output.txt')
    df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
    x = np.sort(df['edge_frac'].dropna())
    y = np.arange(1, len(x) + 1) / len(x)
    ax.plot(x, y, color=node_colors[n], label=node_labels[n])

ax.set_xlim(0, 1)
ax.set_xticks(np.arange(0, 1.1, 0.2))
ax.set_xticklabels((100 * np.arange(0, 1.1, 0.2)).astype(int))
ax.set_xlabel('Edge delivery (%)')
ax.set_ylabel('User CDF')
ax.legend(title='Deployment')
ax.grid(True, alpha=0.3)
fig.tight_layout()
fig.savefig(f'{root_dir}/cv-num_node_delivery_cdf.pdf', bbox_inches='tight')
plt.show()

# %%
# ── Figure 3: Per-source boxplots grouped by source, colored by node count ───
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.patches import Patch

sources       = ['bytesFromCloud', 'bytesFromPeer', 'bytesFromCache']
source_labels = ['Cloud', 'Peer', 'Local Cache']

n_sources   = len(sources)
n_configs   = len(configs)
group_width = 0.8
box_width   = group_width / n_configs

fig, ax = plt.subplots(figsize=(6, 4))

for n_idx, n in enumerate(configs):
    c = node_colors[n]
    nodes = node_counts[n]
    for src_idx, src in enumerate(sources):
        node_vals = []
        for i in nodes:
            df_n = pd.read_csv(f'{path_for_nodes(n)}/node{i}_stats.csv')
            node_total = sum(df_n[s].iloc[0] for s in sources)
            node_vals.append(100 * df_n[src].iloc[0] / node_total if node_total > 0 else 0)
        offset = (n_idx - (n_configs - 1) / 2) * box_width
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

legend_handles = [Patch(facecolor='white', edgecolor=node_colors[n], linewidth=2,
                        label=node_labels[n]) for n in configs]
leg = ax.legend(handles=legend_handles, title='Deployment',
                loc='upper center', bbox_to_anchor=(0.45, 1.5),
                ncol=n_configs, frameon=True, columnspacing=0.8)
fig.tight_layout()
fig.subplots_adjust(top=0.82)
plt.show()
fig.savefig(f'{root_dir}/cv-num_node_source_distribution.pdf', bbox_inches='tight')

# %%
