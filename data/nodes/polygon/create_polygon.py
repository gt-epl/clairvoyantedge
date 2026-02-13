#!/usr/bin/env python3
"""
Generate CSV of edge nodes placed at the n vertices of a regular polygon
of constant area 68 km², with the first vertex at (43.762768, 7.478878).
"""

import math
import csv
import argparse
import os

# Polygon area in km^2
AREA_KM2 = 40.0

# First vertex (WGS84)
ORIGIN_LAT = 43.762768
ORIGIN_LON = 7.478878


def circumradius_km(n: int) -> float:
    """Circumradius R of a regular n-gon with given area (km)."""
    return math.sqrt(2 * AREA_KM2 / (n * math.sin(2 * math.pi / n)))


def vertex_coordinates(n: int) -> list[tuple[float, float]]:
    """
    Return n (lat, lon) pairs for vertices of a regular polygon of area AREA_KM2,
    with vertex 0 at (ORIGIN_LAT, ORIGIN_LON) (placed east of center).
    """
    R_km = circumradius_km(n)
    lat_c = ORIGIN_LAT
    # At origin latitude: km per degree
    km_per_deg_lat = 111.32
    lat_rad = math.radians(lat_c)
    km_per_deg_lon = 111.32 * math.cos(lat_rad)
    # Center is R km west of vertex 0 (vertex 0 at angle 0 = east)
    lon_c = ORIGIN_LON - R_km / km_per_deg_lon

    coords = []
    for i in range(n):
        theta = i * 2 * math.pi / n  # 0 = east, counterclockwise
        x_km = R_km * math.cos(theta)   # east
        y_km = R_km * math.sin(theta)   # north
        lon = lon_c + x_km / km_per_deg_lon
        lat = lat_c + y_km / km_per_deg_lat
        coords.append((lat, lon))
    return coords


def main():
    parser = argparse.ArgumentParser(description="Create polygon node CSV")
    parser.add_argument("n", type=int, help="Number of vertices (nodes)")
    parser.add_argument(
        "-o", "--outdir",
        default=os.path.dirname(os.path.abspath(__file__)),
        help="Output directory (default: script directory)",
    )
    args = parser.parse_args()
    n = args.n
    if n < 3:
        raise SystemExit("n must be >= 3")

    coords = vertex_coordinates(n)
    outpath = os.path.join(args.outdir, f"{n}nodes.csv")

    with open(outpath, "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["name", "address", "model", "latitude", "longitude"])
        for i, (lat, lon) in enumerate(coords, start=1):
            name = f"node{i}"
            ip_octet = 11 + i  # 192.168.10.12, 192.168.10.13, ...
            address = f"192.168.10.{ip_octet}:50056"
            model = "model1.csv" if i % 2 == 1 else "model2.csv"
            w.writerow([name, address, model, f"{lat:.6f}", f"{lon:.6f}"])

    print(f"Wrote {len(coords)} nodes to {outpath}")


if __name__ == "__main__":
    main()
