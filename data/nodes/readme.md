# Edge node organization

For synthetic experiments, nodes are aranged in the following manner:

The original paper sourced coordinate arrangement from the Monaco traffic simulation data. Therefore the edge nodes are arranged in the same geographical region.

1. line - a series of nodes form a line and user routes traverse these nodes
    - user routes stored in ../routes/line/
    - route lasts 17 min in real time (as obtained from the legacy repository)
2. polygon - a series of nodes are arranged on the vertices of the polygon