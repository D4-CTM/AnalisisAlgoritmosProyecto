import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { createMarket, PairBettingApiError, solveMarket } from '../api/pairBettingApi';
import type { BetMarket, BetOrder, BetSolveResult, BetSolverName, MarketKind } from '../types/pairBetting';
import { formatChipDuration } from '../utils/formatters';
import {
  DOLLARS_PER_UNIT,
  findBetCycles,
  formatDollars,
  formatSignedDollars,
  horseOf,
  houseCash,
  MAX_HORSES,
  houseExposure,
  orderCost,
  orderPayout,
  planRace,
  raceProgress,
  ticketState,
  type RacePlan,
} from '../utils/pairBetting';
import { RaceTrackStage, type TrackPlaque } from './RaceTrackStage';
import { clampInt, MAX_TICKET_UNITS, MAX_TICKETS, TicketEditor } from './TicketEditor';

interface HipodromoViewProps {
  onBackToLobby: () => void;
  onBackendReachable: (online: boolean) => void;
}

// Minimum risk-free profit the house asks for when the page opens, in dollars (1 unit = DOLLARS_PER_UNIT dollars).
const DEFAULT_TARGET_DOLLARS = DOLLARS_PER_UNIT;

// Highest target the form takes: the profitable generator plants at most MAX_TICKET_UNITS units of profit.
const MAX_TARGET_DOLLARS = MAX_TICKET_UNITS * DOLLARS_PER_UNIT;

type TableStatus = 'loading' | 'ready' | 'offline' | 'error';
type RacePhase = 'idle' | 'racing' | 'finished';

interface LoadedTable {
  market: BetMarket;
  target: number; // in units, the one both results were asked for
  results: Record<BetSolverName, BetSolveResult>;
}

interface RaceRecord {
  profit: number;
  allProfit: number;
}

const MARKET_PILLS: readonly { key: MarketKind; label: string }[] = [
  { key: 'profitable', label: 'Mercado con Ganancia' },
  { key: 'random', label: 'Mercado al Azar' },
];

const SOLVER_PILLS: readonly { key: BetSolverName; label: string; hint: string }[] = [
  { key: 'bruteForce', label: 'Casa Exacta', hint: 'bruteForce' },
  { key: 'cycleGreedy', label: 'Casa Rapida', hint: 'cycleGreedy' },
];

// What the next generated market looks like: picked in the settings panel, applied by the market pills.
interface MarketRequest {
  kind: MarketKind;
  horses: number;
  orders: number;
  target: number; // in units
  nonce: number;
}

// Asks both houses about the same `market` and `target`, in parallel.
async function solveBoth(
  market: BetMarket,
  target: number,
  signal?: AbortSignal,
): Promise<Record<BetSolverName, BetSolveResult>> {
  const [exact, quick] = await Promise.all([
    solveMarket('bruteForce', market, target, signal),
    solveMarket('cycleGreedy', market, target, signal),
  ]);
  return { bruteForce: exact, cycleGreedy: quick };
}

const SETTING_CLS =
  'w-14 rounded-md border border-[#c9a227]/30 bg-[#0b2419] px-1.5 py-0.5 text-xs text-[#f5efe0] tabular-nums focus:border-[#d4af37] focus:outline-none';

function solverLabel(solver: BetSolverName): string {
  return SOLVER_PILLS.find((p) => p.key === solver)?.label ?? solver;
}

function horseName(id: number): string {
  return `${id + 1} ${horseOf(id).name}`;
}

function HorseDot({ id }: { id: number }) {
  const profile = horseOf(id);
  return (
    <svg width="18" height="18" viewBox="0 0 18 18" aria-hidden="true" className="shrink-0">
      <circle cx="9" cy="9.8" r="7" fill={profile.silkShade} />
      <circle cx="9" cy="8.8" r="7" fill={profile.silk} stroke="#faf6eb" strokeWidth="1.2" />
      <text
        x="9"
        y="11.6"
        textAnchor="middle"
        fontSize="8"
        fontWeight="800"
        fill="#faf6eb"
        fontFamily="ui-sans-serif, system-ui, sans-serif"
      >
        {id + 1}
      </text>
    </svg>
  );
}

