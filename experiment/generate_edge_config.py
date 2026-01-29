#!/usr/bin/env python3
"""
Generate edge configuration files for all nodes from a template and nodes CSV.

Usage:
    python generate_edge_config.py --template <template.yaml> --nodes <nodes.csv> [--output <output_dir>]

Example:
    python generate_edge_config.py --template config/edge.template.yaml --nodes data/nodes/line/5nodes.csv --output experiment/exp1/5nodes/edge_configs
"""

import argparse
import csv
import os
import yaml
from pathlib import Path


def load_template(template_path: str) -> dict:
    """Load the edge config template YAML file."""
    with open(template_path, 'r') as f:
        return yaml.safe_load(f)


def load_nodes(nodes_path: str) -> list[dict]:
    """Load nodes from CSV file."""
    nodes = []
    with open(nodes_path, 'r') as f:
        reader = csv.DictReader(f)
        for row in reader:
            if row.get('name'):  # Skip empty rows
                nodes.append(row)
    return nodes


def generate_edge_config(template: dict, node: dict) -> dict:
    """Generate edge config for a single node based on template."""
    config = template.copy()
    
    # Set node-specific values
    config['nodeId'] = node['name']
    
    # Extract port from node address and use it for the listening address
    # Node address format: "192.168.10.11:50056"
    if ':' in node['address']:
        port = node['address'].split(':')[1]
        config['address'] = f"0.0.0.0:{port}"
    
    # Set the model file
    config['modelFile'] = node['model']
    
    return config


def write_config(config: dict, output_path: str):
    """Write config to YAML file."""
    with open(output_path, 'w') as f:
        yaml.dump(config, f, default_flow_style=False, sort_keys=False)


def main():
    parser = argparse.ArgumentParser(
        description='Generate edge configuration files for all nodes from a template.'
    )
    parser.add_argument(
        '--template', '-t',
        required=True,
        help='Path to edge config template YAML file (e.g., config/edge.template.yaml)'
    )
    parser.add_argument(
        '--nodes', '-n',
        required=True,
        help='Path to nodes CSV file (e.g., data/nodes/line/5nodes.csv)'
    )
    parser.add_argument(
        '--output', '-o',
        default='.',
        help='Output directory for generated config files (default: current directory)'
    )
    
    args = parser.parse_args()
    
    # Validate inputs
    if not os.path.exists(args.template):
        print(f"Error: Template file not found: {args.template}")
        return 1
    
    if not os.path.exists(args.nodes):
        print(f"Error: Nodes file not found: {args.nodes}")
        return 1
    
    # Create output directory if it doesn't exist
    output_dir = Path(args.output)
    output_dir.mkdir(parents=True, exist_ok=True)
    
    # Load template and nodes
    template = load_template(args.template)
    nodes = load_nodes(args.nodes)
    
    if not nodes:
        print("Error: No nodes found in CSV file")
        return 1
    
    print(f"Loaded template from: {args.template}")
    print(f"Loaded {len(nodes)} nodes from: {args.nodes}")
    print(f"Output directory: {output_dir.absolute()}")
    print()
    
    # Generate config for each node
    for node in nodes:
        config = generate_edge_config(template, node)
        output_file = output_dir / f"{node['name']}.yaml"
        write_config(config, str(output_file))
        print(f"Generated: {output_file}")
    
    print(f"\nSuccessfully generated {len(nodes)} edge config files.")
    return 0


if __name__ == '__main__':
    exit(main())
