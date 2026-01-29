#!/usr/bin/env python3
"""
Plot edge node topology and optionally overlay user trajectory.

Usage:
    python plot_topology.py --config line --nodes 5nodes.csv
    python plot_topology.py --config line --nodes 5nodes.csv --route user0.csv
    python plot_topology.py --config line --nodes 10nodes.csv --route user0.csv --arrow-interval 50
"""

import argparse
import os
import sys
from pathlib import Path

import matplotlib.pyplot as plt
import matplotlib.patches as mpatches
import numpy as np
import pandas as pd


def load_nodes(data_dir: Path, config: str, nodes_file: str) -> pd.DataFrame:
    """Load edge node positions from CSV file."""
    nodes_path = data_dir / "nodes" / config / nodes_file
    if not nodes_path.exists():
        print(f"Error: Node file not found: {nodes_path}")
        sys.exit(1)
    
    df = pd.read_csv(nodes_path)
    print(f"Loaded {len(df)} nodes from {nodes_path}")
    return df


def load_route(data_dir: Path, config: str, route_file: str) -> pd.DataFrame:
    """Load user route/trajectory from CSV file."""
    route_path = data_dir / "routes" / config / route_file
    if not route_path.exists():
        print(f"Error: Route file not found: {route_path}")
        sys.exit(1)
    
    df = pd.read_csv(route_path)
    print(f"Loaded {len(df)} trajectory points from {route_path}")
    return df


def plot_topology(
    nodes_df: pd.DataFrame,
    route_df: pd.DataFrame = None,
    config: str = "line",
    nodes_file: str = "",
    route_file: str = None,
    arrow_interval: int = 100,
    output_file: str = None,
    show_plot: bool = True
):
    """
    Plot edge nodes and optionally overlay user trajectory.
    
    Args:
        nodes_df: DataFrame with node positions (x, y columns)
        route_df: Optional DataFrame with trajectory points
        config: Configuration name (line/polygon)
        nodes_file: Name of the nodes file (for title)
        route_file: Name of the route file (for legend)
        arrow_interval: Interval between direction arrows on trajectory
        output_file: Optional path to save the plot
        show_plot: Whether to display the plot interactively
    """
    fig, ax = plt.subplots(figsize=(14, 8))
    
    # Plot trajectory first (so nodes appear on top)
    if route_df is not None:
        # Plot trajectory line (longitude = x, latitude = y)
        ax.plot(
            route_df['longitude'], route_df['latitude'],
            color='#3498db', linewidth=1.5, alpha=0.7,
            label=f'User trajectory ({route_file})', zorder=2
        )
        
        # Add direction arrows at regular intervals
        n_points = len(route_df)
        arrow_indices = range(0, n_points - 1, arrow_interval)
        
        for i in arrow_indices:
            if i + 1 < n_points:
                dx = route_df['longitude'].iloc[i + 1] - route_df['longitude'].iloc[i]
                dy = route_df['latitude'].iloc[i + 1] - route_df['latitude'].iloc[i]
                
                # Normalize and scale arrow
                magnitude = np.sqrt(dx**2 + dy**2)
                if magnitude > 0:
                    # Scale arrow for visibility
                    scale = 0.003
                    ax.annotate(
                        '',
                        xy=(route_df['longitude'].iloc[i] + dx/magnitude * scale,
                            route_df['latitude'].iloc[i] + dy/magnitude * scale),
                        xytext=(route_df['longitude'].iloc[i], route_df['latitude'].iloc[i]),
                        arrowprops=dict(
                            arrowstyle='->',
                            color='#2980b9',
                            lw=1.5
                        ),
                        zorder=3
                    )
        
        # Mark start and end points
        ax.scatter(
            route_df['longitude'].iloc[0], route_df['latitude'].iloc[0],
            color='#27ae60', s=150, marker='^', 
            edgecolors='white', linewidths=2,
            label='Start', zorder=5
        )
        ax.scatter(
            route_df['longitude'].iloc[-1], route_df['latitude'].iloc[-1],
            color='#e74c3c', s=150, marker='s',
            edgecolors='white', linewidths=2,
            label='End', zorder=5
        )
    
    # Plot edge nodes (longitude = x, latitude = y)
    ax.scatter(
        nodes_df['longitude'], nodes_df['latitude'],
        color='#e74c3c', s=200, marker='o',
        edgecolors='white', linewidths=2,
        label=f'Edge nodes ({len(nodes_df)})', zorder=4
    )
    
    # Add node labels (use 'name' column if available, otherwise use index)
    for idx, row in nodes_df.iterrows():
        label = row['name'] if 'name' in nodes_df.columns else f'N{idx}'
        ax.annotate(
            label,
            (row['longitude'], row['latitude']),
            xytext=(5, 5), textcoords='offset points',
            fontsize=9, fontweight='bold',
            color='#2c3e50', zorder=6
        )
    
    # Styling
    ax.set_xlabel('Longitude (°E)', fontsize=12)
    ax.set_ylabel('Latitude (°N)', fontsize=12)
    ax.set_title(
        f'Edge Node Topology: {config}/{nodes_file}' + 
        (f' with {route_file}' if route_file else ''),
        fontsize=14, fontweight='bold'
    )
    
    ax.legend(loc='upper right', fontsize=10)
    
    # Configure grid
    ax.grid(True, which='major', alpha=0.5, linestyle='-', linewidth=0.8)
    ax.grid(True, which='minor', alpha=0.2, linestyle='--', linewidth=0.5)
    ax.minorticks_on()
    
    # Format tick labels with degree notation
    def format_lon(x, pos):
        return f'{x:.2f}°'
    
    def format_lat(y, pos):
        return f'{y:.4f}°'
    
    from matplotlib.ticker import FuncFormatter
    ax.xaxis.set_major_formatter(FuncFormatter(format_lon))
    ax.yaxis.set_major_formatter(FuncFormatter(format_lat))
    
    # Set aspect ratio based on data range
    # Use 'auto' to let matplotlib scale axes independently for visibility
    # Use 'equal' for true geographic proportions (may flatten lines at constant lat/lon)
    x_range = nodes_df['longitude'].max() - nodes_df['longitude'].min()
    y_range = nodes_df['latitude'].max() - nodes_df['latitude'].min()
    
    # If one dimension has very small variation relative to the other, use auto scaling
    if y_range < 1e-4 or x_range < 1e-4 or (x_range / max(y_range, 1e-10)) > 1000:
        ax.set_aspect('auto')
    else:
        # Use geographic aspect ratio for proper distance representation
        mean_lat = nodes_df['latitude'].mean()
        aspect_ratio = 1 / np.cos(np.radians(mean_lat))
        ax.set_aspect(aspect_ratio, adjustable='box')
    
    plt.tight_layout()
    
    if output_file:
        plt.savefig(output_file, dpi=150, bbox_inches='tight')
        print(f"Plot saved to {output_file}")
    
    if show_plot:
        plt.show()
    
    return fig, ax


