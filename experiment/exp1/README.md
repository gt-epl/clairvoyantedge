# Experiment 1 - Ansible Setup

## Prerequisites

- SSH access to all nodes via aliases (node0, node1, node2, ... nodeK)
- Binaries deployed to `/tmp/bin/` on all nodes
- Experiment configs deployed to `/tmp/experiment/` on all nodes
- `yq` installed on node0
- `rsync` installed on all nodes
- `ansible-galaxy collection install ansible.posix`

## Usage

Run the experiment with a specific number of nodes:

```bash
# 5 node setup (8 runs)
ansible-playbook -i inventory.ini run_experiment.yaml -e "num_nodes=5"

# 10 node setup (15 runs)
ansible-playbook -i inventory.ini run_experiment.yaml -e "num_nodes=10"

# 20 node setup (30 runs)
ansible-playbook -i inventory.ini run_experiment.yaml -e "num_nodes=20"
```

## What the experiment does

1. **One-time setup**: Loads data into Redis on node0
2. **For each run** (run_num = 1 to ceil(num_nodes * 1.5)):
   - Starts edge servers on node1 through nodeK
   - Starts cloud server on node0
   - Configures clientrunner.yaml:
     - Sets `numUsers` to run_num
     - Sets `outputFile` to include run number
   - Runs clientrunner on node0
   - Kills all servers after clientrunner completes

## Output

Results are collected to local `experiment/results/exp1/{nodes}nodes/` directory:

- Output files: `output.run{i}.txt`
- Logs: `logs/exp1.*.log`

Remote locations (on nodes):
- Edge logs: `/tmp/exp1.edge.{nodes}nodes.run{i}.node{j}.log`
- Cloud logs: `/tmp/exp1.cloud.{nodes}nodes.run{i}.log`
- Clientrunner logs: `/tmp/exp1.clientrunner.{nodes}nodes.run{i}.log`
- Results: `/tmp/experiment/exp1/{nodes}nodes/output.run{i}.txt`
