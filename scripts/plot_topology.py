#!/usr/bin/env python3
"""Plot edge nodes and optional routes from CSV (latitude, longitude)."""

import argparse
import sys
from pathlib import Path

import matplotlib.pyplot as plt
import numpy as np
import pandas as pd

MARKERS = ['o', 's', '^', 'v', 'D', 'P', '*', 'X']
COLORS = ['#e74c3c', '#3498db', '#2ecc71', '#9b59b6', '#f39c12', '#1abc9c', '#e67e22', '#34495e']


def load(path):
    df = pd.read_csv(path)
    if 'latitude' not in df.columns or 'longitude' not in df.columns:
        print(f"Error: {path} needs latitude, longitude", file=sys.stderr)
        sys.exit(1)
    return df


def plot(nodes, routes=None, out=None):
    fig, ax = plt.subplots(figsize=(10, 6))
    routes = routes or []
    all_xy = []

    for p in routes:
        df = load(p)
        all_xy.extend(zip(df['longitude'], df['latitude']))
        ax.plot(df['longitude'], df['latitude'], color='#3498db', lw=1.5, alpha=0.7, label=p.name, zorder=2)
        for i in range(0, len(df) - 1, 100):
            if i + 1 < len(df):
                dx = df['longitude'].iloc[i + 1] - df['longitude'].iloc[i]
                dy = df['latitude'].iloc[i + 1] - df['latitude'].iloc[i]
                m = np.hypot(dx, dy)
                if m > 0:
                    s = 0.003
                    ax.annotate('', xy=(df['longitude'].iloc[i] + dx/m*s, df['latitude'].iloc[i] + dy/m*s),
                                xytext=(df['longitude'].iloc[i], df['latitude'].iloc[i]),
                                arrowprops=dict(arrowstyle='->', color='#2980b9', lw=1.5), zorder=3)
        ax.scatter(df['longitude'].iloc[0], df['latitude'].iloc[0], c='#27ae60', s=100, marker='^', zorder=5)
        ax.scatter(df['longitude'].iloc[-1], df['latitude'].iloc[-1], c='#e74c3c', s=100, marker='s', zorder=5)

    for i, p in enumerate(nodes):
        df = load(p)
        all_xy.extend(zip(df['longitude'], df['latitude']))
        ax.scatter(df['longitude'], df['latitude'], facecolors='none', edgecolors=COLORS[i % len(COLORS)],
                  s=150, marker=MARKERS[i % len(MARKERS)], lw=2, label=p.stem, zorder=4)
        for j, row in df.iterrows():
            ax.annotate(row.get('name', f'N{j}'), (row['longitude'], row['latitude']),
                       xytext=(4, 4), textcoords='offset points', fontsize=8, zorder=6)

    ax.set_xlabel('Longitude')
    ax.set_ylabel('Latitude')
    ax.legend()
    ax.grid(alpha=0.5)
    if all_xy:
        lons, lats = zip(*all_xy)
        xr, yr = max(lons) - min(lons), max(lats) - min(lats)
        if yr > 1e-6 and xr / yr < 1000:
            ax.set_aspect(1 / np.cos(np.radians(np.mean(lats))), adjustable='box')
    plt.tight_layout()
    if out:
        plt.savefig(out, dpi=150, bbox_inches='tight')
    else:
        plt.show()


if __name__ == '__main__':
    p = argparse.ArgumentParser(description='Plot node/route CSVs')
    p.add_argument('-n', '--nodes', nargs='+', type=Path, help='Node CSV(s)')
    p.add_argument('-r', '--route', type=Path, action='append', default=[], help='Route CSV(s)')
    p.add_argument('-o', '--output', help='Save to file')
    args = p.parse_args()
    nodes = [n.resolve() if not n.is_absolute() else n for n in args.nodes]
    routes = [r.resolve() if not r.is_absolute() else r for r in args.route]
    plot(nodes, routes if routes else None, args.output)
