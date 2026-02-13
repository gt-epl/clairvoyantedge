#!/usr/bin/env python3
"""Generate user routes traversing nodes in random order."""

import argparse
import csv
import itertools
import math
from pathlib import Path

SPEED_M_S = 15
START_TIME = 400


def haversine_m(lat1, lon1, lat2, lon2):
    R = 6371000  # Earth radius in m
    a = math.radians(lat2 - lat1)
    b = math.radians(lon2 - lon1)
    x = math.sin(a / 2) ** 2 + math.cos(math.radians(lat1)) * math.cos(math.radians(lat2)) * math.sin(b / 2) ** 2
    return 2 * R * math.asin(math.sqrt(x))


def gen_route(nodes_path: Path, out_path: Path, speed: float = SPEED_M_S, start_time: int = START_TIME, perm_index: int = 0):
    with open(nodes_path) as f:
        rows = list(csv.DictReader(f))
    nodes = [(float(r["latitude"]), float(r["longitude"])) for r in rows]
    n = len(nodes)
    total_perms = math.factorial(n)
    idx = perm_index % total_perms if total_perms else 0
    order = list(next(itertools.islice(itertools.permutations(range(n)), idx, idx + 1)))

    points = []
    t = start_time
    for i in range(len(order) - 1):
        lat1, lon1 = nodes[order[i]]
        lat2, lon2 = nodes[order[i + 1]]
        dist_m = haversine_m(lat1, lon1, lat2, lon2)
        n = max(1, math.ceil(dist_m / speed))
        skip_first = i > 0
        for step in range(0 if not skip_first else 1, n + 1):
            f = min(1.0, step * speed / dist_m)
            lat = lat1 + f * (lat2 - lat1)
            lon = lon1 + f * (lon2 - lon1)
            points.append((lat, lon, t, speed))
            t += 1

    out_path.parent.mkdir(parents=True, exist_ok=True)
    with open(out_path, "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["latitude", "longitude", "time", "velocity"])
        w.writerows(points)


def main():
    p = argparse.ArgumentParser()
    p.add_argument("nodes", type=Path, default=Path(__file__).parent.parent.parent / "nodes" / "polygon" / "5nodes.csv", nargs="?")
    p.add_argument("-n", "--num", type=int, default=1, help="Number of routes")
    p.add_argument("-o", "--out", type=Path, default=Path(__file__).parent, help="Output dir")
    p.add_argument("-s", "--speed", type=float, default=SPEED_M_S)
    args = p.parse_args()

    with open(args.nodes) as f:
        n = sum(1 for _ in csv.DictReader(f))
    max_routes = math.factorial(n)
    num_routes = min(args.num, max_routes)

    for i in range(num_routes):
        out_path = args.out / f"user{i}.csv"
        gen_route(args.nodes, out_path, speed=args.speed, perm_index=i)
        print(out_path)


if __name__ == "__main__":
    main()
