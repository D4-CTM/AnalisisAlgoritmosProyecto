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
  seedsTried?: number;
  bestGreedySize?: number;
  winningSeed: number;
  greedySteps: GreedyStep[];
  repairSteps: RepairStep[];
  phase: TracePhase;
  found: boolean;
  clique: number[];
}

export interface BkInspectMetrics {
  recursiveCalls: number;
  pivotsChosen: number;
  branchesPruned: number;
  initialCandidates: number;
  maxDepth: number;
}

export interface SolverRunSummary {
  hasClique: boolean;
  clique: number[];
  durationNs: number;
  timedOut?: boolean;
  metrics?: BkInspectMetrics;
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

export interface CustomGraphPlayerInput {
  name: string;
  role: string;
}

export interface CustomGraphRequest {
  title?: string;
  k: number;
  players: CustomGraphPlayerInput[];
  edges: [number, number][];
}

export type ExperimentMode = 'planted' | 'random' | 'turan' | 'bipartite';

export interface ExperimentRequest {
  mode: ExperimentMode;
  verts: number;
  k: number;
  density?: number;
  edges?: number;
}

export interface ExperimentHistoryEntry {
  id: number;
  label: string;
  verts: number;
  edges: number;
  densityPct: number;
  k: number;
  coreSwapFound: boolean;
  coreSwapPhase: TracePhase;
  coreSwapNs: number;
  bkFound: boolean;
  bkNs: number;
  bkTimedOut: boolean;
  bkCalls: number | null;
  bk2Found: boolean;
  bk2Ns: number;
  bk2TimedOut: boolean;
  bk2Calls: number | null;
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
