import type {
  AdjacencyList,
  BankGraph,
  BankScenario,
  CycleResult,
  CycleSolverKey,
  CycleStatus,
} from '../types/hamiltonian';

export class HamiltonianApiError extends Error {
  public readonly status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = 'HamiltonianApiError';
    this.status = status;
  }
}

const CYCLE_STATUSES: readonly CycleStatus[] = ['found', 'notFound', 'provenNone'];

// Backend generator behind each scenario: 'ring' always hides a ring, 'clean' never does, 'random' may or may not.
const STRATEGIES: Record<BankScenario, string> = {
  ring: 'hamiltonian',
  random: 'random',
  clean: 'nonHamiltonian',
};

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function malformed(field: string): HamiltonianApiError {
  return new HamiltonianApiError(`Malformed response: unexpected value for "${field}"`, 502);
}

function parseAdjacency(value: unknown): AdjacencyList {
  if (!Array.isArray(value)) {
    throw malformed('data');
  }
  return value.map((row, idx) => {
    if (!isRecord(row)) {
      throw malformed(`data[${idx}]`);
    }
    const out: Record<string, number> = {};
    for (const [key, weight] of Object.entries(row)) {
      if (typeof weight !== 'number') {
        throw malformed(`data[${idx}].${key}`);
      }
      out[key] = weight;
    }
    return out;
  });
}

// Each undirected edge once, as [low, high].
function edgesOf(adjacency: AdjacencyList): [number, number][] {
  const edges: [number, number][] = [];
  adjacency.forEach((row, v) => {
    for (const key of Object.keys(row)) {
      const u = Number(key);
      if (v < u) {
        edges.push([v, u]);
      }
    }
  });
  return edges;
}

function parseCycleResult(value: unknown): CycleResult {
  if (!isRecord(value)) {
    throw malformed('response');
  }
  const { isHamiltonian, status, cycle, solver, duration } = value;
  if (typeof isHamiltonian !== 'boolean') {
    throw malformed('isHamiltonian');
  }
  if (typeof status !== 'string' || !CYCLE_STATUSES.includes(status as CycleStatus)) {
    throw malformed('status');
  }
  if (!Array.isArray(cycle) || cycle.some((v) => typeof v !== 'number')) {
    throw malformed('cycle');
  }
  if (typeof solver !== 'string') {
    throw malformed('solver');
  }
  if (!isRecord(duration) || typeof duration.nanoseconds !== 'number') {
    throw malformed('duration');
  }
  return {
    isHamiltonian,
    status: status as CycleStatus,
    cycle: cycle as number[],
    solver,
    durationNs: duration.nanoseconds,
  };
}

async function parseErrorMessage(response: Response): Promise<string> {
  try {
    const body: unknown = await response.json();
    if (isRecord(body) && typeof body.error === 'string' && body.error.trim().length > 0) {
      return body.error;
    }
  } catch {
    // Fall back to HTTP status text when response body is not valid JSON.
  }
  return `Request failed with status ${response.status} ${response.statusText}`.trim();
}

async function requestJson(url: string, init: RequestInit): Promise<unknown> {
  const response = await fetch(url, {
    ...init,
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
  });
  if (!response.ok) {
    throw new HamiltonianApiError(await parseErrorMessage(response), response.status);
  }
  return response.json();
}

// Generates a bank of `verts` accounts and `edges` transfers with the scenario's generator (see STRATEGIES). Always
// requested as an adjacency list: JSON numbers can't hold bitmap words.
export async function generateBank(
  scenario: BankScenario,
  verts: number,
  edges: number,
  signal?: AbortSignal,
): Promise<BankGraph> {
  const payload = await requestJson(`/api/graph/${STRATEGIES[scenario]}?type=list`, {
    method: 'POST',
    body: JSON.stringify({ verts, edges }),
    signal,
  });
  if (!isRecord(payload)) {
    throw malformed('response');
  }
  const adjacency = parseAdjacency(payload.data);
  return { adjacency, verts: adjacency.length, edges: edgesOf(adjacency) };
}

// Asks `solver` for a Hamiltonian cycle (the laundering ring) through every account of `adjacency`.
export async function detectRing(
  adjacency: AdjacencyList,
  solver: CycleSolverKey,
  signal?: AbortSignal,
): Promise<CycleResult> {
  const payload = await requestJson(`/api/graph/1/hamiltonian/cycle/${solver}`, {
    method: 'PUT',
    body: JSON.stringify(adjacency),
    signal,
  });
  return parseCycleResult(payload);
}
