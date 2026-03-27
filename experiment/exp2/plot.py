# %%
import pandas as pd
import matplotlib.pyplot as plt
import numpy as np



# %%
def plot_cdf(ax, df):
    df['edge_delivery_fraction'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])
    x = np.sort(df['edge_delivery_fraction'].dropna())
    # x = x[x > 0]
    y = np.arange(1, len(x) + 1) / len(x)
    ax.plot(x, y)
    ax.set_xlim(0, 1)
    ax.set_xticks(np.arange(0, 1.1, 0.2))
    ax.set_xticklabels((100*np.arange(0, 1.1, 0.2)).astype(int))
    ax.set_xlabel('Edge delivery Percentage')
    ax.set_ylabel('User CDF')
    ax.grid(True, alpha=0.3)

root_dir = '../../results/exp2'


# %%
df1 = pd.read_csv(f'{root_dir}/5nodes/lam0.2_15mps/output.txt')
df2 = pd.read_csv(f'{root_dir}/10nodes/lam0.2_15mps/output.txt')

fig, ax = plt.subplots(figsize=(6, 4))
plot_cdf(ax, df1)
plot_cdf(ax, df2)
ax.set_title(f'inter-node distance')
ax.legend(['5 nodes', '10 nodes'])
fig.tight_layout()

# %%

fig, ax = plt.subplots(figsize=(5, 4))
df1 = pd.read_csv(f'{root_dir}/10nodes/lam0.2_10mps/output.txt')
df2 = pd.read_csv(f'{root_dir}/10nodes/lam0.2_15mps/output.txt')
df3 = pd.read_csv(f'{root_dir}/10nodes/lam0.2_20mps/output.txt')
plot_cdf(ax, df1)
plot_cdf(ax, df2)
plot_cdf(ax, df3)
ax.set_title(f'speed')
ax.legend(['10m/s', '15m/s', '20m/s'])
fig.tight_layout()
# %%
fig, ax = plt.subplots(figsize=(5, 4))
# df0 = pd.read_csv(f'{root_dir}/10nodes/lam0.04_15mps/output.txt')
df1 = pd.read_csv(f'{root_dir}/10nodes/lam0.1_15mps/output.txt')
df2 = pd.read_csv(f'{root_dir}/10nodes/lam0.2_15mps/output.txt')
df3 = pd.read_csv(f'{root_dir}/10nodes/lam0.4_15mps/output.txt')
# plot_cdf(ax, df0)
plot_cdf(ax, df1)
plot_cdf(ax, df2)
plot_cdf(ax, df3)
ax.set_title(f'user arrival rate')
ax.legend(['0.1', '0.2', '0.4'])
fig.tight_layout()
# %%
len(df0), len(df1), len(df2), len(df3)
# %%

df = pd.read_csv('../../data/nodes/polygon/old/10nodes.csv')
df
import haversine
x1,y1 = df.iloc[0]['longitude'], df.iloc[0]['latitude']
x2,y2 = df.iloc[1]['longitude'], df.iloc[1]['latitude']
haversine.haversine((x1,y1), (x2,y2))
# %%
sizes = [1, 10, 40, 60, 80] # GB
yvals = []
for size in sizes:
    df = pd.read_csv(f'{root_dir}/10nodes/lam0.2_15mps_{size}GB_lru/output.txt')
    yval = df['receivedBytesEdge'].sum() / (df['receivedBytesCloud'].sum() + df['receivedBytesEdge'].sum())
    yvals.append(yval)

fig,ax = plt.subplots(figsize=(5, 4))
ax.set_xticks(range(len(yvals)))
ax.set_xticklabels([f'{size}GB' for size in sizes])
ax.set_title('Cumulative edge delivery fraction across cache sizes')
ax.plot(range(len(yvals)), yvals)
ax.set_ylim(0,1)
ax.set_yticks(np.arange(0, 1.1, 0.2))
ax.set_yticklabels((100*np.arange(0, 1.1, 0.2)).astype(int))
ax.set_xlabel('Cache size (GB)')
ax.set_ylabel('Edge delivery fraction (%)')
ax.grid(True, alpha=0.3)
fig.tight_layout()


