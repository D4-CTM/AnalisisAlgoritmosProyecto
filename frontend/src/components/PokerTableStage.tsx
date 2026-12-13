import { useMemo, type CSSProperties } from 'react';
import type { TimelineFrame, TraceApiResponse } from '../types/clique';
import {
  getCenterPlaqueCopy,
  getPlayerInitial,
  getShortPlayerName,
} from '../utils/formatters';

interface PokerTableStageProps {
  data: TraceApiResponse;
  frame: TimelineFrame;
  totalFrames: number;
  triangleScores?: readonly number[];
}

interface ChipPalette {
  main: string;
  shade: string;
}

interface DealMotionStyle extends CSSProperties {
  '--from-x'?: string;
  '--from-y'?: string;
}

const COLOR_GROUP_CHIPS: readonly ChipPalette[] = [
  { main: '#ef4444', shade: '#991b1b' }, // Casino Red
  { main: '#3b82f6', shade: '#1e3a8a' }, // Royal Blue
  { main: '#eab308', shade: '#854d0e' }, // Gold
  { main: '#a855f7', shade: '#581c87' }, // Amethyst
  { main: '#f97316', shade: '#9a3412' }, // Tangerine
  { main: '#06b6d4', shade: '#155e75' }, // Turquoise
  { main: '#ec4899', shade: '#9d174d' }, // Rose
  { main: '#84cc16', shade: '#3f6212' }, // Lime
];

const DEFAULT_ACTIVE_CHIP: ChipPalette = { main: '#10b981', shade: '#065f46' };
const GOLD_WINNER_CHIP: ChipPalette = { main: '#facc15', shade: '#a16207' };
const EVICTED_CHIP: ChipPalette = { main: '#ef4444', shade: '#7f1d1d' };
const CLEAN_CHIP: ChipPalette = { main: '#22c55e', shade: '#15803d' };

const TABLE_CX = 500;
const TABLE_CY = 314;

// Top-center Dealer Rack & Card Shoe coordinates in SVG table space:
const DEALER_RACK_X = 483;
const DEALER_RACK_Y = 129;
const DEALER_SHOE_X = 538;
const DEALER_SHOE_Y = 128;

interface SeatGeometry {
  id: number;
  seatIndex: number;
  shortName: string;
  initial: string;
  theta: number;
  cos: number;
  sin: number;
  chairX: number;
  chairY: number;
  chairDeg: number;
  medallionX: number;
  medallionY: number;
  nameX: number;
  nameY: number;
  activeHandX: number;
  activeHandY: number;
  foldedHandX: number;
  foldedHandY: number;
  restingChipOffsetX: number;
  restingChipOffsetY: number;
  pushedChipOffsetX: number;
  pushedChipOffsetY: number;
  anteOffsetX: number;
  anteOffsetY: number;
}

interface SignalArcSpec {
  key: string;
  fromId: number;
  toId: number;
  variant: 'gold-solid' | 'gold-bold' | 'gold-dashed' | 'candidate-dotted' | 'evicted-crimson';
}

function edgeKey(a: number, b: number): string {
  return a < b ? `${a}-${b}` : `${b}-${a}`;
}

function buildDealStyle(fromDx: number, fromDy: number, delayMs = 0): DealMotionStyle {
  return {
    '--from-x': `${Math.round(fromDx)}px`,
    '--from-y': `${Math.round(fromDy)}px`,
    animationDelay: `${delayMs}ms`,
  };
}

function MiniCardBack({ folded }: { folded: boolean }) {
  return (
    <g>
      <rect
        x="-7.5"
        y="-10.5"
        width="15"
        height="21"
        rx="2.3"
        fill={folded ? '#cbd5e1' : '#faf6eb'}
        stroke={folded ? '#64748b' : '#d6cbb5'}
        strokeWidth="0.7"
      />
      <rect
        x="-5.7"
        y="-8.7"
        width="11.4"
        height="17.4"
        rx="1.3"
        fill={folded ? '#475569' : '#991b1b'}
      />
      <polygon
        points="0,-4 2.8,0 0,4 -2.8,0"
        fill={folded ? '#94a3b8' : '#d4af37'}
        opacity={folded ? 0.45 : 0.85}
      />
    </g>
  );
}

function MiniCardFaceUp({
  suit,
  accentColor,
}: {
  suit: 'spade' | 'diamond' | 'goldenCrown';
  accentColor: string;
}) {
  const isGoldenCard = suit === 'goldenCrown';

  return (
    <g className="svg-card-reveal">
      <rect
        x="-8"
        y="-11.5"
        width="16"
        height="23"
        rx="2.5"
        fill={isGoldenCard ? '#fef3c7' : '#fffbeb'}
        stroke={isGoldenCard ? '#f59e0b' : '#eab308'}
        strokeWidth={isGoldenCard ? '1.3' : '1.1'}
      />
      {isGoldenCard && (
        <rect
          x="-6.4"
          y="-9.9"
          width="12.8"
          height="19.8"
          rx="1.6"
          fill="none"
          stroke="#d97706"
          strokeOpacity="0.45"
          strokeWidth="0.55"
        />
      )}
      <text
        x="-5.4"
        y="-5.6"
        fontSize="5"
        fontWeight="700"
        fill={accentColor}
        fontFamily="ui-sans-serif, system-ui, sans-serif"
      >
        {isGoldenCard ? 'K' : 'A'}
      </text>
      {suit === 'diamond' ? (
        <polygon
          points="0,-4.2 3.5,0.6 0,5.4 -3.5,0.6"
          fill={accentColor}
        />
      ) : suit === 'spade' ? (
        <path
          d="M 0 -4.2 C -3.9 -0.8 -4.3 2.3 -1.8 2.7 C -0.8 2.8 -0.3 2.1 0 1.5 C 0.3 2.1 0.8 2.8 1.8 2.7 C 4.3 2.3 3.9 -0.8 0 -4.2 Z M -1.5 4.6 L 1.5 4.6 L 0.55 2 L -0.55 2 Z"
          fill={accentColor}
        />
      ) : (
        <g fill={accentColor}>
          <polygon points="-4.3,2.6 -4.9,-2.2 -1.9,0.5 0,-3.6 1.9,0.5 4.9,-2.2 4.3,2.6" />
          <rect x="-4.1" y="3.2" width="8.2" height="1.4" rx="0.5" />
        </g>
      )}
    </g>
  );
}

