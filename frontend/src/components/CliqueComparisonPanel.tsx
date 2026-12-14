import { useMemo } from 'react';
import type {
  ExperimentHistoryEntry,
  TraceApiResponse,
  TracePhase,
} from '../types/clique';
import { formatChipDuration, getShortPlayerName } from '../utils/formatters';

interface CliqueComparisonPanelProps {
  data: TraceApiResponse;
  history: readonly ExperimentHistoryEntry[];
  canShowPokerTable: boolean;
  onShowPokerTable: () => void;
  onOpenEditor: (initialTab?: 'people' | 'scale' | 'import') => void;
  onClearHistory: () => void;
}

function formatDurationPrecise(ns: number, timedOut?: boolean): string {
  if (timedOut) {
    return `> ${(ns / 1e9).toFixed(1)} s (timeout)`;
  }
  if (!Number.isFinite(ns) || ns < 0) {
    return '0.0 us';
  }
  if (ns >= 1e9) {
    return `${(ns / 1e9).toFixed(2)} s`;
  }
  return formatChipDuration(ns);
}

function formatRatio(fasterNs: number, slowerNs: number): string {
  const denom = Math.max(1, fasterNs);
  const ratio = slowerNs / denom;
  if (ratio >= 100) {
    return `${Math.round(ratio).toLocaleString('es-ES')}x`;
  }
  if (ratio >= 10) {
    return `${ratio.toFixed(1)}x`;
  }
  return `${ratio.toFixed(2)}x`;
}

function phaseSpanishLabel(phase: TracePhase): string {
  switch (phase) {
    case 'trivial':
      return 'Caso trivial';
    case 'kcore':
      return 'Fase 1a · (k-1)-core';
    case 'coloring':
      return 'Fase 1b · Coloracion';
    case 'greedy':
      return 'Fase 2 · Voraz';
    case 'repair':
      return 'Fase 3 · 1-swap tabu';
  }
}

function coreSwapBadge(data: TraceApiResponse): {
  label: string;
  tone: 'found' | 'exact-no' | 'heuristic-no';
} {
  const { trace } = data;
  if (trace.found) {
    return {
      label: 'Encontro clique · Verificada (0% FP)',
      tone: 'found',
    };
  }
  if (trace.phase === 'kcore' || trace.phase === 'coloring' || trace.phase === 'trivial') {
    return {
      label: `Sin clique · Prueba exacta (${phaseSpanishLabel(trace.phase)})`,
      tone: 'exact-no',
    };
  }
  return {
    label: 'No encontro · Heuristico (Fases 2-3)',
    tone: 'heuristic-no',
  };
}

function logBarWidth(ns: number, maxNs: number): number {
  const safeVal = Math.max(100, ns);
  const safeMax = Math.max(1000, maxNs);
  const ratio = Math.log10(safeVal) / Math.log10(safeMax);
  return Math.max(8, Math.min(100, Math.round(ratio * 100)));
}