# %%
sizes = [1,10,40,60,80] # GB
cloud = []
peer = []
cache = []
for size in sizes:
    bytes_from_cloud = []
    bytes_from_peer = []
    bytes_from_cache = []
    for i in range(1,11):
        df = pd.read_csv(f'{root_dir}/10nodes/lam0.2_15mps_{size}GB_lru/node{i}_stats.csv')
        bytes_from_cloud.append(df['bytesFromCloud'].sum())
        bytes_from_peer.append(df['bytesFromPeer'].sum())
        bytes_from_cache.append(df['bytesFromCache'].sum())
    cloud.append(bytes_from_cloud)
    peer.append(bytes_from_peer)
    cache.append(bytes_from_cache)

cloud = np.array(cloud)
peer = np.array(peer)
cache = np.array(cache)

fig,ax = plt.subplots(figsize=(5, 4))
xvals = np.arange(len(sizes))
ax.bar(xvals, cloud.mean(axis=1), yerr=np.std(cloud, axis=1), label='cloud', width=0.2)
ax.bar(xvals + 0.2, peer.mean(axis=1), yerr=np.std(peer, axis=1), label='peer', width=0.2)
ax.bar(xvals + 0.4, cache.mean(axis=1), yerr=np.std(cache, axis=1), label='cache', width=0.2)
ax.legend()
ax.set_xticks(xvals + 0.2)
ax.set_xticklabels([f'{size}GB' for size in sizes])
ax.set_title('Prefetch Bytes from cloud, peer, and cache')
ax.set_xlabel('Cache size (GB)')
ax.set_ylabel('Bytes')
fig.tight_layout()
# %%
types = ['lru', 'lfu', 'pop']
cloud = []
peer = []
cache = []
for t in types:
    bytes_from_cloud = []
    bytes_from_peer = []
    bytes_from_cache = []
    for i in range(1,11):
        df = pd.read_csv(f'{root_dir}/10nodes/lam0.2_15mps_10GB_{t}/node{i}_stats.csv')
        bytes_from_cloud.append(df['bytesFromCloud'].sum())
        bytes_from_peer.append(df['bytesFromPeer'].sum())
        bytes_from_cache.append(df['bytesFromCache'].sum())
    cloud.append(bytes_from_cloud)
    peer.append(bytes_from_peer)
    cache.append(bytes_from_cache)

cloud = np.array(cloud)
peer = np.array(peer)
cache = np.array(cache)

all_sum = np.vstack([cloud.sum(axis=1), peer.sum(axis=1), cache.sum(axis=1)])
normalized_sum = 100*(all_sum/np.sum(all_sum, axis=0))

lru = normalized_sum[:,0]
lfu = normalized_sum[:,1]
pop = normalized_sum[:,2]

fig,axs = plt.subplots(1,2, figsize=(10, 4))
ax = axs[0]
# x positions: 0=cloud, 1=peer, 2=cache
xvals = np.arange(3)
ax.bar(xvals, lru, width=0.2, color='C0', label='lru')
ax.bar(xvals + 0.2, lfu, width=0.2, color='C1', label='lfu')
ax.bar(xvals + 0.4, pop, width=0.2, color='C2', label='pop')

ax.set_title('Prefetch Bytes from cloud, peer, and cache')
ax.set_xlabel('Segment source')
ax.set_ylabel('Bytes (%)')

ax.set_xticks(xvals + 0.2)
ax.set_xticklabels(['cloud', 'peer', 'cache'])
ax.legend()

ax = axs[1]
yvals = []
for type in types:
    df = pd.read_csv(f'{root_dir}/10nodes/lam0.2_15mps_5GB_{type}/output.txt')
    yval = df['receivedBytesEdge'].sum() / (df['receivedBytesCloud'].sum() + df['receivedBytesEdge'].sum())
    yvals.append(yval)

