#!/usr/bin/env python3
"""Total distance for route: node1 -> node3 -> node5 -> node2 -> node4."""

import math
import csv
from pathlib import Path

CSV_PATH = Path(__file__).parent / "5nodes.csv"
ORDER = ["node1", "node3", "node5", "node2", "node4"]
ORDER = ["node1", "node2", "node3", "node4", "node5"]
SPEED_M_S = 15  # m/s


def haversine_km(lat1, lon1, lat2, lon2):
    R = 6371  # Earth radius km
    a = math.radians(lat2 - lat1)
    b = math.radians(lon2 - lon1)
    x = math.sin(a / 2) ** 2 + math.cos(math.radians(lat1)) * math.cos(math.radians(lat2)) * math.sin(b / 2) ** 2
    return 2 * R * math.asin(math.sqrt(x))


def main():
    with open(CSV_PATH) as f:
        rows = {r["name"]: (float(r["latitude"]), float(r["longitude"])) for r in csv.DictReader(f)}

    total = 0.0
    for i in range(len(ORDER) - 1):
        a, b = ORDER[i], ORDER[i + 1]
        lat1, lon1 = rows[a]
        lat2, lon2 = rows[b]
        d = haversine_km(lat1, lon1, lat2, lon2)
        total += d
        print(f"  {a} -> {b}: {d:.3f} km")

    total_m = total * 1000
    time_s = total_m / SPEED_M_S
    print(f"\nTotal distance: {total:.3f} km")
    print(f"Time at {SPEED_M_S} m/s: {time_s:.1f} s or {time_s / 60:.1f} min or {time_s / 3600:.2f} h")


if __name__ == "__main__":
    main()
