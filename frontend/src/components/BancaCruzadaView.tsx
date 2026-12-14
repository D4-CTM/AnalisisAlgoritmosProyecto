import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { detectRing, generateBank } from '../api/hamiltonianApi';
import type {
  BankGraph,
  BankScenario,
  CycleResult,
  CycleSolverKey,
} from '../types/hamiltonian';
import { type CleanCertificate, findCleanCertificate } from '../utils/cleanCertificate';
import { formatChipDuration } from '../utils/formatters';
import { BankRingStage } from './BankRingStage';

interface BancaCruzadaViewProps {
  onBackToLobby: () => void;
  onBackendReachable: (online: boolean) => void;
}

type StampKind = 'culpable' | 'limpia' | 'inconcluso' | 'escapo' | 'verificada';

interface Score {
  caught: number;
  escaped: number;
  clean: number;
}

const SCENARIO_PILLS: readonly { key: BankScenario; label: string }[] = [
  { key: 'ring', label: 'Banca Sospechosa' },
  { key: 'random', label: 'Banca al Azar' },
  { key: 'clean', label: 'Banca Limpia' },
];

// Heuristic detectors only: the exact search is kept for the forensic audit.
const DETECTORS: readonly { key: CycleSolverKey; label: string }[] = [
  { key: 'branching', label: 'Ramificado (final)' },
  { key: 'pathCover', label: 'Path cover' },
  { key: 'posa', label: 'Posa' },
  { key: 'windows', label: 'Ventanas' },
  { key: 'reductions', label: 'Reducciones' },
];

const STAMPS: Record<StampKind, { label: string; color: string }> = {
  culpable: { label: 'CULPABLE', color: '#ef4444' },
  limpia: { label: 'LIMPIA', color: '#34d399' },
  inconcluso: { label: 'INCONCLUSO', color: '#f59e0b' },
  escapo: { label: 'SE ESCAPO', color: '#fb923c' },
  verificada: { label: 'LIMPIA · VERIFICADA', color: '#34d399' },
};

const MIN_ACCOUNTS = 6;
const MAX_ACCOUNTS = 40;
// The forensic audit is one exact window search, and windows/core's Held–Karp stops at 20 vertices.
const MAX_FORENSIC_ACCOUNTS = 20;
const ESCAPED_RING_COLOR = '#fb923c';

// Fewest and most transfers a bank of `accounts` can have in `scenario`. A clean bank is two blocks sharing one
// account (backend creator.NonHamiltonian): it needs both cycles and holds at most a triangle plus a complete block.
function transferBounds(scenario: BankScenario, accounts: number): [number, number] {
  const most = Math.min((accounts * (accounts - 1)) / 2, accounts * 4);
  if (scenario === 'clean') {
    return [accounts + 1, Math.min(most, 3 + ((accounts - 2) * (accounts - 3)) / 2)];
  }
  return [accounts, most];
}

function clamp(value: number, [lo, hi]: [number, number]): number {
  return Math.max(lo, Math.min(hi, value));
}

function shuffled(n: number): number[] {
  const out = Array.from({ length: n }, (_, i) => i);
  for (let i = n - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [out[i], out[j]] = [out[j], out[i]];
  }
  return out;
}

// Distinct 4-digit account numbers, so labels don't give away the generator's 0 -> 1 -> ... -> n-1 ring.
function accountLabels(n: number): string[] {
  const used = new Set<number>();
  const labels: string[] = [];
  while (labels.length < n) {
    const num = 1000 + Math.floor(Math.random() * 9000);
    if (!used.has(num)) {
      used.add(num);
      labels.push(`Cta. ${num}`);
    }
  }
  return labels;
}

// "a", "a y b", "a, b y c".
function joinSpanish(items: string[]): string {
  return items.length <= 1 ? items.join('') : `${items.slice(0, -1).join(', ')} y ${items[items.length - 1]}`;
}

