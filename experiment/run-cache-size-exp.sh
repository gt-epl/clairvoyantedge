# for cache_size_GB in 10 40 60 80; do # in GB
for cache_size_GB in 1 5 10; do # in GB
    cache_size=$((cache_size_GB*10**9))
    ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10"\
                                                                    -e "rate=0.2" \
                                                                    -e "speed=15" \
                                                                    -e "cache_size=${cache_size}" \
                                                                    -e "cache_type=lru"\
                                                                    -e "delay_fraction=0.5" \
                                                                    -e "lead_time=100"
done