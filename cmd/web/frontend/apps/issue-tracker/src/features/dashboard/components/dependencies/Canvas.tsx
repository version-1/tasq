import { useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  ReactFlow,
  Background,
  Position,
  Controls,
  MarkerType,
  type ReactFlowInstance,
  type Node,
  type Edge,
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";
import type { IssueSummary } from "@/lib/types";
import { Card, type Actions } from "./Card";
import { height, width, positionGraph, topology, edgeStyle, type trace } from "./graph";
import styles from "./index.module.css";

type Props = Actions & {
  tasks: IssueSummary[];
  focus: { id: number } | null;
  highlight: ReturnType<typeof trace> | null;
  hover: (id: number | null) => void;
  matches: (issue: IssueSummary) => boolean;
  grouped: boolean;
};

export function Canvas({ tasks, focus, highlight, hover, matches, grouped, ...actions }: Props) {
  const { t } = useTranslation();
  const key = topology(tasks);
  const positions = useMemo(() => positionGraph(key), [key]);
  const [flow, setFlow] = useState<ReactFlowInstance>();
  const container = useRef<HTMLDivElement>(null);
  const target = focus && positions.get(focus.id);
  useEffect(() => {
    if (!flow || !target) return;
    container.current?.scrollIntoView?.({ block: "nearest" });
    void flow.setCenter(target.x + width / 2, target.y + height / 2, { zoom: 1 });
  }, [focus, flow, target]);
  const nodes: Node[] = tasks.map((issue) => {
    const active = highlight?.nodes.has(issue.id);
    return {
      id: String(issue.id),
      position: positions.get(issue.id)!,
      sourcePosition: Position.Right,
      targetPosition: Position.Left,
      className: styles.node,
      // Preserve fixed dimensions and handle bounds when hover rebuilds the nodes.
      measured: { width, height },
      style: {
        pointerEvents: "all",
        width,
        height,
        opacity: highlight && !active ? 0.2 : matches(issue) ? 1 : 0.4,
        outline: active || focus?.id === issue.id ? "2px solid var(--status-in-progress-accent)" : undefined,
      },
      data: { label: <Card issue={issue} {...actions} /> },
    };
  });
  const byId = new Map(tasks.map((i) => [i.id, i]));
  const edges: Edge[] = tasks.flatMap((issue) =>
    issue.dependency_ids
      .filter((id) => byId.has(id))
      .map((parent) => {
        const id = parent + "-" + issue.id;
        const style = edgeStyle(byId.get(parent)!.status);
        const active = highlight?.edges.has(id);
        return {
          id,
          source: String(parent),
          target: String(issue.id),
          type: "smoothstep",
          markerEnd: { type: MarkerType.ArrowClosed, color: style.stroke },
          style: { ...style, strokeWidth: active ? 3 : 2, opacity: highlight && !active ? 0.14 : 1 },
        };
      }),
  );
  return (
    <div ref={container} className={grouped ? styles.groupCanvas : styles.canvas}>
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onInit={setFlow}
        onNodeMouseEnter={(_, node) => hover(Number(node.id))}
        onNodeMouseLeave={() => hover(null)}
        nodesDraggable={false}
        nodesConnectable={false}
        elementsSelectable={false}
        deleteKeyCode={null}
        fitView
        minZoom={0.01}
        fitViewOptions={{ maxZoom: 1, padding: 0.12 }}
        ariaLabelConfig={{
          "controls.zoomIn.ariaLabel": t("graph.zoomIn"),
          "controls.zoomOut.ariaLabel": t("graph.zoomOut"),
          "controls.fitView.ariaLabel": t("graph.fit"),
        }}
      >
        <Background color="var(--border)" />
        <Controls showInteractive={false} fitViewOptions={{ maxZoom: 1 }} />
      </ReactFlow>
    </div>
  );
}
