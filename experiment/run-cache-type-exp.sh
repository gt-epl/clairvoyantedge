cache_size_GB=40
cache_size=$((cache_size_GB*10**9))
ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10"\
                                                                -e "rate=0.4" \
                                                                -e "speed=15" \
                                                                -e "cache_size=${cache_size}" \
                                                                -e "cache_type=lru"\
                                                                -e "delay_fraction=0.5" \

ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10"\
                                                                -e "rate=0.4" \
                                                                -e "speed=15" \
                                                                -e "cache_size=${cache_size}" \
                                                                -e "cache_type=lfu"\
                                                                -e "delay_fraction=0.5" \

ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10"\
                                                                -e "rate=0.4" \
                                                                -e "speed=15" \
                                                                -e "cache_size=${cache_size}" \
                                                                -e "cache_type=pop"\
                                                                -e "delay_fraction=0.5" \
