# %%
# ── Shared config ─────────────────────────────────────────────────────────────
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.patches import Patch
from matplotlib.lines import Line2D

root_dir     = '../../results/exp2/'
base_dir     = f'{root_dir}/10nodes'

lam          = 0.4          # client arrival rate (λ)
speed        = 15           # client speed (m/s)
cache_policy = 'lru'        # cache eviction policy
lead_time    = 100          # lead time (s)
num_nodes    = 10

delays      = [0.0, 0.5, 0.9]
cache_sizes = [5, 10, 20]

cache_labels  = {cs: f'{cs} GB' for cs in cache_sizes}
delay_colors  = {d: f'C{i}' for i, d in enumerate(delays)}
delay_labels  = {d: f'delay={d}' for d in delays}

sources       = ['bytesFromCloud', 'bytesFromPeer', 'bytesFromCache']
source_labels = ['Cloud', 'Peer', 'Local Cache']

_cfg_str = f'(10 nodes, λ={lam}, {speed} m/s, {cache_policy.upper()}, lead={lead_time} s)'

def exp_path(cs, delay):
    return f'{base_dir}/lam{lam}_{speed}mps_{cs}GB_{cache_policy}_delay{delay}'

# %%
# ── Plot 1: CDF — edge delivery fraction, one subplot per cache size, colour = delay ──
fig, axes = plt.subplots(1, len(cache_sizes), figsize=(14, 4), sharey=True)
for ax, cs in zip(axes, cache_sizes):
    for delay in delays:
        df = pd.read_csv(f'{exp_path(cs, delay)}/output.txt')
        df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
        x = np.sort(df['edge_frac'].dropna())
        y = np.arange(1, len(x) + 1) / len(x)
        ax.plot(x, y, color=delay_colors[delay])
    ax.set_xlim(0, 1)
    ax.set_xticks(np.arange(0, 1.1, 0.2))
    ax.set_xticklabels((100 * np.arange(0, 1.1, 0.2)).astype(int))
    ax.set_xlabel('Edge delivery (%)')
    ax.set_title(cache_labels[cs])
    ax.grid(True, alpha=0.3)

axes[0].set_ylabel('User CDF')
knob_handles = [Line2D([0], [0], color=delay_colors[d], label=delay_labels[d]) for d in delays]
axes[-1].legend(handles=knob_handles, title='Delay', fontsize=8)

fig.tight_layout()
fig.savefig(f'{base_dir}/cv-delay_vs_cachesize_cdf.pdf', bbox_inches='tight')
plt.show()

# %%
# ── Plot 2: Per-source prefetch bytes — one subplot per cache size, X = source, colour = delay ──
group_gap = 0.5
box_w     = 0.3
n_delays  = len(delays)

src_group_centers = [
    src_idx * (n_delays * box_w + group_gap) + (n_delays - 1) * box_w / 2
    for src_idx in range(len(sources))
]

legend_handles = [Patch(facecolor='white', edgecolor=delay_colors[d], linewidth=2,
                        label=f'delay={d}') for d in delays]

fig, axes = plt.subplots(1, len(cache_sizes), figsize=(14, 4), sharey=True)
for ax, cs in zip(axes, cache_sizes):
    for src_idx, (src, slabel) in enumerate(zip(sources, source_labels)):
        for d_idx, delay in enumerate(delays):
            node_vals = []
            for i in range(1, num_nodes + 1):
                df_n  = pd.read_csv(f'{exp_path(cs, delay)}/node{i}_stats.csv')
                total = sum(df_n[s].iloc[0] for s in sources)
                node_vals.append(100 * df_n[src].iloc[0] / total if total > 0 else 0)
            pos = src_idx * (n_delays * box_w + group_gap) + d_idx * box_w
            c   = delay_colors[delay]
            ax.boxplot(
                node_vals, positions=[pos], widths=box_w * 0.85,
                patch_artist=True, whis=[0, 100],
                showmeans=True, meanline=True,
                boxprops=dict(facecolor='white', edgecolor=c, linewidth=2),
                medianprops=dict(linewidth=0),
                meanprops=dict(color=c, linewidth=2, linestyle='-'),
                whiskerprops=dict(color=c, linewidth=1.5),
                capprops=dict(color=c, linewidth=1.5),
                flierprops=dict(markeredgecolor=c, marker='o', markersize=4),
            )
    ax.set_xticks(src_group_centers)
    ax.set_xticklabels(source_labels)
    ax.set_title(cache_labels[cs])
    ax.legend(handles=legend_handles, fontsize=7)
    ax.grid(True, axis='y', alpha=0.3)

axes[0].set_ylabel('% of total bytes\n committed for delivery')
axes[1].set_xlabel('source')
fig.tight_layout()
fig.savefig(f'{base_dir}/cv-delay_vs_cachesize_segment_source.pdf', bbox_inches='tight')
plt.show()

# %%
# ── Plot 3: Bar plot — edge-served users by cache size and delay ──────────────
# Y: % of users with edge_frac > threshold
# X: cache size groups; 3 bars per group = delays
threshold = 0.0
bar_w     = 0.22
bar_gap   = 0.15
n_delays  = len(delays)
bar_colors = {d: f'C{i}' for i, d in enumerate(delays)}

fig, ax = plt.subplots(figsize=(6, 3))
for cs_idx, cs in enumerate(cache_sizes):
    for d_idx, delay in enumerate(delays):
        df = pd.read_csv(f'{exp_path(cs, delay)}/output.txt')
        df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
        pct = 100 * (df['edge_frac'] > threshold).sum() / len(df)
        x   = cs_idx * (n_delays * bar_w + bar_gap) + d_idx * bar_w
        ax.bar(x, pct, width=bar_w, color=bar_colors[delay], edgecolor='black',
               linewidth=0.8, label=f'delay={delay}' if cs_idx == 0 else None)

group_centers = [
    cs_idx * (n_delays * bar_w + bar_gap) + (n_delays - 1) * bar_w / 2
    for cs_idx in range(len(cache_sizes))
]
ax.set_xticks(group_centers)
ax.set_xticklabels([f'{cs} GB' for cs in cache_sizes])
ax.set_xlabel('Cache size')
ax.set_ylabel(f'Users with edge \ndelivery > {threshold} (%)')
ax.set_ylim(0, 100)
ax.legend(title='Prefetch delay', fontsize=8)
ax.grid(True, axis='y', alpha=0.3)

fig.tight_layout()
fig.savefig(f'{base_dir}/cv-delay_vs_cachesize_edge_served_users.pdf', bbox_inches='tight')
plt.show()

# %%
