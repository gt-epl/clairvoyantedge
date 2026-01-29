
# Experiments


## Common setup for all experiments

1. Copy experiment config files (experiment directory) to all nodes.
2. Build the binaries by running `make`. This should build `clientrunner`,`edge` and `cloud`
3. Copy `clientrunner` and `cloud` binaries to "node0". "node0" acts as cloud.
4. Copy `edge` binary to remaining nodes.
5. Setup redis on node0 and add video and node data. `experiment/common/setup_redis.sh` `experiment/common/load_video_info.py` `experiment/common/load_node_info.py`


## Exp 1
mmwave capacity - Implication of a limit on the number of concurrent users using mmWave links, assuming the baseline scenario where only 2 users are allowed.
Fig 12. in paper