// Why a clean bank has no ring, in words: the certificate when there is one, otherwise where the proof came from.
//
// Function created by claude
function cleanReason(certificate: CleanCertificate | null, labels: string[], stamp: StampKind): string {
  if (certificate?.kind === 'cut') {
    const cut = labels[certificate.cut];
    const sizes = certificate.groups.map((g) => String(g.length));
    return `La ${cut} es una cuenta de corte: sin ella, la banca queda partida en ${certificate.groups.length} grupos de ${joinSpanish(sizes)} cuentas. Un anillo tendria que salir de un grupo y volver a el pasando por ${cut}, asi que la visitaria dos veces.`;
  }
  if (certificate?.kind === 'forced') {
    const hub = labels[certificate.hub];
    const forced = joinSpanish(certificate.forced.map((v) => labels[v]));
    return `${forced} tienen solo dos transferencias, y un anillo debe usar las dos. Cada una manda una a ${hub}, que terminaria con ${certificate.forced.length} transferencias del anillo, pero en un anillo cada cuenta usa exactamente 2.`;
  }
  if (stamp === 'verificada') {
    return 'No hay una causa simple que mostrar: la auditoria exacta probo todas las rutas posibles y ninguna cierra el anillo.';
  }
  return 'Una reduccion del detector encontro una contradiccion en las transferencias obligatorias: una cuenta que se queda con menos de 2 transferencias, una con 3 forzadas, o un anillo forzado que deja cuentas afuera.';
}

function isAbort(err: unknown): boolean {
  return err instanceof DOMException && err.name === 'AbortError';
}

function formatDuration(ns: number): string {
  return ns >= 1e9 ? `${(ns / 1e9).toFixed(2)} s` : formatChipDuration(ns);
}

// Stamp on the case: the forensic audit, when it ran, overrides the detector.
function stampOf(result: CycleResult | null, forensic: CycleResult | null): StampKind | null {
  if (forensic) {
    return forensic.status === 'found' ? 'escapo' : 'verificada';
  }
  if (!result) {
    return null;
  }
  if (result.status === 'found') {
    return 'culpable';
  }
  return result.status === 'provenNone' ? 'limpia' : 'inconcluso';
}

