ROOT=~/Workspace/ClairvoyantEdge/clairvoyantedge
# ROOT=~/Workspace/clairvoyantedge

nodeinfo="$ROOT/data/nodes/polygon/10nodes.csv"

dst_dir=/tmp

echo "[+] Setup files for cloud (node0)"
rsync -avzO $ROOT/bin node0:$dst_dir/
rsync -avzO $ROOT/experiment node0:$dst_dir/
rsync -avzO $ROOT/data node0:$dst_dir/

while IFS=, read -r host _; do
    if [ "$host" == "name" ]; then
        continue
    fi
    rsync -avzO $ROOT/bin/edge "$host:$dst_dir/bin/"
    rsync -avzO $ROOT/experiment "$host:$dst_dir/"
    rsync -avzO --exclude='routes' $ROOT/data "$host:$dst_dir"
done < "$nodeinfo"