interface PokerChipStackProps {
  count: number;
  palette: ChipPalette;
  topAccentPalette?: ChipPalette;
  topAccentCount?: number;
  dropFromIndex?: number;
  dropPhaseKey?: string;
  baseDelayMs?: number;
  enlarged: boolean;
  pulsing: boolean;
  showCleanCheck: boolean;
}

function PokerChipStack({
  count,
  palette,
  topAccentPalette,
  topAccentCount = 0,
  dropFromIndex,
  dropPhaseKey = 'steady',
  baseDelayMs = 0,
  enlarged,
  pulsing,
  showCleanCheck,
}: PokerChipStackProps) {
  const clampedCount = Math.max(0, Math.min(6, Math.round(count)));
  if (clampedCount === 0) {
    return null;
  }

  return (
    <g
      className={`chip-stack-group ${pulsing ? 'svg-chip-pulse' : ''}`}
      style={{ transform: enlarged ? 'scale(1.18)' : 'scale(1)' }}
    >
      {Array.from({ length: clampedCount }).map((_, idx) => {
        const isTopDisk = idx === clampedCount - 1;
        const useAccent =
          topAccentPalette !== undefined && idx >= clampedCount - topAccentCount;
        const diskPalette = useAccent ? topAccentPalette : palette;
        const cy = 3.2 - idx * 2.55;
        const shouldDrop = dropFromIndex !== undefined && idx >= dropFromIndex;
        const delayMs = baseDelayMs + Math.max(0, idx - (dropFromIndex ?? 0)) * 55;

        return (
          <g
            key={shouldDrop ? `${dropPhaseKey}-disk-${idx}` : `disk-${idx}`}
            className={shouldDrop ? 'svg-chip-drop' : undefined}
            style={shouldDrop ? { animationDelay: `${delayMs}ms` } : undefined}
          >
            {/* Shaded isometric cylinder rim */}
            <circle cx="0" cy={cy + 0.9} r="6.1" fill={diskPalette.shade} />
            {/* Chip face with casino edge stripes */}
            <circle
              cx="0"
              cy={cy}
              r="6.1"
              fill={diskPalette.main}
              stroke="#faf6eb"
              strokeWidth={isTopDisk ? '1.22' : '0.88'}
              strokeDasharray="2.2 2.2"
            />
            {isTopDisk && (
              <circle
                cx="0"
                cy={cy}
                r="3.5"
                fill="none"
                stroke="#faf6eb"
                strokeOpacity="0.58"
                strokeWidth="0.65"
              />
            )}
            {isTopDisk && showCleanCheck && (
              <path
                d={`M -2.1 ${cy} L -0.6 ${cy + 1.5} L 2.3 ${cy - 1.5}`}
                fill="none"
                stroke="#ffffff"
                strokeWidth="1.35"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            )}
          </g>
        );
      })}
    </g>
  );
}

function SingleBettingChip({ palette }: { palette: ChipPalette }) {
  return (
    <g>
      <circle cx="0" cy="0.9" r="5" fill={palette.shade} />
      <circle
        cx="0"
        cy="0"
        r="5"
        fill={palette.main}
        stroke="#faf6eb"
        strokeWidth="1.1"
        strokeDasharray="2 2"
      />
      <circle
        cx="0"
        cy="0"
        r="2.6"
        fill="none"
        stroke="#faf6eb"
        strokeOpacity="0.6"
        strokeWidth="0.55"
      />
    </g>
  );
}

