import type {
  BetMarket,
  BetOrder,
  BetSolveResult,
  BetSolverName,
  MarketKind,
} from '../types/pairBetting';

// Status of a PairBettingApiError raised for a response that arrived but didn't have the expected shape.
export const MALFORMED_STATUS = 0;

export class PairBettingApiError extends Error {
  public readonly status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = 'PairBettingApiError';
    this.status = status;
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function assertNumber(value: unknown, field: string): number {
  if (typeof value !== 'number' || !Number.isFinite(value)) {
    throw new PairBettingApiError(`Malformed response: expected finite number for "${field}"`, MALFORMED_STATUS);
  }
  return value;
}

function assertNumberArray(value: unknown, field: string): number[] {
  if (!Array.isArray(value)) {
    throw new PairBettingApiError(`Malformed response: expected number[] for "${field}"`, MALFORMED_STATUS);
  }
  return value.map((item, idx) => assertNumber(item, `${field}[${idx}]`));
}

function parseOrder(value: unknown, idx: number): BetOrder {
  if (!isRecord(value)) {
    throw new PairBettingApiError(`Malformed response: expected object for "orders[${idx}]"`, MALFORMED_STATUS);
  }
  return {
    first: assertNumber(value.first, `orders[${idx}].first`),
    second: assertNumber(value.second, `orders[${idx}].second`),
    price: assertNumber(value.price, `orders[${idx}].price`),
    quantity: assertNumber(value.quantity, `orders[${idx}].quantity`),
  };
}

function parseMarket(value: unknown): BetMarket {
  if (!isRecord(value)) {
    throw new PairBettingApiError('Malformed response: expected market object', MALFORMED_STATUS);
  }
  const orders = value.orders === null ? [] : value.orders;
  if (!Array.isArray(orders)) {
    throw new PairBettingApiError('Malformed response: expected array for "orders"', MALFORMED_STATUS);
  }
  return {
    candidates: assertNumber(value.candidates, 'candidates'),
    orders: orders.map(parseOrder),
  };
}

function parseSolveResult(value: unknown): BetSolveResult {
  if (!isRecord(value)) {
    throw new PairBettingApiError('Malformed response: expected solve object', MALFORMED_STATUS);
  }
  if (typeof value.profitable !== 'boolean') {
    throw new PairBettingApiError('Malformed response: expected boolean for "profitable"', MALFORMED_STATUS);
  }
  if (value.solver !== 'cycleGreedy' && value.solver !== 'bruteForce') {
    throw new PairBettingApiError('Malformed response: unknown "solver"', MALFORMED_STATUS);
  }
  if (typeof value.version !== 'string' || !isRecord(value.duration)) {
    throw new PairBettingApiError('Malformed response: expected "version" and "duration"', MALFORMED_STATUS);
  }
  return {
    profitable: value.profitable,
    target: assertNumber(value.target, 'target'),
    accepted: assertNumberArray(value.accepted, 'accepted'),
    solver: value.solver,
    version: value.version,
    durationNs: assertNumber(value.duration.nanoseconds, 'duration.nanoseconds'),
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

async function requestJson(url: string, method: string, body: unknown, signal?: AbortSignal): Promise<unknown> {
  const response = await fetch(url, {
    method,
    headers: {
      'Content-Type': 'application/json',
      Accept: 'application/json',
    },
    body: JSON.stringify(body),
    signal,
  });

  if (!response.ok) {
    const message = await parseErrorMessage(response);
    throw new PairBettingApiError(message, response.status);
  }

  return response.json();
}

// Generates a market: `profitable` plants a set of bets worth at least `target`, `random` guarantees nothing.
export async function createMarket(
  kind: MarketKind,
  candidates: number,
  orders: number,
  target: number,
  signal?: AbortSignal,
): Promise<BetMarket> {
  const body = kind === 'profitable' ? { candidates, orders, target } : { candidates, orders };
  const payload = await requestJson(`/api/pairBetting/${kind}`, 'POST', body, signal);
  return parseMarket(payload);
}

// Asks `solver` which orders of `market` the house can accept with a risk-free profit of at least `target`.
export async function solveMarket(
  solver: BetSolverName,
  market: BetMarket,
  target: number,
  signal?: AbortSignal,
): Promise<BetSolveResult> {
  const params = new URLSearchParams({ target: String(target) });
  const payload = await requestJson(
    `/api/pairBetting/solve/${solver}?${params.toString()}`,
    'PUT',
    market,
    signal,
  );
  return parseSolveResult(payload);
}
