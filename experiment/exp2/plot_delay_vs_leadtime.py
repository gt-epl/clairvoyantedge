# %%
# ── Lead-time comparison: lead_time=100 s vs lead_time=5 s ───────────────────
# Config: num_nodes=10, λ=0.4, 15 m/s, 5 GB cache, LRU
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.patches import Patch

_lt_base_dir      = f'{root_dir}/10nodes'
_lt_delays        = [0.0, 0.5, 0.9, 0.99]
_lt_nodes         = list(range(1, 11))
_lt_lead_times    = [100, 5]
_lt_lead_suffixes = {100: '', 5: '_lead5'}
_lt_lead_labels   = {100: 'lead=100 s', 5: 'lead=5 s'}
_lt_lead_ls       = {100: '-', 5: '--'}
_lt_lt_colors     = {lt: f'C{i}' for i, lt in enumerate(_lt_lead_times)}
_lt_delay_colors  = {d: f'C{i}' for i, d in enumerate(_lt_delays)}
_lt_sources       = ['bytesFromCloud', 'bytesFromPeer', 'bytesFromCache']
_lt_source_labels = ['Cloud', 'Peer', 'Cache']
_lt_group_gap     = 0.5
_lt_box_w         = 0.3

# Figure 1: CDF — 3 subplots, one per delay; colour = lead time
from matplotlib.lines import Line2D

fig, axes = plt.subplots(1, len(_lt_delays), figsize=(14, 4), sharey=True)
for ax, delay in zip(axes, _lt_delays):
    for lt in _lt_lead_times:
        path = f'{_lt_base_dir}/lam0.4_15mps_5GB_lru_delay{delay}{_lt_lead_suffixes[lt]}'
        df = pd.read_csv(f'{path}/output.txt')
        df['edge_frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
        x = np.sort(df['edge_frac'].dropna())
        y = np.arange(1, len(x) + 1) / len(x)
        ax.plot(x, y, color=_lt_lt_colors[lt])
    ax.set_xlim(0, 1)
    ax.set_xticks(np.arange(0, 1.1, 0.2))
    ax.set_xticklabels((100 * np.arange(0, 1.1, 0.2)).astype(int))
    ax.set_xlabel('Edge delivery (%)')
    ax.set_title(f'delay = {delay}')
    ax.grid(True, alpha=0.3)

axes[0].set_ylabel('User CDF')
_lt_knob_handles = [Line2D([0], [0], color=_lt_lt_colors[lt], label=_lt_lead_labels[lt])
                    for lt in _lt_lead_times]
axes[-1].legend(handles=_lt_knob_handles, title='Lead time', fontsize=8)

fig.suptitle('Edge delivery fraction CDF — lead-time comparison: 100 s vs 5 s\n(10 nodes, λ=0.4, 15 m/s, 5 GB LRU)')
fig.tight_layout()
fig.savefig(f'{_lt_base_dir}/lead_time_cdf.png', bbox_inches='tight')
plt.show()

# %%
# ── Lead-time comparison: per-source boxplots ────────────────────────────────
# Config: num_nodes=10, λ=0.4, 15 m/s, 5 GB cache, LRU
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.patches import Patch

_lt_base_dir      = f'{root_dir}/10nodes'
_lt_delays        = [0.0, 0.5, 0.9, 0.99]
_lt_nodes         = list(range(1, 11))
_lt_lead_times    = [100, 5]
_lt_lead_suffixes = {100: '', 5: '_lead5'}
_lt_lead_labels   = {100: 'lead=100 s', 5: 'lead=5 s'}
_lt_lt_colors     = {lt: f'C{i}' for i, lt in enumerate(_lt_lead_times)}
_lt_sources       = ['bytesFromCloud', 'bytesFromPeer', 'bytesFromCache']
_lt_source_labels = ['Cloud', 'Peer', 'Cache']
_lt_group_gap     = 0.5
_lt_box_w         = 0.3

# Figure 2: per-source boxplots (one subplot per source)
n_variants     = len(_lt_lead_times)
legend_handles = [Patch(facecolor='white', edgecolor=_lt_lt_colors[lt], linewidth=2,
                        label=_lt_lead_labels[lt]) for lt in _lt_lead_times]
group_centers  = [
    d_idx * (n_variants * _lt_box_w + _lt_group_gap) + (n_variants - 1) * _lt_box_w / 2
    for d_idx in range(len(_lt_delays))
]

fig, axes = plt.subplots(1, 3, figsize=(14, 4), sharey=True)
for ax, src, slabel in zip(axes, _lt_sources, _lt_source_labels):
    for lt_idx, lt in enumerate(_lt_lead_times):
        for d_idx, delay in enumerate(_lt_delays):
            path = f'{_lt_base_dir}/lam0.4_15mps_5GB_lru_delay{delay}{_lt_lead_suffixes[lt]}'
            node_vals = []
            for i in _lt_nodes:
                df_n = pd.read_csv(f'{path}/node{i}_stats.csv')
                total = sum(df_n[s].iloc[0] for s in _lt_sources)
                node_vals.append(100 * df_n[src].iloc[0] / total if total > 0 else 0)
            pos = d_idx * (n_variants * _lt_box_w + _lt_group_gap) + lt_idx * _lt_box_w
            c = _lt_lt_colors[lt]
            ax.boxplot(
                node_vals, positions=[pos], widths=_lt_box_w * 0.85,
                patch_artist=True,
                boxprops=dict(facecolor='white', edgecolor=c, linewidth=2),
                medianprops=dict(color=c, linewidth=2),
                whiskerprops=dict(color=c, linewidth=1.5),
                capprops=dict(color=c, linewidth=1.5),
                flierprops=dict(markeredgecolor=c, marker='o', markersize=4),
            )
    ax.set_xticks(group_centers)
    ax.set_xticklabels([f'{d}' for d in _lt_delays])
    ax.set_xlabel('Prefetch delay fraction')
    ax.set_ylabel('% of total bytes committed for delivery')
    ax.set_title(slabel)
    ax.legend(handles=legend_handles, fontsize=7)
    ax.grid(True, axis='y', alpha=0.3)

fig.suptitle('Per-node prefetch source as % of total bytes committed for delivery\nlead-time comparison: 100 s vs 5 s  (10 nodes, λ=0.4, 15 m/s, 5 GB LRU)', y=1.02)
fig.tight_layout()
fig.savefig(f'{_lt_base_dir}/lead_time_segment_source.png', bbox_inches='tight')
plt.show()