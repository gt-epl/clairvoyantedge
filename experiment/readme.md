
# Experiments




## Common setup for all experiments

1. Copy experiment config files (experiment directory) to all nodes.
2. Build the binaries by running `make`. This should build `clientrunner`,`edge` and `cloud`
3. Copy `clientrunner` and `cloud` binaries to "node0". "node0" acts as cloud.
4. Copy `edge` binary to remaining nodes.
5. Setup redis on node0 and add video and node data. `experiment/common/setup_redis.sh` `experiment/common/load_video_info.py` `experiment/common/load_node_info.py`
> NOTE: for evaluation simplicity, cloud[(metadata.go)](../pkg/cloud/metadata.go) always requests video0 from redis so that only one video needs to be stored in redis. The cloud maps the video0 segments to the actual requested video id say video22.

## Exp 1
mmwave capacity - Implication of a limit on the number of concurrent users using mmWave links, assuming the baseline scenario where only 2 users are allowed.
Fig 12. in paper


## Goals

1. Network conservation: Sensitivity of backhaul bandwidth savings to
    1. External factors:
        1.[x] user arrival rate 
        2.[x] user speed
    2. Deployment-related factors:
        1.[x] cache storage size
        2.[x] cache eviction policy
2. Storage conservation: 
    1.[x] cache eviction policy
    2.[] prefetching policy (procrastination)

