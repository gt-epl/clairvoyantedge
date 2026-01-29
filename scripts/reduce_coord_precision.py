#!/usr/bin/env python3
import pandas as pd
import sys

df = pd.read_csv(sys.argv[1])
df['latitude'] = df['latitude'].apply(lambda x: f"{float(x):.6f}")
df['longitude'] = df['longitude'].apply(lambda x: f"{float(x):.6f}")
df.to_csv(sys.argv[1], index=False)
