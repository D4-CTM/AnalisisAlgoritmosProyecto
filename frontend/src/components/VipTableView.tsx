import { useCallback, useEffect, useRef, useState } from 'react';
import {
  CliqueApiError,
  fetchScenarioTrace,
  generateLiveTableTrace,
  runCustomGraphTrace,
  runExperimentTrace,
} from '../api/cliqueApi';
import { useTracePlayer } from '../hooks/useTracePlayer';
import type {
  CustomGraphRequest,
  ExperimentHistoryEntry,
  ExperimentRequest,
  ScenarioKey,
  TraceApiResponse,
} from '../types/clique';
import { formatChipDuration, formatGameClock } from '../utils/formatters';
import { CliqueComparisonPanel } from './CliqueComparisonPanel';
import { PokerTableStage } from './PokerTableStage';
import { type EditorTab, TableDataEditorModal } from './TableDataEditorModal';

type TableHandMode = ScenarioKey | 'random' | 'custom' | 'experiment';
type StageViewMode = 'table' | 'compare';

const MAX_TABLE_PLAYERS = 26;

interface VipTableViewProps {
  initialVipTrace: TraceApiResponse | null;
  onBackToLobby: () => void;
  onBackendReachable: (online: boolean) => void;
}

const HAND_PILLS: readonly { key: ScenarioKey; label: string }[] = [
  { key: 'vip', label: 'Mesa VIP' },
  { key: 'trap', label: 'Mesa con Trampa' },
  { key: 'clean', label: 'Mesa Limpia' },
];

function MiniChipBadge({ main, shade }: { main: string; shade: string }) {
  return (
    <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true" className="shrink-0">
      <circle cx="8" cy="8.6" r="6.2" fill={shade} />
      <circle
        cx="8"
        cy="7.6"
        r="6.2"
        fill={main}
        stroke="#faf6eb"
        strokeWidth="1.3"
        strokeDasharray="2.3 2.3"
      />
      <circle
        cx="8"
        cy="7.6"
        r="3.4"
        fill="none"
        stroke="#faf6eb"
        strokeOpacity="0.6"
        strokeWidth="0.7"
      />
    </svg>
  );
}

function toHistoryEntry(id: number, response: TraceApiResponse): ExperimentHistoryEntry {
  const verts = response.players.length;
  const edges = response.edges.length;
  const maxE = (verts * (verts - 1)) / 2;
  const densityPct = maxE > 0 ? Math.round((edges / maxE) * 100) : 0;

  return {
    id,
    label: response.title,
    verts,
    edges,
    densityPct,
    k: response.k,
    coreSwapFound: response.comparison.coreSwap.hasClique,
    coreSwapPhase: response.trace.phase,
    coreSwapNs: response.comparison.coreSwap.durationNs,
    bkFound: response.comparison.bk.hasClique,
    bkNs: response.comparison.bk.durationNs,
    bkTimedOut: Boolean(response.comparison.bk.timedOut),
    bkCalls: response.comparison.bk.metrics?.recursiveCalls ?? null,
    bk2Found: response.comparison.bk2.hasClique,
    bk2Ns: response.comparison.bk2.durationNs,
    bk2TimedOut: Boolean(response.comparison.bk2.timedOut),
    bk2Calls: response.comparison.bk2.metrics?.recursiveCalls ?? null,
  };
}

function formatFooterDuration(ns: number, timedOut?: boolean): string {
  if (timedOut) {
    return `> ${(ns / 1e9).toFixed(1)}s`;
  }
  if (ns >= 1e9) {
    return `${(ns / 1e9).toFixed(2)} s`;
  }
  return formatChipDuration(ns);
}

