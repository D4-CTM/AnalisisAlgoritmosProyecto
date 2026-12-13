import { useCallback, useEffect, useState } from 'react';
import { fetchScenarioTrace } from './api/cliqueApi';
import {
  CasinoLobby,
  type BackendConnectionStatus,
} from './components/CasinoLobby';
import { VipTableView } from './components/VipTableView';
import type { TraceApiResponse } from './types/clique';

type ActiveView = 'lobby' | 'vip';

export default function App() {
  const [activeView, setActiveView] = useState<ActiveView>('lobby');
  const [backendStatus, setBackendStatus] =
    useState<BackendConnectionStatus>('checking');
  const [prefetchedVipTrace, setPrefetchedVipTrace] =
    useState<TraceApiResponse | null>(null);
  const [probeCounter, setProbeCounter] = useState<number>(0);

  // Pre-warm the default VIP poker hand on startup.
  useEffect(() => {
    const controller = new AbortController();
    setBackendStatus('checking');

    fetchScenarioTrace('vip', controller.signal)
      .then((trace) => {
        setPrefetchedVipTrace(trace);
        setBackendStatus('online');
      })
      .catch((err: unknown) => {
        if (err instanceof DOMException && err.name === 'AbortError') {
          return;
        }
        setBackendStatus('offline');
      });

    return () => {
      controller.abort();
    };
  }, [probeCounter]);

  const handleBackToLobby = useCallback(() => {
    setActiveView('lobby');
  }, []);

  const handleSelectVipTable = useCallback(() => {
    setActiveView('vip');
  }, []);

  const handleRetryConnection = useCallback(() => {
    setProbeCounter((prev) => prev + 1);
  }, []);

  const handleBackendReachable = useCallback((online: boolean) => {
    setBackendStatus(online ? 'online' : 'offline');
  }, []);

  // Escape shortcut returns from the VIP poker table back to the Casino Lobby.
  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && activeView === 'vip') {
        event.preventDefault();
        setActiveView('lobby');
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [activeView]);

  return activeView === 'lobby' ? (
    <CasinoLobby
      backendStatus={backendStatus}
      onSelectVipTable={handleSelectVipTable}
      onRetryConnection={handleRetryConnection}
    />
  ) : (
    <VipTableView
      initialVipTrace={prefetchedVipTrace}
      onBackToLobby={handleBackToLobby}
      onBackendReachable={handleBackendReachable}
    />
  );
}
