#!/usr/bin/env python3
"""
Generate edge configuration files for all nodes from a template.

Usage:
    python generate_edge_config.py --template <template.yaml> --num-nodes <N> [--output <output_dir>]

Example:
    python generate_edge_config.py --template config/edge.template.yaml --num-nodes 5 --output experiment/exp1/5nodes
"""

import argparse
import os
import yaml
from pathlib import Path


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
        '--num-nodes', '-n',
        required=True,
        type=int,
        help='Number of node configs to generate'
    )
    parser.add_argument(
        '--output', '-o',
        default='.',
        help='Output directory for generated config files (default: current directory)'
    )
    
    args = parser.parse_args()
    
    if not os.path.exists(args.template):
        print(f"Error: Template file not found: {args.template}")
        return 1
    
    # Create output directory if it doesn't exist
    output_dir = Path(args.output)
    output_dir.mkdir(parents=True, exist_ok=True)
    
    # Load template
    with open(args.template, 'r') as f:
        template = yaml.safe_load(f)
    
    print(f"Loaded template from: {args.template}")
    print(f"Generating {args.num_nodes} node configs to: {output_dir.absolute()}")
    print()
    
    # Generate config for each node (only nodeId changes)
    for i in range(1, args.num_nodes + 1):
        config = template.copy()
        config['nodeId'] = f"node{i}"
        
        output_file = output_dir / f"node{i}.yaml"
        with open(output_file, 'w') as f:
            yaml.dump(config, f, default_flow_style=False, sort_keys=False)
        print(f"Generated: {output_file}")
    
    print(f"\nSuccessfully generated {args.num_nodes} edge config files.")
    return 0


if __name__ == '__main__':
    exit(main())
