import pandas as pd
import os

files = os.listdir(".")
print('name,count,total size (MB),mean size (MB),std size (MB)')
for file in files:
    if file.endswith(".csv"):
        df = pd.read_csv(file)
        df['size'] = df['size']/1e6 # convert to MB
        print(f"{file},%d,%0.2f,%0.2f,%0.2f" % (len(df), df['size'].sum(), df['size'].mean(), df['size'].std()))