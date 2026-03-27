for speed in 10 15 20; do # in m/s
    ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10"\
                                                                    -e "rate=0.2" \
                                                                    -e "speed=${speed}" \
                                                                    -e "cache_size=40000000000" \
                                                                    -e "cache_type=lru"\
                                                                    -e "delay_fraction=0.5" \
                                                                    -e "lead_time=100"
done