yvals = np.array(yvals)
xvals = np.arange(len(yvals))
min_yval = yvals.min()
normalized_yvals = 100*(yvals/min_yval-1)

ax.bar(xvals, normalized_yvals, color=['C0', 'C1', 'C2'])
ax.set_xticks(range(len(yvals)))
ax.set_xticklabels(types)
ax.set_title('Normalized edge delivery fraction across cache types')

ax.set_ylabel('Normalized edge deliver fraction (%)')

fig.tight_layout()
fig.subplots_adjust(top=0.88)
# %%
cache_sizes = [5, 10]
delays = [0.0, 0.5, 0.9, 0.99]

fig, axes = plt.subplots(1, 2, figsize=(10, 4), sharey=True)

for ax, cache_size in zip(axes, cache_sizes):
    yvals = []
    for delay in delays:
        df = pd.read_csv(f'{root_dir}/10nodes/lam0.4_15mps_{cache_size}GB_lru_delay{delay}/output.txt')
        yval = len(df[df['receivedBytesEdge'] > 0]) / len(df)
        print(len(df[df['receivedBytesEdge'] > 0]), len(df))
        df['frac'] = df['receivedBytesEdge'] / (df['receivedBytesCloud'] + df['receivedBytesEdge'])

        plot_cdf(ax, df)
        print(df['receivedBytesEdge'].values)

        yvals.append(df['frac'].values)

    ax.legend(delays)
    ax.set_title(f'{cache_size} GB cache')

fig.suptitle('Edge delivery fraction by delay\n(λ=0.4, 15 m/s, LRU)', y=1.02)
fig.tight_layout()
fig.savefig(f'{root_dir}/10nodes/edge_delivery_fraction_by_delay.png', bbox_inches='tight')

    
# %%
delays = [0.0, 0.5, 1.0]
linestyles = ['-', '--', '-.', ':']
fig,ax = plt.subplots(figsize=(5, 4))
for delay_idx,delay in enumerate(delays):
    total_df = pd.DataFrame()
    total_df2 = pd.DataFrame()
    for i in range(1,11):
        df = pd.read_csv(f'{root_dir}/10nodes/lam0.4_15mps_5GB_lru_delay{delay}/node{i}_stats.csv.size')
        df2 = pd.read_csv(f'{root_dir}/10nodes/lam0.4_15mps_5GB_lru_delay{delay}/node{i}_stats.csv')
        if len(total_df) == 0:
            total_df = df
            total_df2 = df2
        else:
            total_df['sizeLogs'] += df['sizeLogs']
            total_df['pendingPrefetchSizeLogs'] += df['pendingPrefetchSizeLogs']
            total_df['prefetchSkippedFullBackhaulLogs'] += df['prefetchSkippedFullBackhaulLogs']
            total_df['prefetchSkippedFullCacheLogs'] += df['prefetchSkippedFullCacheLogs']

            total_df2['bytesFromCache'] += df2['bytesFromCache']

    print(delay_idx)
    # ax.plot(total_df['sizeLogs'], color=f'C0', linestyle=linestyles[delay_idx])
    # ax.plot(total_df['pendingPrefetchSizeLogs'], linestyle=linestyles[delay_idx], color='C1')
    # ax.plot(total_df['prefetchSkippedLogs'], linestyle=linestyles[delay_idx], color='C2')
    print(total_df['prefetchSkippedFullBackhaulLogs'].sum(), total_df['prefetchSkippedFullCacheLogs'].sum())
    alltotal = total_df['prefetchSkippedFullBackhaulLogs'].sum() + total_df['prefetchSkippedFullCacheLogs'].sum()
    print(alltotal)
    total_df['total'] = total_df['sizeLogs'] + total_df['pendingPrefetchSizeLogs']

    print('hi',total_df2['bytesFromCache'].sum())
    # ax.plot(total_df['total'], color='C2', linestyle=linestyles[delay_idx])

