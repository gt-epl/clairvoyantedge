"""CloudLab profile for a Xen VM cluster.

This profile creates a cluster of Xen virtual machines with configurable size, each with:
- 4 CPU cores
- 8GB RAM
- 40GB additional storage mounted at /data
- Ubuntu 22.04 LTS
- Connected via a common LAN
"""

import geni.portal as portal
import geni.rspec.pg as pg
import geni.rspec.emulab as emulab

# Create a portal object
pc = portal.Context()

# Add a parameter for number of nodes
pc.defineParameter("num_nodes", "Number of Nodes",
                   portal.ParameterType.INTEGER, 20,
                   longDescription="Number of nodes in the cluster (minimum 1)")

# Bind parameters
params = pc.bindParameters()

# Validate number of nodes
if params.num_nodes < 1:
    pc.reportError(portal.ParameterError("Number of nodes must be at least 1"))

# Create a Request object to start building the RSpec
request = pc.makeRequestRSpec()

# Define cluster parameters
NUM_NODES = params.num_nodes
CORES_PER_NODE = 4
RAM_PER_NODE = 8192  # 8GB in MB
DISK_PER_NODE = 40   # 40GB

# Create the nodes
nodes = []
for i in range(NUM_NODES):
    # Create a Xen VM node
    node = request.XenVM("node{}".format(i))
    
    # Set hardware specifications
    node.cores = CORES_PER_NODE
    node.ram = RAM_PER_NODE
    
    # Set disk image and size
    node.disk_image = "urn:publicid:IDN+emulab.net+image+emulab-ops//UBUNTU22-64-STD"
    node.exclusive = False
    
    # Add a blockstore for additional storage
    bs = node.Blockstore("bs-{}".format(i), "/data")
    bs.size = "{}GB".format(DISK_PER_NODE)
    
    nodes.append(node)

# Create a LAN connecting all nodes
lan = request.LAN("cluster-lan")
for i in range(NUM_NODES):
    node = nodes[i]
    iface = node.addInterface("if0")
    iface.addAddress(pg.IPv4Address("192.168.10.{}".format(11+i), "255.255.255.0"))
    lan.addInterface(iface)

# Set LAN properties
lan.link_multiplexing = True
lan.vlan_tagging = True
lan.best_effort = True

pc.printRequestRSpec(request)