for rate in 0.1 0.2 0.4; do # in arrivals per second
    ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10"\
                                                                    -e "rate=${rate}" \
                                                                    -e "speed=15" \
                                                                    -e "cache_size=40000000000" \
                                                                    -e "cache_type=lru"\
                                                                    -e "delay_fraction=0.5" \
                                                                    -e "lead_time=100"
done