function buildDirectAnalysis(data: TraceApiResponse): {
  summary: string;
  coreSwapReason: string;
  communityReason: string;
  tradeoffNote: string;
} {
  const { trace, comparison, players, edges, k } = data;
  const v = players.length;
  const e = edges.length;
  const maxE = (v * (v - 1)) / 2;
  const densityPct = maxE > 0 ? Math.round((e / maxE) * 100) : 0;

  const cs = comparison.coreSwap;
  const bk = comparison.bk;
  const bk2 = comparison.bk2;
  const bkCalls = bk.metrics?.recursiveCalls ?? 0;
  const bk2Calls = bk2.metrics?.recursiveCalls ?? 0;

  const isFalseNegative = !cs.hasClique && (bk.hasClique || bk2.hasClique);
  const csWonVsBk = bk.timedOut || cs.durationNs < bk.durationNs;

  let summary = '';
  if (isFalseNegative) {
    summary =
      'Bron-Kerbosch encontro una k-clique que CoreSwap no alcanzo (diferencia entre exacto y heuristico).';
  } else if (bk.timedOut || bk2.timedOut) {
    summary = `CoreSwap termino en ${formatDurationPrecise(cs.durationNs)}, mientras Bron-Kerbosch agoto el limite de tiempo.`;
  } else if (csWonVsBk) {
    summary = `CoreSwap fue ${formatRatio(cs.durationNs, bk.durationNs)} mas rapido que Bron-Kerbosch v1 (${formatDurationPrecise(cs.durationNs)} vs ${formatDurationPrecise(bk.durationNs)}).`;
  } else {
    summary = `Bron-Kerbosch v1 fue ${formatRatio(bk.durationNs, cs.durationNs)} mas rapido que CoreSwap (${formatDurationPrecise(bk.durationNs)} vs ${formatDurationPrecise(cs.durationNs)}).`;
  }

  let coreSwapReason = '';
  if (trace.phase === 'kcore' && !trace.found) {
    coreSwapReason = `CoreSwap corto en Fase 1a: elimino ${trace.corePruned.length} de ${v} personas con grado < ${k - 1}, dejando ${trace.coreAlive.length} (< k=${k}).`;
  } else if (trace.phase === 'coloring' && !trace.found) {
    coreSwapReason = `CoreSwap corto en Fase 1b: pinto el nucleo de ${trace.coreAlive.length} personas con solo ${trace.colorsUsed} colores (< k=${k}), descartando cualquier ${k}-clique en tiempo polinomial.`;
  } else if (trace.phase === 'greedy' && trace.found) {
    const tried = trace.seedsTried ?? 1;
    coreSwapReason = `CoreSwap filtro ${trace.corePruned.length} nodos, calculo triangulos y ${trace.colorsUsed} colores, y encontro la ${k}-clique en Fase 2 tras probar ${tried} ${tried === 1 ? 'semilla' : 'semillas'}.`;
  } else if (trace.phase === 'repair' && trace.found) {
    coreSwapReason = `CoreSwap se atasco en tamano ${trace.bestGreedySize ?? k - 1} en Fase 2, pero Fase 3 aplico ${trace.repairSteps.length} intercambio(s) 1-swap con lista tabu y completo la ${k}-clique.`;
  } else if (isFalseNegative) {
    coreSwapReason = `CoreSwap llego a tamano ${trace.bestGreedySize ?? '?'} y probo ${trace.repairSteps.length} paso(s) 1-swap sin poder escapar; salir de esa clique trampa requeria un salto 2-swap.`;
  } else {
    coreSwapReason = `CoreSwap recorrio sus 4 fases (${trace.coreAlive.length} en nucleo, ${trace.colorsUsed} colores, ${trace.seedsTried ?? 0} semillas, ${trace.repairSteps.length} swaps) sin encontrar ${k}-clique.`;
  }

  const bkCallsText = bk.timedOut
    ? `mas de ${bkCalls.toLocaleString('es-ES')} llamadas recursivas (timeout)`
    : `${bkCalls.toLocaleString('es-ES')} llamada(s) recursiva(s)`;
  const bk2CallsText = bk2.timedOut
    ? `mas de ${bk2Calls.toLocaleString('es-ES')} llamadas (timeout)`
    : `${bk2Calls.toLocaleString('es-ES')} llamada(s)`;

  const communityReason = `Bron-Kerbosch v1 exploro ${bkCallsText} (${bk.metrics?.branchesPruned.toLocaleString('es-ES') ?? 0} ramas podadas) y v2 exploro ${bk2CallsText} sobre el mismo grafo de ${v} personas y ${e} conexiones (${densityPct}%).`;

  let tradeoffNote = '';
  if (isFalseNegative) {
    tradeoffNote =
      'Balance: aqui gana la comunidad en exactitud (siempre encuentra la solucion), mientras CoreSwap paga el limite de ser una heuristica polinomial.';
  } else if (!csWonVsBk) {
    tradeoffNote = `Balance: en este grafo pequeno (V=${v}, ${bkCalls} llamadas), Bron-Kerbosch gana en velocidad porque evita el precalculo fijo de triangulos y doble coloracion de CoreSwap.`;
  } else if (trace.phase === 'coloring' && !trace.found) {
    tradeoffNote =
      'Balance: aqui gana CoreSwap en tiempo porque la coloracion corta el grafo de golpe, mientras Bron-Kerbosch clasico no usa cota cromatica y enumera miles de cliques maximales de tamano k-1.';
  } else {
    tradeoffNote = `Balance: al aumentar tamano y densidad (V=${v}, ${densityPct}%), el arbol recursivo exacto de Bron-Kerbosch crece exponencialmente mientras CoreSwap se mantiene polinomial.`;
  }

  return { summary, coreSwapReason, communityReason, tradeoffNote };
}

