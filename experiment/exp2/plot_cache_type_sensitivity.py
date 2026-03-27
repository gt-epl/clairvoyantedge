# %%
# ── CDF: Cache type sensitivity — lru vs lfu vs pop ─────────────────────────
# Config: λ=0.2, speed=15 m/s, cache_size=5 GB, delay=0.5, num_nodes=10
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.lines import Line2D
import matplotlib as mpl

mpl.rcParams['font.family'] = 'Linux Libertine'
mpl.rcParams['font.size'] = 20

root_dir   = '../../results/exp2/'
base_dir   = f'{root_dir}/10nodes'
exp_suffix = '40GB'
delay      = '_delay0.5'
rate       = '0.4'
configs    = ['lru', 'lfu', 'pop']
type_colors = {t: f'C{i}' for i, t in enumerate(configs)}
type_labels = {t: t.upper() for t in configs}
nodes       = list(range(1, 11))

def path_for_type(cache_type):
    return f'{base_dir}/lam{rate}_15mps_{exp_suffix}_{cache_type}{delay}'

# ── Figure 1: CDF (one line per cache type) ──────────────────────────────────
fig, ax = plt.subplots(figsize=(6, 4))

for t in configs:
    df = pd.read_csv(f'{path_for_type(t)}/output.txt')
    df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
    x = np.sort(df['edge_frac'].dropna())
    y = np.arange(1, len(x) + 1) / len(x)
    ax.plot(x, y, color=type_colors[t], label=type_labels[t])

ax.set_xlim(0, 1)
ax.set_xticks(np.arange(0, 1.1, 0.2))
ax.set_xticklabels((100 * np.arange(0, 1.1, 0.2)).astype(int))
ax.set_xlabel('Edge delivery (%)')
ax.set_ylabel('User CDF')
ax.legend(title='Cache type')
ax.grid(True, alpha=0.3)
fig.tight_layout()
fig.savefig(f'{root_dir}/cv-cache_type_{exp_suffix}_delivery_cdf.pdf', bbox_inches='tight')
plt.show()

# %%
# ── Figure 2: Per-source boxplots grouped by source, colored by cache type ───
from matplotlib.patches import Patch

sources       = ['bytesFromCloud', 'bytesFromPeer', 'bytesFromCache']
source_labels = ['Cloud', 'Peer', 'Local Cache']

n_sources   = len(sources)
n_configs   = len(configs)
group_width = 0.8
box_width   = group_width / n_configs

fig, ax = plt.subplots(figsize=(6, 4))

for t_idx, t in enumerate(configs):
    c = type_colors[t]
    for src_idx, src in enumerate(sources):
        node_vals = []
        for i in nodes:
            df_n = pd.read_csv(f'{path_for_type(t)}/node{i}_stats.csv')
            node_total = sum(df_n[s].iloc[0] for s in sources)
            node_vals.append(100 * df_n[src].iloc[0] / node_total if node_total > 0 else 0)
        offset = (t_idx - (n_configs - 1) / 2) * box_width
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

legend_handles = [Patch(facecolor='white', edgecolor=type_colors[t], linewidth=2,
                        label=type_labels[t]) for t in configs]
leg = ax.legend(handles=legend_handles, title='Cache type',
                loc='upper center', bbox_to_anchor=(0.45, 1.5),
                ncol=n_configs, frameon=True, columnspacing=0.8)
fig.tight_layout()
fig.subplots_adjust(top=0.82)
plt.show()
fig.savefig(f'{root_dir}/cv-cache_type_{exp_suffix}_source_distribution.pdf', bbox_inches='tight')

# %%
# ── Figure 3: LRU all-nodes overlay with theoretical Zipf reference line ──────
# Global request distribution: P(video k) ∝ (1 + k)^(-s), s=1.1, k=0…1999
# (matches rand.NewZipf(r, s=1.1, v=1, imax=1999) used in clientrunner)
# Reference line = theoretical expected frequency per node, scaled to total
# observed requests.  Deviations show where local access diverges from global.

zipf_s    = 1.1
num_videos = 2000

