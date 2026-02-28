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
