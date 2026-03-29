// GraphVisualiser renders the live entity graph using vis-network.
// Shows Organisations, People, Systems as nodes — relationships as edges.
// This is the centrepiece UI component that demos the graph model to Capventis.
import { useEffect, useRef, useState } from "react";
import { Network, DataSet } from "vis-network/standalone";
import type { Options, Node, Edge } from "vis-network/standalone";
import { useOrganisations } from "../../hooks/useGraphQL";

// ── Node/edge colour palette by entity type ───────────────────────────────────
const COLOURS = {
  Organisation: { background: "#7c6af7", border: "#5b4fd4", font: "#ffffff" },
  Person:       { background: "#3dd9a4", border: "#2ab584", font: "#0e0f14" },
  System:       { background: "#f7a36a", border: "#e0854a", font: "#0e0f14" },
  DataFlow:     { background: "#4a90d9", border: "#2b6db3", font: "#ffffff" },
};

const NETWORK_OPTIONS: Options = {
  physics: {
    enabled: true,
    solver: "forceAtlas2Based",
    forceAtlas2Based: {
      gravitationalConstant: -50,
      centralGravity: 0.005,
      springLength: 130,
      springConstant: 0.08,
    },
    stabilization: { iterations: 150 },
  },
  nodes: {
    shape: "dot",
    size: 18,
    font: { size: 12, face: "JetBrains Mono, monospace" },
    borderWidth: 2,
    shadow: true,
  },
  edges: {
    width: 1.5,
    color: { color: "#2a2d3e", highlight: "#7c6af7" },
    arrows: { to: { enabled: true, scaleFactor: 0.7 } },
    font: { size: 10, color: "#7a7d91", align: "middle" },
    smooth: { enabled: true, type: "curvedCW", roundness: 0.2 },
  },
  interaction: {
    hover: true,
    tooltipDelay: 200,
    navigationButtons: true,
    keyboard: true,
  },
};

interface GraphVisualiserProps {
  onNodeSelect?: (nodeId: string, nodeType: string) => void;
}

export function GraphVisualiser({ onNodeSelect }: GraphVisualiserProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const networkRef = useRef<Network | null>(null);
  const [selectedNode, setSelectedNode] = useState<string | null>(null);
  const { data, loading, error } = useOrganisations(50);

  // Build vis-network DataSets from GraphQL response
  useEffect(() => {
    if (!containerRef.current || !data?.organisations) return;

    const nodes = new DataSet<Node>();
    const edges = new DataSet<Edge>();

    data.organisations.forEach((org) => {
      // Organisation node
      nodes.add({
        id: org.id,
        label: org.name,
        title: `${org.type} | ${org.industry || ""}`,
        color: COLOURS.Organisation,
        group: "Organisation",
        size: 22, // orgs are bigger
      });

      // People nodes + EMPLOYS edges
      org.people?.forEach((person) => {
        if (!nodes.get(person.id)) {
          nodes.add({
            id: person.id,
            label: `${person.firstName}\n${person.lastName}`,
            title: person.role || "Person",
            color: COLOURS.Person,
            group: "Person",
          });
        }
        edges.add({
          from: org.id,
          to: person.id,
          label: "EMPLOYS",
          dashes: false,
        });
      });

      // System nodes + USES edges
      org.systems?.forEach((system) => {
        if (!nodes.get(system.id)) {
          nodes.add({
            id: system.id,
            label: system.name,
            title: `${system.type} | ${system.status}`,
            color: COLOURS.System,
            group: "System",
          });
        }
        edges.add({
          from: org.id,
          to: system.id,
          label: "USES",
          dashes: system.status !== "ACTIVE",
        });
      });
    });

    // Initialise or update the network
    if (!networkRef.current) {
      networkRef.current = new Network(
        containerRef.current,
        { nodes, edges },
        NETWORK_OPTIONS
      );

      // Click handler — surface node info to parent
      networkRef.current.on("click", (params) => {
        if (params.nodes.length > 0) {
          const id = String(params.nodes[0]);
          const node = nodes.get(id);
          setSelectedNode(id);
          onNodeSelect?.(id, (node as any)?.group || "Unknown");
        }
      });
    } else {
      // Update existing network with fresh data
      networkRef.current.setData({ nodes, edges });
    }

    return () => {
      networkRef.current?.destroy();
      networkRef.current = null;
    };
  }, [data]);

  if (loading)
    return (
      <div className="graph-loading">
        <span>Loading entity graph…</span>
      </div>
    );

  if (error)
    return (
      <div className="graph-error">
        <span>Graph unavailable: {error.message}</span>
      </div>
    );

  return (
    <div style={{ position: "relative", width: "100%", height: "100%" }}>
      {/* Legend */}
      <div className="graph-legend">
        {Object.entries(COLOURS).map(([type, col]) => (
          <div key={type} className="legend-item">
            <span className="legend-dot" style={{ background: col.background }} />
            <span>{type}</span>
          </div>
        ))}
      </div>

      {/* vis-network mount point */}
      <div
        ref={containerRef}
        style={{ width: "100%", height: "100%", background: "#0e0f14" }}
      />

      {/* Selected node info */}
      {selectedNode && (
        <div className="node-tooltip">
          Selected: <code>{selectedNode}</code>
        </div>
      )}
    </div>
  );
}