// Third table of the casino: a bank whose accounts may hide a laundering ring, i.e. a Hamiltonian cycle through every
// account. A heuristic detector traces the ring; when it gives up, an exact forensic audit settles the case, and the
// session score keeps how often the detector caught the ring, let it escape or cleared the bank.
//
// Function created by claude
export function BancaCruzadaView({ onBackToLobby, onBackendReachable }: BancaCruzadaViewProps) {
  const [scenario, setScenario] = useState<BankScenario>('ring');
  const [accounts, setAccounts] = useState<number>(14);
  const [transfers, setTransfers] = useState<number>(24);
  const [detector, setDetector] = useState<CycleSolverKey>('branching');

  const [graph, setGraph] = useState<BankGraph | null>(null);
  const [seatOf, setSeatOf] = useState<number[]>([]);
  const [labels, setLabels] = useState<string[]>([]);
  const [result, setResult] = useState<CycleResult | null>(null);
  const [forensic, setForensic] = useState<CycleResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [isGenerating, setIsGenerating] = useState<boolean>(false);
  const [isTracing, setIsTracing] = useState<boolean>(false);
  const [isAuditing, setIsAuditing] = useState<boolean>(false);
  const [score, setScore] = useState<Score>({ caught: 0, escaped: 0, clean: 0 });

  const requestRef = useRef<AbortController | null>(null);
  // Every bank is scored once, on its first final verdict.
  const bankIdRef = useRef<number>(0);
  const scoredBankRef = useRef<number>(-1);

  const startRequest = useCallback((): AbortController => {
    requestRef.current?.abort();
    const controller = new AbortController();
    requestRef.current = controller;
    return controller;
  }, []);

  const scoreBank = useCallback((key: keyof Score) => {
    if (scoredBankRef.current === bankIdRef.current) {
      return;
    }
    scoredBankRef.current = bankIdRef.current;
    setScore((prev) => ({ ...prev, [key]: prev[key] + 1 }));
  }, []);

  const handleFailure = useCallback(
    (err: unknown) => {
      setError(err instanceof Error ? err.message : String(err));
      if (err instanceof TypeError) {
        onBackendReachable(false);
      }
    },
    [onBackendReachable],
  );

  const handleGenerate = useCallback(
    async (nextScenario: BankScenario) => {
      const controller = startRequest();
      const edges = clamp(transfers, transferBounds(nextScenario, accounts));
      setScenario(nextScenario);
      setTransfers(edges);
      setIsGenerating(true);
      setIsTracing(false);
      setIsAuditing(false);
      setResult(null);
      setForensic(null);
      setError(null);

      try {
        const bank = await generateBank(nextScenario, accounts, edges, controller.signal);
        bankIdRef.current++;
        setGraph(bank);
        setSeatOf(shuffled(bank.verts));
        setLabels(accountLabels(bank.verts));
        onBackendReachable(true);
      } catch (err: unknown) {
        if (!isAbort(err)) {
          handleFailure(err);
        }
      } finally {
        if (requestRef.current === controller) {
          setIsGenerating(false);
        }
      }
    },
    [accounts, transfers, startRequest, onBackendReachable, handleFailure],
  );

  const handleTrace = useCallback(async () => {
    if (!graph) {
      return;
    }
    const controller = startRequest();
    setIsTracing(true);
    setResult(null);
    setForensic(null);
    setError(null);

    try {
      const traced = await detectRing(graph.adjacency, detector, controller.signal);
      setResult(traced);
      if (traced.status === 'found') {
        scoreBank('caught');
      } else if (traced.status === 'provenNone') {
        scoreBank('clean');
      }
      onBackendReachable(true);
    } catch (err: unknown) {
      if (!isAbort(err)) {
        handleFailure(err);
      }
    } finally {
      if (requestRef.current === controller) {
        setIsTracing(false);
      }
    }
  }, [graph, detector, startRequest, scoreBank, onBackendReachable, handleFailure]);

  const handleAudit = useCallback(async () => {
    if (!graph) {
      return;
    }
    const controller = startRequest();
    setIsAuditing(true);
    setForensic(null);
    setError(null);

    try {
      const audited = await detectRing(graph.adjacency, 'exactWindow', controller.signal);
      setForensic(audited);
      scoreBank(audited.status === 'found' ? 'escaped' : 'clean');
      onBackendReachable(true);
    } catch (err: unknown) {
      if (!isAbort(err)) {
        handleFailure(err);
      }
    } finally {
      if (requestRef.current === controller) {
        setIsAuditing(false);
      }
    }
  }, [graph, startRequest, scoreBank, onBackendReachable, handleFailure]);

  // Open the table with a suspicious bank already on it. Runs on mount only: later banks come from the buttons, not
  // from moving the sliders.
  useEffect(() => {
    void handleGenerate('ring');
    return () => requestRef.current?.abort();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const handleAccountsChange = (value: number) => {
    setAccounts(value);
    setTransfers((prev) => clamp(prev, transferBounds(scenario, value)));
  };

  const ring =
    forensic?.status === 'found'
      ? forensic.cycle
      : result?.status === 'found'
        ? result.cycle
        : [];
  const busy = isGenerating || isTracing || isAuditing;
  const stamp = busy ? null : stampOf(result, forensic);
  const [minTransfers, maxTransfers] = transferBounds(scenario, accounts);
  const isClean = stamp === 'limpia' || stamp === 'verificada';
  const certificate = useMemo(
    () => (isClean && graph ? findCleanCertificate(graph) : null),
    [isClean, graph],
  );

  return (
    <div className="min-h-screen lg:h-screen casino-room-bg flex flex-col overflow-hidden px-4 py-3 gap-3">
      <header className="w-full max-w-7xl mx-auto flex flex-wrap items-center justify-between gap-2.5 z-10">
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
          aria-label="Seleccionar banca"
          className="inline-flex flex-wrap items-center gap-1 rounded-full border border-[#c9a227]/30 bg-[#091f15]/90 p-1 shadow-lg"
        >
          {SCENARIO_PILLS.map((pill) => (
            <button
              key={pill.key}
              type="button"
              disabled={busy}
              onClick={(e) => {
                e.currentTarget.blur();
                void handleGenerate(pill.key);
              }}
              className={`rounded-full px-3.5 py-1 text-xs font-semibold transition-all cursor-pointer disabled:opacity-50 ${
                scenario === pill.key
                  ? 'bg-[#d4af37] text-[#1a1208] shadow-sm'
                  : 'text-[#f5efe0]/80 hover:text-[#fffbeb] hover:bg-[#133825]'
              }`}
            >
              {pill.label}
            </button>
          ))}
        </nav>

        <div className="text-right">
          <h1 className="text-lg font-semibold tracking-[0.18em] text-[#f5efe0]">BANCA CRUZADA</h1>
          <p className="text-[11px] uppercase tracking-[0.14em] text-[#d4af37]/80">Detector de Anillos de Lavado</p>
        </div>
      </header>

      <main className="w-full max-w-7xl mx-auto flex-1 min-h-0 grid grid-cols-1 lg:grid-cols-[1fr_320px] gap-4">
        <section className="relative min-h-[320px] lg:min-h-0 flex items-center justify-center animate-table-zoom">
          <BankRingStage
            graph={graph}
            seatOf={seatOf}
            labels={labels}
            ring={ring}
            isTracing={isTracing || isAuditing}
            ringColor={forensic?.status === 'found' ? ESCAPED_RING_COLOR : undefined}
            certificate={certificate}
          />
          {stamp && <CaseStamp kind={stamp} />}
        </section>

        <aside className="flex flex-col gap-3 lg:overflow-y-auto">
          <div className="rounded-2xl border border-[#c9a227]/30 bg-[#0b2419]/90 p-4 shadow-xl text-[#f5efe0]">
            <h2 className="text-xs uppercase tracking-[0.15em] text-[#d4af37]/85 mb-3">Libro de la Banca</h2>

            <label className="block text-xs mb-3">
              <span className="flex justify-between">
                <span>Cuentas</span>
                <span className="text-[#fde68a] font-semibold">{accounts}</span>
              </span>
              <input
                type="range"
                min={MIN_ACCOUNTS}
                max={MAX_ACCOUNTS}
                value={accounts}
                disabled={busy}
                onChange={(e) => handleAccountsChange(Number(e.target.value))}
                className="w-full accent-[#d4af37]"
              />
            </label>

            <label className="block text-xs mb-3">
              <span className="flex justify-between">
                <span>Transferencias</span>
                <span className="text-[#fde68a] font-semibold">{transfers}</span>
              </span>
              <input
                type="range"
                min={minTransfers}
                max={maxTransfers}
                value={transfers}
                disabled={busy}
                onChange={(e) => setTransfers(Number(e.target.value))}
                className="w-full accent-[#d4af37]"
              />
            </label>

            <label className="block text-xs mb-4">
              <span className="block mb-1">Detector</span>
              <select
                value={detector}
                disabled={busy}
                onChange={(e) => setDetector(e.target.value as CycleSolverKey)}
                className="w-full rounded-lg border border-[#c9a227]/35 bg-[#091f15] px-2 py-1.5 text-xs text-[#f5efe0] cursor-pointer"
              >
                {DETECTORS.map((d) => (
                  <option key={d.key} value={d.key}>
                    {d.label}
                  </option>
                ))}
              </select>
            </label>

            <div className="flex gap-2">
              <button
                type="button"
                disabled={busy}
                onClick={() => void handleGenerate(scenario)}
                className="flex-1 rounded-full border border-[#d4af37]/60 px-3 py-2 text-[11px] font-bold tracking-[0.12em] text-[#fde68a] hover:bg-[#14452c] transition-colors cursor-pointer disabled:opacity-50"
              >
                NUEVA BANCA
              </button>
              <button
                type="button"
                disabled={busy || !graph}
                onClick={() => void handleTrace()}
                className="flex-1 rounded-full bg-gradient-to-b from-[#e5c148] to-[#c9a227] px-3 py-2 text-[11px] font-bold tracking-[0.12em] text-[#1a1209] shadow-md hover:from-[#fde047] hover:to-[#d4af37] transition-all cursor-pointer disabled:opacity-50"
              >
                {isTracing ? 'RASTREANDO...' : 'RASTREAR ANILLO'}
              </button>
            </div>
          </div>

          <CaseFile
            graph={graph}
            labels={labels}
            result={result}
            forensic={forensic}
            stamp={stamp}
            certificate={certificate}
            error={error}
            isGenerating={isGenerating}
            isTracing={isTracing}
            isAuditing={isAuditing}
            onAudit={() => void handleAudit()}
          />

          <Scoreboard score={score} />
        </aside>
      </main>
    </div>
  );
}

// Rubber stamp over the table with the case's verdict.
//
// Function created by claude
function CaseStamp({ kind }: { kind: StampKind }) {
  const { label, color } = STAMPS[kind];
  return (
    <div className="pointer-events-none absolute top-4 right-4 animate-banner-pop" aria-hidden="true">
      <span
        className="inline-block -rotate-12 rounded-lg border-4 px-4 py-1.5 text-xl font-black tracking-[0.2em] bg-[#04110b]/70 shadow-xl"
        style={{ borderColor: color, color }}
      >
        {label}
      </span>
    </div>
  );
}

interface CaseFileProps {
  graph: BankGraph | null;
  labels: string[];
  result: CycleResult | null;
  forensic: CycleResult | null;
  stamp: StampKind | null;
  certificate: CleanCertificate | null;
  error: string | null;
  isGenerating: boolean;
  isTracing: boolean;
  isAuditing: boolean;
  onAudit: () => void;
}

// Case file of the current bank: the verdict, the audit button for inconclusive cases, the times of the detector and
// the audit, and the route of the money once a ring is known.
//
// Function created by claude
function CaseFile({
  graph,
  labels,
  result,
  forensic,
  stamp,
  certificate,
  error,
  isGenerating,
  isTracing,
  isAuditing,
  onAudit,
}: CaseFileProps) {
  const detectorName = result?.solver ?? '';
  let title = 'Banca en espera';
  let body =
    'Rastrea la banca para buscar un anillo que pase por todas las cuentas una sola vez y vuelva al origen.';

  if (error) {
    title = 'El detector fallo';
    body = error;
  } else if (isGenerating) {
    title = 'Abriendo libros...';
    body = 'Generando las cuentas y sus transferencias.';
  } else if (isTracing) {
    title = 'Rastreando...';
    body = 'Siguiendo el dinero de cuenta en cuenta.';
  } else if (isAuditing) {
    title = 'Auditoria forense en curso...';
    body = 'Revisando de forma exacta todas las rutas posibles entre las cuentas.';
  } else if (stamp === 'culpable') {
    title = 'Anillo de lavado detectado';
    body = `El detector ${detectorName} trazo el anillo: el dinero pasa por las ${result?.cycle.length} cuentas una sola vez y vuelve a la cuenta de origen.`;
  } else if (stamp === 'limpia') {
    title = 'Banca limpia';
    body = 'Una reduccion del detector probo que ningun anillo puede pasar por todas las cuentas.';
  } else if (stamp === 'inconcluso') {
    title = 'Caso inconcluso';
    body = `El detector ${detectorName} se rindio sin encontrar un anillo, pero eso no prueba que no exista: es una heuristica.`;
  } else if (stamp === 'escapo') {
    title = 'El lavado se escapo';
    body = `La auditoria encontro el anillo que el detector ${detectorName} no vio. Es el precio de la heuristica: es rapida, pero no siempre encuentra lo que existe.`;
  } else if (stamp === 'verificada') {
    title = 'Banca limpia (verificada)';
    body = 'La auditoria reviso todas las rutas: no existe ningun anillo. El detector no fallo; no habia nada que encontrar.';
  }

  const stampColor = !error && stamp ? STAMPS[stamp].color : error ? '#ef4444' : 'rgba(201, 162, 39, 0.3)';
  const ring = forensic?.status === 'found' ? forensic.cycle : result?.status === 'found' ? result.cycle : [];
  const canAudit = graph !== null && graph.verts <= MAX_FORENSIC_ACCOUNTS;
  const settled = !error && !isTracing && !isAuditing;

  return (
    <div
      className="rounded-2xl border-2 bg-[#0b2419]/90 p-4 shadow-xl text-[#f5efe0] animate-banner-pop"
      style={{ borderColor: stampColor }}
    >
      <h2 className="text-base font-semibold text-[#fffbeb]">{title}</h2>
      <p className="mt-1 text-xs text-[#f5efe0]/75 break-words">{body}</p>

      {settled && (stamp === 'limpia' || stamp === 'verificada') && (
        <div className="mt-3 rounded-xl border border-[#ef4444]/40 bg-[#091f15] p-3">
          <h3 className="text-[11px] uppercase tracking-[0.12em] text-[#fca5a5]">Por que esta limpia</h3>
          <p className="mt-1 text-xs text-[#f5efe0]/85">{cleanReason(certificate, labels, stamp)}</p>
          {certificate && (
            <p className="mt-1.5 text-[10px] text-[#f5efe0]/55">
              {certificate.kind === 'cut'
                ? 'En la mesa: la cuenta de corte va marcada en rojo y cada grupo con su color.'
                : 'En la mesa: la cuenta saturada va marcada en rojo, con sus transferencias forzadas.'}
            </p>
          )}
        </div>
      )}

      {settled && stamp === 'inconcluso' && (
        <div className="mt-3">
          <button
            type="button"
            disabled={!canAudit}
            onClick={onAudit}
            className="w-full rounded-full bg-gradient-to-b from-[#fbbf24] to-[#d97706] px-3 py-2 text-[11px] font-bold tracking-[0.12em] text-[#1a1209] shadow-md hover:from-[#fcd34d] hover:to-[#f59e0b] transition-all cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
          >
            ENVIAR A AUDITORIA FORENSE
          </button>
          <p className="mt-1.5 text-[10px] text-[#f5efe0]/55">
            {canAudit
              ? 'Busqueda exacta: backtracking hasta 12 cuentas, Held–Karp hasta 20. Da un veredicto definitivo.'
              : `La auditoria solo cubre bancas de hasta ${MAX_FORENSIC_ACCOUNTS} cuentas: Held–Karp guarda una tabla de 2^n entradas.`}
          </p>
        </div>
      )}

      {graph && (
        <p className="mt-3 text-[11px] text-[#d4af37]/80">
          {graph.verts} cuentas &middot; {graph.edges.length} transferencias
        </p>
      )}

      {settled && result && (
        <dl className="mt-1 grid grid-cols-[auto_1fr] gap-x-2 text-[11px] text-[#d4af37]/80">
          <dt>Detector {result.solver}</dt>
          <dd className="text-right">{formatDuration(result.durationNs)}</dd>
          {forensic && (
            <>
              <dt>Auditoria exacta</dt>
              <dd className="text-right">{formatDuration(forensic.durationNs)}</dd>
              {result.durationNs > 0 && forensic.durationNs > 0 && (
                <dd className="col-span-2 text-right text-[10px] text-[#f5efe0]/55">
                  {forensic.durationNs >= result.durationNs
                    ? `${(forensic.durationNs / result.durationNs).toFixed(1)}x mas lenta que el detector`
                    : `${(result.durationNs / forensic.durationNs).toFixed(1)}x mas rapida que el detector`}
                </dd>
              )}
            </>
          )}
        </dl>
      )}

      {settled && ring.length > 0 && (
        <ol className="mt-3 max-h-40 overflow-y-auto text-[11px] leading-5 text-[#fde68a]/90 columns-2">
          {[...ring, ring[0]].map((v, i) => (
            <li key={i}>
              {i + 1}. {labels[v]}
            </li>
          ))}
        </ol>
      )}
    </div>
  );
}

// Session tally of every bank with a final verdict, and how often the detector caught a ring that existed.
//
// Function created by claude
function Scoreboard({ score }: { score: Score }) {
  const rings = score.caught + score.escaped;
  const cells = [
    { label: 'Atrapados', value: score.caught, color: '#facc15' },
    { label: 'Escapados', value: score.escaped, color: ESCAPED_RING_COLOR },
    { label: 'Limpias', value: score.clean, color: '#34d399' },
  ];

  return (
    <div className="rounded-2xl border border-[#c9a227]/30 bg-[#0b2419]/90 p-4 shadow-xl text-[#f5efe0]">
      <h2 className="text-xs uppercase tracking-[0.15em] text-[#d4af37]/85 mb-3">Marcador de la Sesion</h2>
      <div className="grid grid-cols-3 gap-2 text-center">
        {cells.map((cell) => (
          <div key={cell.label} className="rounded-xl bg-[#091f15] py-2">
            <div className="text-xl font-semibold" style={{ color: cell.color }}>
              {cell.value}
            </div>
            <div className="text-[10px] uppercase tracking-[0.1em] text-[#f5efe0]/60">{cell.label}</div>
          </div>
        ))}
      </div>
      <p className="mt-3 text-[11px] text-[#f5efe0]/70">
        Acierto del detector:{' '}
        <span className="font-semibold text-[#fde68a]">
          {rings > 0 ? `${Math.round((score.caught / rings) * 100)}%` : '—'}
        </span>
        {rings > 0 && (
          <span className="text-[#f5efe0]/50">
            {' '}
            ({score.caught} de {rings} anillos)
          </span>
        )}
      </p>
    </div>
  );
}
