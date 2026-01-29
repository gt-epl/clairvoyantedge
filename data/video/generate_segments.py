import pandas as pd

'''
This script simply doubles the number of segments for the given video while preserving the total size.

Rationale: Playback in simulation is done 1 segment per unit time. 
Increasing segments gives a longer playback time useful for benchmark 1.
In Benchmark 1, additional concurrent users can use edge nodes later in the route 
to continue downloading segments because playback isn't done.
'''

df = pd.read_csv('data/video/bbb.csv')
df = df.iloc[1:]  # skip init row
n = len(df)*2
# double the number of segments
sizes = (df['size'].tolist() * (n // len(df) + 1))[:n]
base = 'BigBuckBunny/1sec/bunny_4726737bps/BigBuckBunny_1s{}.m4s'
df_out = pd.DataFrame({'id': [base.format(i) for i in range(1, n+1)], 'size': sizes})
df_out['size'] = df_out['size'] / 2  # preserve total size
df_out.to_csv('data/video/bbb.csv', index=False)
