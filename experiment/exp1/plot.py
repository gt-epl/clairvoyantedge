# %%
import pandas as pd
import matplotlib.pyplot as plt
import numpy as np

plt.rcParams.update({'font.size': 18})

root_dir = '../../results/exp1/'


#%%
nc = [5,10,20]
fig, ax = plt.subplots(figsize=(4,3))
for n in nc:
   yvals = []
   for run in range(1, 31):
      df = pd.read_csv(f'{root_dir}{n}nodes/output.run{run}.txt')
      df['total'] = df['receivedBytesCloud'] + df['receivedBytesEdge']
      edge_delivery_fraction = df['receivedBytesEdge'].sum() / df['total'].sum()
      yvals.append(edge_delivery_fraction)
   xvals = np.arange(len(yvals))
   print(yvals)
   ax.plot(xvals, yvals, label=f'{n} nodes')

xticks = np.arange(0,31,5)
ax.set_xticks(xticks)
ax.set_xticklabels(xticks)
ax.set_xlim(0,30)
ax.legend(nc, title='Number of nodes')

ax.set_ylabel('Edge delivery\n fraction')
ax.set_xlabel('Number of concurrent users')
    

# %%
