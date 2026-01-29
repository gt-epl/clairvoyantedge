#!/usr/bin/env python3
"""
Load node location data into Redis for geo queries.

Usage:
    python load_node_info.py --csv <path_to_nodes.csv> [--redis-host <host>]

Example:
    python load_node_info.py --csv ../../data/nodes/line/20nodes.csv
"""

import argparse
import csv
import redis


def main():
    parser = argparse.ArgumentParser(description="Load node location data into Redis")
    parser.add_argument("--csv", required=True, help="Path to nodes CSV file (columns: name, address, model, latitude, longitude)")
    parser.add_argument("--redis-host", default="localhost", help="Redis host (default: localhost)")
    parser.add_argument("--redis-port", type=int, default=6379, help="Redis port (default: 6379)")
    args = parser.parse_args()

    # Read nodes from CSV
    with open(args.csv, "r") as f:
        reader = csv.DictReader(f)
        nodes = [(row["name"], float(row["longitude"]), float(row["latitude"])) for row in reader]

    if not nodes:
        print(f"No nodes found in {args.csv}")
        return 1

    # Connect to Redis
    r = redis.Redis(host=args.redis_host, port=args.redis_port, decode_responses=True)
    r.ping()

    # Clear existing geo data
    r.delete("nodes")

    # Add nodes using GEOADD (longitude, latitude, member)
    for name, lon, lat in nodes:
        r.geoadd("nodes", (lon, lat, name))

    print(f"Loaded {len(nodes)} nodes into Redis geo index 'nodes'")
    return 0


if __name__ == "__main__":
    exit(main())
