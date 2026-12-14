import type { BetMarket, BetOrder } from '../types/pairBetting';

// A winning ticket pays $100 per unit, so a price of 0.62 is $62 per unit.
export const DOLLARS_PER_UNIT = 100;

// Most horses the track draws. Also keeps the worst-case enumeration (n!) instant.
export const MAX_HORSES = 8;

export interface HorseProfile {
  name: string;
  silk: string;
  silkShade: string;
  coat: string;
}

export const HORSES: readonly HorseProfile[] = [
  { name: 'Relampago', silk: '#ef4444', silkShade: '#991b1b', coat: '#7c4a2a' },
  { name: 'Canela', silk: '#3b82f6', silkShade: '#1e3a8a', coat: '#a0522d' },
  { name: 'Duquesa', silk: '#eab308', silkShade: '#854d0e', coat: '#3f2a1d' },
  { name: 'Bandido', silk: '#a855f7', silkShade: '#581c87', coat: '#1f1a17' },
  { name: 'Lucero', silk: '#f97316', silkShade: '#9a3412', coat: '#8b6b4a' },
  { name: 'Centella', silk: '#06b6d4', silkShade: '#155e75', coat: '#6b3e26' },
  { name: 'Tormenta', silk: '#ec4899', silkShade: '#9d174d', coat: '#9ca3af' },
  { name: 'Trueno', silk: '#84cc16', silkShade: '#3f6212', coat: '#5c3a21' },
];

export function horseOf(id: number): HorseProfile {
  return HORSES[id % HORSES.length] ?? HORSES[0];
}

// What the bettor paid the house for `order`, in dollars.
export function orderCost(order: BetOrder): number {
  return Math.round(order.price * DOLLARS_PER_UNIT) * order.quantity;
}

// What the house pays if `order` wins, in dollars.
export function orderPayout(order: BetOrder): number {
  return DOLLARS_PER_UNIT * order.quantity;
}

export function formatDollars(amount: number): string {
  const sign = amount < 0 ? '-' : '';
  return `${sign}$${Math.abs(Math.round(amount)).toLocaleString('en-US')}`;
}

export function formatSignedDollars(amount: number): string {
  return amount > 0 ? `+${formatDollars(amount)}` : formatDollars(amount);
}

export interface HouseExposure {
  revenue: number;
  worstPayout: number;
  guaranteed: number;
  worstFinish: number[];
}

// Collects the revenue of the orders in `indices` and, over every finishing order of the horses, the largest
// payout they can force. `guaranteed` is what the house keeps in the worst race.
export function houseExposure(market: BetMarket, indices: readonly number[]): HouseExposure {
  const orders = indices.map((i) => market.orders[i]).filter((o): o is BetOrder => o !== undefined);
  const revenue = orders.reduce((sum, o) => sum + orderCost(o), 0);
  const n = Math.min(market.candidates, MAX_HORSES);

  const rank = new Array<number>(n).fill(-1);
  const finish: number[] = [];
  let worstPayout = 0;
  let worstFinish: number[] = Array.from({ length: n }, (_, i) => i);

  const place = (position: number) => {
    if (position === n) {
      let payout = 0;
      for (const o of orders) {
        if (rank[o.first] < rank[o.second]) {
          payout += orderPayout(o);
        }
      }
      if (payout > worstPayout) {
        worstPayout = payout;
        worstFinish = [...finish];
      }
      return;
    }
    for (let h = 0; h < n; h += 1) {
      if (rank[h] !== -1) {
        continue;
      }
      rank[h] = position;
      finish.push(h);
      place(position + 1);
      finish.pop();
      rank[h] = -1;
    }
  };

  if (orders.length > 0) {
    place(0);
  }

  return { revenue, worstPayout, guaranteed: revenue - worstPayout, worstFinish };
}

