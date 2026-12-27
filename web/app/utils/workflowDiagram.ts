import type { NamedTransition } from "./transitions";
import type { WorkflowStatus } from "./workflows";

/** The size of a status in the drawing. 16 units are 1rem, so the drawing grows with the text. */
export const STATUS_BOX = { width: 208, height: 56 } as const;
export const DIAGRAM_UNITS_PER_REM = 16;

/** From the top of one status to the top of the next. */
const ROW_HEIGHT = 88;
const MARGIN = 16;
/** Transitions leave and reach a status this far from its middle, so that the two never touch. */
const PORT_OFFSET = 12;
/** How far the arc between two neighbours reaches out. Longer ways reach further. */
const ARC_REACH = 40;
/** A curve comes this close to the control points that pull it outwards. */
const CURVE_SHARE = 0.75;
const ARROW = { length: 10, halfWidth: 5 } as const;

interface StatusBox {
  status: WorkflowStatus;
  x: number;
  y: number;
}

export interface DiagramArc {
  id: string;
  name: string;
  /** The line, for the `d` of a path. */
  line: string;
  /** The points of the arrowhead at its end. */
  arrowhead: string;
}

export interface WorkflowDiagramLayout {
  width: number;
  height: number;
  boxes: StatusBox[];
  arcs: DiagramArc[];
}

/**
 * Places the statuses below each other in their order. Transitions to a later status are arcs on the right
 * and those to an earlier one on the left, so both directions of a pair are told apart.
 */
export function layOutWorkflow(
  statuses: readonly WorkflowStatus[],
  transitions: readonly NamedTransition[],
): WorkflowDiagramLayout {
  const places = new Map(statuses.map(({ id }, place) => [id, place]));
  const ways = transitions.map(({ id, name, from, to }) => {
    const start = places.get(from.id) ?? 0;
    const end = places.get(to.id) ?? 0;
    return { id, name, start, end, reach: ARC_REACH * Math.sqrt(Math.abs(end - start)) };
  });

  const spaceFor = (side: typeof ways): number =>
    MARGIN + CURVE_SHARE * Math.max(0, ...side.map(({ reach }) => reach));
  const left = spaceFor(ways.filter(({ start, end }) => start > end));
  const right = spaceFor(ways.filter(({ start, end }) => start < end));
  const middleOf = (place: number): number => MARGIN + place * ROW_HEIGHT + STATUS_BOX.height / 2;

  return {
    width: left + STATUS_BOX.width + right,
    height: 2 * MARGIN + (statuses.length - 1) * ROW_HEIGHT + STATUS_BOX.height,
    boxes: statuses.map((status, place) => ({ status, x: left, y: MARGIN + place * ROW_HEIGHT })),
    arcs: ways.map(({ id, name, start, end, reach }) => {
      /** 1 on the right and downwards, -1 on the left and upwards. */
      const direction = start < end ? 1 : -1;
      const x = direction === 1 ? left + STATUS_BOX.width : left;
      const startY = middleOf(start) + direction * PORT_OFFSET;
      const endY = middleOf(end) - direction * PORT_OFFSET;
      const pull = x + direction * reach;
      const neck = x + direction * ARROW.length;
      return {
        id,
        name,
        line: `M ${x} ${startY} C ${pull} ${startY} ${pull} ${endY} ${neck} ${endY}`,
        arrowhead: `${x},${endY} ${neck},${endY - ARROW.halfWidth} ${neck},${endY + ARROW.halfWidth}`,
      };
    }),
  };
}
