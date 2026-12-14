// Adjacency list as the backend sends it with ?type=list: one `{neighbor: weight}` map per vertex.
export type AdjacencyList = Record<string, number>[];

export type BankScenario = 'ring' | 'random' | 'clean';

export type CycleSolverKey =
  | 'branching'
  | 'pathCover'
  | 'posa'
  | 'windows'
  | 'reductions'
  | 'exactWindow';

export type CycleStatus = 'found' | 'notFound' | 'provenNone';

export interface BankGraph {
  adjacency: AdjacencyList;
  verts: number;
  edges: [number, number][];
}

export interface CycleResult {
  isHamiltonian: boolean;
  status: CycleStatus;
  cycle: number[];
  solver: string;
  durationNs: number;
}
