import type {
  BkInspectMetrics,
  CasinoPlayer,
  CustomGraphRequest,
  ExperimentRequest,
  GreedyStep,
  LiveTableRequest,
  RepairStep,
  ScenarioKey,
  SolverComparison,
  SolverRunSummary,
  TraceApiResponse,
  TracePhase,
  TraceResult,
} from '../types/clique';

export class CliqueApiError extends Error {
  public readonly status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = 'CliqueApiError';
    this.status = status;
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function assertString(value: unknown, field: string): string {
  if (typeof value !== 'string') {
    throw new CliqueApiError(`Malformed response: expected string for "${field}"`, 502);
  }
  return value;
}

function assertNumber(value: unknown, field: string): number {
  if (typeof value !== 'number' || !Number.isFinite(value)) {
    throw new CliqueApiError(`Malformed response: expected finite number for "${field}"`, 502);
  }
  return value;
}

function assertBoolean(value: unknown, field: string): boolean {
  if (typeof value !== 'boolean') {
    throw new CliqueApiError(`Malformed response: expected boolean for "${field}"`, 502);
  }
  return value;
}

function assertNumberArray(value: unknown, field: string): number[] {
  if (!Array.isArray(value)) {
    throw new CliqueApiError(`Malformed response: expected number[] for "${field}"`, 502);
  }
  return value.map((item, idx) => assertNumber(item, `${field}[${idx}]`));
}

function assertEdgeList(value: unknown, field: string): [number, number][] {
  if (!Array.isArray(value)) {
    throw new CliqueApiError(`Malformed response: expected edge array for "${field}"`, 502);
  }
  return value.map((item, idx) => {
    if (!Array.isArray(item) || item.length !== 2) {
      throw new CliqueApiError(`Malformed response: expected 2-tuple for "${field}[${idx}]"`, 502);
    }
    return [
      assertNumber(item[0], `${field}[${idx}][0]`),
      assertNumber(item[1], `${field}[${idx}][1]`),
    ];
  });
}

function parsePlayer(value: unknown, idx: number): CasinoPlayer {
  if (!isRecord(value)) {
    throw new CliqueApiError(`Malformed response: expected player object at players[${idx}]`, 502);
  }
  return {
    id: assertNumber(value.id, `players[${idx}].id`),
    name: assertString(value.name, `players[${idx}].name`),
    role: assertString(value.role, `players[${idx}].role`),
  };
}

function parseGreedyStep(value: unknown, idx: number): GreedyStep {
  if (!isRecord(value)) {
    throw new CliqueApiError(`Malformed response: expected greedy step at [${idx}]`, 502);
  }
  return {
    step: assertNumber(value.step, `greedySteps[${idx}].step`),
    chosen: assertNumber(value.chosen, `greedySteps[${idx}].chosen`),
    support: assertNumber(value.support, `greedySteps[${idx}].support`),
    clique: assertNumberArray(value.clique, `greedySteps[${idx}].clique`),
    candidates: assertNumberArray(value.candidates, `greedySteps[${idx}].candidates`),
  };
}

function parseRepairStep(value: unknown, idx: number): RepairStep {
  if (!isRecord(value)) {
    throw new CliqueApiError(`Malformed response: expected repair step at [${idx}]`, 502);
  }
  return {
    step: assertNumber(value.step, `repairSteps[${idx}].step`),
    evicted: assertNumber(value.evicted, `repairSteps[${idx}].evicted`),
    inserted: assertNumber(value.inserted, `repairSteps[${idx}].inserted`),
    aspiration: assertBoolean(value.aspiration, `repairSteps[${idx}].aspiration`),
    tabu: assertNumberArray(value.tabu, `repairSteps[${idx}].tabu`),
    cliqueAfter: assertNumberArray(value.cliqueAfter, `repairSteps[${idx}].cliqueAfter`),
    extendedTo: assertNumberArray(value.extendedTo, `repairSteps[${idx}].extendedTo`),
  };
}

function parseTracePhase(value: unknown): TracePhase {
  const phase = assertString(value, 'trace.phase');
  if (
    phase === 'trivial' ||
    phase === 'kcore' ||
    phase === 'coloring' ||
    phase === 'greedy' ||
    phase === 'repair'
  ) {
    return phase;
  }
  throw new CliqueApiError(`Malformed response: unexpected trace phase "${phase}"`, 502);
}

function parseTraceResult(value: unknown): TraceResult {
  if (!isRecord(value)) {
    throw new CliqueApiError('Malformed response: expected trace object', 502);
  }
  if (!Array.isArray(value.colorClasses)) {
    throw new CliqueApiError('Malformed response: expected trace.colorClasses array', 502);
  }
  if (!Array.isArray(value.greedySteps)) {
    throw new CliqueApiError('Malformed response: expected trace.greedySteps array', 502);
  }
  if (!Array.isArray(value.repairSteps)) {
    throw new CliqueApiError('Malformed response: expected trace.repairSteps array', 502);
  }

  return {
    vertices: assertNumber(value.vertices, 'trace.vertices'),
    edges: assertNumber(value.edges, 'trace.edges'),
    k: assertNumber(value.k, 'trace.k'),
    initialDegrees: assertNumberArray(value.initialDegrees, 'trace.initialDegrees'),
    corePruned: assertNumberArray(value.corePruned, 'trace.corePruned'),
    coreAlive: assertNumberArray(value.coreAlive, 'trace.coreAlive'),
    coreDegrees: assertNumberArray(value.coreDegrees, 'trace.coreDegrees'),
    triangleScores: assertNumberArray(value.triangleScores, 'trace.triangleScores'),
    orderedSeeds: assertNumberArray(value.orderedSeeds, 'trace.orderedSeeds'),
    colorClasses: value.colorClasses.map((cls, idx) =>
      assertNumberArray(cls, `trace.colorClasses[${idx}]`),
    ),
    colorsUsed: assertNumber(value.colorsUsed, 'trace.colorsUsed'),
    seedsTried:
      typeof value.seedsTried === 'number' && Number.isFinite(value.seedsTried)
        ? value.seedsTried
        : undefined,
    bestGreedySize:
      typeof value.bestGreedySize === 'number' && Number.isFinite(value.bestGreedySize)
        ? value.bestGreedySize
        : undefined,
    winningSeed: assertNumber(value.winningSeed, 'trace.winningSeed'),
    greedySteps: value.greedySteps.map(parseGreedyStep),
    repairSteps: value.repairSteps.map(parseRepairStep),
    phase: parseTracePhase(value.phase),
    found: assertBoolean(value.found, 'trace.found'),
    clique: assertNumberArray(value.clique, 'trace.clique'),
  };
}

function parseBkMetrics(value: unknown, field: string): BkInspectMetrics | undefined {
  if (value === undefined || value === null) {
    return undefined;
  }
  if (!isRecord(value)) {
    throw new CliqueApiError(`Malformed response: expected metrics object for "${field}"`, 502);
  }
  return {
    recursiveCalls: assertNumber(value.recursiveCalls, `${field}.recursiveCalls`),
    pivotsChosen: assertNumber(value.pivotsChosen, `${field}.pivotsChosen`),
    branchesPruned: assertNumber(value.branchesPruned, `${field}.branchesPruned`),
    initialCandidates: assertNumber(value.initialCandidates, `${field}.initialCandidates`),
    maxDepth: assertNumber(value.maxDepth, `${field}.maxDepth`),
  };
}

function parseSolverRunSummary(value: unknown, field: string): SolverRunSummary {
  if (!isRecord(value)) {
    throw new CliqueApiError(`Malformed response: expected solver summary for "${field}"`, 502);
  }
  return {
    hasClique: assertBoolean(value.hasClique, `${field}.hasClique`),
    clique: assertNumberArray(value.clique, `${field}.clique`),
    durationNs: assertNumber(value.durationNs, `${field}.durationNs`),
    timedOut: typeof value.timedOut === 'boolean' ? value.timedOut : undefined,
    metrics: parseBkMetrics(value.metrics, `${field}.metrics`),
  };
}

function parseSolverComparison(value: unknown): SolverComparison {
  if (!isRecord(value)) {
    throw new CliqueApiError('Malformed response: expected comparison object', 502);
  }
  return {
    coreSwap: parseSolverRunSummary(value.coreSwap, 'comparison.coreSwap'),
    bk: parseSolverRunSummary(value.bk, 'comparison.bk'),
    bk2: parseSolverRunSummary(value.bk2, 'comparison.bk2'),
  };
}

function parseTraceApiResponse(value: unknown): TraceApiResponse {
  if (!isRecord(value)) {
    throw new CliqueApiError('Malformed response: expected JSON object', 502);
  }
  if (!Array.isArray(value.players)) {
    throw new CliqueApiError('Malformed response: expected players array', 502);
  }

  return {
    scenario: assertString(value.scenario, 'scenario'),
    title: assertString(value.title, 'title'),
    subtitle: assertString(value.subtitle, 'subtitle'),
    description: assertString(value.description, 'description'),
    k: assertNumber(value.k, 'k'),
    players: value.players.map(parsePlayer),
    edges: assertEdgeList(value.edges, 'edges'),
    trace: parseTraceResult(value.trace),
    comparison: parseSolverComparison(value.comparison),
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

export async function fetchScenarioTrace(
  scenario: ScenarioKey,
  signal?: AbortSignal,
): Promise<TraceApiResponse> {
  const params = new URLSearchParams({ scenario });
  const response = await fetch(`/api/clique/casino/trace?${params.toString()}`, {
    method: 'GET',
    headers: {
      Accept: 'application/json',
    },
    signal,
  });

  if (!response.ok) {
    const message = await parseErrorMessage(response);
    throw new CliqueApiError(message, response.status);
  }

  const payload: unknown = await response.json();
  return parseTraceApiResponse(payload);
}

export async function generateLiveTableTrace(
  req: LiveTableRequest,
  signal?: AbortSignal,
): Promise<TraceApiResponse> {
  const response = await fetch('/api/clique/trace', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'application/json',
    },
    body: JSON.stringify(req),
    signal,
  });

  if (!response.ok) {
    const message = await parseErrorMessage(response);
    throw new CliqueApiError(message, response.status);
  }

  const payload: unknown = await response.json();
  return parseTraceApiResponse(payload);
}

export async function runCustomGraphTrace(
  req: CustomGraphRequest,
  signal?: AbortSignal,
): Promise<TraceApiResponse> {
  const response = await fetch('/api/clique/custom', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'application/json',
    },
    body: JSON.stringify(req),
    signal,
  });

  if (!response.ok) {
    const message = await parseErrorMessage(response);
    throw new CliqueApiError(message, response.status);
  }

  const payload: unknown = await response.json();
  return parseTraceApiResponse(payload);
}

export async function runExperimentTrace(
  req: ExperimentRequest,
  signal?: AbortSignal,
): Promise<TraceApiResponse> {
  const response = await fetch('/api/clique/experiment', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'application/json',
    },
    body: JSON.stringify(req),
    signal,
  });

  if (!response.ok) {
    const message = await parseErrorMessage(response);
    throw new CliqueApiError(message, response.status);
  }

  const payload: unknown = await response.json();
  return parseTraceApiResponse(payload);
}
