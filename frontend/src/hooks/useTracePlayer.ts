import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type {
  TimelineFrame,
  TraceApiResponse,
} from '../types/clique';

export const MAX_TOTAL_DURATION_MS = 26000;
export const MIN_TARGET_DURATION_MS = 18000;
const TICK_INTERVAL_MS = 50;

interface DraftFrame extends Omit<TimelineFrame, 'index' | 'startMs' | 'endMs'> {}

function fitDurationsToBudget(drafts: DraftFrame[]): TimelineFrame[] {
  if (drafts.length === 0) {
    return [];
  }

  const rawTotal = drafts.reduce((sum, frame) => sum + frame.durationMs, 0);
  let targetTotal = rawTotal;
  if (rawTotal > MAX_TOTAL_DURATION_MS) {
    targetTotal = MAX_TOTAL_DURATION_MS;
  } else if (rawTotal < MIN_TARGET_DURATION_MS && drafts.length >= 2) {
    targetTotal = MIN_TARGET_DURATION_MS;
  }

  const scale = rawTotal > 0 ? targetTotal / rawTotal : 1;
  const scaled = drafts.map((frame) => Math.max(1, Math.floor(frame.durationMs * scale)));

  let currentSum = scaled.reduce((sum, ms) => sum + ms, 0);

  if (currentSum < targetTotal) {
    let remainder = targetTotal - currentSum;
    let idx = 0;
    while (remainder > 0) {
      scaled[idx % scaled.length] += 1;
      remainder -= 1;
      idx += 1;
    }
    currentSum = targetTotal;
  }

  if (currentSum > MAX_TOTAL_DURATION_MS) {
    let excess = currentSum - MAX_TOTAL_DURATION_MS;
    for (let i = scaled.length - 1; i >= 0 && excess > 0; i -= 1) {
      const reducible = Math.max(0, scaled[i] - 1);
      const take = Math.min(reducible, excess);
      scaled[i] -= take;
      excess -= take;
    }
  }

  let cursorMs = 0;
  return drafts.map((draft, index) => {
    const durationMs = scaled[index];
    const startMs = cursorMs;
    const endMs = cursorMs + durationMs;
    cursorMs = endMs;
    return {
      ...draft,
      index,
      durationMs,
      startMs,
      endMs,
    };
  });
}

