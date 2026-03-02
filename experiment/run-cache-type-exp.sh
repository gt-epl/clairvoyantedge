ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10"\
                                                                -e "rate=0.2" \
                                                                -e "speed=15" \
                                                                -e "cache_size=5000000000" \
                                                                -e "cache_type=lru"\

ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10"\
                                                                -e "rate=0.2" \
                                                                -e "speed=15" \
                                                                -e "cache_size=5000000000" \
                                                                -e "cache_type=lfu"

ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10"\
                                                                -e "rate=0.2" \
                                                                -e "speed=15" \
                                                                -e "cache_size=5000000000" \
                                                                -e "cache_type=pop"