// Explains why a cycle of tickets can't all win, for the infield plaque.
function cycleSentence(market: BetMarket, cycle: readonly number[]): string {
  const name = (i: number, side: 'first' | 'second') => {
    const order = market.orders[i];
    return order ? horseOf(order[side]).name : '?';
  };
  const [a, b, c] = cycle;
  if (c === undefined) {
    return `${name(a, 'first')} antes que ${name(a, 'second')} y al reves: uno de los dos boletos siempre pierde`;
  }
  return `${name(a, 'first')} > ${name(b, 'first')} > ${name(c, 'first')} > ${name(a, 'first')}: los tres nunca ganan juntos`;
}

export function HipodromoView({ onBackToLobby, onBackendReachable }: HipodromoViewProps) {
  const [horsesSetting, setHorsesSetting] = useState<number>(() => 5 + Math.floor(Math.random() * 3));
  const [ordersSetting, setOrdersSetting] = useState<number>(() => 8 + Math.floor(Math.random() * 5));
  const [targetDollars, setTargetDollars] = useState<number>(DEFAULT_TARGET_DOLLARS);
  const [request, setRequest] = useState<MarketRequest>(() => ({
    kind: 'profitable',
    horses: horsesSetting,
    orders: ordersSetting,
    target: DEFAULT_TARGET_DOLLARS / DOLLARS_PER_UNIT,
    nonce: 0,
  }));
  const marketKind = request.kind;
  const [draft, setDraft] = useState<BetOrder[] | null>(null);
  const [solving, setSolving] = useState<boolean>(false);
  const [solveError, setSolveError] = useState<string>('');
  const solveAbort = useRef<AbortController | null>(null);
  const [solver, setSolver] = useState<BetSolverName>('bruteForce');
  const [table, setTable] = useState<LoadedTable | null>(null);
  const [status, setStatus] = useState<TableStatus>('loading');
  const [errorMessage, setErrorMessage] = useState<string>('');
  const [plan, setPlan] = useState<RacePlan | null>(null);
  const [phase, setPhase] = useState<RacePhase>('idle');
  const [elapsedMs, setElapsedMs] = useState<number>(0);
  const [history, setHistory] = useState<RaceRecord[]>([]);

  // Open a new betting market and ask both solvers which tickets the house should accept.
  useEffect(() => {
    const controller = new AbortController();
    solveAbort.current?.abort();
    setStatus('loading');
    setTable(null);
    setDraft(null);
    setSolving(false);
    setSolveError('');
    setPlan(null);
    setPhase('idle');
    setElapsedMs(0);
    setHistory([]);

    (async () => {
      const market = await createMarket(request.kind, request.horses, request.orders, request.target, controller.signal);
      const results = await solveBoth(market, request.target, controller.signal);
      setTable({ market, target: request.target, results });
      setStatus('ready');
      onBackendReachable(true);
    })().catch((err: unknown) => {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return;
      }
      if (err instanceof PairBettingApiError && err.status < 500) {
        setErrorMessage(err.message);
        setStatus('error');
        return;
      }
      setStatus('offline');
      onBackendReachable(false);
    });

    return () => {
      controller.abort();
    };
  }, [request, onBackendReachable]);

  useEffect(() => () => solveAbort.current?.abort(), []);

  const market = table?.market ?? null;
  const result = table?.results[solver] ?? null;

  const accepted = useMemo<number[]>(
    () => (result?.profitable ? result.accepted : []),
    [result],
  );
  const acceptedSet = useMemo(() => new Set(accepted), [accepted]);
  const allIndices = useMemo<number[]>(
    () => (market ? market.orders.map((_, i) => i) : []),
    [market],
  );

  const exposure = useMemo(() => (market ? houseExposure(market, accepted) : null), [market, accepted]);
  const allExposure = useMemo(() => (market ? houseExposure(market, allIndices) : null), [market, allIndices]);
  const cycles = useMemo(() => (market ? findBetCycles(market, accepted) : []), [market, accepted]);
  const cycleOf = useMemo(() => {
    const map = new Map<number, number>();
    cycles.forEach((cycle, idx) => cycle.forEach((i) => map.set(i, idx + 1)));
    return map;
  }, [cycles]);

  const cash = market ? houseCash(market, accepted, plan, elapsedMs) : 0;
  const allCash = market ? houseCash(market, allIndices, plan, elapsedMs) : 0;

  // Run the race frame by frame; at the line, book what the house kept.
  useEffect(() => {
    if (phase !== 'racing' || !plan || !market) {
      return undefined;
    }

    const startedAt = performance.now();
    let frameId = 0;
    const tick = (now: number) => {
      const elapsed = Math.min(plan.endMs, now - startedAt);
      setElapsedMs(elapsed);
      if (elapsed >= plan.endMs) {
        setPhase('finished');
        setHistory((prev) => [
          ...prev,
          {
            profit: houseCash(market, accepted, plan, plan.endMs),
            allProfit: houseCash(market, allIndices, plan, plan.endMs),
          },
        ]);
        return;
      }
      frameId = window.requestAnimationFrame(tick);
    };
    frameId = window.requestAnimationFrame(tick);

    return () => {
      window.cancelAnimationFrame(frameId);
    };
  }, [phase, plan, market, accepted, allIndices]);

  const editing = draft !== null;
  const canRace = status === 'ready' && phase !== 'racing' && market !== null && !editing && !solving;
  const draftInvalid = draft?.some((o) => o.first === o.second) ?? false;
  const canSolve = status === 'ready' && phase !== 'racing' && market !== null && !solving && !draftInvalid;

  const handleStartRace = useCallback(() => {
    if (!canRace || !market) {
      return;
    }
    setPlan(planRace(market.candidates));
    setElapsedMs(0);
    setPhase('racing');
  }, [canRace, market]);

  const handleNewMarket = useCallback(
    (kind: MarketKind) => {
      setRequest((prev) => ({
        kind,
        horses: horsesSetting,
        orders: ordersSetting,
        target: targetDollars / DOLLARS_PER_UNIT,
        nonce: prev.nonce + 1,
      }));
    },
    [horsesSetting, ordersSetting, targetDollars],
  );

  // Asks both houses again about the market on the window (the edited tickets while editing) and the current target.
  const handleSolve = useCallback(async () => {
    if (!canSolve || !market) {
      return;
    }
    const next: BetMarket = { candidates: market.candidates, orders: draft ?? market.orders };
    const target = targetDollars / DOLLARS_PER_UNIT;

    solveAbort.current?.abort();
    const controller = new AbortController();
    solveAbort.current = controller;
    setSolving(true);
    setSolveError('');
    try {
      const results = await solveBoth(next, target, controller.signal);
      setTable({ market: next, target, results });
      setDraft(null);
      setPlan(null);
      setPhase('idle');
      setElapsedMs(0);
      setHistory([]);
    } catch (err: unknown) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return;
      }
      if (err instanceof PairBettingApiError && err.status < 500) {
        setSolveError(err.message);
        return;
      }
      setStatus('offline');
      onBackendReachable(false);
    } finally {
      if (solveAbort.current === controller) {
        setSolving(false);
      }
    }
  }, [canSolve, market, draft, targetDollars, onBackendReachable]);

  const handleToggleEdit = useCallback(() => {
    setSolveError('');
    if (draft) {
      setDraft(null);
      return;
    }
    if (market) {
      setDraft(market.orders.map((o) => ({ ...o })));
      setPlan(null);
      setPhase('idle');
      setElapsedMs(0);
    }
  }, [draft, market]);

  const handleSelectSolver = useCallback((next: BetSolverName) => {
    setSolver(next);
    setPlan(null);
    setPhase('idle');
    setElapsedMs(0);
    setHistory([]);
  }, []);

  // Space starts the race when focus isn't on a control.
  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.code !== 'Space') {
        return;
      }
      const activeEl = document.activeElement;
      if (
        activeEl instanceof HTMLElement &&
        (activeEl.matches('button, input, select, textarea, [role="button"]') ||
          activeEl.closest('button, [role="button"]') !== null)
      ) {
        return;
      }
      event.preventDefault();
      handleStartRace();
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [handleStartRace]);

  const horses = market?.candidates ?? 6;
  const tableTargetDollars = (table?.target ?? 0) * DOLLARS_PER_UNIT;

  const leader = useMemo<number | null>(() => {
    if (!plan || phase !== 'racing') {
      return null;
    }
    let best = 0;
    for (let h = 1; h < plan.finishMs.length; h += 1) {
      if (raceProgress(plan, h, elapsedMs) > raceProgress(plan, best, elapsedMs)) {
        best = h;
      }
    }
    return best;
  }, [plan, phase, elapsedMs]);

  const highlightedHorses = useMemo<Set<number>>(() => {
    if (phase === 'racing' && leader !== null) {
      return new Set([leader]);
    }
    if (phase === 'finished' && plan) {
      return new Set(plan.finishOrder.slice(0, 1));
    }
    if (status === 'ready' && market && cycles[0]) {
      return new Set(cycles[0].flatMap((i) => {
        const o = market.orders[i];
        return o ? [o.first, o.second] : [];
      }));
    }
    return new Set();
  }, [phase, leader, plan, status, market, cycles]);

  const plaque = useMemo<TrackPlaque>(() => {
    if (status === 'loading' || !market || !result || !exposure || !allExposure) {
      if (status === 'offline') {
        return {
          topLabel: 'HIPODROMO CERRADO',
          caption: 'Sin conexion con la casa de apuestas',
          detail: 'Enciende el servidor del casino: cd backend && make run web',
          tone: 'alert',
        };
      }
      if (status === 'error') {
        return {
          topLabel: 'HIPODROMO CERRADO',
          caption: 'La casa rechazo el mercado',
          detail: errorMessage,
          tone: 'alert',
        };
      }
      return {
        topLabel: 'HIPODROMO  |  APUESTAS EN PAREJA',
        caption: 'Los apostadores llenan la ventanilla...',
        detail: 'Cada boleto apuesta a que un caballo llega antes que otro',
        tone: 'neutral',
      };
    }

    if (phase === 'racing') {
      return {
        topLabel: `EN CARRERA  |  ${solverLabel(solver).toUpperCase()}`,
        caption: leader !== null ? `Punta: ${horseName(leader)}` : 'Arrancan!',
        detail:
          accepted.length > 0
            ? `Caja de la casa: ${formatDollars(cash)}  |  Minimo garantizado: ${formatDollars(exposure.guaranteed)}`
            : 'La casa no tiene boletos en juego',
        tone: 'gold',
      };
    }

    if (phase === 'finished' && plan) {
      const podium = plan.finishOrder
        .slice(0, 3)
        .map((h, place) => `${place + 1}. ${horseOf(h).name}`)
        .join('   ');
      return {
        topLabel: `LLEGADA  |  ${podium.toUpperCase()}`,
        caption:
          accepted.length > 0
            ? `La casa gana ${formatSignedDollars(cash)} (minimo garantizado ${formatDollars(exposure.guaranteed)})`
            : 'La casa no arriesgo nada: caja en $0',
        detail: `Aceptando todos los boletos habria quedado en ${formatSignedDollars(allCash)}`,
        tone: allCash < 0 ? 'gold' : 'clean',
      };
    }

    const topLabel = `LA CASA BUSCA GANAR MINIMO ${formatDollars(tableTargetDollars)}  |  ${solverLabel(solver).toUpperCase()}`;
    if (accepted.length > 0) {
      return {
        topLabel,
        caption: `Acepta ${accepted.length} de ${market.orders.length} boletos: gana minimo ${formatDollars(exposure.guaranteed)}`,
        detail: cycles[0]
          ? cycleSentence(market, cycles[0])
          : 'Ningun orden de llegada hace ganar a todos sus boletos a la vez',
        tone: 'gold',
      };
    }
    return {
      topLabel,
      caption: 'Ningun grupo de boletos es seguro: la casa los rechaza todos',
      detail:
        solver === 'cycleGreedy'
          ? 'La Casa Rapida solo cruza ciclos de 2 y 3 boletos: prueba la Casa Exacta'
          : `Ninguna combinacion asegura ${formatDollars(tableTargetDollars)} en todas las carreras`,
      tone: 'clean',
    };
  }, [
    status,
    errorMessage,
    market,
    result,
    exposure,
    allExposure,
    phase,
    plan,
    solver,
    leader,
    accepted,
    cash,
    allCash,
    cycles,
    tableTargetDollars,
  ]);

  const startLabel = phase === 'idle' ? 'Arrancar Carrera' : phase === 'racing' ? 'En Carrera...' : 'Correr Otra Vez';

  return (
    <div className="min-h-screen lg:h-screen casino-room-bg flex flex-col gap-3 lg:overflow-hidden px-4 py-3">
      {/* A. Top HUD */}
      <header className="w-full max-w-[1500px] mx-auto flex flex-wrap items-center justify-between gap-2.5 z-10">
        <button
          type="button"
          onClick={(e) => {
            e.currentTarget.blur();
            onBackToLobby();
          }}
          className="inline-flex items-center gap-2 rounded-full border border-[#c9a227]/35 bg-[#0a2217]/90 px-4 py-1.5 text-xs font-medium text-[#f5efe0] hover:border-[#d4af37] hover:bg-[#103322] transition-colors cursor-pointer"
        >
          <svg width="14" height="14" viewBox="0 0 16 16" fill="none" aria-hidden="true">
            <path
              d="M 10 3.5 L 5.5 8 L 10 12.5"
              stroke="#d4af37"
              strokeWidth="1.8"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </svg>
          <span>Salir al Salon</span>
        </button>

        <nav
          aria-label="Mercado y casa de apuestas"
          className="inline-flex flex-wrap items-center gap-1 rounded-full border border-[#c9a227]/30 bg-[#091f15]/90 p-1 shadow-lg"
        >
          {MARKET_PILLS.map((pill) => (
            <button
              key={pill.key}
              type="button"
              disabled={phase === 'racing' || status === 'loading'}
              onClick={(e) => {
                e.currentTarget.blur();
                handleNewMarket(pill.key);
              }}
              title="Abre un mercado nuevo"
              className={`rounded-full px-3.5 py-1 text-xs font-semibold transition-all cursor-pointer disabled:opacity-50 ${
                marketKind === pill.key
                  ? 'bg-[#d4af37] text-[#1a1208] shadow-sm'
                  : 'text-[#f5efe0]/80 hover:text-[#fffbeb] hover:bg-[#133825]'
              }`}
            >
              {pill.label}
            </button>
          ))}

          <span className="h-4 w-px bg-[#c9a227]/25 mx-0.5" aria-hidden="true" />

          {SOLVER_PILLS.map((pill) => (
            <button
              key={pill.key}
              type="button"
              disabled={phase === 'racing'}
              onClick={(e) => {
                e.currentTarget.blur();
                handleSelectSolver(pill.key);
              }}
              title={pill.hint}
              className={`rounded-full px-3.5 py-1 text-xs font-semibold transition-all cursor-pointer disabled:opacity-50 ${
                solver === pill.key
                  ? 'bg-[#196e41] text-[#fef08a] border border-[#d4af37]/60'
                  : 'text-[#fde68a] hover:bg-[#14452c] border border-transparent'
              }`}
            >
              {pill.label}
            </button>
          ))}
        </nav>

        <button
          type="button"
          disabled={!canRace}
          onClick={(e) => {
            e.currentTarget.blur();
            handleStartRace();
          }}
          className="inline-flex items-center gap-2 rounded-full bg-gradient-to-b from-[#e5c148] to-[#c9a227] px-5 py-1.5 text-xs font-bold tracking-[0.14em] text-[#1a1209] shadow-md transition-all hover:from-[#fde047] hover:to-[#d4af37] disabled:opacity-50 cursor-pointer disabled:cursor-default"
        >
          <svg width="12" height="12" viewBox="0 0 12 12" aria-hidden="true">
            <rect x="1" y="1" width="2" height="10" fill="#1a1209" />
            <rect x="3" y="1" width="7" height="5" fill="#1a1209" />
          </svg>
          <span>{startLabel.toUpperCase()}</span>
        </button>
      </header>

      {/* B. Track + ticket window */}
      <main className="flex-1 min-h-0 w-full max-w-[1500px] mx-auto flex flex-col lg:flex-row gap-4 animate-table-zoom">
        <section className="flex-1 min-w-0 min-h-0 flex items-center justify-center">
          <RaceTrackStage
            horses={horses}
            plan={plan}
            elapsedMs={elapsedMs}
            plaque={plaque}
            highlightedHorses={highlightedHorses}
          />
        </section>

        <aside className="lg:w-[380px] shrink-0 min-h-0 flex flex-col gap-3 rounded-3xl border border-[#c9a227]/30 bg-[#0a2217]/90 p-4 shadow-xl">
          <div className="flex items-baseline justify-between">
            <h2 className="text-sm font-semibold uppercase tracking-[0.16em] text-[#d4af37]">
              Ventanilla de Boletos
            </h2>
            {market && (
              <span className="text-[11px] text-[#f5efe0]/65">
                {market.candidates} caballos · {(draft ?? market.orders).length} boletos
              </span>
            )}
          </div>

          <div className="flex flex-col gap-2 rounded-2xl border border-[#c9a227]/20 px-3 py-2 text-[11px] text-[#f5efe0]/75">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
              <label className="inline-flex items-center gap-1.5" title="Se aplica al abrir un mercado nuevo">
                Caballos
                <input
                  type="number"
                  min={2}
                  max={MAX_HORSES}
                  value={horsesSetting}
                  onChange={(e) => setHorsesSetting(clampInt(e.target.valueAsNumber, 2, MAX_HORSES))}
                  className={SETTING_CLS}
                />
              </label>
              <label className="inline-flex items-center gap-1.5" title="Se aplica al abrir un mercado nuevo">
                Boletos
                <input
                  type="number"
                  min={2}
                  max={MAX_TICKETS}
                  value={ordersSetting}
                  onChange={(e) => setOrdersSetting(clampInt(e.target.valueAsNumber, 2, MAX_TICKETS))}
                  className={SETTING_CLS}
                />
              </label>
              <label className="inline-flex items-center gap-1.5" title="Ganancia minima que la casa exige en cualquier carrera">
                Meta $
                <input
                  type="number"
                  min={1}
                  max={MAX_TARGET_DOLLARS}
                  value={targetDollars}
                  onChange={(e) => setTargetDollars(clampInt(e.target.valueAsNumber, 1, MAX_TARGET_DOLLARS))}
                  className={SETTING_CLS}
                />
              </label>
            </div>
            <p className="text-[10px] leading-snug text-[#f5efe0]/50">
              Caballos y boletos se usan al abrir un mercado nuevo (botones de arriba). La meta y los boletos
              editados se aplican con Resolver.
            </p>
            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                disabled={!market || phase === 'racing' || solving}
                onClick={(e) => {
                  e.currentTarget.blur();
                  handleToggleEdit();
                }}
                className="rounded-full border border-[#c9a227]/50 px-3 py-0.5 text-xs font-semibold text-[#fde68a] hover:bg-[#14452c] disabled:opacity-50 cursor-pointer disabled:cursor-default"
              >
                {editing ? 'Descartar cambios' : 'Editar boletos'}
              </button>
              <button
                type="button"
                disabled={!canSolve}
                onClick={(e) => {
                  e.currentTarget.blur();
                  void handleSolve();
                }}
                title="Corre la Casa Exacta y la Casa Rapida sobre estos boletos y esta meta"
                className="rounded-full bg-[#d4af37] px-3 py-0.5 text-xs font-semibold text-[#1c140d] hover:bg-[#facc15] disabled:opacity-50 cursor-pointer disabled:cursor-default"
              >
                {solving ? 'Resolviendo...' : 'Resolver con ambas casas'}
              </button>
            </div>
            {draftInvalid && (
              <p className="text-[10px] text-[#fca5a5]">Un boleto apuesta un caballo contra si mismo.</p>
            )}
            {solveError && <p className="text-[10px] text-[#fca5a5]">{solveError}</p>}
          </div>

          {market && draft ? (
            <TicketEditor horses={market.candidates} orders={draft} onChange={setDraft} />
          ) : market && exposure && allExposure ? (
            <>
              <div className="grid grid-cols-3 gap-2 text-center">
                <div className="rounded-2xl bg-[#0d2c1e] px-2 py-2">
                  <div className="text-[10px] uppercase tracking-[0.12em] text-[#f5efe0]/60">Cobrado</div>
                  <div className="text-sm font-semibold tabular-nums text-[#fde68a]">
                    {formatDollars(exposure.revenue)}
                  </div>
                </div>
                <div className="rounded-2xl bg-[#0d2c1e] px-2 py-2">
                  <div className="text-[10px] uppercase tracking-[0.12em] text-[#f5efe0]/60">Peor pago</div>
                  <div className="text-sm font-semibold tabular-nums text-[#fca5a5]">
                    {formatDollars(exposure.worstPayout)}
                  </div>
                </div>
                <div className="rounded-2xl bg-[#0d2c1e] px-2 py-2">
                  <div className="text-[10px] uppercase tracking-[0.12em] text-[#f5efe0]/60">Minimo</div>
                  <div className="text-sm font-semibold tabular-nums text-[#86efac]">
                    {formatDollars(exposure.guaranteed)}
                  </div>
                </div>
              </div>

              <div className="flex items-center justify-between rounded-2xl border border-[#c9a227]/20 px-3 py-2 text-xs">
                <span className="text-[#f5efe0]/70">Caja de la casa</span>
                <strong
                  className={`text-lg tabular-nums ${cash < 0 ? 'text-[#fca5a5]' : 'text-[#fef08a]'}`}
                >
                  {formatDollars(cash)}
                </strong>
              </div>

              <p className="text-[11px] leading-snug text-[#f5efe0]/60">
                Si aceptara los {market.orders.length} boletos cobraria{' '}
                {formatDollars(allExposure.revenue)}, pero en la peor carrera quedaria en{' '}
                <span className={allExposure.guaranteed < 0 ? 'text-[#fca5a5]' : 'text-[#86efac]'}>
                  {formatSignedDollars(allExposure.guaranteed)}
                </span>
                .
              </p>

              <ul className="flex-1 min-h-0 overflow-y-auto flex flex-col gap-1.5 pr-1 [scrollbar-width:thin] [scrollbar-color:#c9a22766_transparent]">
                {market.orders.map((order, i) => {
                  const isAccepted = acceptedSet.has(i);
                  const state = ticketState(order, plan, elapsedMs);
                  const cycle = cycleOf.get(i);
                  let badge: { text: string; cls: string };
                  if (!isAccepted) {
                    badge = { text: 'Rechazado', cls: 'border-[#f5efe0]/15 text-[#f5efe0]/45' };
                  } else if (state === 'won') {
                    badge = {
                      text: `Paga ${formatDollars(orderPayout(order))}`,
                      cls: 'border-[#f87171]/50 bg-[#7f1d1d]/40 text-[#fecaca]',
                    };
                  } else if (state === 'lost') {
                    badge = { text: 'Cobrado', cls: 'border-[#4ade80]/50 bg-[#14532d]/60 text-[#bbf7d0]' };
                  } else {
                    badge = { text: 'Aceptado', cls: 'border-[#d4af37]/60 text-[#fde68a]' };
                  }

                  return (
                    <li
                      key={i}
                      className={`flex items-center gap-2 rounded-xl border px-2.5 py-1.5 text-xs transition-opacity ${
                        isAccepted
                          ? 'border-[#c9a227]/35 bg-[#103322]'
                          : 'border-transparent bg-[#0b2419] opacity-55'
                      }`}
                    >
                      <span className="w-5 text-right tabular-nums text-[#f5efe0]/45">{i + 1}</span>
                      <HorseDot id={order.first} />
                      <span className="text-[#f5efe0]/55">antes que</span>
                      <HorseDot id={order.second} />
                      <span className="ml-1 tabular-nums text-[#f5efe0]/80">
                        {formatDollars(orderCost(order) / order.quantity)} x {order.quantity}
                      </span>
                      {cycle !== undefined && (
                        <span
                          className="rounded-full bg-[#d4af37]/20 px-1.5 text-[10px] font-semibold text-[#fde68a]"
                          title="Ciclo de boletos que nunca ganan juntos"
                        >
                          C{cycle}
                        </span>
                      )}
                      <span className={`ml-auto shrink-0 rounded-full border px-2 py-0.5 text-[10px] font-semibold ${badge.cls}`}>
                        {badge.text}
                      </span>
                    </li>
                  );
                })}
              </ul>

              <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                <span className="text-[#f5efe0]/60">Carreras:</span>
                {history.length === 0 ? (
                  <span className="text-[#f5efe0]/40">ninguna todavia</span>
                ) : (
                  history.map((race, idx) => (
                    <span
                      key={idx}
                      title={`Aceptando todos: ${formatSignedDollars(race.allProfit)}`}
                      className={`rounded-full px-2 py-0.5 font-semibold tabular-nums ${
                        race.profit < 0 ? 'bg-[#7f1d1d]/50 text-[#fecaca]' : 'bg-[#14532d]/70 text-[#bbf7d0]'
                      }`}
                    >
                      {formatSignedDollars(race.profit)}
                    </span>
                  ))
                )}
              </div>
            </>
          ) : (
            <p className="text-xs text-[#f5efe0]/60">
              {status === 'loading' ? 'Abriendo la ventanilla...' : 'La ventanilla esta cerrada.'}
            </p>
          )}
        </aside>
      </main>

      {/* C. Bottom scoreboard (or offline banner) */}
      <footer className="w-full flex items-center justify-center z-10">
        {status === 'offline' || status === 'error' ? (
          <div className="inline-flex flex-wrap items-center justify-center gap-3 rounded-full border border-[#d4af37]/50 bg-[#1a120b]/95 px-5 py-1.5 text-xs text-[#fde68a] shadow-xl">
            <span>
              {status === 'offline'
                ? 'Enciende el servidor del casino: cd backend && make run web'
                : errorMessage}
            </span>
            <button
              type="button"
              onClick={() => setRequest((prev) => ({ ...prev, nonce: prev.nonce + 1 }))}
              className="rounded-full bg-[#d4af37] px-3.5 py-0.5 text-xs font-semibold text-[#1c140d] hover:bg-[#facc15] transition-colors cursor-pointer"
            >
              Reintentar
            </button>
          </div>
        ) : table ? (
          <div className="inline-flex flex-wrap items-center justify-center gap-4 rounded-full border border-[#c9a227]/28 bg-[#091f15]/90 px-4 py-1.5 text-xs text-[#f5efe0]/90 shadow-lg">
            {SOLVER_PILLS.map((pill, idx) => {
              const run = table.results[pill.key];
              return (
                <span key={pill.key} className="inline-flex items-center gap-1.5">
                  {idx > 0 && <span className="mr-2.5 h-3.5 w-px bg-[#c9a227]/25" aria-hidden="true" />}
                  <span className="text-[#f5efe0]/70">
                    {pill.label} ({pill.hint}):
                  </span>
                  <strong className="font-semibold tabular-nums text-[#fde68a]">
                    {formatChipDuration(run.durationNs)}
                  </strong>
                  <span className={run.profitable ? 'text-[#86efac]' : 'text-[#f5efe0]/50'}>
                    {run.profitable ? `${run.accepted.length} boletos` : 'sin ganancia segura'}
                  </span>
                </span>
              );
            })}
          </div>
        ) : null}
      </footer>
    </div>
  );
}