export function buildTimelineFrames(response: TraceApiResponse): TimelineFrame[] {
  const { trace, players } = response;
  const allIds = players.map((p) => p.id);
  const drafts: DraftFrame[] = [];

  // 1. Opening table view.
  drafts.push({
    id: 'intro',
    kind: 'intro',
    durationMs: 2600,
    prunedIds: [],
    newlyPrunedIds: [],
    aliveIds: allIds,
    highlightedIds: [],
    cliqueIds: [],
    candidateIds: [],
    tabuIds: [],
    evictedId: null,
    insertedId: null,
    aspiration: false,
    colorClasses: [],
    showTriangles: false,
    greedyStep: null,
    repairStep: null,
    verdictFound: null,
  });

  // 2. Players without enough contacts fold from the hand.
  const pruned = trace.corePruned;
  const alive = trace.coreAlive;

  drafts.push({
    id: 'kcore',
    kind: 'kcore',
    durationMs: 2800,
    prunedIds: pruned,
    newlyPrunedIds: pruned,
    aliveIds: alive,
    highlightedIds: pruned.length > 0 ? pruned : alive,
    cliqueIds: [],
    candidateIds: [],
    tabuIds: [],
    evictedId: null,
    insertedId: null,
    aspiration: false,
    colorClasses: [],
    showTriangles: false,
    greedyStep: null,
    repairStep: null,
    verdictFound: null,
  });

  // 3. Cross-signal check among top active players.
  if (trace.orderedSeeds.length > 0) {
    const topSeeds = trace.orderedSeeds.slice(0, Math.min(4, trace.orderedSeeds.length));

    drafts.push({
      id: 'triangles',
      kind: 'triangles',
      durationMs: 2400,
      prunedIds: pruned,
      newlyPrunedIds: [],
      aliveIds: alive,
      highlightedIds: topSeeds,
      cliqueIds: [],
      candidateIds: [],
      tabuIds: [],
      evictedId: null,
      insertedId: null,
      aspiration: false,
      colorClasses: [],
      showTriangles: true,
      greedyStep: null,
      repairStep: null,
      verdictFound: null,
    });
  }

  // 4. Chip color grouping around the table.
  if (trace.colorClasses.length > 0) {
    drafts.push({
      id: 'coloring',
      kind: 'coloring',
      durationMs: 3000,
      prunedIds: pruned,
      newlyPrunedIds: [],
      aliveIds: alive,
      highlightedIds: alive,
      cliqueIds: [],
      candidateIds: [],
      tabuIds: [],
      evictedId: null,
      insertedId: null,
      aspiration: false,
      colorClasses: trace.colorClasses,
      showTriangles: false,
      greedyStep: null,
      repairStep: null,
      verdictFound: null,
    });
  }

  // 5. Following suspect signal trails step-by-step.
  for (const step of trace.greedySteps) {
    drafts.push({
      id: `greedy-${step.step}`,
      kind: 'greedy',
      durationMs: 2200,
      prunedIds: pruned,
      newlyPrunedIds: [],
      aliveIds: alive,
      highlightedIds: [step.chosen],
      cliqueIds: step.clique,
      candidateIds: step.candidates,
      tabuIds: [],
      evictedId: null,
      insertedId: null,
      aspiration: false,
      colorClasses: [],
      showTriangles: false,
      greedyStep: step,
      repairStep: null,
      verdictFound: null,
    });
  }

  // 6. Discarding a false lead and swapping in a connected suspect.
  for (const step of trace.repairSteps) {
    drafts.push({
      id: `repair-${step.step}`,
      kind: 'repair',
      durationMs: 2800,
      prunedIds: pruned,
      newlyPrunedIds: [],
      aliveIds: alive,
      highlightedIds: [step.inserted, step.evicted],
      cliqueIds: step.extendedTo,
      candidateIds: [],
      tabuIds: step.tabu,
      evictedId: step.evicted,
      insertedId: step.inserted,
      aspiration: step.aspiration,
      colorClasses: [],
      showTriangles: false,
      greedyStep: null,
      repairStep: step,
      verdictFound: null,
    });
  }

  // 7. Final table reveal.
  drafts.push({
    id: 'verdict',
    kind: 'verdict',
    durationMs: 3600,
    prunedIds: pruned,
    newlyPrunedIds: [],
    aliveIds: alive,
    highlightedIds: trace.found ? trace.clique : [],
    cliqueIds: trace.found ? trace.clique : [],
    candidateIds: [],
    tabuIds: [],
    evictedId: null,
    insertedId: null,
    aspiration: false,
    colorClasses: !trace.found && trace.phase === 'coloring' ? trace.colorClasses : [],
    showTriangles: false,
    greedyStep: null,
    repairStep: null,
    verdictFound: trace.found,
  });

  return fitDurationsToBudget(drafts);
}

function findFrameIndexForElapsed(frames: TimelineFrame[], elapsedMs: number): number {
  if (frames.length === 0) {
    return 0;
  }
  for (let i = 0; i < frames.length; i += 1) {
    if (elapsedMs < frames[i].endMs) {
      return i;
    }
  }
  return frames.length - 1;
}

export interface UseTracePlayerResult {
  frames: TimelineFrame[];
  currentIndex: number;
  currentFrame: TimelineFrame | null;
  isPlaying: boolean;
  elapsedMs: number;
  totalDurationMs: number;
  play: () => void;
  pause: () => void;
  togglePlay: () => void;
  restart: () => void;
  stepNext: () => void;
  stepPrev: () => void;
  goToFrame: (index: number) => void;
}