export function PokerTableStage({
  data,
  frame,
  totalFrames,
  triangleScores,
}: PokerTableStageProps) {
  const { players, edges, trace } = data;
  const resolvedTriangleScores = triangleScores ?? trace.triangleScores;

  // Build seat positions evenly around the oval rail, leaving 12 o'clock open for the Dealer Rack.
  const seats = useMemo<SeatGeometry[]>(() => {
    const count = players.length;
    const dealerHalfGap = 0.26;
    const startAngle = -Math.PI / 2 + dealerHalfGap;
    const totalArc = 2 * Math.PI - 2 * dealerHalfGap;

    return players.map((player, idx) => {
      const theta =
        count > 1 ? startAngle + (idx / (count - 1)) * totalArc : Math.PI / 2;
      const cos = Math.cos(theta);
      const sin = Math.sin(theta);
      const shortName = getShortPlayerName(players, player.id);

      return {
        id: player.id,
        seatIndex: idx,
        shortName,
        initial: getPlayerInitial(shortName),
        theta,
        cos,
        sin,
        chairX: TABLE_CX + 402 * cos,
        chairY: TABLE_CY + 220 * sin,
        chairDeg: (theta * 180) / Math.PI + 90,
        medallionX: TABLE_CX + 376 * cos,
        medallionY: TABLE_CY + 196 * sin,
        nameX: TABLE_CX + 444 * cos,
        nameY: TABLE_CY + 247 * sin,
        activeHandX: TABLE_CX + 306 * cos,
        activeHandY: TABLE_CY + 136 * sin,
        foldedHandX: TABLE_CX + 334 * cos,
        foldedHandY: TABLE_CY + 158 * sin,
        restingChipOffsetX: 19,
        restingChipOffsetY: 4,
        pushedChipOffsetX: 14 - 38 * cos,
        pushedChipOffsetY: 4 - 28 * sin,
        anteOffsetX: -52 * cos,
        anteOffsetY: -36 * sin,
      };
    });
  }, [players]);

  const seatById = useMemo<Map<number, SeatGeometry>>(() => {
    const map = new Map<number, SeatGeometry>();
    for (const seat of seats) {
      map.set(seat.id, seat);
    }
    return map;
  }, [seats]);

  const edgeLookup = useMemo<Set<string>>(() => {
    const set = new Set<string>();
    for (const [u, v] of edges) {
      set.add(edgeKey(u, v));
    }
    return set;
  }, [edges]);

  // Map player id -> color class index & group size during coloring phase.
  const colorInfoById = useMemo<Map<number, { groupIdx: number; groupSize: number }>>(() => {
    const map = new Map<number, { groupIdx: number; groupSize: number }>();
    frame.colorClasses.forEach((group, groupIdx) => {
      for (const pid of group) {
        map.set(pid, { groupIdx, groupSize: group.length });
      }
    });
    return map;
  }, [frame.colorClasses]);

  // Maximum triangle score across surviving suspects for proportional 2..6 chip height.
  const maxTriangleScore = useMemo<number>(() => {
    let maxScore = 0;
    for (const id of frame.aliveIds) {
      const val = resolvedTriangleScores[id] ?? 0;
      if (val > maxScore) {
        maxScore = val;
      }
    }
    return maxScore;
  }, [frame.aliveIds, resolvedTriangleScores]);

  // Compute ONLY active story signal arcs (strictly zero static graph hairball!).
  const signalArcs = useMemo<SignalArcSpec[]>(() => {
    const arcs: SignalArcSpec[] = [];
    const seen = new Set<string>();

    const pushArc = (
      a: number,
      b: number,
      variant: SignalArcSpec['variant'],
      requireEdge = true,
    ) => {
      if (a === b) {
        return;
      }
      const key = edgeKey(a, b);
      if (seen.has(key)) {
        return;
      }
      if (requireEdge && !edgeLookup.has(key)) {
        return;
      }
      seen.add(key);
      arcs.push({ key: `${variant}-${key}`, fromId: a, toId: b, variant });
    };

    if (frame.kind === 'triangles') {
      const top = frame.highlightedIds.slice(0, 4);
      for (let i = 0; i < top.length; i += 1) {
        for (let j = i + 1; j < top.length; j += 1) {
          pushArc(top[i], top[j], 'gold-dashed', true);
        }
      }
    } else if (frame.kind === 'greedy') {
      const clique = frame.cliqueIds;
      for (let i = 0; i < clique.length; i += 1) {
        for (let j = i + 1; j < clique.length; j += 1) {
          pushArc(clique[i], clique[j], 'gold-solid', false);
        }
      }
      const chosen = frame.greedyStep?.chosen;
      if (chosen !== undefined) {
        for (const cand of frame.candidateIds.slice(0, 5)) {
          pushArc(chosen, cand, 'candidate-dotted', true);
        }
      }
    } else if (frame.kind === 'repair') {
      const clique = frame.cliqueIds;
      for (let i = 0; i < clique.length; i += 1) {
        for (let j = i + 1; j < clique.length; j += 1) {
          pushArc(clique[i], clique[j], 'gold-solid', false);
        }
      }
      if (frame.evictedId !== null) {
        for (const member of clique) {
          pushArc(frame.evictedId, member, 'evicted-crimson', true);
        }
      }
    } else if (frame.kind === 'verdict' && frame.verdictFound === true) {
      const winners = frame.cliqueIds;
      for (let i = 0; i < winners.length; i += 1) {
        for (let j = i + 1; j < winners.length; j += 1) {
          pushArc(winners[i], winners[j], 'gold-bold', false);
        }
      }
    }

    return arcs;
  }, [frame, edgeLookup]);

  const prunedSet = useMemo(() => new Set<number>(frame.prunedIds), [frame.prunedIds]);
  const newlyPrunedSet = useMemo(
    () => new Set<number>(frame.newlyPrunedIds),
    [frame.newlyPrunedIds],
  );
  const cliqueSet = useMemo(() => new Set<number>(frame.cliqueIds), [frame.cliqueIds]);
  const candidateSet = useMemo(
    () => new Set<number>(frame.candidateIds),
    [frame.candidateIds],
  );
  const highlightSet = useMemo(
    () => new Set<number>(frame.highlightedIds),
    [frame.highlightedIds],
  );

  const plaque = getCenterPlaqueCopy(frame, data, totalFrames);

  const plaqueBorderColor =
    plaque.tone === 'gold'
      ? '#facc15'
      : plaque.tone === 'clean'
        ? '#4ade80'
        : plaque.tone === 'alert'
          ? '#f59e0b'
          : '#c9a227';

  return (
    <div className="w-full h-full flex items-center justify-center">
      <svg
        viewBox="0 0 1000 620"
        className="w-full max-w-[1140px] max-h-[calc(100vh-128px)] select-none drop-shadow-2xl"
        role="img"
        aria-label={plaque.caption}
      >
        <defs>
          <radialGradient id="pokerWoodRail" cx="50%" cy="45%" r="60%">
            <stop offset="0%" stopColor="#6b3f21" />
            <stop offset="72%" stopColor="#4e2e18" />
            <stop offset="100%" stopColor="#371f0f" />
          </radialGradient>

          <radialGradient id="pokerBaizeFelt" cx="50%" cy="47%" r="58%">
            <stop offset="0%" stopColor="#1f7d48" />
            <stop offset="62%" stopColor="#166238" />
            <stop offset="100%" stopColor="#10492a" />
          </radialGradient>

          <radialGradient id="goldSpotlightGlow" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stopColor="#facc15" stopOpacity="0.44" />
            <stop offset="65%" stopColor="#eab308" stopOpacity="0.16" />
            <stop offset="100%" stopColor="#eab308" stopOpacity="0" />
          </radialGradient>

          <radialGradient id="crimsonSpotlightGlow" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stopColor="#ef4444" stopOpacity="0.42" />
            <stop offset="70%" stopColor="#dc2626" stopOpacity="0.14" />
            <stop offset="100%" stopColor="#dc2626" stopOpacity="0" />
          </radialGradient>
        </defs>

        {/* Soft floor shadow beneath the entire oval poker table */}
        <ellipse
          cx={TABLE_CX}
          cy={TABLE_CY + 14}
          rx="412"
          ry="228"
          fill="#020906"
          opacity="0.72"
        />

        {/* 1. Player Chairs tucked under the outer mahogany rail */}
        <g aria-hidden="true">
          {seats.map((seat) => {
            const isPruned = prunedSet.has(seat.id);
            return (
              <g
                key={`chair-${seat.id}`}
                transform={`translate(${seat.chairX}, ${seat.chairY}) rotate(${seat.chairDeg})`}
                opacity={isPruned ? 0.42 : 0.95}
              >
                <rect
                  x="-17"
                  y="-7"
                  width="34"
                  height="13"
                  rx="5.5"
                  fill="#3b2010"
                  stroke="#6e4226"
                  strokeWidth="1.3"
                />
                <rect
                  x="-13"
                  y="-4.5"
                  width="26"
                  height="6"
                  rx="3"
                  fill="#553019"
                />
              </g>
            );
          })}
        </g>

        {/* 2. Oval Poker Table Architecture */}
        <g aria-hidden="true">
          {/* Outer Mahogany Wood Rail */}
          <ellipse
            cx={TABLE_CX}
            cy={TABLE_CY}
            rx="392"
            ry="212"
            fill="url(#pokerWoodRail)"
            stroke="#2a160a"
            strokeWidth="3"
          />
          {/* Warm wood bevel highlight */}
          <ellipse
            cx={TABLE_CX}
            cy={TABLE_CY}
            rx="383"
            ry="203"
            fill="none"
            stroke="#7c4d2b"
            strokeWidth="1.6"
            strokeOpacity="0.75"
          />

          {/* 8 Brass Rail Studs */}
          {[32, 70, 110, 148, 212, 250, 290, 328].map((deg) => {
            const rad = (deg * Math.PI) / 180;
            const sx = TABLE_CX + 377 * Math.cos(rad);
            const sy = TABLE_CY + 197 * Math.sin(rad);
            return (
              <g key={`stud-${deg}`}>
                <circle cx={sx} cy={sy} r="3" fill="#b88917" />
                <circle cx={sx - 0.5} cy={sy - 0.5} r="1.7" fill="#fde047" />
              </g>
            );
          })}

          {/* Inner Dark Leather Padded Rim */}
          <ellipse
            cx={TABLE_CX}
            cy={TABLE_CY}
            rx="362"
            ry="182"
            fill="#1b1410"
            stroke="#0d0907"
            strokeWidth="2"
          />

          {/* Outer Baize Felt Trim */}
          <ellipse
            cx={TABLE_CX}
            cy={TABLE_CY}
            rx="350"
            ry="170"
            fill="#14532d"
          />

          {/* Illuminated Lush Casino Green Baize Felt */}
          <ellipse
            cx={TABLE_CX}
            cy={TABLE_CY}
            rx="346"
            ry="166"
            fill="url(#pokerBaizeFelt)"
          />

          {/* Subtle Cream/Gold Betting Line Inset */}
          <ellipse
            cx={TABLE_CX}
            cy={TABLE_CY}
            rx="272"
            ry="110"
            fill="none"
            stroke="#d4af37"
            strokeOpacity="0.34"
            strokeWidth="1.5"
          />
          {/* Small brass diamond accents on left & right poles of betting line */}
          <polygon
            points={`${TABLE_CX - 272},${TABLE_CY - 4} ${TABLE_CX - 268},${TABLE_CY} ${TABLE_CX - 272},${TABLE_CY + 4} ${TABLE_CX - 276},${TABLE_CY}`}
            fill="#d4af37"
            opacity="0.45"
          />
          <polygon
            points={`${TABLE_CX + 272},${TABLE_CY - 4} ${TABLE_CX + 276},${TABLE_CY} ${TABLE_CX + 272},${TABLE_CY + 4} ${TABLE_CX + 268},${TABLE_CY}`}
            fill="#d4af37"
            opacity="0.45"
          />

          {/* Top-Center Dealer Spot: Chip Rack + Shoe of Ivory Cards */}
          <g transform={`translate(${TABLE_CX - 54}, ${TABLE_CY - 196})`}>
            {/* Dealer Chip Rack */}
            <rect
              x="0"
              y="0"
              width="74"
              height="22"
              rx="4"
              fill="#1d130c"
              stroke="#c9a227"
              strokeWidth="1.2"
            />
            {[
              { x: 6, main: '#ef4444', dark: '#991b1b' },
              { x: 23, main: '#3b82f6', dark: '#1e3a8a' },
              { x: 40, main: '#eab308', dark: '#854d0e' },
              { x: 57, main: '#10b981', dark: '#065f46' },
            ].map((tube, idx) => (
              <g key={idx} transform={`translate(${tube.x}, 3)`}>
                <rect x="0" y="0" width="11" height="16" rx="1.5" fill="#0f0906" />
                {[1, 4, 7, 10, 13].map((cy) => (
                  <rect
                    key={cy}
                    x="1"
                    y={cy}
                    width="9"
                    height="2.1"
                    rx="0.6"
                    fill={cy % 2 === 0 ? tube.dark : tube.main}
                  />
                ))}
              </g>
            ))}

            {/* Card Shoe / Ivory Deck beside Rack */}
            <g transform="translate(84, -2)">
              <rect
                x="2.2"
                y="2.2"
                width="17"
                height="24"
                rx="2.5"
                fill="#cfc5ad"
              />
              <rect
                x="1.1"
                y="1.1"
                width="17"
                height="24"
                rx="2.5"
                fill="#e5dec9"
              />
              <rect
                x="0"
                y="0"
                width="17"
                height="24"
                rx="2.5"
                fill="#faf6eb"
                stroke="#c9a227"
                strokeWidth="0.8"
              />
              <rect
                x="2"
                y="2"
                width="13"
                height="20"
                rx="1.5"
                fill="#991b1b"
              />
              <polygon
                points="8.5,8 11.5,12 8.5,16 5.5,12"
                fill="#d4af37"
              />
            </g>
          </g>
        </g>

        {/* 3. Active Signal Arcs across the Green Felt (Zero static hairball!) */}
        <g aria-hidden="true">
          {signalArcs.map((arc) => {
            const fromSeat = seatById.get(arc.fromId);
            const toSeat = seatById.get(arc.toId);
            if (!fromSeat || !toSeat) {
              return null;
            }

            const x1 = prunedSet.has(fromSeat.id) ? fromSeat.foldedHandX : fromSeat.activeHandX;
            const y1 = prunedSet.has(fromSeat.id) ? fromSeat.foldedHandY : fromSeat.activeHandY;
            const x2 = prunedSet.has(toSeat.id) ? toSeat.foldedHandX : toSeat.activeHandX;
            const y2 = prunedSet.has(toSeat.id) ? toSeat.foldedHandY : toSeat.activeHandY;

            const midX = (x1 + x2) / 2;
            const midY = (y1 + y2) / 2;
            const ctrlX = midX * 0.64 + TABLE_CX * 0.36;
            const ctrlY = midY * 0.64 + TABLE_CY * 0.36;
            const pathD = `M ${x1} ${y1} Q ${ctrlX} ${ctrlY} ${x2} ${y2}`;

            if (arc.variant === 'gold-bold') {
              return (
                <g key={arc.key}>
                  <path
                    d={pathD}
                    fill="none"
                    stroke="#eab308"
                    strokeWidth="7"
                    strokeOpacity="0.24"
                    strokeLinecap="round"
                  />
                  <path
                    d={pathD}
                    fill="none"
                    stroke="#fde047"
                    strokeWidth="2.6"
                    strokeOpacity="0.96"
                    strokeLinecap="round"
                  />
                </g>
              );
            }

            if (arc.variant === 'gold-solid') {
              return (
                <path
                  key={arc.key}
                  d={pathD}
                  fill="none"
                  stroke="#facc15"
                  strokeWidth="2.2"
                  strokeOpacity="0.88"
                  strokeLinecap="round"
                />
              );
            }

            if (arc.variant === 'gold-dashed') {
              return (
                <path
                  key={arc.key}
                  d={pathD}
                  fill="none"
                  stroke="#fde047"
                  strokeWidth="1.9"
                  strokeDasharray="6 5"
                  strokeOpacity="0.82"
                  strokeLinecap="round"
                  className="svg-signal-flow"
                />
              );
            }

            if (arc.variant === 'evicted-crimson') {
              return (
                <path
                  key={arc.key}
                  d={pathD}
                  fill="none"
                  stroke="#ef4444"
                  strokeWidth="1.9"
                  strokeDasharray="5 5"
                  strokeOpacity="0.78"
                  strokeLinecap="round"
                />
              );
            }

            return (
              <path
                key={arc.key}
                d={pathD}
                fill="none"
                stroke="#fef08a"
                strokeWidth="1.4"
                strokeDasharray="3 5"
                strokeOpacity="0.44"
                strokeLinecap="round"
              />
            );
          })}
        </g>

        {/* 4. Seated Players: Rail Medallions, Nameplates, Tactile Cards & Dynamic Chip Stacks */}
        <g>
          {seats.map((seat) => {
            const isIntro = frame.kind === 'intro';
            const isPruned = prunedSet.has(seat.id);
            const isNewlyPruned = newlyPrunedSet.has(seat.id) && frame.kind === 'kcore';
            const inClique = cliqueSet.has(seat.id);
            const isCandidate =
              frame.kind === 'greedy' && candidateSet.has(seat.id) && !inClique && !isPruned;
            const isNewlyChosenGreedy =
              frame.kind === 'greedy' &&
              inClique &&
              (frame.greedyStep?.chosen === seat.id || highlightSet.has(seat.id));
            const isEvicted = frame.kind === 'repair' && frame.evictedId === seat.id;
            const isInserted = frame.kind === 'repair' && frame.insertedId === seat.id;
            const isTrianglePhase = frame.kind === 'triangles' && !isPruned;
            const isTriangleLead = isTrianglePhase && highlightSet.has(seat.id);
            const isCaughtVerdict =
              frame.kind === 'verdict' && frame.verdictFound === true && inClique;
            const isCleanVerdictAlive =
              frame.kind === 'verdict' && frame.verdictFound === false && !isPruned;
            const isBystanderOnCaughtVerdict =
              frame.kind === 'verdict' && frame.verdictFound === true && !inClique;

            const isSpotlight =
              isCaughtVerdict ||
              ((frame.kind === 'greedy' || frame.kind === 'repair') && inClique) ||
              isInserted ||
              isTriangleLead;

            // 3rd extra golden card accumulates on active clique suspects & caught syndicate!
            const hasThirdCard =
              !isPruned &&
              !isEvicted &&
              (isCaughtVerdict ||
                ((frame.kind === 'greedy' || frame.kind === 'repair') && inClique));
            const isNewlyDealtThirdCard =
              hasThirdCard && (isNewlyChosenGreedy || isInserted);

            // Base 2 cards reveal state:
            // - Verdict caught: all 3 cards face-up (Royal fan: Spade Ace + Diamond Ace + Golden King)
            // - Greedy / repair active clique: 1st card face-down, 2nd card Diamond Ace, 3rd card Golden King
            const flipBothBaseCards = isCaughtVerdict;
            const flipSecondCard =
              !flipBothBaseCards &&
              !isPruned &&
              ((frame.kind === 'greedy' && inClique) ||
                (frame.kind === 'repair' && inClique));

            // Coloring phase info:
            const colorInfo = colorInfoById.get(seat.id);
            const isColoringStep = frame.kind === 'coloring' && colorInfo !== undefined && !isPruned;
            const hasColorPalette = colorInfo !== undefined && !isPruned;
            const colorGroupPalette =
              colorInfo !== undefined
                ? (COLOR_GROUP_CHIPS[colorInfo.groupIdx % COLOR_GROUP_CHIPS.length] ??
                  DEFAULT_ACTIVE_CHIP)
                : DEFAULT_ACTIVE_CHIP;

            // Dynamic physical chip stack count (0..6) & drop-in / deal behavior per phase:
            let chipCount = 2;
            let chipPalette: ChipPalette = DEFAULT_ACTIVE_CHIP;
            let topAccentPalette: ChipPalette | undefined;
            let topAccentCount = 0;
            let dropFromIndex: number | undefined;
            let dropPhaseKey = 'steady';
            let dropBaseDelayMs = 0;

            if (isPruned) {
              // Retired players lose their chips on kcore and stay at 0 chips.
              chipCount = 0;
            } else if (frame.kind === 'intro') {
              chipCount = 2;
              chipPalette = DEFAULT_ACTIVE_CHIP;
            } else if (frame.kind === 'kcore') {
              // Surviving suspects visibly gain +1 emerald chip (3 total) with drop-in.
              chipCount = 3;
              chipPalette = DEFAULT_ACTIVE_CHIP;
              dropFromIndex = 2;
              dropPhaseKey = 'kcore';
              dropBaseDelayMs = seat.seatIndex * 24;
            } else if (frame.kind === 'triangles') {
              // Stack grows to 2..6 proportional to triangleScores[id] relative to table max.
              const rawTri = resolvedTriangleScores[seat.id] ?? 0;
              chipCount =
                maxTriangleScore > 0
                  ? Math.max(2, Math.min(6, 2 + Math.round((rawTri / maxTriangleScore) * 4)))
                  : 2;
              chipPalette = DEFAULT_ACTIVE_CHIP;
              dropFromIndex = 2;
              dropPhaseKey = 'triangles';
              dropBaseDelayMs = seat.seatIndex * 26;
              if (isTriangleLead) {
                topAccentPalette = GOLD_WINNER_CHIP;
                topAccentCount = Math.min(2, Math.max(1, chipCount - 1));
              }
            } else if (frame.kind === 'coloring') {
              chipCount = colorInfo && colorInfo.groupSize >= 3 ? 4 : 3;
              chipPalette = colorGroupPalette;
            } else if (frame.kind === 'greedy') {
              if (inClique) {
                chipCount = 5;
                chipPalette = GOLD_WINNER_CHIP;
                if (isNewlyChosenGreedy) {
                  dropFromIndex = 3;
                  dropPhaseKey = `greedy-${frame.id}`;
                }
              } else if (isCandidate) {
                chipCount = 3;
                chipPalette = DEFAULT_ACTIVE_CHIP;
              } else {
                chipCount = 2;
                chipPalette = DEFAULT_ACTIVE_CHIP;
              }
            } else if (frame.kind === 'repair') {
              if (isEvicted) {
                chipCount = 2;
                chipPalette = EVICTED_CHIP;
              } else if (inClique) {
                chipCount = 5;
                chipPalette = GOLD_WINNER_CHIP;
                if (isInserted) {
                  dropFromIndex = 2;
                  dropPhaseKey = `repair-${frame.id}`;
                }
              } else {
                chipCount = 2;
                chipPalette = DEFAULT_ACTIVE_CHIP;
              }
            } else if (frame.kind === 'verdict') {
              if (frame.verdictFound === true) {
                if (inClique) {
                  chipCount = 6;
                  chipPalette = GOLD_WINNER_CHIP;
                  dropFromIndex = 5;
                  dropPhaseKey = 'verdict-win';
                  dropBaseDelayMs = seat.seatIndex * 30;
                } else {
                  chipCount = 2;
                  chipPalette = DEFAULT_ACTIVE_CHIP;
                }
              } else {
                chipCount = 2;
                chipPalette = hasColorPalette ? colorGroupPalette : CLEAN_CHIP;
              }
            }

            // Push tall gold stack forward across the gold betting line when in clique / caught!
            const pushStackAcrossLine =
              !isPruned &&
              !isEvicted &&
              (isCaughtVerdict ||
                ((frame.kind === 'greedy' || frame.kind === 'repair') && inClique));

            const chipOffsetX = pushStackAcrossLine
              ? seat.pushedChipOffsetX
              : seat.restingChipOffsetX;
            const chipOffsetY = pushStackAcrossLine
              ? seat.pushedChipOffsetY
              : seat.restingChipOffsetY;

            // Betting-line single ante / group marker token chip:
            // - Coloring: vivid group-colored dealer token pushed onto the inner betting line
            // - Greedy: remaining candidateIds push a bright emerald ante chip into the pot
            // - Verdict (found): caught cheaters push a golden ante chip into the pot
            const showBettingToken =
              !isPruned &&
              (isColoringStep || isCandidate || isCaughtVerdict);
            const bettingTokenPalette: ChipPalette = isCaughtVerdict
              ? GOLD_WINNER_CHIP
              : isColoringStep
                ? colorGroupPalette
                : DEFAULT_ACTIVE_CHIP;

            const handX = isPruned ? seat.foldedHandX : seat.activeHandX;
            const handY = isPruned ? seat.foldedHandY : seat.activeHandY;
            const handOpacity = isPruned
              ? 0.28
              : isBystanderOnCaughtVerdict
                ? 0.36
                : 1;

            const pillWidth = Math.max(46, seat.shortName.length * 7.2 + 16);

            // Relative vectors from the Top-Center Dealer Shoe / Rack for physical deal animations:
            const introCardsDealStyle = buildDealStyle(
              DEALER_SHOE_X - handX,
              DEALER_SHOE_Y - handY,
              seat.seatIndex * 34,
            );
            const introChipsDealStyle = buildDealStyle(
              DEALER_RACK_X - (handX + chipOffsetX),
              DEALER_RACK_Y - (handY + chipOffsetY),
              seat.seatIndex * 34 + 60,
            );
            const coloringDealStyle = buildDealStyle(
              DEALER_RACK_X - (handX + chipOffsetX),
              DEALER_RACK_Y - (handY + chipOffsetY),
              seat.seatIndex * 45,
            );
            const coloringTokenDealStyle = buildDealStyle(
              DEALER_RACK_X - (handX + seat.anteOffsetX),
              DEALER_RACK_Y - (handY + seat.anteOffsetY),
              seat.seatIndex * 45 + 50,
            );
            const thirdCardDealStyle = buildDealStyle(
              DEALER_SHOE_X - (handX + 10),
              DEALER_SHOE_Y - (handY + 1),
              0,
            );
            const newlyChosenChipDealStyle = buildDealStyle(
              DEALER_RACK_X - (handX + chipOffsetX),
              DEALER_RACK_Y - (handY + chipOffsetY),
              45,
            );

            return (
              <g key={`seat-${seat.id}`}>
                {/* Avatar Medallion on the Mahogany Rail */}
                <g
                  transform={`translate(${seat.medallionX}, ${seat.medallionY})`}
                  opacity={isPruned ? 0.38 : isBystanderOnCaughtVerdict ? 0.48 : 1}
                >
                  <circle
                    cx="0"
                    cy="0"
                    r="11"
                    fill={
                      isCaughtVerdict || isSpotlight
                        ? '#3b2207'
                        : isEvicted
                          ? '#3f1111'
                          : '#0d291b'
                    }
                    stroke={
                      isCaughtVerdict || isSpotlight
                        ? '#facc15'
                        : isEvicted
                          ? '#ef4444'
                          : '#c9a227'
                    }
                    strokeWidth={isCaughtVerdict || isSpotlight ? '1.8' : '1.2'}
                  />
                  <text
                    x="0"
                    y="3.8"
                    textAnchor="middle"
                    fontSize="10.5"
                    fontWeight="700"
                    fill={isCaughtVerdict || isSpotlight ? '#fef08a' : '#f5efe0'}
                    fontFamily="ui-sans-serif, system-ui, sans-serif"
                  >
                    {seat.initial}
                  </text>
                </g>

                {/* Short Player Nameplate outside the Rail */}
                <g
                  transform={`translate(${seat.nameX}, ${seat.nameY})`}
                  opacity={isPruned ? 0.34 : isBystanderOnCaughtVerdict ? 0.45 : 1}
                >
                  <rect
                    x={-pillWidth / 2}
                    y="-9.5"
                    width={pillWidth}
                    height="19"
                    rx="9.5"
                    fill={
                      isCaughtVerdict
                        ? '#facc15'
                        : isEvicted
                          ? '#7f1d1d'
                          : isSpotlight
                            ? '#133b26'
                            : '#092015'
                    }
                    stroke={
                      isCaughtVerdict
                        ? '#fef9c3'
                        : isEvicted
                          ? '#ef4444'
                          : isSpotlight
                            ? '#facc15'
                            : '#c9a227'
                    }
                    strokeOpacity={isCaughtVerdict || isSpotlight || isEvicted ? 0.95 : 0.45}
                    strokeWidth={isCaughtVerdict ? '1.4' : '1'}
                  />
                  <text
                    x="0"
                    y="3.8"
                    textAnchor="middle"
                    fontSize="10.8"
                    fontWeight={isCaughtVerdict || isSpotlight ? '700' : '600'}
                    fill={
                      isCaughtVerdict
                        ? '#1c1408'
                        : isEvicted
                          ? '#fecaca'
                          : isSpotlight
                            ? '#fef08a'
                            : '#f5efe0'
                    }
                    fontFamily="ui-sans-serif, system-ui, sans-serif"
                  >
                    {seat.shortName}
                  </text>
                </g>

                {/* Hand on the Felt: Spotlight + 2..3 Fanned Cards + Dynamic 0..6 Chip Stack + Betting Token */}
                <g
                  className="seat-hand-group"
                  style={{
                    transform: `translate(${handX}px, ${handY}px)`,
                    opacity: handOpacity,
                  }}
                >
                  {/* Golden Spotlight Ring for active suspects or final caught cheaters */}
                  {isSpotlight && !isEvicted && (
                    <g className="svg-spotlight-pulse">
                      <circle cx="0" cy="0" r="27" fill="url(#goldSpotlightGlow)" />
                      <circle
                        cx="0"
                        cy="0"
                        r="22"
                        fill="none"
                        stroke="#facc15"
                        strokeWidth={isCaughtVerdict ? '2.1' : '1.4'}
                        strokeOpacity={isCaughtVerdict ? '0.96' : '0.72'}
                      />
                    </g>
                  )}

                  {/* Crimson Ring for evicted false lead during repair */}
                  {isEvicted && (
                    <g>
                      <circle cx="0" cy="0" r="25" fill="url(#crimsonSpotlightGlow)" />
                      <circle
                        cx="0"
                        cy="0"
                        r="20"
                        fill="none"
                        stroke="#ef4444"
                        strokeWidth="1.7"
                        strokeDasharray="4 3"
                      />
                    </g>
                  )}

                  {/* Betting Line Ante / Group Token Chip (slides forward into pot or pulls back) */}
                  <g
                    className="ante-chip-mover"
                    style={{
                      transform: showBettingToken
                        ? `translate(${seat.anteOffsetX}px, ${seat.anteOffsetY}px) scale(1)`
                        : 'translate(0px, 0px) scale(0.45)',
                      opacity: showBettingToken ? 1 : 0,
                    }}
                  >
                    <g
                      key={isColoringStep ? `color-token-${seat.id}` : 'steady-token'}
                      className={isColoringStep ? 'svg-deal-from-dealer' : undefined}
                      style={isColoringStep ? coloringTokenDealStyle : undefined}
                    >
                      <SingleBettingChip palette={bettingTokenPalette} />
                    </g>
                  </g>

                  {/* Base 2 Playing Cards (stagger-dealt from the Dealer Shoe on intro) */}
                  <g
                    key={isIntro ? `intro-cards-${seat.id}` : 'table-cards'}
                    className={isIntro ? 'svg-card-deal-from-dealer' : undefined}
                    style={isIntro ? introCardsDealStyle : undefined}
                  >
                    {/* Card 1 (Left) */}
                    <g
                      transform={
                        isPruned
                          ? 'translate(-7, 1) rotate(-20)'
                          : hasThirdCard
                            ? 'translate(-10, 1) rotate(-15)'
                            : 'translate(-8, 0) rotate(-9)'
                      }
                    >
                      {flipBothBaseCards ? (
                        <MiniCardFaceUp suit="spade" accentColor="#18181b" />
                      ) : (
                        <MiniCardBack folded={isPruned} />
                      )}
                    </g>

                    {/* Card 2 (Center / Right) */}
                    <g
                      transform={
                        isPruned
                          ? 'translate(2, 2) rotate(-7)'
                          : hasThirdCard
                            ? 'translate(0, -1) rotate(2)'
                            : 'translate(3, 0) rotate(9)'
                      }
                    >
                      {flipBothBaseCards || flipSecondCard ? (
                        <MiniCardFaceUp suit="diamond" accentColor="#dc2626" />
                      ) : (
                        <MiniCardBack folded={isPruned} />
                      )}
                    </g>
                  </g>

                  {/* Extra 3rd Face-Up Golden Royal Card (dealt from Dealer Shoe onto chosen/inserted suspects) */}
                  {hasThirdCard && (
                    <g
                      key="third-golden-card"
                      className={isNewlyDealtThirdCard ? 'svg-card-deal-from-dealer' : undefined}
                      style={isNewlyDealtThirdCard ? thirdCardDealStyle : undefined}
                    >
                      <g transform="translate(10, 1) rotate(19)">
                        <MiniCardFaceUp suit="goldenCrown" accentColor="#b45309" />
                      </g>
                    </g>
                  )}

                  {/* Dynamic Stacked Poker Chips (0..6 disks, slides across betting line when active in clique) */}
                  <g
                    className="chip-stack-mover"
                    style={{
                      transform: `translate(${chipOffsetX}px, ${chipOffsetY}px)`,
                      opacity: chipCount > 0 ? 1 : 0,
                    }}
                  >
                    <g
                      key={
                        isIntro
                          ? `intro-chips-${seat.id}`
                          : isColoringStep
                            ? `color-chips-${seat.id}`
                            : isNewlyDealtThirdCard
                              ? `deal-gold-chips-${frame.id}-${seat.id}`
                              : 'steady-chips'
                      }
                      className={
                        isIntro || isColoringStep || isNewlyDealtThirdCard
                          ? 'svg-deal-from-dealer'
                          : undefined
                      }
                      style={
                        isIntro
                          ? introChipsDealStyle
                          : isColoringStep
                            ? coloringDealStyle
                            : isNewlyDealtThirdCard
                              ? newlyChosenChipDealStyle
                              : undefined
                      }
                    >
                      <PokerChipStack
                        count={chipCount}
                        palette={chipPalette}
                        topAccentPalette={topAccentPalette}
                        topAccentCount={topAccentCount}
                        dropFromIndex={dropFromIndex}
                        dropPhaseKey={dropPhaseKey}
                        baseDelayMs={dropBaseDelayMs}
                        enlarged={isColoringStep || isCaughtVerdict}
                        pulsing={isColoringStep || isCaughtVerdict}
                        showCleanCheck={isCleanVerdictAlive}
                      />
                    </g>
                  </g>

                  {/* Tiny "PASO" folded tag only when newly pruned in kcore */}
                  {isNewlyPruned && (
                    <g transform="translate(-2, -17)">
                      <rect
                        x="-16"
                        y="-6.5"
                        width="32"
                        height="13"
                        rx="6.5"
                        fill="#1e293b"
                        stroke="#94a3b8"
                        strokeWidth="0.8"
                      />
                      <text
                        x="0"
                        y="3"
                        textAnchor="middle"
                        fontSize="8"
                        fontWeight="700"
                        letterSpacing="0.06em"
                        fill="#e2e8f0"
                        fontFamily="ui-sans-serif, system-ui, sans-serif"
                      >
                        PASO
                      </text>
                    </g>
                  )}

                  {/* Tiny "FUERA" stamp on evicted decoy during repair */}
                  {isEvicted && (
                    <g transform="translate(-2, -17)">
                      <rect
                        x="-19"
                        y="-7"
                        width="38"
                        height="14"
                        rx="7"
                        fill="#dc2626"
                        stroke="#fecaca"
                        strokeWidth="0.9"
                      />
                      <text
                        x="0"
                        y="3.2"
                        textAnchor="middle"
                        fontSize="8"
                        fontWeight="800"
                        letterSpacing="0.06em"
                        fill="#ffffff"
                        fontFamily="ui-sans-serif, system-ui, sans-serif"
                      >
                        FUERA
                      </text>
                    </g>
                  )}
                </g>
              </g>
            );
          })}
        </g>

        {/* 5. Center Felt Casino Story Plaque (Ultra-minimal 1-line Spanish caption) */}
        <g transform={`translate(${TABLE_CX}, ${TABLE_CY})`}>
          <rect
            x="-216"
            y="-33"
            width="432"
            height="66"
            rx="20"
            fill="#0b351e"
            fillOpacity="0.94"
            stroke={plaqueBorderColor}
            strokeWidth="1.5"
            strokeOpacity="0.82"
          />
          <rect
            x="-211"
            y="-28"
            width="422"
            height="56"
            rx="16"
            fill="none"
            stroke={plaqueBorderColor}
            strokeWidth="0.6"
            strokeOpacity="0.35"
          />

          <text
            x="0"
            y="-10"
            textAnchor="middle"
            fontSize="9.8"
            fontWeight="700"
            letterSpacing="0.13em"
            fill="#d4af37"
            fontFamily="ui-sans-serif, system-ui, sans-serif"
          >
            {plaque.topLabel}
          </text>

          <text
            x="0"
            y="13"
            textAnchor="middle"
            fontSize="13.8"
            fontWeight="600"
            fill={
              plaque.tone === 'gold'
                ? '#fef9c3'
                : plaque.tone === 'clean'
                  ? '#dcfce7'
                  : '#f5efe0'
            }
            fontFamily="ui-sans-serif, system-ui, sans-serif"
          >
            {plaque.caption}
          </text>
        </g>
      </svg>
    </div>
  );
}
