import { useEffect, useMemo, useState } from 'react';
import type { BankGraph } from '../types/hamiltonian';
import type { CleanCertificate } from '../utils/cleanCertificate';

interface BankRingStageProps {
  graph: BankGraph | null;
  // Seat of each account around the table, so the ring the generator plants (0 -> 1 -> ... -> n-1) isn't visible.
  seatOf: number[];
  labels: string[];
  // Laundering ring found by the solver, in cycle order. Empty when there is none to show.
  ring: number[];
  isTracing: boolean;
  // Colour of the ring and its chip. Defaults to gold.
  ringColor?: string;
  // Why the bank is clean, drawn over the table: the key account, the groups it splits, the edges that prove it.
  certificate?: CleanCertificate | null;
}

const WIDTH = 720;
const HEIGHT = 470;
const CX = WIDTH / 2;
const CY = HEIGHT / 2;
const RX = 300;
const RY = 182;
const EVIDENCE_COLOR = '#ef4444';
const GROUP_FILLS = ['#1e3a8a', '#581c87', '#134e4a', '#831843', '#78350f'];

interface Point {
  x: number;
  y: number;
}

function seatPoint(seat: number, seats: number): Point {
  const angle = (seat * 2 * Math.PI) / seats - Math.PI / 2;
  return { x: CX + RX * Math.cos(angle), y: CY + RY * Math.sin(angle) };
}

function lerp(a: Point, b: Point, t: number): Point {
  return { x: a.x + (b.x - a.x) * t, y: a.y + (b.y - a.y) * t };
}