export function CliqueComparisonPanel({
  data,
  history,
  canShowPokerTable,
  onShowPokerTable,
  onOpenEditor,
  onClearHistory,
}: CliqueComparisonPanelProps) {
  const { trace, comparison, players, edges, k } = data;
  const v = players.length;
  const e = edges.length;
  const maxE = (v * (v - 1)) / 2;
  const densityPct = maxE > 0 ? Math.round((e / maxE) * 100) : 0;

  const csBadge = useMemo(() => coreSwapBadge(data), [data]);
  const analysis = useMemo(() => buildDirectAnalysis(data), [data]);

  const maxRunNs = Math.max(
    comparison.coreSwap.durationNs,
    comparison.bk.durationNs,
    comparison.bk2.durationNs,
    1000,
  );

  const consensus =
    !comparison.bk.timedOut &&
    !comparison.bk2.timedOut &&
    comparison.coreSwap.hasClique === comparison.bk.hasClique &&
    comparison.bk.hasClique === comparison.bk2.hasClique;

  const formatCliquePreview = (ids: number[]) => {
    if (ids.length === 0) {
      return '—';
    }
    const names = ids.slice(0, 6).map((id) => getShortPlayerName(players, id));
    return ids.length > 6 ? `${names.join(', ')} (+${ids.length - 6})` : names.join(', ');
  };

  return (
    <div className="w-full max-w-6xl mx-auto h-full overflow-y-auto px-1 py-2 space-y-3 text-[#f5efe0]">
      {/* Header: Same input fed to all algorithms */}
      <section className="rounded-2xl border border-[#c9a227]/35 bg-[#091f15]/92 px-4 py-3 shadow-xl flex flex-wrap items-center justify-between gap-3">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2">
            <span className="rounded-full bg-[#d4af37]/15 border border-[#d4af37]/40 px-2.5 py-0.5 text-[11px] font-semibold text-[#fde68a]">
              Mismos datos en ambos algoritmos
            </span>
            <span
              className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold border ${
                consensus
                  ? 'bg-[#10b981]/15 border-[#10b981]/45 text-[#a7f3d0]'
                  : comparison.bk.timedOut || comparison.bk2.timedOut
                    ? 'bg-[#f59e0b]/15 border-[#f59e0b]/45 text-[#fde68a]'
                    : 'bg-[#ef4444]/15 border-[#ef4444]/45 text-[#fecaca]'
              }`}
            >
              {consensus
                ? 'Mismo resultado (3/3)'
                : comparison.bk.timedOut || comparison.bk2.timedOut
                  ? 'Timeout en exacto'
                  : 'Exacto SI / Heuristico NO'}
            </span>
          </div>
          <h2 className="mt-1 text-base sm:text-lg font-bold text-[#fffbeb] truncate">
            {data.title}
          </h2>
          <p className="text-xs text-[#f5efe0]/75 tabular-nums">
            {v} personas · {e} conexiones ({densityPct}%) · objetivo{' '}
            <strong className="text-[#fde68a]">k = {k}</strong>
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => onOpenEditor('people')}
            className="rounded-full border border-[#d4af37]/50 bg-[#143d28] px-3.5 py-1.5 text-xs font-semibold text-[#fde68a] hover:bg-[#1b5236] transition-colors cursor-pointer"
          >
            Cambiar Personas / Datos
          </button>
          <button
            type="button"
            onClick={() => onOpenEditor('scale')}
            className="rounded-full bg-[#d4af37] px-3.5 py-1.5 text-xs font-semibold text-[#1a1208] hover:bg-[#facc15] transition-colors cursor-pointer"
          >
            Cambiar Escala / Grafo
          </button>
          {canShowPokerTable && (
            <button
              type="button"
              onClick={onShowPokerTable}
              className="rounded-full border border-[#c9a227]/35 bg-[#0a2418] px-3.5 py-1.5 text-xs font-semibold text-[#f5efe0] hover:border-[#d4af37] transition-colors cursor-pointer"
            >
              Ver Mesa
            </button>
          )}
        </div>
      </section>

      {/* 3 Compact Side-by-Side Cards */}
      <section className="grid grid-cols-1 md:grid-cols-3 gap-3">
        {/* CoreSwap */}
        <article className="rounded-2xl border border-[#10b981]/45 bg-[#082217]/95 p-3.5 shadow-xl flex flex-col justify-between gap-2.5">
          <div>
            <div className="flex items-start justify-between gap-2">
              <div>
                <span className="text-[10px] uppercase tracking-wider font-bold text-[#34d399]">
                  Propio · Heuristico Polinomial
                </span>
                <h3 className="text-sm font-bold text-[#ecfdf5]">CoreSwap v1</h3>
              </div>
              <span className="rounded-lg bg-[#10b981]/18 border border-[#10b981]/40 px-2 py-0.5 text-sm font-bold tabular-nums text-[#a7f3d0]">
                {formatDurationPrecise(comparison.coreSwap.durationNs)}
              </span>
            </div>

            <div className="mt-2 h-1.5 rounded-full bg-[#061810] overflow-hidden">
              <div
                className="h-full rounded-full bg-gradient-to-r from-[#10b981] to-[#34d399] transition-all duration-300"
                style={{ width: `${logBarWidth(comparison.coreSwap.durationNs, maxRunNs)}%` }}
              />
            </div>

            <div
              className={`mt-2.5 rounded-lg border px-2.5 py-1.5 text-[11px] font-medium ${
                csBadge.tone === 'found'
                  ? 'border-[#facc15]/40 bg-[#facc15]/10 text-[#fef08a]'
                  : csBadge.tone === 'exact-no'
                    ? 'border-[#34d399]/40 bg-[#10b981]/10 text-[#a7f3d0]'
                    : 'border-[#f59e0b]/40 bg-[#f59e0b]/10 text-[#fde68a]'
              }`}
            >
              {csBadge.label}
            </div>

            <dl className="mt-2.5 grid grid-cols-2 gap-x-2 gap-y-1 text-[11px]">
              <div>
                <dt className="text-[#f5efe0]/55">Fase final</dt>
                <dd className="font-semibold text-[#ecfdf5]">{phaseSpanishLabel(trace.phase)}</dd>
              </div>
              <div>
                <dt className="text-[#f5efe0]/55">Nucleo (k-1)-core</dt>
                <dd className="font-semibold tabular-nums text-[#ecfdf5]">
                  {trace.coreAlive.length} / {v}
                </dd>
              </div>
              <div>
                <dt className="text-[#f5efe0]/55">Colores</dt>
                <dd className="font-semibold tabular-nums text-[#ecfdf5]">
                  {trace.colorsUsed} {trace.colorsUsed < k ? `(< ${k})` : `(>= ${k})`}
                </dd>
              </div>
              <div>
                <dt className="text-[#f5efe0]/55">Semillas / Swaps</dt>
                <dd className="font-semibold tabular-nums text-[#ecfdf5]">
                  {trace.seedsTried ?? 0} / {trace.repairSteps.length}
                </dd>
              </div>
            </dl>
          </div>

          <div className="pt-2 border-t border-[#10b981]/20 text-[11px] text-[#f5efe0]/70 truncate">
            <span className="text-[#f5efe0]/50">Clique: </span>
            <span className="text-[#fef08a] font-medium">
              {formatCliquePreview(comparison.coreSwap.clique)}
            </span>
          </div>
        </article>

        {/* BK v1 */}
        <article className="rounded-2xl border border-[#eab308]/40 bg-[#111e14]/95 p-3.5 shadow-xl flex flex-col justify-between gap-2.5">
          <div>
            <div className="flex items-start justify-between gap-2">
              <div>
                <span className="text-[10px] uppercase tracking-wider font-bold text-[#facc15]">
                  Comunidad · Exacto (Tomita)
                </span>
                <h3 className="text-sm font-bold text-[#fefce8]">Bron-Kerbosch v1</h3>
              </div>
              <span className="rounded-lg bg-[#eab308]/18 border border-[#eab308]/45 px-2 py-0.5 text-sm font-bold tabular-nums text-[#fde68a]">
                {formatDurationPrecise(comparison.bk.durationNs, comparison.bk.timedOut)}
              </span>
            </div>

            <div className="mt-2 h-1.5 rounded-full bg-[#09120c] overflow-hidden">
              <div
                className="h-full rounded-full bg-gradient-to-r from-[#ca8a04] to-[#facc15] transition-all duration-300"
                style={{ width: `${logBarWidth(comparison.bk.durationNs, maxRunNs)}%` }}
              />
            </div>

            <div className="mt-2.5 rounded-lg border border-[#eab308]/30 bg-[#eab308]/10 px-2.5 py-1.5 text-[11px] font-medium text-[#fef08a]">
              {comparison.bk.timedOut
                ? 'Timeout (> 3.0 s) por arbol exponencial'
                : comparison.bk.hasClique
                  ? 'Encontro clique · Exacto 100%'
                  : 'No existe k-clique · Exacto 100%'}
            </div>

            <dl className="mt-2.5 grid grid-cols-2 gap-x-2 gap-y-1 text-[11px]">
              <div>
                <dt className="text-[#f5efe0]/55">Llamadas recursivas</dt>
                <dd className="font-bold tabular-nums text-[#fde047]">
                  {comparison.bk.timedOut ? '> ' : ''}
                  {(comparison.bk.metrics?.recursiveCalls ?? 0).toLocaleString('es-ES')}
                </dd>
              </div>
              <div>
                <dt className="text-[#f5efe0]/55">Pivotes</dt>
                <dd className="font-semibold tabular-nums text-[#fefce8]">
                  {(comparison.bk.metrics?.pivotsChosen ?? 0).toLocaleString('es-ES')}
                </dd>
              </div>
              <div>
                <dt className="text-[#f5efe0]/55">Ramas podadas</dt>
                <dd className="font-semibold tabular-nums text-[#fefce8]">
                  {(comparison.bk.metrics?.branchesPruned ?? 0).toLocaleString('es-ES')}
                </dd>
              </div>
              <div>
                <dt className="text-[#f5efe0]/55">Candidatos</dt>
                <dd className="font-semibold tabular-nums text-[#fefce8]">
                  {comparison.bk.metrics?.initialCandidates ?? 0} / {v}
                </dd>
              </div>
            </dl>
          </div>

          <div className="pt-2 border-t border-[#eab308]/20 text-[11px] text-[#f5efe0]/70 truncate">
            <span className="text-[#f5efe0]/50">Clique: </span>
            <span className="text-[#fef08a] font-medium">
              {formatCliquePreview(comparison.bk.clique)}
            </span>
          </div>
        </article>

        {/* BK v2 */}
        <article className="rounded-2xl border border-[#f59e0b]/40 bg-[#121c14]/95 p-3.5 shadow-xl flex flex-col justify-between gap-2.5">
          <div>
            <div className="flex items-start justify-between gap-2">
              <div>
                <span className="text-[10px] uppercase tracking-wider font-bold text-[#fbbf24]">
                  Comunidad · Exacto (Eppstein)
                </span>
                <h3 className="text-sm font-bold text-[#fffbeb]">Bron-Kerbosch v2</h3>
              </div>
              <span className="rounded-lg bg-[#f59e0b]/18 border border-[#f59e0b]/45 px-2 py-0.5 text-sm font-bold tabular-nums text-[#fed7aa]">
                {formatDurationPrecise(comparison.bk2.durationNs, comparison.bk2.timedOut)}
              </span>
            </div>

            <div className="mt-2 h-1.5 rounded-full bg-[#09120c] overflow-hidden">
              <div
                className="h-full rounded-full bg-gradient-to-r from-[#d97706] to-[#fbbf24] transition-all duration-300"
                style={{ width: `${logBarWidth(comparison.bk2.durationNs, maxRunNs)}%` }}
              />
            </div>

            <div className="mt-2.5 rounded-lg border border-[#f59e0b]/30 bg-[#f59e0b]/10 px-2.5 py-1.5 text-[11px] font-medium text-[#fed7aa]">
              {comparison.bk2.timedOut
                ? 'Timeout (> 3.0 s) aun con (k-1)-core'
                : comparison.bk2.hasClique
                  ? 'Encontro clique · Exacto 100%'
                  : 'No existe k-clique · Exacto 100%'}
            </div>

            <dl className="mt-2.5 grid grid-cols-2 gap-x-2 gap-y-1 text-[11px]">
              <div>
                <dt className="text-[#f5efe0]/55">Llamadas recursivas</dt>
                <dd className="font-bold tabular-nums text-[#fbbf24]">
                  {comparison.bk2.timedOut ? '> ' : ''}
                  {(comparison.bk2.metrics?.recursiveCalls ?? 0).toLocaleString('es-ES')}
                </dd>
              </div>
              <div>
                <dt className="text-[#f5efe0]/55">Nucleo (k-1)-core</dt>
                <dd className="font-semibold tabular-nums text-[#fffbeb]">
                  {comparison.bk2.metrics?.initialCandidates ?? 0} / {v}
                </dd>
              </div>
              <div>
                <dt className="text-[#f5efe0]/55">Ramas podadas</dt>
                <dd className="font-semibold tabular-nums text-[#fffbeb]">
                  {(comparison.bk2.metrics?.branchesPruned ?? 0).toLocaleString('es-ES')}
                </dd>
              </div>
              <div>
                <dt className="text-[#f5efe0]/55">Pivotes</dt>
                <dd className="font-semibold tabular-nums text-[#fffbeb]">
                  {(comparison.bk2.metrics?.pivotsChosen ?? 0).toLocaleString('es-ES')}
                </dd>
              </div>
            </dl>
          </div>

          <div className="pt-2 border-t border-[#f59e0b]/20 text-[11px] text-[#f5efe0]/70 truncate">
            <span className="text-[#f5efe0]/50">Clique: </span>
            <span className="text-[#fef08a] font-medium">
              {formatCliquePreview(comparison.bk2.clique)}
            </span>
          </div>
        </article>
      </section>

      {/* Direct, clean explanation of why this run turned out this way */}
      <section className="rounded-2xl border border-[#d4af37]/30 bg-[#0b2317]/95 p-3.5 shadow-xl space-y-1.5">
        <h3 className="text-xs font-bold uppercase tracking-wider text-[#fde68a]">
          ¿Por que salio asi?
        </h3>
        <p className="text-sm font-semibold text-[#fffbeb]">{analysis.summary}</p>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-2.5 pt-1 text-xs text-[#f5efe0]/85 leading-relaxed">
          <p className="rounded-xl bg-[#071a11] border border-[#10b981]/20 px-3 py-2">
            {analysis.coreSwapReason}
          </p>
          <p className="rounded-xl bg-[#071a11] border border-[#eab308]/20 px-3 py-2">
            {analysis.communityReason}
          </p>
          <p className="rounded-xl bg-[#071a11] border border-[#d4af37]/25 px-3 py-2 text-[#fef08a]/90">
            {analysis.tradeoffNote}
          </p>
        </div>
      </section>

      {/* Session History */}
      <section className="rounded-2xl border border-[#c9a227]/28 bg-[#081b12]/95 p-3.5 shadow-xl">
        <div className="flex flex-wrap items-center justify-between gap-2 mb-2.5">
          <h3 className="text-xs font-bold uppercase tracking-wider text-[#fde68a]">
            Historial de comparaciones ({history.length})
          </h3>
          {history.length > 1 && (
            <button
              type="button"
              onClick={onClearHistory}
              className="rounded-full border border-[#c9a227]/30 px-2.5 py-0.5 text-[11px] text-[#f5efe0]/75 hover:text-[#fde68a] cursor-pointer"
            >
              Limpiar
            </button>
          )}
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse text-xs">
            <thead>
              <tr className="border-b border-[#c9a227]/25 text-[11px] text-[#fde68a]/80">
                <th className="py-1.5 pr-2">#</th>
                <th className="py-1.5 pr-3">Datos</th>
                <th className="py-1.5 pr-3">Resultado</th>
                <th className="py-1.5 pr-3 text-[#6ee7b7]">CoreSwap</th>
                <th className="py-1.5 pr-3 text-[#fde047]">BK v1</th>
                <th className="py-1.5 pr-3 text-[#fbbf24]">BK v2</th>
                <th className="py-1.5">Mas rapido</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#c9a227]/12">
              {history.map((item) => {
                const csFaster = item.bkTimedOut || item.coreSwapNs < item.bkNs;
                const badgeText = item.bkTimedOut
                  ? 'CoreSwap (timeout BK)'
                  : csFaster
                    ? `CoreSwap ${formatRatio(item.coreSwapNs, item.bkNs)}`
                    : `BK v1 ${formatRatio(item.bkNs, item.coreSwapNs)}`;

                return (
                  <tr key={item.id} className="hover:bg-[#102f20]/60">
                    <td className="py-1.5 pr-2 tabular-nums text-[#f5efe0]/55">{item.id}</td>
                    <td className="py-1.5 pr-3">
                      <span className="font-semibold text-[#fffbeb]">{item.label}</span>
                      <span className="ml-2 text-[11px] text-[#f5efe0]/60 tabular-nums">
                        V={item.verts} · E={item.edges} ({item.densityPct}%) · k={item.k}
                      </span>
                    </td>
                    <td className="py-1.5 pr-3">
                      <span
                        className={`inline-block rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                          item.coreSwapFound
                            ? 'bg-[#facc15]/15 text-[#fef08a]'
                            : 'bg-[#10b981]/15 text-[#a7f3d0]'
                        }`}
                      >
                        {item.coreSwapFound ? 'SI' : 'NO'} · {item.coreSwapPhase}
                      </span>
                    </td>
                    <td className="py-1.5 pr-3 tabular-nums font-semibold text-[#a7f3d0]">
                      {formatDurationPrecise(item.coreSwapNs)}
                    </td>
                    <td className="py-1.5 pr-3 tabular-nums">
                      <span className="font-semibold text-[#fde68a]">
                        {formatDurationPrecise(item.bkNs, item.bkTimedOut)}
                      </span>
                      {item.bkCalls !== null && (
                        <span className="ml-1.5 text-[10px] text-[#f5efe0]/55">
                          ({item.bkCalls.toLocaleString('es-ES')})
                        </span>
                      )}
                    </td>
                    <td className="py-1.5 pr-3 tabular-nums">
                      <span className="font-semibold text-[#fed7aa]">
                        {formatDurationPrecise(item.bk2Ns, item.bk2TimedOut)}
                      </span>
                      {item.bk2Calls !== null && (
                        <span className="ml-1.5 text-[10px] text-[#f5efe0]/55">
                          ({item.bk2Calls.toLocaleString('es-ES')})
                        </span>
                      )}
                    </td>
                    <td className="py-1.5">
                      <span
                        className={`inline-block rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                          csFaster
                            ? 'bg-[#10b981]/20 text-[#6ee7b7] border border-[#10b981]/35'
                            : 'bg-[#eab308]/15 text-[#fde047] border border-[#eab308]/35'
                        }`}
                      >
                        {badgeText}
                      </span>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}
