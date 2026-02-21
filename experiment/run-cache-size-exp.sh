ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10" -e "rate=0.2" -e "speed=15" -e "cache_size=1000000000" &&
ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10" -e "rate=0.2" -e "speed=15" -e "cache_size=10000000000" &&
ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10" -e "rate=0.2" -e "speed=15" -e "cache_size=40000000000" &&
ansible-playbook -i exp2/inventory.ini exp2/run_experiment.yaml -e "num_nodes=10" -e "rate=0.2" -e "speed=15" -e "cache_size=60000000000"
