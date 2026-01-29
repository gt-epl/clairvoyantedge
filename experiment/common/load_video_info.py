#!/usr/bin/env python3
"""
Load video segment metadata into Redis.

Usage:
    python load_redis.py --csv <path> --video-id <id> [--num-videos <n>] [--redis-host <host>]

Example:
    python load_redis.py --csv ../../data/video/bbb.csv --video-id video --num-videos 3
    # Creates: video0, video1, video2
"""

import argparse
import csv
import redis


def main():
    parser = argparse.ArgumentParser(description="Load video segment metadata into Redis")
    parser.add_argument("--csv", required=True, help="Path to CSV file with columns: id, size")
    parser.add_argument("--video-id", required=True, help="Base video ID (will append 0,1,2... for multiple)")
    parser.add_argument("--num-videos", type=int, default=1, help="Number of video copies to create (default: 1)")
    parser.add_argument("--redis-host", default="localhost", help="Redis host (default: localhost)")
    parser.add_argument("--redis-port", type=int, default=6379, help="Redis port (default: 6379)")
    args = parser.parse_args()

    # Read segments from CSV
    with open(args.csv, "r") as f:
        reader = csv.DictReader(f)
        segments = [(row["id"], row["size"], row.get("popularity_score", "1.0")) for row in reader]

    if not segments:
        print(f"No segments found in {args.csv}")
        return 1

    # Connect to Redis
    r = redis.Redis(host=args.redis_host, port=args.redis_port, decode_responses=True)
    r.ping()

    # Load each video
    for i in range(args.num_videos):
        video_id = f"{args.video_id}{i}"
        r.delete(video_id)

        segment_names = []
        for seg_id, size, popularity in segments:
            segment_name = f"{video_id}_{seg_id}"
            segment_names.append(segment_name)
            r.delete(segment_name)
            r.hset(segment_name, mapping={"popularity_score": popularity, "size": size})

        r.rpush(video_id, *segment_names)
        print(f"Loaded {len(segments)} segments for '{video_id}'")

    return 0


if __name__ == "__main__":
    exit(main())
