# %%
# ── Cache size sensitivity plots ──────────────────────────────────────────────
# Config: num_nodes=10, lambda=0.2, speed=15 m/s, cache_type=lru
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
import matplotlib as mpl

mpl.rcParams['font.family'] = 'Linux Libertine'
mpl.rcParams['font.size'] = 20

root_dir = '../../results/exp2/'
base_dir = f'{root_dir}/10nodes'
sizes    = [1, 5, 10, 40, 60, 80]  # GB
nodes    = list(range(1, 11))

def path_for_size(size):
    return f'{base_dir}/lam0.2_15mps_{size}GB_lru_delay0.5'

# %%
# ── Figure 1: Edge delivery fraction vs cache size (line plot) ───────────────
fig, ax = plt.subplots(figsize=(6, 4))

yvals = []
for size in sizes:
    df = pd.read_csv(f'{path_for_size(size)}/output.txt')
    yval = df['receivedBytesEdge'].sum() / (df['receivedBytesCloud'].sum() + df['receivedBytesEdge'].sum())
    yvals.append(yval)

ax.plot(range(len(sizes)), yvals, marker='o', color='C0')
ax.set_xticks(range(len(sizes)))
ax.set_xticklabels([f'{s}GB' for s in sizes])
ax.set_ylim(0, 1)
ax.set_yticks(np.arange(0, 1.1, 0.2))
ax.set_yticklabels((100 * np.arange(0, 1.1, 0.2)).astype(int))
ax.set_xlabel('Cache size (GB)')
ax.set_ylabel('Cumulative Edge \n delivery fraction (%)')

ax.grid(True, alpha=0.3)
fig.tight_layout()
fig.savefig(f'{base_dir}/cv-cache_size_delivery_fraction.pdf', bbox_inches='tight')
plt.show()

# %%
# ── Figure 2: Per-source bytes grouped by cache size (grouped bar chart) ─────
sources       = ['bytesFromCloud', 'bytesFromPeer', 'bytesFromCache']
source_labels = ['Cloud', 'Peer', 'Local Cache']
source_colors = {s: f'C{i}' for i, s in enumerate(sources)}

cloud_vals = []
peer_vals  = []
cache_vals = []

for size in sizes:
    node_cloud, node_peer, node_cache = [], [], []
    for i in nodes:
        df_n = pd.read_csv(f'{path_for_size(size)}/node{i}_stats.csv')
        node_cloud.append(df_n['bytesFromCloud'].sum())
        node_peer.append(df_n['bytesFromPeer'].sum())
        node_cache.append(df_n['bytesFromCache'].sum())
    cloud_vals.append(node_cloud)
    peer_vals.append(node_peer)
    cache_vals.append(node_cache)

cloud_arr = np.array(cloud_vals)
peer_arr  = np.array(peer_vals)
cache_arr = np.array(cache_vals)

fig, ax = plt.subplots(figsize=(6, 4))
xvals = np.arange(len(sizes))
ax.bar(xvals,       cloud_arr.mean(axis=1), yerr=np.std(cloud_arr, axis=1), label='Cloud',       color='C0', width=0.25)
ax.bar(xvals + 0.25, peer_arr.mean(axis=1), yerr=np.std(peer_arr,  axis=1), label='Peer',        color='C1', width=0.25)
ax.bar(xvals + 0.50, cache_arr.mean(axis=1), yerr=np.std(cache_arr, axis=1), label='Local Cache', color='C2', width=0.25)
ax.set_xticks(xvals + 0.25)
ax.set_xticklabels([f'{s}GB' for s in sizes])
ax.set_xlabel('Cache size (GB)')
ax.set_ylabel('Bytes')
ax.legend(loc='upper right')
ax.grid(True, axis='y', alpha=0.3)
fig.tight_layout()
fig.savefig(f'{base_dir}/cv-cache_size_source_distribution.pdf', bbox_inches='tight')
plt.show()

# %%
# ── % differences normalised to 1 GB baseline ────────────────────────────────
total_arr   = cloud_arr.sum(axis=1) + peer_arr.sum(axis=1) + cache_arr.sum(axis=1)
cloud_frac  = cloud_arr.sum(axis=1) / total_arr
peer_frac   = peer_arr.sum(axis=1)  / total_arr
cache_frac  = cache_arr.sum(axis=1) / total_arr

base_cloud  = cloud_frac[0]
base_peer   = peer_frac[0]
base_cache  = cache_frac[0]

print(f"{'Size':>6}  {'Cloud %':>10}  {'Cloud Δ vs 1GB':>16}  {'Peer %':>8}  {'Peer Δ vs 1GB':>15}  {'Cache %':>9}  {'Cache Δ vs 1GB':>16}")
print("-" * 100)
for i, size in enumerate(sizes):
    cloud_pct = 100 * cloud_frac[i]
    peer_pct  = 100 * peer_frac[i]
    cache_pct = 100 * cache_frac[i]
    cloud_delta = 100 * (cloud_frac[i] / base_cloud - 1)
    peer_delta  = 100 * (peer_frac[i]  / base_peer  - 1) if base_peer  > 0 else float('nan')
    cache_delta = 100 * (cache_frac[i] / base_cache - 1) if base_cache > 0 else float('nan')
    print(f"{size:>4}GB  {cloud_pct:>9.2f}%  {cloud_delta:>+15.2f}%  {peer_pct:>7.2f}%  {peer_delta:>+14.2f}%  {cache_pct:>8.2f}%  {cache_delta:>+15.2f}%")

# %%
