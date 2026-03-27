# for num_nodes in 5 10; do
for num_nodes in 5; do
    ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=${num_nodes}"\
                                                                -e "rate=0.2" \
                                                                -e "speed=15" \
                                                                -e "cache_size=40000000000" \
                                                                -e "cache_type=lru"\
                                                                -e "delay_fraction=0.5" \
                                                                -e "lead_time=100"
done