num_nodes=$1
redis-cli "flushall"
python /tmp/experiment/common/load_video_info.py --csv /tmp/data/video/bbb.csv --num-videos 1 --video-id video
python /tmp/experiment/common/load_node_info.py --csv /tmp/data/nodes/line/${num_nodes}nodes.csv