// Finds disjoint cycles of 2 and 3 accepted tickets ("A before B", "B before A" / "A before B", "B before C",
// "C before A"): no race can make every ticket of a cycle win, which is where the house's guarantee comes from.
export function findBetCycles(market: BetMarket, accepted: readonly number[]): number[][] {
  const used = new Set<number>();
  const cycles: number[][] = [];
  const orderAt = (i: number) => market.orders[i];

  for (const i of accepted) {
    if (used.has(i)) {
      continue;
    }
    const a = orderAt(i);
    if (!a) {
      continue;
    }

    const pair = accepted.find((j) => {
      const b = orderAt(j);
      return !used.has(j) && j !== i && b !== undefined && b.first === a.second && b.second === a.first;
    });
    if (pair !== undefined) {
      cycles.push([i, pair]);
      used.add(i);
      used.add(pair);
      continue;
    }

    let triangle: number[] | null = null;
    for (const j of accepted) {
      const b = orderAt(j);
      if (used.has(j) || j === i || !b || b.first !== a.second) {
        continue;
      }
      const k = accepted.find((x) => {
        const c = orderAt(x);
        return !used.has(x) && x !== i && x !== j && c !== undefined && c.first === b.second && c.second === a.first;
      });
      if (k !== undefined) {
        triangle = [i, j, k];
        break;
      }
    }
    if (triangle) {
      cycles.push(triangle);
      triangle.forEach((x) => used.add(x));
    }
  }

  return cycles;
}

export interface RacePlan {
  finishOrder: number[];
  finishMs: number[];
  wobble: { amp: number; freq: number; phase: number }[];
  endMs: number;
}

export const RACE_WINNER_MS = 7600;
const RACE_COOLDOWN_MS = 1400;

// Draws a random finishing order of `horses` horses and when each one crosses the line. The race itself is
// independent of the house's decision: the house has already committed to its tickets.
export function planRace(horses: number): RacePlan {
  const finishOrder = Array.from({ length: horses }, (_, i) => i);
  for (let i = finishOrder.length - 1; i > 0; i -= 1) {
    const j = Math.floor(Math.random() * (i + 1));
    [finishOrder[i], finishOrder[j]] = [finishOrder[j], finishOrder[i]];
  }

  const finishMs = new Array<number>(horses).fill(0);
  let clock = RACE_WINNER_MS;
  finishOrder.forEach((horse, place) => {
    if (place > 0) {
      clock += 200 + Math.random() * 260;
    }
    finishMs[horse] = clock;
  });

  const wobble = Array.from({ length: horses }, () => ({
    amp: 0.025 + Math.random() * 0.035,
    freq: 0.8 + Math.random() * 0.9,
    phase: Math.random() * Math.PI * 2,
  }));

  return { finishOrder, finishMs, wobble, endMs: clock + RACE_COOLDOWN_MS };
}

// Fraction of the lap `horse` has run at `elapsedMs`: 1 exactly when it crosses the line, then it eases a few
// strides past it. The wobble vanishes at the start and the finish, so the planned order always holds.
export function raceProgress(plan: RacePlan, horse: number, elapsedMs: number): number {
  const total = plan.finishMs[horse] ?? RACE_WINNER_MS;
  if (elapsedMs >= total) {
    return 1 + 0.035 * (1 - Math.exp(-(elapsedMs - total) / 380));
  }
  const u = Math.max(0, elapsedMs) / total;
  const w = plan.wobble[horse];
  const sway = w ? w.amp * Math.sin(2 * Math.PI * w.freq * u + w.phase) * 4 * u * (1 - u) : 0;
  return Math.max(0, u + sway);
}

export type TicketState = 'pending' | 'won' | 'lost';

// A ticket is decided as soon as either of its two horses crosses the line.
export function ticketState(order: BetOrder, plan: RacePlan | null, elapsedMs: number): TicketState {
  if (!plan) {
    return 'pending';
  }
  const a = plan.finishMs[order.first] ?? Infinity;
  const b = plan.finishMs[order.second] ?? Infinity;
  if (Math.min(a, b) > elapsedMs) {
    return 'pending';
  }
  return a < b ? 'won' : 'lost';
}

// The house's cash so far in the race: the revenue of `indices` minus the tickets among them already paid out.
export function houseCash(market: BetMarket, indices: readonly number[], plan: RacePlan | null, elapsedMs: number): number {
  let cash = 0;
  for (const i of indices) {
    const o = market.orders[i];
    if (!o) {
      continue;
    }
    cash += orderCost(o);
    if (ticketState(o, plan, elapsedMs) === 'won') {
      cash -= orderPayout(o);
    }
  }
  return cash;
}
