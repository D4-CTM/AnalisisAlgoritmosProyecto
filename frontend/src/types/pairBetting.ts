// One bet "`first` finishes before `second`": pays 1 per unit when it wins, bought at `price` for `quantity` units.
export interface BetOrder {
  first: number;
  second: number;
  price: number;
  quantity: number;
}

// A pair betting market, as returned by POST /api/pairBetting/:creationStrategy.
export interface BetMarket {
  candidates: number;
  orders: BetOrder[];
}

export type MarketKind = 'profitable' | 'random';

export type BetSolverName = 'cycleGreedy' | 'bruteForce';

// Response of PUT /api/pairBetting/solve/:solver.
export interface BetSolveResult {
  profitable: boolean;
  target: number;
  accepted: number[];
  solver: BetSolverName;
  version: string;
  durationNs: number;
}
