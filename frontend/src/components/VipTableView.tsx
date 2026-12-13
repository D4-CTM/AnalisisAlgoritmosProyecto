import { useCallback, useEffect, useRef, useState } from 'react';
import {
  fetchScenarioTrace,
  generateLiveTableTrace,
} from '../api/cliqueApi';
import { useTracePlayer } from '../hooks/useTracePlayer';
import type { ScenarioKey, TraceApiResponse } from '../types/clique';
import {
  formatChipDuration,
  formatGameClock,
} from '../utils/formatters';
import { PokerTableStage } from './PokerTableStage';

type TableHandMode = ScenarioKey | 'random';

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

export function VipTableView({
  initialVipTrace,
  onBackToLobby,
  onBackendReachable,
}: VipTableViewProps) {
  const [handMode, setHandMode] = useState<TableHandMode>('vip');
  const [traceData, setTraceData] = useState<TraceApiResponse | null>(initialVipTrace);
  const [isDealing, setIsDealing] = useState<boolean>(initialVipTrace === null);
  const [isOffline, setIsOffline] = useState<boolean>(false);
  const [retryCounter, setRetryCounter] = useState<number>(0);

  const usedInitialCacheRef = useRef<boolean>(initialVipTrace !== null);
  const dealAbortRef = useRef<AbortController | null>(null);

  // Load curated poker hand when switching between vip / trap / clean or retrying.
  useEffect(() => {
    if (handMode === 'random') {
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
  }, [handMode, retryCounter, initialVipTrace, onBackendReachable]);

  // Cleanup any in-flight random deal request on unmount.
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
  }, [onBackendReachable]);

  const handleRetry = useCallback(() => {
    if (handMode === 'random') {
      void handleDealRandomHand();
    } else {
      setRetryCounter((prev) => prev + 1);
    }
  }, [handMode, handleDealRandomHand]);

  const player = useTracePlayer(traceData);
  const {
    frames: playerFrames,
    play: playTimeline,
    togglePlay,
    stepNext,
    stepPrev,
  } = player;

  // Auto-play every newly dealt hand immediately so the <= 30s tabletop story comes alive.
  const autoStartedFramesRef = useRef<typeof playerFrames | null>(null);
  useEffect(() => {
    if (playerFrames.length > 0 && autoStartedFramesRef.current !== playerFrames) {
      autoStartedFramesRef.current = playerFrames;
      playTimeline();
    }
  }, [playerFrames, playTimeline]);

  // Keyboard controls: Space (Play/Pause), ArrowLeft / ArrowRight (Step).
  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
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
  }, [togglePlay, stepNext, stepPrev]);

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
      {/* A. Ultra-Clean Top HUD (1 single slim bar, zero clutter) */}
      <header className="w-full max-w-7xl mx-auto flex flex-wrap items-center justify-between gap-2.5 z-10">
        {/* Left: Back to Salon */}
        <button
          type="button"
          onClick={(e) => {
            e.currentTarget.blur();
            onBackToLobby();
          }}
          className="inline-flex items-center gap-2 rounded-full border border-[#c9a227]/35 bg-[#0a2217]/90 px-4 py-1.5 text-xs font-medium text-[#f5efe0] hover:border-[#d4af37] hover:bg-[#103322] transition-colors cursor-pointer"
        >
          <svg
            width="14"
            height="14"
            viewBox="0 0 16 16"
            fill="none"
            aria-hidden="true"
          >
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

        {/* Center: Hand Selector Pills + Repartir al Azar */}
        <nav
          aria-label="Seleccionar mano de poker"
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
                className={`rounded-full px-3.5 py-1 text-xs font-semibold transition-all cursor-pointer ${
                  active
                    ? 'bg-[#d4af37] text-[#1a1208] shadow-sm'
                    : 'text-[#f5efe0]/80 hover:text-[#fffbeb] hover:bg-[#133825]'
                }`}
              >
                {pill.label}
              </button>
            );
          })}

          <span className="h-4 w-px bg-[#c9a227]/25 mx-0.5" aria-hidden="true" />

          <button
            type="button"
            disabled={isDealing}
            onClick={(e) => {
              e.currentTarget.blur();
              void handleDealRandomHand();
            }}
            className={`inline-flex items-center gap-1.5 rounded-full px-3.5 py-1 text-xs font-semibold transition-all cursor-pointer disabled:opacity-50 ${
              handMode === 'random'
                ? 'bg-[#196e41] text-[#fef08a] border border-[#d4af37]/60'
                : 'text-[#fde68a] hover:bg-[#14452c]'
            }`}
          >
            <svg
              width="13"
              height="13"
              viewBox="0 0 16 16"
              fill="none"
              aria-hidden="true"
            >
              <rect
                x="2.5"
                y="3"
                width="7.5"
                height="10.5"
                rx="1.5"
                stroke="#facc15"
                strokeWidth="1.3"
              />
              <rect
                x="6.5"
                y="2"
                width="7.5"
                height="10.5"
                rx="1.5"
                fill="#0f3422"
                stroke="#facc15"
                strokeWidth="1.3"
              />
              <polygon points="10.25,5.2 12,7.25 10.25,9.3 8.5,7.25" fill="#facc15" />
            </svg>
            <span>{isDealing && handMode === 'random' ? 'Repartiendo...' : 'Repartir al Azar'}</span>
          </button>
        </nav>

        {/* Right: Compact Playback Pill (<= 30s timeline) */}
        <div className="inline-flex items-center gap-2 rounded-full border border-[#c9a227]/30 bg-[#091f15]/90 px-3 py-1.5 shadow-lg">
          {/* Step Back */}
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

          {/* Play / Pause */}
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

          {/* Step Forward */}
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

          {/* Replay */}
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

          {/* Thin 25s Progress Bar */}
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
      </header>

      {/* B. Full-Screen Centered Oval Green Poker Table (90%+ of viewport) */}
      <main className="flex-1 flex items-center justify-center min-h-0 py-1 animate-table-zoom">
        {traceData && player.currentFrame ? (
          <PokerTableStage
            data={traceData}
            frame={player.currentFrame}
            totalFrames={player.frames.length}
            triangleScores={traceData.trace.triangleScores}
          />
        ) : isDealing ? (
          <div className="rounded-full border border-[#c9a227]/35 bg-[#0c291b]/90 px-6 py-3 text-sm text-[#fde68a] shadow-xl">
            Preparando las cartas en la mesa...
          </div>
        ) : null}
      </main>

      {/* C. Tiny Bottom Game Scoreboard (or Friendly Offline Banner) */}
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
          <div className="inline-flex items-center gap-4 rounded-full border border-[#c9a227]/28 bg-[#091f15]/90 px-4 py-1.5 text-xs text-[#f5efe0]/90 shadow-lg">
            <span className="inline-flex items-center gap-1.5">
              <MiniChipBadge main="#10b981" shade="#065f46" />
              <span className="text-[#f5efe0]/70">Tu Detective:</span>
              <strong className="font-semibold tabular-nums text-[#a7f3d0]">
                {formatChipDuration(traceData.comparison.coreSwap.durationNs)}
              </strong>
            </span>

            <span className="h-3.5 w-px bg-[#c9a227]/25" aria-hidden="true" />

            <span className="inline-flex items-center gap-1.5">
              <MiniChipBadge main="#eab308" shade="#854d0e" />
              <span className="text-[#f5efe0]/70">Inspector Clasico:</span>
              <strong className="font-semibold tabular-nums text-[#fde68a]">
                {formatChipDuration(traceData.comparison.bk.durationNs)}
              </strong>
            </span>
          </div>
        ) : null}
      </footer>
    </div>
  );
}
