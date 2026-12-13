export interface CasinoPlayer {
  id: number;
  name: string;
  role: string;
}

export interface GreedyStep {
  step: number;
  chosen: number;
  support: number;
  clique: number[];
  candidates: number[];
}

export interface RepairStep {
  step: number;
  evicted: number;
  inserted: number;
  aspiration: boolean;
  tabu: number[];
  cliqueAfter: number[];
  extendedTo: number[];
}

export type TracePhase = 'trivial' | 'kcore' | 'coloring' | 'greedy' | 'repair';

export interface TraceResult {
  vertices: number;
  edges: number;
  k: number;
  initialDegrees: number[];
  corePruned: number[];
  coreAlive: number[];
  coreDegrees: number[];
  triangleScores: number[];
  orderedSeeds: number[];
  colorClasses: number[][];
  colorsUsed: number;
  winningSeed: number;
  greedySteps: GreedyStep[];
  repairSteps: RepairStep[];
  phase: TracePhase;
  found: boolean;
  clique: number[];
}

export interface SolverRunSummary {
  hasClique: boolean;
  clique: number[];
  durationNs: number;
}

export interface SolverComparison {
  coreSwap: SolverRunSummary;
  bk: SolverRunSummary;
  bk2: SolverRunSummary;
}

export type ScenarioKey = 'vip' | 'trap' | 'clean';

export interface TraceApiResponse {
  scenario: string;
  title: string;
  subtitle: string;
  description: string;
  k: number;
  players: CasinoPlayer[];
  edges: [number, number][];
  trace: TraceResult;
  comparison: SolverComparison;
}

export interface LiveTableRequest {
  verts: number;
  edges: number;
  k: number;
  planted: boolean;
}

export type TimelinePhaseKind =
  | 'intro'
  | 'kcore'
  | 'triangles'
  | 'coloring'
  | 'greedy'
  | 'repair'
  | 'verdict';

export interface TimelineFrame {
  id: string;
  index: number;
  kind: TimelinePhaseKind;
  durationMs: number;
  startMs: number;
  endMs: number;
  prunedIds: number[];
  newlyPrunedIds: number[];
  aliveIds: number[];
  highlightedIds: number[];
  cliqueIds: number[];
  candidateIds: number[];
  tabuIds: number[];
  evictedId: number | null;
  insertedId: number | null;
  aspiration: boolean;
  colorClasses: number[][];
  showTriangles: boolean;
  greedyStep: GreedyStep | null;
  repairStep: RepairStep | null;
  verdictFound: boolean | null;
}