# %%
delays = [0.0, 0.5, 0.75, 0.8, 0.9, 1.0]
cache_sizes = [5]

data = {}  # delay -> {'useful': [], 'useless': [], 'total': []}
for delay in delays:
    for cache_size in cache_sizes:
        df = pd.read_csv(f'{root_dir}/10nodes/lam0.4_15mps_{cache_size}GB_lru_delay{delay}/output.txt.utility')
        per_client = df.groupby('client')[['usefulSegCount', 'uselessSegCount']].sum()
        per_client['total'] = per_client['usefulSegCount'] + per_client['uselessSegCount']
        data[delay] = {
            'used':  per_client['usefulSegCount'].values,
            'unused': per_client['uselessSegCount'].values,
            'total':   per_client['total'].values,
        }

metrics = ['used', 'unused', 'total']
fig, axes = plt.subplots(1, 3, figsize=(12, 4), sharey=False)
for ax, metric in zip(axes, metrics):
    boxes = [data[d][metric] for d in delays]
    bp = ax.boxplot(boxes, labels=[f'delay={d}' for d in delays])
    ax.set_title(metric)
    ax.set_ylabel('Segment count')
    ax.grid(True, alpha=0.3)

fig.suptitle('Per-client segment counts by delay (5 GB cache, λ=0.4)')
fig.tight_layout()
fig.savefig(f'{root_dir}/10nodes/segment_count_by_delay.png')
plt.show()

# %%
# %%
delays = [0.0, 0.5, 0.9, 0.99]
nodes = list(range(1, 11))
cache_sizes = [5, 10]
sources = ['bytesFromCloud', 'bytesFromPeer', 'bytesFromCache']
source_labels = ['Cloud', 'Peer', 'Cache']
colors = ['C0', 'C1', 'C2']

n_sources = len(sources)
n_delays  = len(delays)
group_width = 0.8
box_width   = group_width / n_sources

fig, axes = plt.subplots(1, 2, figsize=(16, 5), sharey=True)

for ax, cache_size in zip(axes, cache_sizes):
    # Collect per-node percentages: data[source][delay] = array of 10 node percentages
    data = {src: {d: [] for d in delays} for src in sources}

    for delay in delays:
        node_arrays = {src: [] for src in sources}
        for i in nodes:
            df = pd.read_csv(f'{root_dir}/10nodes/lam0.4_15mps_{cache_size}GB_lru_delay{delay}/node{i}_stats.csv')
            total = sum(df[src].iloc[0] for src in sources)
            for src in sources:
                node_arrays[src].append(100 * df[src].iloc[0] / total)
        for src in sources:
            data[src][delay] = np.array(node_arrays[src])

    for src_idx, (src, label, color) in enumerate(zip(sources, source_labels, colors)):
        positions = np.arange(n_delays) * (group_width + 0.4) + src_idx * box_width
        boxes = [data[src][d] for d in delays]

        bp = ax.boxplot(boxes, positions=positions, widths=box_width * 0.85,
                        patch_artist=True, zorder=2,
                        boxprops=dict(facecolor=color, alpha=0.4),
                        medianprops=dict(color='black', linewidth=2),
                        whiskerprops=dict(linewidth=1.5),
                        capprops=dict(linewidth=1.5))
        bp['boxes'][0].set_label(label)

    group_centers = np.arange(n_delays) * (group_width + 0.4) + (group_width - box_width) / 2
    ax.set_xticks(group_centers)
    ax.set_xticklabels([f'{d}s' for d in delays])
    ax.set_xlabel('Prefetch delay')
    ax.set_ylabel('Segment source (%)')
    ax.set_title(f'{cache_size} GB cache\n(λ=0.4, 15 m/s, LRU)')
    ax.legend()
    ax.grid(True, axis='y', alpha=0.3)

fig.suptitle('Per-node segment source by delay', y=1.02)
fig.tight_layout()
fig.savefig(f'{root_dir}/10nodes/segment_source_by_delay.png', bbox_inches='tight')
plt.show()



# %%