# Collect observed data (LRU, all nodes) and pool per-video totals
node_dfs = []
for node_idx in nodes:
    freq_path = f'{path_for_type("lru")}/node{node_idx}_stats.csv.videoFrequency'
    try:
        df_freq = pd.read_csv(freq_path)
    except FileNotFoundError:
        continue
    df_freq['rank'] = df_freq['videoID'].str.extract(r'(\d+)').astype(int)
    node_dfs.append(df_freq)

total_requests = sum(df['frequency'].sum() for df in node_dfs)

# Theoretical Zipf PMF: P(k) = (1+k)^(-s) / Z,  Z = normalisation constant
k_all   = np.arange(num_videos)
weights = (1.0 + k_all) ** (-zipf_s)
zipf_pmf = weights / weights.sum()
zipf_expected = zipf_pmf * total_requests   # expected total requests per video

fig, ax = plt.subplots(figsize=(7, 5))

for df_freq in node_dfs:
    ax.scatter(df_freq['rank'] + 1, df_freq['frequency'],
               s=8, alpha=0.35, color=type_colors['lru'], linewidths=0)

ax.plot(k_all + 1, zipf_expected, color='black', linewidth=1.8, linestyle='--',
        label=f'Theoretical Zipf (s={zipf_s})')

ax.set_xscale('log')
ax.set_yscale('log')
ax.set_xlabel('Global Zipf rank (log)')
ax.set_ylabel('Requests per node (log)')
ax.grid(True, alpha=0.3, which='both')
ax.legend()
fig.tight_layout()
fig.savefig(f'{root_dir}/cv-per_node_video_frequency_overlay_{exp_suffix}.pdf', bbox_inches='tight')
plt.show()

# %%
# ── Figure 4: Zipf alignment comparison — λ=0.2 vs λ=0.4 ─────────────────────
# Same LRU / 5 GB / delay=0.5 config; only arrival rate differs.
# Shows whether a higher client arrival rate changes how well per-node access
# tracks the global Zipf popularity order.

rates       = ['0.2', '0.4']
rate_colors = {'0.2': type_colors['lru'], '0.4': 'C3'}

fig, ax = plt.subplots(figsize=(6, 4))

for rate in rates:
    rate_path = f'{base_dir}/lam{rate}_15mps_{exp_suffix}_lru{delay}'
    rate_dfs  = []
    for node_idx in nodes:
        freq_path = f'{rate_path}/node{node_idx}_stats.csv.videoFrequency'
        try:
            df_freq = pd.read_csv(freq_path)
        except FileNotFoundError:
            continue
        df_freq['rank'] = df_freq['videoID'].str.extract(r'(\d+)').astype(int)
        rate_dfs.append(df_freq)

    total_req     = sum(df['frequency'].sum() for df in rate_dfs)
    zipf_expected = (weights / weights.sum()) * total_req

    for df_freq in rate_dfs:
        ax.scatter(df_freq['rank'] + 1, df_freq['frequency'],
                   s=8, alpha=0.3, color=rate_colors[rate], linewidths=0)

    ax.plot(k_all + 1, zipf_expected, color=rate_colors[rate],
            linewidth=1.8, linestyle='--', label=f'Zipf ref  λ={rate}')

scatter_handles = [
    Line2D([0], [0], marker='o', color='w', markerfacecolor=rate_colors[r],
           markersize=8, label=f'λ={r} (data)')
    for r in rates
]
ref_handles = [
    Line2D([0], [0], color=rate_colors[r], linewidth=1.8,
           linestyle='--', label=f'λ={r} (Zipf ref)')
    for r in rates
]
ax.legend(handles=scatter_handles + ref_handles, fontsize=10, ncol=2)

ax.set_xscale('log')
ax.set_yscale('log')
ax.set_xlabel('Global Zipf rank (log)')
ax.set_ylabel('Requests per site (log)')
ax.grid(True, alpha=0.3, which='both')
fig.tight_layout()
fig.savefig(f'{root_dir}/cv-per_node_video_frequency_rate_comparison.pdf', bbox_inches='tight')
plt.show()

# %%
