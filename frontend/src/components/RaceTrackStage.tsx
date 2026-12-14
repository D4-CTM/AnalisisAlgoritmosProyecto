import type { RacePlan } from '../utils/pairBetting';
import { horseOf, raceProgress } from '../utils/pairBetting';

export interface TrackPlaque {
  topLabel: string;
  caption: string;
  detail: string;
  tone: 'neutral' | 'gold' | 'clean' | 'alert';
}

interface RaceTrackStageProps {
  horses: number;
  plan: RacePlan | null;
  elapsedMs: number;
  plaque: TrackPlaque;
  highlightedHorses: ReadonlySet<number>;
}

const CX = 500;
const CY = 304;
const STRAIGHT = 380;
const INNER_R = 156;
const OUTER_R = 276;
const LANE_MARGIN = 10;
const HORSE_SCALE = 1.3;

// Closed stadium outline (two straights joined by half circles) of radius `r` around the infield center.
function stadiumPath(r: number): string {
  const left = CX - STRAIGHT / 2;
  const right = CX + STRAIGHT / 2;
  return [
    `M ${left} ${CY - r}`,
    `H ${right}`,
    `A ${r} ${r} 0 0 1 ${right} ${CY + r}`,
    `H ${left}`,
    `A ${r} ${r} 0 0 1 ${left} ${CY - r}`,
    'Z',
  ].join(' ');
}

// Radius of lane `lane` out of `lanes`, spread across the dirt band.
function laneRadius(lane: number, lanes: number): number {
  const usable = OUTER_R - INNER_R - 2 * LANE_MARGIN;
  const gap = lanes > 1 ? Math.min(17, usable / (lanes - 1)) : 0;
  const spread = gap * (lanes - 1);
  return INNER_R + LANE_MARGIN + (usable - spread) / 2 + lane * gap;
}

// Position and heading (radians) after running `fraction` of a lap at radius `r`. The lap starts at the finish
// line, in the middle of the bottom straight, and runs counterclockwise as seen from above.
function lapPoint(fraction: number, r: number): { x: number; y: number; heading: number } {
  const half = STRAIGHT / 2;
  const arc = Math.PI * r;
  const perimeter = 2 * STRAIGHT + 2 * arc;
  let d = (((fraction % 1) + 1) % 1) * perimeter;

  if (d < half) {
    return { x: CX + d, y: CY + r, heading: 0 };
  }
  d -= half;
  if (d < arc) {
    const theta = Math.PI / 2 - d / r;
    return { x: CX + half + r * Math.cos(theta), y: CY + r * Math.sin(theta), heading: theta - Math.PI / 2 };
  }
  d -= arc;
  if (d < STRAIGHT) {
    return { x: CX + half - d, y: CY - r, heading: Math.PI };
  }
  d -= STRAIGHT;
  if (d < arc) {
    const theta = -Math.PI / 2 - d / r;
    return { x: CX - half + r * Math.cos(theta), y: CY + r * Math.sin(theta), heading: theta - Math.PI / 2 };
  }
  d -= arc;
  return { x: CX - half + d, y: CY + r, heading: 0 };
}

const TONE_STROKE: Record<TrackPlaque['tone'], string> = {
  neutral: '#c9a227',
  gold: '#facc15',
  clean: '#4ade80',
  alert: '#f59e0b',
};

const TONE_TEXT: Record<TrackPlaque['tone'], string> = {
  neutral: '#f5efe0',
  gold: '#fef9c3',
  clean: '#dcfce7',
  alert: '#fde68a',
};

// A horse seen from above: body, neck and head pointing along the track, tail behind, and the jockey's silk
// with the horse's number on top, kept upright by undoing the group's rotation `deg`.
function TopDownHorse({ id, highlighted, deg }: { id: number; highlighted: boolean; deg: number }) {
  const profile = horseOf(id);
  return (
    <g>
      {highlighted && <circle cx="0" cy="0" r="17" fill="url(#raceHighlightGlow)" className="svg-spotlight-pulse" />}
      <ellipse cx="1" cy="1.5" rx="15" ry="6.5" fill="#020906" opacity="0.35" />
      <path d="M -13 0 Q -19 -2 -22 0 Q -19 2 -13 0" fill="#1c1410" />
      <ellipse cx="0" cy="0" rx="13" ry="5.6" fill={profile.coat} stroke="#1c1410" strokeWidth="0.8" />
      <ellipse cx="13" cy="0" rx="5.5" ry="2.7" fill={profile.coat} stroke="#1c1410" strokeWidth="0.7" />
      <ellipse cx="17.5" cy="0" rx="2.6" ry="1.9" fill="#1c1410" opacity="0.55" />
      <circle cx="-1" cy="0" r="5.6" fill={profile.silk} stroke="#faf6eb" strokeWidth="1.3" />
      <text
        x="-1"
        y="2.4"
        textAnchor="middle"
        fontSize="6.6"
        fontWeight="800"
        fill="#faf6eb"
        fontFamily="ui-sans-serif, system-ui, sans-serif"
        transform={`rotate(${(-deg).toFixed(2)} -1 0)`}
      >
        {id + 1}
      </text>
    </g>
  );
}

