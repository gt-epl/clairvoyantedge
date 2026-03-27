# for cache_size in 5 10 20 40; do # in GB
for cache_size in 5; do # in GB
cache_size=$((cache_size*10**9))
    # for delay in 0.0 0.25 0.5 0.75 1.0; do
    # for delay in 0.0 0.5; do
    for delay in 0.0 0.5 0.9; do
        ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10"\
                                                                        -e "rate=0.4" \
                                                                        -e "speed=15" \
                                                                        -e "cache_size=${cache_size}" \
                                                                        -e "cache_type=lru"\
                                                                        -e "delay_fraction=${delay}" \
                                                                        -e "lead_time=100"
    done
done

# ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10" -e "rate=0.2"  -e "speed=15" -e "cache_size=5000000000" -e "cache_type=lru" -e "delay_fraction=0.2" --tags collect_result