import { useCallback, useEffect, useState } from 'react';
import { fetchScenarioTrace } from './api/cliqueApi';
import {
  CasinoLobby,
  type BackendConnectionStatus,
} from './components/CasinoLobby';
import { BancaCruzadaView } from './components/BancaCruzadaView';
import { HipodromoView } from './components/HipodromoView';
import { VipTableView } from './components/VipTableView';
import type { TraceApiResponse } from './types/clique';

type ActiveView = 'lobby' | 'vip' | 'banca' | 'hipodromo';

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

  const handleSelectBanca = useCallback(() => {
    setActiveView('banca');
  }, []);

  const handleSelectHipodromo = useCallback(() => {
    setActiveView('hipodromo');
  }, []);

  const handleRetryConnection = useCallback(() => {
    setProbeCounter((prev) => prev + 1);
  }, []);

  const handleBackendReachable = useCallback((online: boolean) => {
    setBackendStatus(online ? 'online' : 'offline');
  }, []);

  // Escape shortcut returns from any table back to the Casino Lobby.
  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && activeView !== 'lobby') {
        event.preventDefault();
        setActiveView('lobby');
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [activeView]);

  if (activeView === 'banca') {
    return (
      <BancaCruzadaView
        onBackToLobby={handleBackToLobby}
        onBackendReachable={handleBackendReachable}
      />
    );
  }

  if (activeView === 'hipodromo') {
    return (
      <HipodromoView
        onBackToLobby={handleBackToLobby}
        onBackendReachable={handleBackendReachable}
      />
    );
  }

  return activeView === 'lobby' ? (
    <CasinoLobby
      backendStatus={backendStatus}
      onSelectVipTable={handleSelectVipTable}
      onSelectBanca={handleSelectBanca}
      onSelectHipodromo={handleSelectHipodromo}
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