export function VipTableView({
  initialVipTrace,
  onBackToLobby,
  onBackendReachable,
}: VipTableViewProps) {
  const [handMode, setHandMode] = useState<TableHandMode>('vip');
  const [stageView, setStageView] = useState<StageViewMode>('table');
  const [traceData, setTraceData] = useState<TraceApiResponse | null>(initialVipTrace);
  const [isDealing, setIsDealing] = useState<boolean>(initialVipTrace === null);
  const [isOffline, setIsOffline] = useState<boolean>(false);
  const [retryCounter, setRetryCounter] = useState<number>(0);

  const [editorOpen, setEditorOpen] = useState<boolean>(false);
  const [editorTab, setEditorTab] = useState<EditorTab>('people');
  const [editorError, setEditorError] = useState<string | null>(null);

  const nextHistoryIdRef = useRef<number>(initialVipTrace ? 2 : 1);
  const [history, setHistory] = useState<ExperimentHistoryEntry[]>(() =>
    initialVipTrace ? [toHistoryEntry(1, initialVipTrace)] : [],
  );

  const usedInitialCacheRef = useRef<boolean>(initialVipTrace !== null);
  const dealAbortRef = useRef<AbortController | null>(null);

  const recordRun = useCallback((response: TraceApiResponse) => {
    const id = nextHistoryIdRef.current;
    nextHistoryIdRef.current += 1;
    setHistory((prev) => [toHistoryEntry(id, response), ...prev].slice(0, 25));
  }, []);

  // Load curated poker hand when switching between vip / trap / clean or retrying.
  useEffect(() => {
    if (handMode === 'random' || handMode === 'custom' || handMode === 'experiment') {
      return undefined;
    }

    if (
      handMode === 'vip' &&
      retryCounter === 0 &&
      usedInitialCacheRef.current &&
      initialVipTrace !== null
    ) {
      usedInitialCacheRef.current = false;
      setTraceData(initialVipTrace);
      setIsDealing(false);
      setIsOffline(false);
      return undefined;
    }

    const controller = new AbortController();
    setIsDealing(true);
    setIsOffline(false);

    fetchScenarioTrace(handMode, controller.signal)
      .then((response) => {
        setTraceData(response);
        recordRun(response);
        setIsDealing(false);
        setIsOffline(false);
        onBackendReachable(true);
      })
      .catch((err: unknown) => {
        if (err instanceof DOMException && err.name === 'AbortError') {
          return;
        }
        setIsDealing(false);
        setIsOffline(true);
        onBackendReachable(false);
      });

    return () => {
      controller.abort();
    };
  }, [handMode, retryCounter, initialVipTrace, onBackendReachable, recordRun]);

  // Cleanup any in-flight request on unmount.
  useEffect(() => {
    return () => {
      if (dealAbortRef.current) {
        dealAbortRef.current.abort();
      }
    };
  }, []);

  const handleSelectScenario = useCallback((scenario: ScenarioKey) => {
    if (dealAbortRef.current) {
      dealAbortRef.current.abort();
      dealAbortRef.current = null;
    }
    setHandMode(scenario);
    setStageView('table');
  }, []);

  const handleDealRandomHand = useCallback(async () => {
    if (dealAbortRef.current) {
      dealAbortRef.current.abort();
    }
    const controller = new AbortController();
    dealAbortRef.current = controller;

    setHandMode('random');
    setIsDealing(true);
    setIsOffline(false);

    // Random 12-16 player poker hand, target syndicate k = 5, ~46% edge density.
    const verts = 12 + Math.floor(Math.random() * 5);
    const maxEdges = Math.floor((verts * (verts - 1)) / 2);
    const targetEdges = Math.max(14, Math.min(maxEdges, Math.round(maxEdges * 0.46)));
    const planted = Math.random() < 0.65;

    try {
      const response = await generateLiveTableTrace(
        {
          verts,
          edges: targetEdges,
          k: 5,
          planted,
        },
        controller.signal,
      );
      setTraceData(response);
      recordRun(response);
      setIsOffline(false);
      onBackendReachable(true);
    } catch (err: unknown) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return;
      }
      setIsOffline(true);
      onBackendReachable(false);
    } finally {
      if (dealAbortRef.current === controller) {
        setIsDealing(false);
      }
    }
  }, [onBackendReachable, recordRun]);

  const handleSubmitCustomGraph = useCallback(
    async (req: CustomGraphRequest) => {
      if (dealAbortRef.current) {
        dealAbortRef.current.abort();
      }
      const controller = new AbortController();
      dealAbortRef.current = controller;

      setHandMode('custom');
      setIsDealing(true);
      setEditorError(null);
      setIsOffline(false);

      try {
        const response = await runCustomGraphTrace(req, controller.signal);
        setTraceData(response);
        recordRun(response);
        setEditorOpen(false);
        if (response.players.length > MAX_TABLE_PLAYERS) {
          setStageView('compare');
        }
        onBackendReachable(true);
      } catch (err: unknown) {
        if (err instanceof DOMException && err.name === 'AbortError') {
          return;
        }
        if (err instanceof CliqueApiError && err.status < 500) {
          setEditorError(err.message);
        } else {
          setEditorError('No se pudo conectar con el servidor del casino.');
          setIsOffline(true);
          onBackendReachable(false);
        }
      } finally {
        if (dealAbortRef.current === controller) {
          setIsDealing(false);
        }
      }
    },
    [onBackendReachable, recordRun],
  );

  const handleSubmitExperiment = useCallback(
    async (req: ExperimentRequest) => {
      if (dealAbortRef.current) {
        dealAbortRef.current.abort();
      }
      const controller = new AbortController();
      dealAbortRef.current = controller;

      setHandMode('experiment');
      setIsDealing(true);
      setEditorError(null);
      setIsOffline(false);

      try {
        const response = await runExperimentTrace(req, controller.signal);
        setTraceData(response);
        recordRun(response);
        setEditorOpen(false);
        // Scale experiments always highlight the comparator so the timing gap is immediately clear.
        setStageView(response.players.length > MAX_TABLE_PLAYERS ? 'compare' : 'compare');
        onBackendReachable(true);
      } catch (err: unknown) {
        if (err instanceof DOMException && err.name === 'AbortError') {
          return;
        }
        if (err instanceof CliqueApiError && err.status < 500) {
          setEditorError(err.message);
        } else {
          setEditorError('No se pudo conectar con el servidor del casino.');
          setIsOffline(true);
          onBackendReachable(false);
        }
      } finally {
        if (dealAbortRef.current === controller) {
          setIsDealing(false);
        }
      }
    },
    [onBackendReachable, recordRun],
  );

  const handleOpenEditor = useCallback((tab: EditorTab = 'people') => {
    setEditorError(null);
    setEditorTab(tab);
    setEditorOpen(true);
  }, []);

  const handleRetry = useCallback(() => {
    if (handMode === 'random') {
      void handleDealRandomHand();
    } else if (handMode === 'custom' || handMode === 'experiment') {
      setHandMode('vip');
      setRetryCounter((prev) => prev + 1);
    } else {
      setRetryCounter((prev) => prev + 1);
    }
  }, [handMode, handleDealRandomHand]);

  const canShowPokerTable = traceData !== null && traceData.players.length <= MAX_TABLE_PLAYERS;
  const effectiveView: StageViewMode = canShowPokerTable ? stageView : 'compare';

  const player = useTracePlayer(canShowPokerTable ? traceData : null);
  const {
    frames: playerFrames,
    play: playTimeline,
    togglePlay,
    stepNext,
    stepPrev,
  } = player;

  // Auto-play every newly dealt hand immediately when viewing the poker table.
  const autoStartedFramesRef = useRef<typeof playerFrames | null>(null);
  useEffect(() => {
    if (
      effectiveView === 'table' &&
      playerFrames.length > 0 &&
      autoStartedFramesRef.current !== playerFrames
    ) {
      autoStartedFramesRef.current = playerFrames;
      playTimeline();
    }
  }, [effectiveView, playerFrames, playTimeline]);

  // Keyboard controls: Space (Play/Pause), ArrowLeft / ArrowRight (Step).
  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (editorOpen || effectiveView !== 'table') {
        return;
      }
      const activeEl = document.activeElement;
      const isFormControl =
        activeEl instanceof HTMLElement &&
        activeEl.matches('input, select, textarea');

      if (event.code === 'Space') {
        const isInteractiveTarget =
          activeEl instanceof HTMLElement &&
          (activeEl.matches('button, input, select, textarea, [role="button"]') ||
            activeEl.closest('button, [role="button"]') !== null);
        if (isInteractiveTarget) {
          return;
        }
        event.preventDefault();
        togglePlay();
      } else if (event.key === 'ArrowRight' && !isFormControl) {
        event.preventDefault();
        stepNext();
      } else if (event.key === 'ArrowLeft' && !isFormControl) {
        event.preventDefault();
        stepPrev();
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [editorOpen, effectiveView, togglePlay, stepNext, stepPrev]);

  const progressPct =
    player.totalDurationMs > 0
      ? Math.min(100, Math.max(0, (player.elapsedMs / player.totalDurationMs) * 100))
      : 0;

  const handleScrubProgress = (event: React.MouseEvent<HTMLDivElement>) => {
    if (player.frames.length === 0) {
      return;
    }
    const rect = event.currentTarget.getBoundingClientRect();
    if (rect.width <= 0) {
      return;
    }
    const ratio = Math.max(0, Math.min(0.999, (event.clientX - rect.left) / rect.width));
    const targetMs = ratio * player.totalDurationMs;
    const foundIdx = player.frames.findIndex((f) => targetMs < f.endMs);
    player.goToFrame(foundIdx >= 0 ? foundIdx : player.frames.length - 1);
  };

  return (
    <div className="min-h-screen lg:h-screen casino-room-bg flex flex-col justify-between overflow-hidden px-4 py-3">
      {/* A. Top HUD */}
      <header className="w-full max-w-7xl mx-auto flex flex-wrap items-center justify-between gap-2 z-10">
        {/* Left: Back to Salon */}
        <button
          type="button"
          onClick={(e) => {
            e.currentTarget.blur();
            onBackToLobby();
          }}
          className="inline-flex items-center gap-2 rounded-full border border-[#c9a227]/35 bg-[#0a2217]/90 px-3.5 py-1.5 text-xs font-medium text-[#f5efe0] hover:border-[#d4af37] hover:bg-[#103322] transition-colors cursor-pointer"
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

        {/* Center: Scenario Pills + Custom Data Editor + Comparator Toggle */}
        <nav
          aria-label="Seleccionar mano o alimentar datos"
          className="inline-flex flex-wrap items-center gap-1 rounded-full border border-[#c9a227]/30 bg-[#091f15]/90 p-1 shadow-lg"
        >
          {HAND_PILLS.map((pill) => {
            const active = handMode === pill.key;
            return (
              <button
                key={pill.key}
                type="button"
                onClick={(e) => {
                  e.currentTarget.blur();
                  handleSelectScenario(pill.key);
                }}
                className={`rounded-full px-3 py-1 text-xs font-semibold transition-all cursor-pointer ${
                  active
                    ? 'bg-[#d4af37] text-[#1a1208] shadow-sm'
                    : 'text-[#f5efe0]/80 hover:text-[#fffbeb] hover:bg-[#133825]'
                }`}
              >
                {pill.label}
              </button>
            );
          })}

          <button
            type="button"
            disabled={isDealing}
            onClick={(e) => {
              e.currentTarget.blur();
              void handleDealRandomHand();
            }}
            className={`inline-flex items-center gap-1 rounded-full px-3 py-1 text-xs font-semibold transition-all cursor-pointer disabled:opacity-50 ${
              handMode === 'random'
                ? 'bg-[#196e41] text-[#fef08a] border border-[#d4af37]/60'
                : 'text-[#fde68a] hover:bg-[#14452c]'
            }`}
          >
            <span>{isDealing && handMode === 'random' ? 'Repartiendo...' : 'Al Azar'}</span>
          </button>

          <span className="h-4 w-px bg-[#c9a227]/25 mx-0.5" aria-hidden="true" />

          <button
            type="button"
            disabled={isDealing}
            onClick={(e) => {
              e.currentTarget.blur();
              handleOpenEditor('people');
            }}
            className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-semibold transition-all cursor-pointer disabled:opacity-50 ${
              handMode === 'custom' || handMode === 'experiment'
                ? 'bg-[#10b981]/25 text-[#a7f3d0] border border-[#10b981]/55'
                : 'text-[#6ee7b7] hover:bg-[#113a26]'
            }`}
          >
            <span>Editar / Datos</span>
          </button>

          <button
            type="button"
            disabled={!traceData}
            onClick={(e) => {
              e.currentTarget.blur();
              setStageView((prev) => (prev === 'compare' && canShowPokerTable ? 'table' : 'compare'));
            }}
            className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-semibold transition-all cursor-pointer disabled:opacity-40 ${
              effectiveView === 'compare'
                ? 'bg-[#eab308]/25 text-[#fef08a] border border-[#facc15]/60'
                : 'text-[#fde68a] hover:bg-[#1f3b26]'
            }`}
          >
            <span>{effectiveView === 'compare' && canShowPokerTable ? 'Ver Mesa' : 'Comparador'}</span>
          </button>
        </nav>

        {/* Right: Playback Pill (shown on Poker Table view) */}
        {effectiveView === 'table' ? (
          <div className="inline-flex items-center gap-2 rounded-full border border-[#c9a227]/30 bg-[#091f15]/90 px-3 py-1.5 shadow-lg">
            <button
              type="button"
              onClick={(e) => {
                e.currentTarget.blur();
                player.stepPrev();
              }}
              disabled={player.frames.length === 0 || player.currentIndex <= 0}
              aria-label="Paso anterior"
              className="rounded-full p-1 text-[#f5efe0]/75 hover:text-[#fde047] disabled:opacity-30 cursor-pointer"
            >
              <svg width="13" height="13" viewBox="0 0 16 16" fill="none" aria-hidden="true">
                <path
                  d="M 10 3.5 L 5.5 8 L 10 12.5"
                  stroke="currentColor"
                  strokeWidth="1.8"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
            </button>

            <button
              type="button"
              onClick={(e) => {
                e.currentTarget.blur();
                player.togglePlay();
              }}
              disabled={player.frames.length === 0}
              aria-label={player.isPlaying ? 'Pausar' : 'Reproducir'}
              className="flex h-6 w-6 items-center justify-center rounded-full bg-[#d4af37] text-[#1a1208] hover:bg-[#facc15] disabled:opacity-40 transition-colors cursor-pointer"
            >
              {player.isPlaying ? (
                <svg width="11" height="11" viewBox="0 0 12 12" fill="currentColor" aria-hidden="true">
                  <rect x="2.5" y="2" width="2.4" height="8" rx="0.7" />
                  <rect x="7.1" y="2" width="2.4" height="8" rx="0.7" />
                </svg>
              ) : (
                <svg width="11" height="11" viewBox="0 0 12 12" fill="currentColor" aria-hidden="true">
                  <polygon points="3,2 10,6 3,10" />
                </svg>
              )}
            </button>

            <button
              type="button"
              onClick={(e) => {
                e.currentTarget.blur();
                player.stepNext();
              }}
              disabled={
                player.frames.length === 0 ||
                player.currentIndex >= player.frames.length - 1
              }
              aria-label="Paso siguiente"
              className="rounded-full p-1 text-[#f5efe0]/75 hover:text-[#fde047] disabled:opacity-30 cursor-pointer"
            >
              <svg width="13" height="13" viewBox="0 0 16 16" fill="none" aria-hidden="true">
                <path
                  d="M 6 3.5 L 10.5 8 L 6 12.5"
                  stroke="currentColor"
                  strokeWidth="1.8"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
            </button>

            <button
              type="button"
              onClick={(e) => {
                e.currentTarget.blur();
                player.restart();
              }}
              disabled={player.frames.length === 0}
              aria-label="Repetir ronda"
              className="rounded-full p-1 text-[#f5efe0]/75 hover:text-[#fde047] disabled:opacity-30 cursor-pointer"
            >
              <svg width="13" height="13" viewBox="0 0 16 16" fill="none" aria-hidden="true">
                <path
                  d="M 12.5 8 A 4.5 4.5 0 1 1 11 4.6"
                  stroke="currentColor"
                  strokeWidth="1.6"
                  strokeLinecap="round"
                />
                <polygon points="11.6,2.4 12.8,5.5 9.6,5.3" fill="currentColor" />
              </svg>
            </button>

            <div
              onClick={handleScrubProgress}
              role="progressbar"
              aria-valuemin={0}
              aria-valuemax={Math.round(player.totalDurationMs / 1000)}
              aria-valuenow={Math.round(player.elapsedMs / 1000)}
              className="w-20 sm:w-24 h-1.5 rounded-full bg-[#163d29] overflow-hidden cursor-pointer"
            >
              <div
                className="h-full rounded-full bg-gradient-to-r from-[#d4af37] to-[#fde047] transition-[width] duration-75"
                style={{ width: `${progressPct}%` }}
              />
            </div>

            <span className="text-[11px] tabular-nums text-[#f5efe0]/80 min-w-[62px] text-right">
              {formatGameClock(player.elapsedMs)} / {formatGameClock(player.totalDurationMs)}
            </span>
          </div>
        ) : (
          <button
            type="button"
            onClick={() => handleOpenEditor('scale')}
            className="rounded-full border border-[#d4af37]/45 bg-[#091f15]/90 px-3.5 py-1.5 text-xs font-semibold text-[#fde68a] hover:bg-[#133825] transition-colors cursor-pointer"
          >
            + Nuevo Experimento
          </button>
        )}
      </header>

      {/* B. Main Stage: Animated Poker Table OR Live Comparative Laboratory */}
      <main className="flex-1 flex items-center justify-center min-h-0 py-1 animate-table-zoom">
        {isDealing && !traceData ? (
          <div className="rounded-full border border-[#c9a227]/35 bg-[#0c291b]/90 px-6 py-3 text-sm text-[#fde68a] shadow-xl">
            Ejecutando CoreSwap, Bron-Kerbosch v1 y v2...
          </div>
        ) : traceData && effectiveView === 'compare' ? (
          <CliqueComparisonPanel
            data={traceData}
            history={history}
            canShowPokerTable={canShowPokerTable}
            onShowPokerTable={() => setStageView('table')}
            onOpenEditor={handleOpenEditor}
            onClearHistory={() => setHistory([])}
          />
        ) : traceData && player.currentFrame ? (
          <PokerTableStage
            data={traceData}
            frame={player.currentFrame}
            totalFrames={player.frames.length}
            triangleScores={traceData.trace.triangleScores}
          />
        ) : null}
      </main>

      {/* C. Bottom Live Algorithm Scoreboard */}
      <footer className="w-full flex items-center justify-center z-10">
        {isOffline ? (
          <div className="inline-flex flex-wrap items-center justify-center gap-3 rounded-full border border-[#d4af37]/50 bg-[#1a120b]/95 px-5 py-1.5 text-xs text-[#fde68a] shadow-xl">
            <span>
              Enciende el servidor del casino: cd backend &amp;&amp; make run web
            </span>
            <button
              type="button"
              onClick={handleRetry}
              className="rounded-full bg-[#d4af37] px-3.5 py-0.5 text-xs font-semibold text-[#1c140d] hover:bg-[#facc15] transition-colors cursor-pointer"
            >
              Reintentar
            </button>
          </div>
        ) : traceData ? (
          <div className="inline-flex flex-wrap items-center justify-center gap-3 rounded-full border border-[#c9a227]/30 bg-[#091f15]/92 px-4 py-1.5 text-xs text-[#f5efe0]/90 shadow-lg">
            <span className="inline-flex items-center gap-1.5">
              <MiniChipBadge main="#10b981" shade="#065f46" />
              <span className="text-[#f5efe0]/70">CoreSwap (Tuyo):</span>
              <strong className="font-semibold tabular-nums text-[#a7f3d0]">
                {formatFooterDuration(traceData.comparison.coreSwap.durationNs)}
              </strong>
              <span className="text-[10px] text-[#6ee7b7]/80">
                [{traceData.trace.phase}]
              </span>
            </span>

            <span className="h-3.5 w-px bg-[#c9a227]/25 hidden sm:inline-block" aria-hidden="true" />

            <span className="inline-flex items-center gap-1.5">
              <MiniChipBadge main="#eab308" shade="#854d0e" />
              <span className="text-[#f5efe0]/70">BK v1:</span>
              <strong className="font-semibold tabular-nums text-[#fde68a]">
                {formatFooterDuration(
                  traceData.comparison.bk.durationNs,
                  traceData.comparison.bk.timedOut,
                )}
              </strong>
              {traceData.comparison.bk.metrics && (
                <span className="text-[10px] text-[#fde68a]/75 tabular-nums">
                  ({traceData.comparison.bk.metrics.recursiveCalls.toLocaleString('es-ES')} llam.)
                </span>
              )}
            </span>

            <span className="h-3.5 w-px bg-[#c9a227]/25 hidden sm:inline-block" aria-hidden="true" />

            <span className="inline-flex items-center gap-1.5">
              <MiniChipBadge main="#f59e0b" shade="#92400e" />
              <span className="text-[#f5efe0]/70">BK v2:</span>
              <strong className="font-semibold tabular-nums text-[#fed7aa]">
                {formatFooterDuration(
                  traceData.comparison.bk2.durationNs,
                  traceData.comparison.bk2.timedOut,
                )}
              </strong>
              {traceData.comparison.bk2.metrics && (
                <span className="text-[10px] text-[#fed7aa]/75 tabular-nums">
                  ({traceData.comparison.bk2.metrics.recursiveCalls.toLocaleString('es-ES')} llam.)
                </span>
              )}
            </span>

            {effectiveView === 'table' && (
              <>
                <span className="h-3.5 w-px bg-[#c9a227]/25 hidden sm:inline-block" aria-hidden="true" />
                <button
                  type="button"
                  onClick={() => setStageView('compare')}
                  className="rounded-full bg-[#d4af37]/18 border border-[#d4af37]/45 px-2.5 py-0.5 text-[11px] font-semibold text-[#fef08a] hover:bg-[#d4af37]/30 transition-colors cursor-pointer"
                >
                  ¿Por que salio asi?
                </button>
              </>
            )}
          </div>
        ) : null}
      </footer>

      {/* D. Interactive Data & People Editor Modal */}
      <TableDataEditorModal
        isOpen={editorOpen}
        initialTab={editorTab}
        currentData={traceData}
        isSubmitting={isDealing}
        errorMessage={editorError}
        onClose={() => setEditorOpen(false)}
        onSubmitCustomGraph={(req) => {
          void handleSubmitCustomGraph(req);
        }}
        onSubmitExperiment={(req) => {
          void handleSubmitExperiment(req);
        }}
      />
    </div>
  );
}