export function RaceTrackStage({ horses, plan, elapsedMs, plaque, highlightedHorses }: RaceTrackStageProps) {
  const finishInner = CY + INNER_R;
  const finishOuter = CY + OUTER_R;

  return (
    <svg
      viewBox="0 0 1000 620"
      className="w-full h-full max-h-[calc(100vh-150px)] select-none drop-shadow-2xl"
      role="img"
      aria-label={`${plaque.caption}. ${plaque.detail}`}
    >
      <defs>
        <radialGradient id="raceTurf" cx="50%" cy="48%" r="62%">
          <stop offset="0%" stopColor="#1f7d48" />
          <stop offset="70%" stopColor="#166238" />
          <stop offset="100%" stopColor="#10492a" />
        </radialGradient>
        <radialGradient id="raceDirt" cx="50%" cy="50%" r="60%">
          <stop offset="0%" stopColor="#a86c3f" />
          <stop offset="100%" stopColor="#8a5530" />
        </radialGradient>
        <radialGradient id="raceHighlightGlow" cx="50%" cy="50%" r="50%">
          <stop offset="0%" stopColor="#facc15" stopOpacity="0.6" />
          <stop offset="100%" stopColor="#facc15" stopOpacity="0" />
        </radialGradient>
        <pattern id="raceCheckered" width="8" height="8" patternUnits="userSpaceOnUse">
          <rect width="8" height="8" fill="#faf6eb" />
          <rect width="4" height="4" fill="#18181b" />
          <rect x="4" y="4" width="4" height="4" fill="#18181b" />
        </pattern>
      </defs>

      {/* 1. Mahogany grandstand frame and outer turf */}
      <rect x="8" y="8" width="984" height="604" rx="296" fill="#020906" opacity="0.55" />
      <rect x="4" y="2" width="992" height="604" rx="300" fill="#4e2e18" stroke="#734627" strokeWidth="3" />
      <path d={stadiumPath(OUTER_R + 18)} fill="url(#raceTurf)" />

      {/* 2. Dirt track with rails */}
      <path d={stadiumPath(OUTER_R)} fill="url(#raceDirt)" stroke="#faf6eb" strokeWidth="2.4" strokeOpacity="0.85" />
      {Array.from({ length: Math.max(0, horses - 1) }).map((_, lane) => {
        const r = (laneRadius(lane, horses) + laneRadius(lane + 1, horses)) / 2;
        return (
          <path
            key={lane}
            d={stadiumPath(r)}
            fill="none"
            stroke="#faf6eb"
            strokeOpacity="0.22"
            strokeWidth="1"
            strokeDasharray="7 9"
          />
        );
      })}

      {/* 3. Infield */}
      <path d={stadiumPath(INNER_R)} fill="url(#raceTurf)" stroke="#faf6eb" strokeWidth="2.4" strokeOpacity="0.85" />
      <path
        d={stadiumPath(INNER_R - 26)}
        fill="none"
        stroke="#d4af37"
        strokeOpacity="0.3"
        strokeWidth="1.2"
        strokeDasharray="2 6"
      />

      {/* 4. Finish line and flag on the bottom straight */}
      <rect x={CX - 4} y={finishInner} width="8" height={finishOuter - finishInner} fill="url(#raceCheckered)" />
      <g transform={`translate(${CX + 8}, ${finishOuter + 4})`}>
        <line x1="0" y1="0" x2="0" y2="20" stroke="#d4af37" strokeWidth="2" />
        <rect x="1" y="0" width="16" height="10" fill="url(#raceCheckered)" stroke="#18181b" strokeWidth="0.6" />
      </g>
      <text
        x={CX}
        y={finishInner - 8}
        textAnchor="middle"
        fontSize="10"
        fontWeight="700"
        letterSpacing="0.2em"
        fill="#fde68a"
        fontFamily="ui-sans-serif, system-ui, sans-serif"
      >
        META
      </text>

      {/* 5. Horses, one per lane */}
      {Array.from({ length: horses }).map((_, id) => {
        const progress = plan ? raceProgress(plan, id, elapsedMs) : 0;
        const p = lapPoint(progress, laneRadius(id, horses));
        // Before the start the field waits behind the line, nose to it.
        const x = plan ? p.x : p.x - 22 * HORSE_SCALE;
        const deg = (p.heading * 180) / Math.PI;
        return (
          <g key={id} transform={`translate(${x.toFixed(2)}, ${p.y.toFixed(2)}) rotate(${deg.toFixed(2)})`}>
            <g transform={`scale(${HORSE_SCALE})`}>
              <TopDownHorse id={id} highlighted={highlightedHorses.has(id)} deg={deg} />
            </g>
          </g>
        );
      })}

      {/* 6. Infield story plaque */}
      <g transform={`translate(${CX}, ${CY})`}>
        <rect
          x="-250"
          y="-50"
          width="500"
          height="100"
          rx="22"
          fill="#0b351e"
          fillOpacity="0.94"
          stroke={TONE_STROKE[plaque.tone]}
          strokeWidth="1.5"
          strokeOpacity="0.82"
        />
        <rect
          x="-245"
          y="-45"
          width="490"
          height="90"
          rx="18"
          fill="none"
          stroke={TONE_STROKE[plaque.tone]}
          strokeWidth="0.6"
          strokeOpacity="0.35"
        />
        <text
          x="0"
          y="-20"
          textAnchor="middle"
          fontSize="10"
          fontWeight="700"
          letterSpacing="0.13em"
          fill="#d4af37"
          fontFamily="ui-sans-serif, system-ui, sans-serif"
        >
          {plaque.topLabel}
        </text>
        <text
          x="0"
          y="4"
          textAnchor="middle"
          fontSize="15"
          fontWeight="600"
          fill={TONE_TEXT[plaque.tone]}
          fontFamily="ui-sans-serif, system-ui, sans-serif"
        >
          {plaque.caption}
        </text>
        <text
          x="0"
          y="27"
          textAnchor="middle"
          fontSize="11"
          fill="#f5efe0"
          fillOpacity="0.75"
          fontFamily="ui-sans-serif, system-ui, sans-serif"
        >
          {plaque.detail}
        </text>
      </g>
    </svg>
  );
}