def list_available_files(data_dir: Path):
    """List available node and route files."""
    print("\nAvailable configurations and files:")
    print("=" * 50)
    
    nodes_dir = data_dir / "nodes"
    routes_dir = data_dir / "routes"
    
    if nodes_dir.exists():
        print("\nNode files:")
        for config_dir in sorted(nodes_dir.iterdir()):
            if config_dir.is_dir():
                files = sorted([f.name for f in config_dir.glob("*.csv")])
                if files:
                    print(f"  {config_dir.name}/: {', '.join(files)}")
    
    if routes_dir.exists():
        print("\nRoute files:")
        for config_dir in sorted(routes_dir.iterdir()):
            if config_dir.is_dir():
                files = sorted([f.name for f in config_dir.glob("*.csv")])
                if files:
                    print(f"  {config_dir.name}/: {', '.join(files)}")


def main():
    parser = argparse.ArgumentParser(
        description='Plot edge node topology and user trajectories',
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Examples:
  %(prog)s --config line --nodes 5nodes.csv
  %(prog)s --config line --nodes 10nodes.csv --route user0.csv
  %(prog)s --config line --nodes 5nodes.csv --route user0.csv --arrow-interval 50
  %(prog)s --list
        """
    )
    
    parser.add_argument(
        '--config', '-c',
        type=str,
        help='Configuration folder name (e.g., line, polygon)'
    )
    parser.add_argument(
        '--nodes', '-n',
        type=str,
        help='Node file name (e.g., 5nodes.csv, 10nodes.csv)'
    )
    parser.add_argument(
        '--route', '-r',
        type=str,
        default=None,
        help='Optional route/trajectory file (e.g., user0.csv)'
    )
    parser.add_argument(
        '--arrow-interval', '-a',
        type=int,
        default=100,
        help='Interval between direction arrows on trajectory (default: 100)'
    )
    parser.add_argument(
        '--output', '-o',
        type=str,
        default=None,
        help='Output file path to save the plot (e.g., plot.png)'
    )
    parser.add_argument(
        '--no-show',
        action='store_true',
        help='Do not display the plot interactively (useful with --output)'
    )
    parser.add_argument(
        '--list', '-l',
        action='store_true',
        help='List available configuration files'
    )
    parser.add_argument(
        '--data-dir',
        type=str,
        default=None,
        help='Path to data directory (default: auto-detect from script location)'
    )
    
    args = parser.parse_args()
    
    # Determine data directory
    if args.data_dir:
        data_dir = Path(args.data_dir)
    else:
        # Auto-detect: script is in scripts/, data is in data/
        script_dir = Path(__file__).parent
        data_dir = script_dir.parent / "data"
    
    if not data_dir.exists():
        print(f"Error: Data directory not found: {data_dir}")
        sys.exit(1)
    
    # List files if requested
    if args.list:
        list_available_files(data_dir)
        return
    
    # Validate required arguments
    if not args.config or not args.nodes:
        parser.error("--config and --nodes are required (use --list to see available files)")
    
    # Load data
    nodes_df = load_nodes(data_dir, args.config, args.nodes)
    
    route_df = None
    if args.route:
        route_df = load_route(data_dir, args.config, args.route)
    
    # Plot
    plot_topology(
        nodes_df=nodes_df,
        route_df=route_df,
        config=args.config,
        nodes_file=args.nodes,
        route_file=args.route,
        arrow_interval=args.arrow_interval,
        output_file=args.output,
        show_plot=not args.no_show
    )


if __name__ == '__main__':
    main()