function prefersReducedMotion(): boolean {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

// Number of ring hops travelled since `ring` changed: drives both the edge reveal and the moving chip.
//
// Function created by claude
function useRingProgress(ring: number[]): number {
  const [progress, setProgress] = useState<number>(0);

  useEffect(() => {
    setProgress(0);
    if (ring.length === 0) {
      return undefined;
    }
    if (prefersReducedMotion()) {
      setProgress(ring.length);
      return undefined;
    }

    const hopMs = Math.max(90, Math.min(420, 4200 / ring.length));
    const start = performance.now();
    // `now` is when the frame began, which can be slightly before `start`.
    let frame = requestAnimationFrame(function tick(now) {
      setProgress(Math.max(0, now - start) / hopMs);
      frame = requestAnimationFrame(tick);
    });

    return () => cancelAnimationFrame(frame);
  }, [ring]);

  return progress;
}

// Bank floor: accounts seated around an oval table, transfers as faint lines and, once found, the laundering ring
// lit hop by hop while a gold chip travels around it.
//
// Function created by claude
export function BankRingStage({
  graph,
  seatOf,
  labels,
  ring,
  isTracing,
  ringColor = '#facc15',
  certificate = null,
}: BankRingStageProps) {
  const progress = useRingProgress(ring);

  const points = useMemo<Point[]>(() => {
    if (!graph) {
      return [];
    }
    return seatOf.map((seat) => seatPoint(seat, graph.verts));
  }, [graph, seatOf]);

  if (!graph || points.length !== graph.verts) {
    return (
      <svg viewBox={`0 0 ${WIDTH} ${HEIGHT}`} className="w-full h-full" aria-hidden="true">
        <ellipse cx={CX} cy={CY} rx={RX + 34} ry={RY + 34} fill="#155e37" opacity="0.35" />
      </svg>
    );
  }

  const n = ring.length;
  const revealed = Math.min(n, Math.floor(progress));
  const partial = revealed < n ? progress - revealed : 0;
  const lap = n > 0 ? progress % n : 0;
  const hop = Math.floor(lap);
  const chip = n > 0 ? lerp(points[ring[hop]], points[ring[(hop + 1) % n]], lap - hop) : null;
  const lit = new Set<number>(ring.slice(0, Math.min(n, revealed + 1)));
  const nodeR = Math.max(9, Math.min(19, 260 / graph.verts));
  const showLabels = graph.verts <= 24;

  // Evidence of the certificate: the key account, a fill per group, and the edges to mark.
  const keyAccount = certificate ? (certificate.kind === 'cut' ? certificate.cut : certificate.hub) : null;
  const groupFill = new Map<number, string>();
  if (certificate?.kind === 'cut') {
    certificate.groups.forEach((group, i) => {
      for (const v of group) {
        groupFill.set(v, GROUP_FILLS[i % GROUP_FILLS.length]);
      }
    });
  } else if (certificate?.kind === 'forced') {
    for (const v of certificate.forced) {
      groupFill.set(v, GROUP_FILLS[0]);
    }
  }
  const evidenceEdges = graph.edges.filter(([a, b]) => {
    if (certificate?.kind === 'cut') {
      return a === certificate.cut || b === certificate.cut;
    }
    if (certificate?.kind === 'forced') {
      const hub = certificate.hub;
      return (a === hub && certificate.forced.includes(b)) || (b === hub && certificate.forced.includes(a));
    }
    return false;
  });

  return (
    <svg
      viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
      className="w-full h-full select-none"
      role="img"
      aria-label={`Banca con ${graph.verts} cuentas y ${graph.edges.length} transferencias`}
    >
      {/* Mahogany rim and felt */}
      <ellipse cx={CX} cy={CY + 6} rx={RX + 44} ry={RY + 44} fill="#030c08" opacity="0.5" />
      <ellipse cx={CX} cy={CY} rx={RX + 42} ry={RY + 42} fill="#4e2e18" stroke="#734627" strokeWidth="3" />
      <ellipse cx={CX} cy={CY} rx={RX + 30} ry={RY + 30} fill="#155e37" stroke="#1b1410" strokeWidth="2" />
      <ellipse
        cx={CX}
        cy={CY}
        rx={RX - 70}
        ry={RY - 60}
        fill="none"
        stroke="#d4af37"
        strokeOpacity="0.18"
        strokeDasharray="4 6"
      />

      {/* Every possible transfer */}
      <g stroke="#f5efe0" strokeOpacity={n > 0 ? 0.07 : isTracing ? 0.22 : 0.15} strokeWidth="1">
        {graph.edges.map(([a, b]) => (
          <line
            key={`${a}-${b}`}
            x1={points[a].x}
            y1={points[a].y}
            x2={points[b].x}
            y2={points[b].y}
            className={isTracing ? 'svg-signal-flow' : undefined}
            strokeDasharray={isTracing ? '6 5' : undefined}
          />
        ))}
      </g>

      {/* Evidence that the bank is clean */}
      <g stroke={EVIDENCE_COLOR} strokeWidth="2.4" strokeLinecap="round" strokeOpacity="0.85">
        {evidenceEdges.map(([a, b]) => (
          <line
            key={`evidence-${a}-${b}`}
            x1={points[a].x}
            y1={points[a].y}
            x2={points[b].x}
            y2={points[b].y}
          />
        ))}
      </g>

      {/* Laundering ring, hop by hop */}
      <g stroke={ringColor} strokeWidth="3" strokeLinecap="round">
        {ring.slice(0, revealed).map((v, i) => {
          const u = ring[(i + 1) % n];
          return (
            <line
              key={`ring-${v}-${u}`}
              x1={points[v].x}
              y1={points[v].y}
              x2={points[u].x}
              y2={points[u].y}
            />
          );
        })}
        {partial > 0 && (
          <line
            x1={points[ring[revealed]].x}
            y1={points[ring[revealed]].y}
            x2={lerp(points[ring[revealed]], points[ring[(revealed + 1) % n]], partial).x}
            y2={lerp(points[ring[revealed]], points[ring[(revealed + 1) % n]], partial).y}
          />
        )}
      </g>

      {/* Accounts */}
      {points.map((p, v) => {
        const inRing = lit.has(v);
        return (
          <g key={v}>
            <title>{labels[v]}</title>
            <circle cx={p.x} cy={p.y + 2} r={nodeR} fill="#04110b" opacity="0.6" />
            <circle
              cx={p.x}
              cy={p.y}
              r={nodeR}
              fill={inRing ? '#7c2d12' : (groupFill.get(v) ?? '#1c140d')}
              stroke={inRing ? ringColor : '#c9a227'}
              strokeOpacity={inRing ? 1 : 0.6}
              strokeWidth={inRing ? 2.4 : 1.4}
            />
            <circle
              cx={p.x}
              cy={p.y}
              r={nodeR * 0.62}
              fill="none"
              stroke="#faf6eb"
              strokeOpacity="0.45"
              strokeWidth="1"
              strokeDasharray="2.5 2.5"
            />
            {keyAccount === v && (
              <circle
                cx={p.x}
                cy={p.y}
                r={nodeR + 6}
                fill="none"
                stroke={EVIDENCE_COLOR}
                strokeWidth="2.4"
                strokeDasharray="5 3"
                className="svg-signal-flow"
              />
            )}
            {showLabels && (
              <text
                x={p.x}
                y={p.y + nodeR + 13}
                textAnchor="middle"
                fontSize="11"
                fill={inRing ? '#fde68a' : '#f5efe0'}
                fillOpacity={inRing ? 1 : 0.7}
              >
                {labels[v]}
              </text>
            )}
          </g>
        );
      })}

      {/* Laundered chip travelling the ring */}
      {chip && (
        <g transform={`translate(${chip.x}, ${chip.y})`}>
          <circle r={nodeR * 0.75} fill={ringColor} stroke="#fffbeb" strokeWidth="1.6" />
          <text textAnchor="middle" dy="4" fontSize={Math.max(9, nodeR * 0.8)} fontWeight="700" fill="#1a1209">
            $
          </text>
        </g>
      )}
    </svg>
  );
}
