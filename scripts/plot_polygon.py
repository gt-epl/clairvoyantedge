#!/usr/bin/env python3
"""Plot 5-node and 10-node polygon topologies side by side."""

from itertools import combinations
from pathlib import Path

import matplotlib.patches as mpatches
import matplotlib.pyplot as plt
import numpy as np
import pandas as pd


def haversine_m(lat1, lon1, lat2, lon2):
    """Return distance in metres between two lat/lon points."""
    R = 6_371_000
    phi1, phi2 = np.radians(lat1), np.radians(lat2)
    dphi = np.radians(lat2 - lat1)
    dlam = np.radians(lon2 - lon1)
    a = np.sin(dphi / 2) ** 2 + np.cos(phi1) * np.cos(phi2) * np.sin(dlam / 2) ** 2
    return 2 * R * np.arcsin(np.sqrt(a))

plt.rcParams.update({"font.size": 18, "font.family": "Linux Libertine"})

SCRIPT_DIR = Path(__file__).parent
DATA_DIR = SCRIPT_DIR.parent / "data" / "nodes" / "polygon"

DATASETS = [
    (DATA_DIR / "5nodes" / "5nodes.csv", "5-Node Polygon"),
    (DATA_DIR / "10nodes" / "10nodes.csv", "10-Node Polygon"),
]


def plot_topology(ax, csv_path, title):
    df = pd.read_csv(csv_path)
    lons, lats = df["longitude"].values, df["latitude"].values

    # Close the polygon
    lons_closed = np.append(lons, lons[0])
    lats_closed = np.append(lats, lats[0])
    ax.plot(lons_closed, lats_closed, color="#3498db", lw=1.5, alpha=0.7, zorder=2)

    ax.scatter(lons, lats, s=120, zorder=4, color="#e74c3c", edgecolors="white", lw=1)

    for _, row in df.iterrows():
        ax.annotate(
            row["name"],
            (row["longitude"], row["latitude"]),
            xytext=(5, 5),
            textcoords="offset points",
            fontsize=18,
        )

    mean_lat = np.mean(lats)
    cos_lat = np.cos(np.radians(mean_lat))

    # Enclosing circle: centroid + max distance from centroid to any node
    cx, cy = np.mean(lons), np.mean(lats)
    radius_m = max(haversine_m(cy, cx, lats[i], lons[i]) for i in range(len(df)))

    # Convert radius to degrees for each axis (lon degrees are shorter)
    radius_lat_deg = radius_m / 111_320
    radius_lon_deg = radius_m / (111_320 * cos_lat)

    circle = mpatches.Ellipse(
        (cx, cy),
        width=2 * radius_lon_deg,
        height=2 * radius_lat_deg,
        linewidth=1.5,
        edgecolor="#95a5a6",
        facecolor="none",
        linestyle="--",
        zorder=1,
    )
    ax.add_patch(circle)

    # Diameter line through center (horizontal in geographic space)
    diam_m = 2 * radius_m
    label = f"d = {diam_m:.0f} m" if diam_m < 1000 else f"d = {diam_m / 1000:.2f} km"
    ax.annotate(
        "",
        xy=(cx + radius_lon_deg, cy),
        xytext=(cx - radius_lon_deg, cy),
        arrowprops=dict(arrowstyle="<->", color="#2c3e50", lw=1.5),
        zorder=5,
    )
    ax.annotate(
        label,
        (cx, cy),
        xytext=(0, 6),
        textcoords="offset points",
        fontsize=18,
        color="#2c3e50",
        fontweight="bold",
        ha="center",
        bbox=dict(boxstyle="round,pad=0.2", fc="white", alpha=0.8, ec="none"),
        zorder=6,
    )

    ax.set_title(title)
    ax.set_xlabel("Longitude")
    ax.set_ylabel("Latitude")
    ax.grid(alpha=0.4)

    ax.set_aspect(1 / cos_lat, adjustable="datalim")


fig, axes = plt.subplots(1, 2, figsize=(14, 6))
fig.suptitle("Polygon Topologies", fontsize=18, fontweight="bold")

for ax, (path, title) in zip(axes, DATASETS):
    plot_topology(ax, path, title)

plt.tight_layout()
plt.savefig(SCRIPT_DIR / "polygon_topology.pdf", dpi=150, bbox_inches="tight")
plt.show()
