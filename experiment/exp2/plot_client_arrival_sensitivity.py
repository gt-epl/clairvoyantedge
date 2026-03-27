# %%
# ── CDF: Client arrival rate sensitivity — λ=0.1 vs 0.2 vs 0.4 ──────────────
# Config: num_nodes=10, speed=15 m/s, cache_size=40 GB, cache_type=lru, delay=0.5, lead_time=100
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.lines import Line2D
import matplotlib as mpl

mpl.rcParams['font.family'] = 'Linux Libertine'
mpl.rcParams['font.size'] = 20

root_dir = '../../results/exp2/'
base_dir = f'{root_dir}/10nodes'
rates    = [0.1, 0.2, 0.4]
rate_colors = {r: f'C{i}' for i, r in enumerate(rates)}
rate_labels = {r: f'λ={r}' for r in rates}

def path_for_rate(rate):
    return f'{base_dir}/lam{rate}_15mps_40GB_lru_delay0.5'

# ── Figure 1: CDF (one line per arrival rate) ────────────────────────────────
fig, ax = plt.subplots(figsize=(6, 4))

for rate in rates:
    df = pd.read_csv(f'{path_for_rate(rate)}/output.txt')
    df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
    x = np.sort(df['edge_frac'].dropna())
    y = np.arange(1, len(x) + 1) / len(x)
    ax.plot(x, y, color=rate_colors[rate], label=rate_labels[rate])

ax.set_xlim(0, 1)
ax.set_xticks(np.arange(0, 1.1, 0.2))
ax.set_xticklabels((100 * np.arange(0, 1.1, 0.2)).astype(int))
ax.set_xlabel('Edge delivery (%)')
ax.set_ylabel('User CDF')
# ax.legend(title='Arrival rate')
ax.grid(True, alpha=0.3)
fig.tight_layout()
fig.savefig(f'{base_dir}/cv-client_arrival_delivery_cdf.pdf', bbox_inches='tight')
plt.show()

# %%
# ── Figure 2: Edge delivery fraction boxplot by arrival rate ─────────────────
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.patches import Patch

fig, ax = plt.subplots(figsize=(6, 4))

for r_idx, rate in enumerate(rates):
    df = pd.read_csv(f'{path_for_rate(rate)}/output.txt')
    df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
    vals = 100 * df['edge_frac'].dropna().values
    c = rate_colors[rate]
    ax.boxplot(
        vals, positions=[r_idx], widths=0.5,
        patch_artist=True,
        boxprops=dict(facecolor='white', edgecolor=c, linewidth=2),
        medianprops=dict(color=c, linewidth=2),
        whiskerprops=dict(color=c, linewidth=1.5),
        capprops=dict(color=c, linewidth=1.5),
        flierprops=dict(markeredgecolor=c, marker='o', markersize=3),
    )

ax.set_xticks(range(len(rates)))
ax.set_xticklabels([rate_labels[r] for r in rates])
ax.set_xlabel('Arrival rate')
ax.set_ylabel('Edge delivery fraction (%)')
ax.grid(True, axis='y', alpha=0.3)
fig.tight_layout()
fig.savefig(f'{base_dir}/client_arrival_edge_delivery_boxplot.png', bbox_inches='tight')
plt.show()

# %%
# ── Figure 3: Per-source boxplots grouped by source, colored by arrival rate ─
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.patches import Patch

nodes         = list(range(1, 11))
sources       = ['bytesFromCloud', 'bytesFromPeer', 'bytesFromCache']
source_labels = ['Cloud', 'Peer', 'Local Cache']

n_sources = len(sources)
n_rates   = len(rates)
group_width = 0.8
box_width   = group_width / n_rates

fig, ax = plt.subplots(figsize=(6, 4))

for r_idx, rate in enumerate(rates):
    c = rate_colors[rate]
    for src_idx, src in enumerate(sources):
        node_vals = []
        for i in nodes:
            df_n = pd.read_csv(f'{path_for_rate(rate)}/node{i}_stats.csv')
            node_total = sum(df_n[s].iloc[0] for s in sources)
            node_vals.append(100 * df_n[src].iloc[0] / node_total if node_total > 0 else 0)
        offset = (r_idx - (n_rates - 1) / 2) * box_width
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

legend_handles = [Patch(facecolor='white', edgecolor=rate_colors[r], linewidth=2,
                        label=rate_labels[r]) for r in rates]
leg = ax.legend(handles=legend_handles, title='Arrival rate',
                loc='upper center', bbox_to_anchor=(0.45, 1.5),
                ncol=n_rates, frameon=True, columnspacing=0.8)
fig.tight_layout()
fig.subplots_adjust(top=0.82)
plt.show()
fig.savefig(f'{base_dir}/cv-client_arrival_source_distribution.pdf', bbox_inches='tight')

# %%
# ── Figure 4: % of users with any edge delivery by arrival rate ──────────────
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt

threshold = 0.0

fig, ax = plt.subplots(figsize=(6, 4))

pcts = []
for rate in rates:
    df = pd.read_csv(f'{path_for_rate(rate)}/output.txt')
    df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
    pcts.append(100 * (df['edge_frac'] > threshold).sum() / len(df))

ax.bar(range(len(rates)), pcts, width=0.5,
       color=[rate_colors[r] for r in rates],
       edgecolor='black', linewidth=0.8)
ax.set_xticks(range(len(rates)))
ax.set_xticklabels([rate_labels[r] for r in rates])
ax.set_xlabel('Arrival rate')
ax.set_ylabel(f'Users with edge delivery > {threshold} (%)')
ax.set_ylim(0, 100)
ax.grid(True, axis='y', alpha=0.3)
fig.tight_layout()
fig.savefig(f'{base_dir}/client_arrival_edge_served_users.png', bbox_inches='tight')
plt.show()

# %%