export function useTracePlayer(response: TraceApiResponse | null): UseTracePlayerResult {
  const frames = useMemo<TimelineFrame[]>(
    () => (response ? buildTimelineFrames(response) : []),
    [response],
  );

  const totalDurationMs = useMemo<number>(
    () => (frames.length > 0 ? frames[frames.length - 1].endMs : 0),
    [frames],
  );

  const [currentIndex, setCurrentIndex] = useState<number>(0);
  const [elapsedMs, setElapsedMs] = useState<number>(0);
  const [isPlaying, setIsPlaying] = useState<boolean>(false);

  const elapsedRef = useRef<number>(0);
  const lastTickRef = useRef<number>(0);

  // Reset timeline state cleanly whenever the trace payload changes.
  useEffect(() => {
    elapsedRef.current = 0;
    lastTickRef.current = 0;
    setCurrentIndex(0);
    setElapsedMs(0);
    setIsPlaying(false);
  }, [frames]);

  // Manage playback interval with guaranteed cleanup on unmount, pause, or trace change.
  useEffect(() => {
    if (!isPlaying || frames.length === 0 || totalDurationMs <= 0) {
      return undefined;
    }

    lastTickRef.current = performance.now();

    const intervalId = window.setInterval(() => {
      const now = performance.now();
      const delta = Math.max(0, now - lastTickRef.current);
      lastTickRef.current = now;

      const nextElapsed = Math.min(totalDurationMs, elapsedRef.current + delta);
      elapsedRef.current = nextElapsed;
      setElapsedMs(nextElapsed);

      const nextIndex = findFrameIndexForElapsed(frames, nextElapsed);
      setCurrentIndex(nextIndex);

      if (nextElapsed >= totalDurationMs) {
        setIsPlaying(false);
      }
    }, TICK_INTERVAL_MS);

    return () => {
      window.clearInterval(intervalId);
    };
  }, [isPlaying, frames, totalDurationMs]);

  const play = useCallback(() => {
    if (frames.length === 0) {
      return;
    }
    if (elapsedRef.current >= totalDurationMs) {
      elapsedRef.current = 0;
      setElapsedMs(0);
      setCurrentIndex(0);
    }
    setIsPlaying(true);
  }, [frames.length, totalDurationMs]);

  const pause = useCallback(() => {
    setIsPlaying(false);
  }, []);

  const togglePlay = useCallback(() => {
    if (isPlaying) {
      pause();
    } else {
      play();
    }
  }, [isPlaying, pause, play]);

  const restart = useCallback(() => {
    if (frames.length === 0) {
      return;
    }
    elapsedRef.current = 0;
    setElapsedMs(0);
    setCurrentIndex(0);
    setIsPlaying(true);
  }, [frames.length]);

  const goToFrame = useCallback(
    (index: number) => {
      if (frames.length === 0) {
        return;
      }
      const clamped = Math.max(0, Math.min(frames.length - 1, index));
      const targetStart = frames[clamped].startMs;
      elapsedRef.current = targetStart;
      lastTickRef.current = performance.now();
      setElapsedMs(targetStart);
      setCurrentIndex(clamped);
    },
    [frames],
  );

  const stepNext = useCallback(() => {
    if (frames.length === 0) {
      return;
    }
    setIsPlaying(false);
    goToFrame(currentIndex + 1);
  }, [frames.length, currentIndex, goToFrame]);

  const stepPrev = useCallback(() => {
    if (frames.length === 0) {
      return;
    }
    setIsPlaying(false);
    goToFrame(currentIndex - 1);
  }, [frames.length, currentIndex, goToFrame]);

  const currentFrame = frames.length > 0 ? (frames[currentIndex] ?? frames[0]) : null;

  return {
    frames,
    currentIndex,
    currentFrame,
    isPlaying,
    elapsedMs,
    totalDurationMs,
    play,
    pause,
    togglePlay,
    restart,
    stepNext,
    stepPrev,
    goToFrame,
  };
}
