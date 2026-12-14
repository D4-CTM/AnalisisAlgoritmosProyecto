import { useEffect, useMemo, useState } from 'react';
import type {
  CustomGraphPlayerInput,
  CustomGraphRequest,
  ExperimentMode,
  ExperimentRequest,
  TraceApiResponse,
} from '../types/clique';

export type EditorTab = 'people' | 'scale' | 'import';

interface TableDataEditorModalProps {
  isOpen: boolean;
  initialTab: EditorTab;
  currentData: TraceApiResponse | null;
  isSubmitting: boolean;
  errorMessage: string | null;
  onClose: () => void;
  onSubmitCustomGraph: (req: CustomGraphRequest) => void;
  onSubmitExperiment: (req: ExperimentRequest) => void;
}

const VIP_ROLES: readonly string[] = [
  'Poker Pro',
  'High Roller',
  'Blackjack VIP',
  'Roulette VIP',
  'Baccarat VIP',
  'Craps VIP',
  'Sportsbook VIP',
  'Floor Guest',
];

const EXTRA_NAMES: readonly string[] = [
  'Daniel',
  'Josh',
  'Omar',
  'Sofia',
  'Mateo',
  'Valeria',
  'Lucas',
  'Camila',
  'Bruno',
  'Elena',
  'Diego',
  'Nora',
  'Ivan',
  'Clara',
  'Hugo',
  'Paula',
  'Raul',
  'Ines',
  'Tomas',
  'Alma',
];

const TEST_PRESETS: readonly {
  title: string;
  subtitle: string;
  req: ExperimentRequest;
}[] = [
  {
    title: 'Grafo Chico (V=16, k=5)',
    subtitle: 'Menor costo inicial en Bron-Kerbosch',
    req: { mode: 'planted', verts: 16, k: 5, density: 0.45 },
  },
  {
    title: 'Escala Media (V=55, k=9)',
    subtitle: 'Densidad 58% con mayor ramificacion',
    req: { mode: 'planted', verts: 55, k: 9, density: 0.58 },
  },
  {
    title: 'Grafo Turan T(32, 6), k=7',
    subtitle: 'Denso 6-partito sin 7-clique',
    req: { mode: 'turan', verts: 32, k: 7 },
  },
  {
    title: 'Turan Grande T(44, 7), k=8',
    subtitle: 'Denso 7-partito sin 8-clique',
    req: { mode: 'turan', verts: 44, k: 8 },
  },
  {
    title: 'Grafo Denso (V=90, k=12)',
    subtitle: 'Alta densidad (65%) con 12-clique',
    req: { mode: 'planted', verts: 90, k: 12, density: 0.65 },
  },
];

const SAMPLE_PLAYERS_TEXT = `Daniel, Poker Pro
Josh, High Roller
Omar, Blackjack VIP
Sofia, Roulette VIP
Mateo, Baccarat VIP
Valeria, Floor Guest
Lucas, Floor Guest`;

const SAMPLE_EDGES_TEXT = `Daniel - Josh
Daniel - Omar
Daniel - Sofia
Josh - Omar
Josh - Sofia
Omar - Sofia
Sofia - Mateo
Mateo - Valeria
Valeria - Lucas`;

function canonicalEdgeKey(a: number, b: number): string {
  return a < b ? `${a}-${b}` : `${b}-${a}`;
}

function buildDefaultPlayers(): CustomGraphPlayerInput[] {
  return [
    { name: 'Daniel', role: 'Poker Pro' },
    { name: 'Josh', role: 'High Roller' },
    { name: 'Omar', role: 'Blackjack VIP' },
    { name: 'Sofia', role: 'Roulette VIP' },
    { name: 'Mateo', role: 'Baccarat VIP' },
    { name: 'Valeria', role: 'Craps VIP' },
    { name: 'Lucas', role: 'Floor Guest' },
    { name: 'Camila', role: 'Floor Guest' },
  ];
}

function parseFreeTextGraph(
  playersText: string,
  edgesText: string,
): { players: CustomGraphPlayerInput[]; edges: [number, number][]; warnings: string[] } {
  const warnings: string[] = [];
  const players: CustomGraphPlayerInput[] = [];
  const nameToIndex = new Map<string, number>();

  const registerPlayer = (rawName: string, rawRole?: string): number => {
    const cleanName = rawName.trim();
    const key = cleanName.toLowerCase();
    const existing = nameToIndex.get(key);
    if (existing !== undefined) {
      return existing;
    }
    const idx = players.length;
    players.push({
      name: cleanName || `Persona ${idx + 1}`,
      role: rawRole?.trim() || VIP_ROLES[idx % VIP_ROLES.length],
    });
    nameToIndex.set(key, idx);
    return idx;
  };

  for (const rawLine of playersText.split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line || line.startsWith('#')) {
      continue;
    }
    const [namePart, ...rest] = line.split(',');
    const name = (namePart ?? '').trim();
    if (!name) {
      continue;
    }
    registerPlayer(name, rest.join(',').trim());
  }

  const seenEdges = new Set<string>();
  const edges: [number, number][] = [];

  const resolveEndpoint = (token: string): number | null => {
    const clean = token.trim();
    if (!clean) {
      return null;
    }
    const byName = nameToIndex.get(clean.toLowerCase());
    if (byName !== undefined) {
      return byName;
    }
    if (/^\d+$/.test(clean)) {
      const idx = Number.parseInt(clean, 10);
      while (players.length <= idx && players.length < 160) {
        const nextIdx = players.length;
        registerPlayer(`Persona ${nextIdx + 1}`);
      }
      if (idx >= 0 && idx < players.length) {
        return idx;
      }
      return null;
    }
    if (players.length < 160) {
      return registerPlayer(clean);
    }
    return null;
  };

  for (const rawLine of edgesText.split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line || line.startsWith('#')) {
      continue;
    }
    let parts: string[];
    if (line.includes('-')) {
      parts = line.split('-');
    } else if (line.includes(',')) {
      parts = line.split(',');
    } else {
      parts = line.split(/\s+/);
    }
    if (parts.length < 2) {
      warnings.push(`Linea ignorada: "${line}"`);
      continue;
    }
    const u = resolveEndpoint(parts[0] ?? '');
    const v = resolveEndpoint(parts[1] ?? '');
    if (u === null || v === null || u === v) {
      warnings.push(`Conexion invalida: "${line}"`);
      continue;
    }
    const key = canonicalEdgeKey(u, v);
    if (!seenEdges.has(key)) {
      seenEdges.add(key);
      edges.push(u < v ? [u, v] : [v, u]);
    }
  }

  return { players, edges, warnings };
}

export function TableDataEditorModal({
  isOpen,
  initialTab,
  currentData,
  isSubmitting,
  errorMessage,
  onClose,
  onSubmitCustomGraph,
  onSubmitExperiment,
}: TableDataEditorModalProps) {
  const [activeTab, setActiveTab] = useState<EditorTab>(initialTab);

  // Tab 1: Visual people & connections editor
  const [customTitle, setCustomTitle] = useState<string>('Mesa Personalizada');
  const [customK, setCustomK] = useState<number>(4);
  const [players, setPlayers] = useState<CustomGraphPlayerInput[]>(buildDefaultPlayers);
  const [edgeKeys, setEdgeKeys] = useState<Set<string>>(() => new Set());
  const [selectedIdx, setSelectedIdx] = useState<number>(0);

  // Tab 2: Scale & structure generator
  const [expMode, setExpMode] = useState<ExperimentMode>('turan');
  const [expVerts, setExpVerts] = useState<number>(32);
  const [expK, setExpK] = useState<number>(7);
  const [expDensityPct, setExpDensityPct] = useState<number>(55);

  // Tab 3: Free-text import
  const [importTitle, setImportTitle] = useState<string>('Datos Alimentados');
  const [importK, setImportK] = useState<number>(4);
  const [playersText, setPlayersText] = useState<string>(SAMPLE_PLAYERS_TEXT);
  const [edgesText, setEdgesText] = useState<string>(SAMPLE_EDGES_TEXT);

  // Sync editor state whenever modal opens
  useEffect(() => {
    if (!isOpen) {
      return;
    }
    setActiveTab(initialTab);

    if (currentData && currentData.players.length <= 30) {
      setCustomTitle(
        currentData.scenario === 'custom-manual' ? currentData.title : `${currentData.title} (Editada)`,
      );
      setCustomK(Math.max(2, Math.min(currentData.k, currentData.players.length)));
      setPlayers(
        currentData.players.map((p) => ({
          name: p.name,
          role: p.role,
        })),
      );
      const nextKeys = new Set<string>();
      for (const [u, v] of currentData.edges) {
        if (u !== v) {
          nextKeys.add(canonicalEdgeKey(u, v));
        }
      }
      setEdgeKeys(nextKeys);
      setSelectedIdx(0);
    }
  }, [isOpen, initialTab, currentData]);

  // Keep selected index and customK valid when players change
  useEffect(() => {
    if (selectedIdx >= players.length) {
      setSelectedIdx(Math.max(0, players.length - 1));
    }
    if (customK > players.length && players.length >= 2) {
      setCustomK(players.length);
    }
  }, [players.length, selectedIdx, customK]);

  // Keep expK <= expVerts
  useEffect(() => {
    if (expK > expVerts) {
      setExpK(expVerts);
    }
  }, [expVerts, expK]);

  const degrees = useMemo(() => {
    const deg = new Array<number>(players.length).fill(0);
    for (const key of edgeKeys) {
      const [aStr, bStr] = key.split('-');
      const a = Number(aStr);
      const b = Number(bStr);
      if (a >= 0 && a < players.length && b >= 0 && b < players.length) {
        deg[a] += 1;
        deg[b] += 1;
      }
    }
    return deg;
  }, [edgeKeys, players.length]);

  const parsedImport = useMemo(
    () => parseFreeTextGraph(playersText, edgesText),
    [playersText, edgesText],
  );

  if (!isOpen) {
    return null;
  }

  const maxPossibleEdges = (players.length * (players.length - 1)) / 2;
  const currentDensityPct =
    maxPossibleEdges > 0 ? Math.round((edgeKeys.size / maxPossibleEdges) * 100) : 0;

  const toggleEdge = (a: number, b: number) => {
    if (a === b) {
      return;
    }
    const key = canonicalEdgeKey(a, b);
    setEdgeKeys((prev) => {
      const next = new Set(prev);
      if (next.has(key)) {
        next.delete(key);
      } else {
        next.add(key);
      }
      return next;
    });
  };

  const handleAddPlayer = () => {
    if (players.length >= 30) {
      return;
    }
    const nextNum = players.length;
    const candidateName =
      EXTRA_NAMES.find(
        (name) => !players.some((p) => p.name.toLowerCase() === name.toLowerCase()),
      ) ?? `Jugador ${nextNum + 1}`;
    setPlayers((prev) => [
      ...prev,
      { name: candidateName, role: VIP_ROLES[nextNum % VIP_ROLES.length] },
    ]);
    setSelectedIdx(nextNum);
  };

  const handleRemovePlayer = (removeIdx: number) => {
    if (players.length <= 3) {
      return;
    }
    setPlayers((prev) => prev.filter((_, idx) => idx !== removeIdx));
    setEdgeKeys((prev) => {
      const next = new Set<string>();
      for (const key of prev) {
        const [aStr, bStr] = key.split('-');
        let a = Number(aStr);
        let b = Number(bStr);
        if (a === removeIdx || b === removeIdx) {
          continue;
        }
        if (a > removeIdx) {
          a -= 1;
        }
        if (b > removeIdx) {
          b -= 1;
        }
        next.add(canonicalEdgeKey(a, b));
      }
      return next;
    });
  };

  const handleConnectSelectedToAll = () => {
    setEdgeKeys((prev) => {
      const next = new Set(prev);
      for (let i = 0; i < players.length; i += 1) {
        if (i !== selectedIdx) {
          next.add(canonicalEdgeKey(selectedIdx, i));
        }
      }
      return next;
    });
  };

  const handleDisconnectSelected = () => {
    setEdgeKeys((prev) => {
      const next = new Set<string>();
      for (const key of prev) {
        const [aStr, bStr] = key.split('-');
        const a = Number(aStr);
        const b = Number(bStr);
        if (a !== selectedIdx && b !== selectedIdx) {
          next.add(key);
        }
      }
      return next;
    });
  };

  const handlePlantFirstKClique = () => {
    const limit = Math.min(customK, players.length);
    setEdgeKeys((prev) => {
      const next = new Set(prev);
      for (let i = 0; i < limit; i += 1) {
        for (let j = i + 1; j < limit; j += 1) {
          next.add(canonicalEdgeKey(i, j));
        }
      }
      return next;
    });
  };

  const handleSprinkleRandomEdges = () => {
    setEdgeKeys((prev) => {
      const next = new Set(prev);
      const missing: [number, number][] = [];
      for (let i = 0; i < players.length; i += 1) {
        for (let j = i + 1; j < players.length; j += 1) {
          if (!next.has(canonicalEdgeKey(i, j))) {
            missing.push([i, j]);
          }
        }
      }
      const addCount = Math.max(1, Math.round(maxPossibleEdges * 0.12));
      for (let step = 0; step < addCount && missing.length > 0; step += 1) {
        const pick = Math.floor(Math.random() * missing.length);
        const [u, v] = missing.splice(pick, 1)[0];
        next.add(canonicalEdgeKey(u, v));
      }
      return next;
    });
  };

  const handleRunManual = () => {
    const edges: [number, number][] = [];
    for (const key of edgeKeys) {
      const [aStr, bStr] = key.split('-');
      const a = Number(aStr);
      const b = Number(bStr);
      if (a >= 0 && a < players.length && b >= 0 && b < players.length && a !== b) {
        edges.push([a, b]);
      }
    }
    onSubmitCustomGraph({
      title: customTitle.trim() || 'Mesa Personalizada',
      k: Math.max(2, Math.min(customK, players.length)),
      players,
      edges,
    });
  };

  const handleRunScale = () => {
    const req: ExperimentRequest = {
      mode: expMode,
      verts: expVerts,
      k: Math.max(2, Math.min(expK, expVerts)),
      density: expDensityPct / 100,
    };
    onSubmitExperiment(req);
  };

  const handleRunImport = () => {
    if (parsedImport.players.length < 3) {
      return;
    }
    onSubmitCustomGraph({
      title: importTitle.trim() || 'Datos Importados',
      k: Math.max(2, Math.min(importK, parsedImport.players.length)),
      players: parsedImport.players,
      edges: parsedImport.edges,
    });
  };

  const expMaxEdges = Math.floor((expVerts * (expVerts - 1)) / 2);
  const expEstimatedEdges =
    expMode === 'turan'
      ? Math.round(expMaxEdges * (1 - 1 / Math.max(2, expK - 1)))
      : expMode === 'bipartite'
        ? Math.floor(expVerts / 2) * (expVerts - Math.floor(expVerts / 2))
        : Math.round((expDensityPct / 100) * expMaxEdges);

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/72 backdrop-blur-xs p-3 sm:p-5"
      role="dialog"
      aria-modal="true"
      aria-label="Alimentar datos y comparar algoritmos"
    >
      <div className="w-full max-w-4xl max-h-[90vh] flex flex-col rounded-2xl border border-[#d4af37]/45 bg-[#071d13] text-[#f5efe0] shadow-2xl overflow-hidden">
        {/* Modal Header */}
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#c9a227]/25 bg-[#092418] px-5 py-3.5">
          <div>
            <h2 className="text-base font-bold text-[#fef08a]">
              Alimentar Datos a CoreSwap y Bron-Kerbosch
            </h2>
            <p className="text-xs text-[#f5efe0]/70">
              Cambia personas, conexiones, objetivo k o escala: ambos algoritmos se ejecutan
              simultaneamente sobre exactamente el mismo grafo.
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-full border border-[#c9a227]/35 px-3 py-1 text-xs font-semibold text-[#f5efe0]/80 hover:text-[#fffbeb] hover:border-[#d4af37] cursor-pointer"
          >
            Cerrar
          </button>
        </div>

        {/* Tab Bar */}
        <div className="flex flex-wrap gap-1.5 border-b border-[#c9a227]/20 bg-[#081f15] px-5 py-2.5">
          {[
            { id: 'people' as const, label: '1. Editar Personas y Senas' },
            { id: 'scale' as const, label: '2. Escala, Densidad y Turan' },
            { id: 'import' as const, label: '3. Pegar Datos (Texto)' },
          ].map((tab) => {
            const active = activeTab === tab.id;
            return (
              <button
                key={tab.id}
                type="button"
                onClick={() => setActiveTab(tab.id)}
                className={`rounded-full px-3.5 py-1.5 text-xs font-semibold transition-colors cursor-pointer ${
                  active
                    ? 'bg-[#d4af37] text-[#1a1208]'
                    : 'bg-[#0e2e1f] text-[#f5efe0]/80 hover:bg-[#15412c]'
                }`}
              >
                {tab.label}
              </button>
            );
          })}
        </div>

        {/* Error banner */}
        {errorMessage && (
          <div className="mx-5 mt-3 rounded-xl border border-[#ef4444]/45 bg-[#ef4444]/15 px-3.5 py-2 text-xs text-[#fecaca]">
            {errorMessage}
          </div>
        )}

        {/* Modal Body */}
        <div className="flex-1 overflow-y-auto px-5 py-4">
          {activeTab === 'people' && (
            <div className="space-y-4">
              {/* Top Settings Row */}
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 rounded-xl border border-[#c9a227]/25 bg-[#0a2519] p-3">
                <div>
                  <label className="block text-[11px] text-[#f5efe0]/65 mb-1">
                    Nombre de la mesa
                  </label>
                  <input
                    type="text"
                    value={customTitle}
                    onChange={(e) => setCustomTitle(e.target.value)}
                    className="w-full rounded-lg border border-[#c9a227]/30 bg-[#061810] px-2.5 py-1.5 text-xs text-[#fffbeb] focus:outline-none focus:border-[#d4af37]"
                  />
                </div>
                <div>
                  <label className="block text-[11px] text-[#f5efe0]/65 mb-1">
                    Tamano del sindicato objetivo (k)
                  </label>
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => setCustomK((k) => Math.max(2, k - 1))}
                      className="h-7 w-7 rounded-lg border border-[#c9a227]/35 bg-[#061810] text-sm font-bold text-[#fde68a] hover:bg-[#133825] cursor-pointer"
                    >
                      -
                    </button>
                    <span className="min-w-[44px] text-center text-sm font-bold tabular-nums text-[#fef08a]">
                      k = {customK}
                    </span>
                    <button
                      type="button"
                      onClick={() => setCustomK((k) => Math.min(players.length, k + 1))}
                      className="h-7 w-7 rounded-lg border border-[#c9a227]/35 bg-[#061810] text-sm font-bold text-[#fde68a] hover:bg-[#133825] cursor-pointer"
                    >
                      +
                    </button>
                  </div>
                </div>
                <div className="flex flex-col justify-center">
                  <span className="text-[11px] text-[#f5efe0]/65">Resumen del grafo actual</span>
                  <span className="text-xs font-semibold text-[#a7f3d0] tabular-nums mt-0.5">
                    {players.length} personas · {edgeKeys.size} senas ({currentDensityPct}%)
                  </span>
                </div>
              </div>

              {/* Quick Graph Actions */}
              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  disabled={players.length >= 30}
                  onClick={handleAddPlayer}
                  className="rounded-full border border-[#10b981]/50 bg-[#10b981]/15 px-3 py-1 text-xs font-semibold text-[#a7f3d0] hover:bg-[#10b981]/25 disabled:opacity-40 cursor-pointer"
                >
                  + Agregar Persona
                </button>
                <button
                  type="button"
                  onClick={handlePlantFirstKClique}
                  className="rounded-full border border-[#d4af37]/45 bg-[#d4af37]/12 px-3 py-1 text-xs font-semibold text-[#fde68a] hover:bg-[#d4af37]/22 cursor-pointer"
                >
                  Formar sindicato ({customK}-clique) con los primeros {customK}
                </button>
                <button
                  type="button"
                  onClick={handleSprinkleRandomEdges}
                  className="rounded-full border border-[#c9a227]/35 bg-[#0f2f20] px-3 py-1 text-xs font-semibold text-[#f5efe0]/85 hover:bg-[#16422d] cursor-pointer"
                >
                  + Agregar senas al azar
                </button>
                <button
                  type="button"
                  onClick={() => setEdgeKeys(new Set())}
                  className="rounded-full border border-[#ef4444]/35 bg-[#ef4444]/10 px-3 py-1 text-xs font-semibold text-[#fecaca] hover:bg-[#ef4444]/20 cursor-pointer"
                >
                  Limpiar senas
                </button>
              </div>

              {/* Two-column People + Connections Editor */}
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                {/* Left: People list */}
                <div className="rounded-xl border border-[#c9a227]/25 bg-[#061810] p-3">
                  <h3 className="text-xs font-bold text-[#fde68a] mb-2">
                    Personas en la mesa (selecciona una para editar sus senas)
                  </h3>
                  <div className="max-h-72 overflow-y-auto space-y-1.5 pr-1">
                    {players.map((p, idx) => {
                      const selected = idx === selectedIdx;
                      return (
                        <div
                          key={idx}
                          onClick={() => setSelectedIdx(idx)}
                          className={`flex items-center gap-2 rounded-lg border px-2.5 py-1.5 transition-colors cursor-pointer ${
                            selected
                              ? 'border-[#d4af37] bg-[#133825]'
                              : 'border-[#c9a227]/15 bg-[#0a2117] hover:border-[#c9a227]/40'
                          }`}
                        >
                          <span className="text-[11px] font-bold tabular-nums text-[#f5efe0]/55 w-5">
                            {idx}
                          </span>
                          <input
                            type="text"
                            value={p.name}
                            onClick={(e) => e.stopPropagation()}
                            onChange={(e) => {
                              const value = e.target.value;
                              setPlayers((prev) =>
                                prev.map((item, i) =>
                                  i === idx ? { ...item, name: value } : item,
                                ),
                              );
                            }}
                            aria-label={`Nombre persona ${idx}`}
                            className="flex-1 min-w-0 rounded border border-transparent bg-transparent px-1 py-0.5 text-xs font-semibold text-[#fffbeb] focus:border-[#d4af37]/60 focus:bg-[#061810] focus:outline-none"
                          />
                          <select
                            value={p.role}
                            onClick={(e) => e.stopPropagation()}
                            onChange={(e) => {
                              const value = e.target.value;
                              setPlayers((prev) =>
                                prev.map((item, i) =>
                                  i === idx ? { ...item, role: value } : item,
                                ),
                              );
                            }}
                            aria-label={`Rol persona ${idx}`}
                            className="rounded border border-[#c9a227]/20 bg-[#061810] px-1.5 py-0.5 text-[10px] text-[#f5efe0]/80 focus:outline-none"
                          >
                            {!VIP_ROLES.includes(p.role) && (
                              <option value={p.role}>{p.role}</option>
                            )}
                            {VIP_ROLES.map((r) => (
                              <option key={r} value={r}>
                                {r}
                              </option>
                            ))}
                          </select>
                          <span className="rounded-full bg-[#061810] px-1.5 py-0.5 text-[10px] tabular-nums text-[#a7f3d0]">
                            d={degrees[idx] ?? 0}
                          </span>
                          <button
                            type="button"
                            disabled={players.length <= 3}
                            onClick={(e) => {
                              e.stopPropagation();
                              handleRemovePlayer(idx);
                            }}
                            title="Quitar persona"
                            className="rounded px-1 text-xs text-[#f5efe0]/55 hover:text-[#fca5a5] disabled:opacity-25 cursor-pointer"
                          >
                            ×
                          </button>
                        </div>
                      );
                    })}
                  </div>
                </div>

                {/* Right: Connections of selected person */}
                <div className="rounded-xl border border-[#c9a227]/25 bg-[#061810] p-3 flex flex-col justify-between">
                  <div>
                    <div className="flex items-center justify-between gap-2 mb-2">
                      <h3 className="text-xs font-bold text-[#fde68a] truncate">
                        Senas de: {players[selectedIdx]?.name || `Persona ${selectedIdx}`}
                      </h3>
                      <div className="flex gap-1.5">
                        <button
                          type="button"
                          onClick={handleConnectSelectedToAll}
                          className="rounded-full border border-[#10b981]/40 px-2 py-0.5 text-[10px] text-[#a7f3d0] hover:bg-[#10b981]/20 cursor-pointer"
                        >
                          Todos
                        </button>
                        <button
                          type="button"
                          onClick={handleDisconnectSelected}
                          className="rounded-full border border-[#ef4444]/35 px-2 py-0.5 text-[10px] text-[#fecaca] hover:bg-[#ef4444]/15 cursor-pointer"
                        >
                          Ninguno
                        </button>
                      </div>
                    </div>
                    <p className="text-[11px] text-[#f5efe0]/60 mb-2.5">
                      Haz clic para conectar o desconectar a esta persona con cualquier otra:
                    </p>
                    <div className="flex flex-wrap gap-1.5 max-h-60 overflow-y-auto pr-1">
                      {players.map((other, otherIdx) => {
                        if (otherIdx === selectedIdx) {
                          return null;
                        }
                        const connected = edgeKeys.has(canonicalEdgeKey(selectedIdx, otherIdx));
                        return (
                          <button
                            key={otherIdx}
                            type="button"
                            onClick={() => toggleEdge(selectedIdx, otherIdx)}
                            className={`rounded-full px-2.5 py-1 text-xs font-medium border transition-all cursor-pointer ${
                              connected
                                ? 'border-[#10b981] bg-[#10b981]/22 text-[#ecfdf5] shadow-xs'
                                : 'border-[#c9a227]/20 bg-[#0b2318] text-[#f5efe0]/65 hover:border-[#d4af37]/50'
                            }`}
                          >
                            {connected ? '● ' : '○ '}
                            {other.name || `P${otherIdx}`}
                          </button>
                        );
                      })}
                    </div>
                  </div>
                  <p className="mt-3 text-[11px] text-[#f5efe0]/60">
                    Al ejecutar, estos mismos datos entran a CoreSwap, Bron-Kerbosch v1 y v2.
                  </p>
                </div>
              </div>
            </div>
          )}

          {activeTab === 'scale' && (
            <div className="space-y-4">
              {/* Quick Scenarios */}
              <div>
                <h3 className="text-xs font-bold uppercase tracking-wider text-[#fde68a]/85 mb-2">
                  Escenarios de prueba
                </h3>
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
                  {TEST_PRESETS.map((preset) => (
                    <button
                      key={preset.title}
                      type="button"
                      disabled={isSubmitting}
                      onClick={() => onSubmitExperiment(preset.req)}
                      className="text-left rounded-xl border border-[#c9a227]/30 bg-[#0a2418] p-3 hover:border-[#d4af37] hover:bg-[#113624] transition-colors cursor-pointer disabled:opacity-50"
                    >
                      <div className="text-xs font-bold text-[#fef08a]">{preset.title}</div>
                      <div className="mt-1 text-[11px] text-[#f5efe0]/70 leading-snug">
                        {preset.subtitle}
                      </div>
                    </button>
                  ))}
                </div>
              </div>

              {/* Manual Sliders */}
              <div className="rounded-xl border border-[#c9a227]/25 bg-[#061810] p-4 space-y-4">
                <h3 className="text-xs font-bold uppercase tracking-wider text-[#fde68a]/85">
                  Configuracion personalizada
                </h3>

                {/* Structure selector */}
                <div className="flex flex-wrap gap-2">
                  {(
                    [
                      { id: 'planted', label: 'Sindicato Plantado (SI)' },
                      { id: 'random', label: 'Aleatorio (SI/NO)' },
                      { id: 'turan', label: 'Trampa de Turan T(V, k-1) (NO)' },
                      { id: 'bipartite', label: 'Bipartito Completo (NO)' },
                    ] as const
                  ).map((m) => (
                    <button
                      key={m.id}
                      type="button"
                      onClick={() => setExpMode(m.id)}
                      className={`rounded-full px-3 py-1 text-xs font-semibold border transition-colors cursor-pointer ${
                        expMode === m.id
                          ? 'border-[#d4af37] bg-[#d4af37] text-[#1a1208]'
                          : 'border-[#c9a227]/25 bg-[#0b2318] text-[#f5efe0]/80 hover:border-[#d4af37]/50'
                      }`}
                    >
                      {m.label}
                    </button>
                  ))}
                </div>

                {/* Sliders */}
                <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                  <div>
                    <div className="flex justify-between text-xs mb-1">
                      <span className="text-[#f5efe0]/75">Personas (V)</span>
                      <strong className="tabular-nums text-[#fef08a]">{expVerts}</strong>
                    </div>
                    <input
                      type="range"
                      min={6}
                      max={140}
                      value={expVerts}
                      onChange={(e) => setExpVerts(Number(e.target.value))}
                      className="w-full accent-[#d4af37]"
                    />
                    <div className="flex justify-between text-[10px] text-[#f5efe0]/45">
                      <span>6</span>
                      <span>26 (mesa)</span>
                      <span>140</span>
                    </div>
                  </div>

                  <div>
                    <div className="flex justify-between text-xs mb-1">
                      <span className="text-[#f5efe0]/75">Tamano sindicato (k)</span>
                      <strong className="tabular-nums text-[#fef08a]">{expK}</strong>
                    </div>
                    <input
                      type="range"
                      min={3}
                      max={Math.min(20, expVerts)}
                      value={expK}
                      onChange={(e) => setExpK(Number(e.target.value))}
                      className="w-full accent-[#d4af37]"
                    />
                    <div className="flex justify-between text-[10px] text-[#f5efe0]/45">
                      <span>3</span>
                      <span>{Math.min(20, expVerts)}</span>
                    </div>
                  </div>

                  <div className={expMode === 'turan' || expMode === 'bipartite' ? 'opacity-45' : ''}>
                    <div className="flex justify-between text-xs mb-1">
                      <span className="text-[#f5efe0]/75">Densidad de senas</span>
                      <strong className="tabular-nums text-[#fef08a]">
                        {expMode === 'turan' || expMode === 'bipartite'
                          ? 'Fija por estructura'
                          : `${expDensityPct}%`}
                      </strong>
                    </div>
                    <input
                      type="range"
                      min={15}
                      max={95}
                      disabled={expMode === 'turan' || expMode === 'bipartite'}
                      value={expDensityPct}
                      onChange={(e) => setExpDensityPct(Number(e.target.value))}
                      className="w-full accent-[#d4af37]"
                    />
                    <div className="flex justify-between text-[10px] text-[#f5efe0]/45">
                      <span>15%</span>
                      <span>~{expEstimatedEdges} senas</span>
                      <span>95%</span>
                    </div>
                  </div>
                </div>

                <p className="text-[11px] text-[#a7f3d0]/85">
                  {expVerts <= 26
                    ? 'Con <= 26 personas podras ver la animacion completa en la Mesa de Poker y tambien el Comparador Detallado.'
                    : 'Con > 26 personas se abrira directamente el Comparador en Vivo (sin saturar la mesa de poker) con todas las metricas de CoreSwap vs Bron-Kerbosch.'}
                </p>
              </div>
            </div>
          )}

          {activeTab === 'import' && (
            <div className="space-y-3.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex flex-wrap items-center gap-3">
                  <div>
                    <label className="block text-[11px] text-[#f5efe0]/65 mb-1">Titulo</label>
                    <input
                      type="text"
                      value={importTitle}
                      onChange={(e) => setImportTitle(e.target.value)}
                      className="rounded-lg border border-[#c9a227]/30 bg-[#061810] px-2.5 py-1 text-xs text-[#fffbeb] focus:outline-none focus:border-[#d4af37]"
                    />
                  </div>
                  <div>
                    <label className="block text-[11px] text-[#f5efe0]/65 mb-1">Objetivo k</label>
                    <input
                      type="number"
                      min={2}
                      max={Math.max(2, parsedImport.players.length)}
                      value={importK}
                      onChange={(e) => setImportK(Math.max(2, Number(e.target.value) || 2))}
                      className="w-20 rounded-lg border border-[#c9a227]/30 bg-[#061810] px-2.5 py-1 text-xs text-[#fffbeb] focus:outline-none focus:border-[#d4af37]"
                    />
                  </div>
                </div>

                <button
                  type="button"
                  onClick={() => {
                    setPlayersText(SAMPLE_PLAYERS_TEXT);
                    setEdgesText(SAMPLE_EDGES_TEXT);
                    setImportK(4);
                  }}
                  className="rounded-full border border-[#d4af37]/45 px-3 py-1 text-xs font-semibold text-[#fde68a] hover:bg-[#133825] cursor-pointer"
                >
                  Cargar ejemplo
                </button>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold text-[#fde68a] mb-1">
                    Personas (una por linea: Nombre, Rol)
                  </label>
                  <textarea
                    rows={8}
                    value={playersText}
                    onChange={(e) => setPlayersText(e.target.value)}
                    placeholder="Ana, Poker Pro&#10;Carlos, High Roller"
                    className="w-full rounded-xl border border-[#c9a227]/25 bg-[#061810] p-2.5 font-mono text-xs text-[#fffbeb] focus:outline-none focus:border-[#d4af37]"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-[#fde68a] mb-1">
                    Conexiones / Senas (Nombre1 - Nombre2 o indices 0 1)
                  </label>
                  <textarea
                    rows={8}
                    value={edgesText}
                    onChange={(e) => setEdgesText(e.target.value)}
                    placeholder="Ana - Carlos&#10;0 1"
                    className="w-full rounded-xl border border-[#c9a227]/25 bg-[#061810] p-2.5 font-mono text-xs text-[#fffbeb] focus:outline-none focus:border-[#d4af37]"
                  />
                </div>
              </div>

              <div className="rounded-xl border border-[#c9a227]/20 bg-[#0a2418] px-3 py-2 text-xs flex flex-wrap items-center justify-between gap-2">
                <span className="text-[#a7f3d0] font-semibold">
                  Detectado: {parsedImport.players.length} personas · {parsedImport.edges.length}{' '}
                  conexiones unicas · k = {importK}
                </span>
                {parsedImport.warnings.length > 0 && (
                  <span className="text-[#fde68a]">
                    {parsedImport.warnings.length} linea(s) ignoradas
                  </span>
                )}
              </div>
            </div>
          )}
        </div>

        {/* Modal Footer */}
        <div className="flex flex-wrap items-center justify-between gap-2 border-t border-[#c9a227]/25 bg-[#092418] px-5 py-3">
          <span className="text-[11px] text-[#f5efe0]/65">
            Se ejecutaran CoreSwap v1 (tuyo), Bron-Kerbosch v1 y v2 (comunidad) sobre el mismo grafo.
          </span>
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={onClose}
              className="rounded-full border border-[#c9a227]/35 px-4 py-1.5 text-xs font-semibold text-[#f5efe0]/80 hover:text-[#fffbeb] cursor-pointer"
            >
              Cancelar
            </button>
            {activeTab === 'people' && (
              <button
                type="button"
                disabled={isSubmitting || players.length < 3}
                onClick={handleRunManual}
                className="rounded-full bg-[#d4af37] px-5 py-1.5 text-xs font-bold text-[#1a1208] hover:bg-[#facc15] disabled:opacity-50 transition-colors cursor-pointer"
              >
                {isSubmitting ? 'Ejecutando...' : 'Ejecutar y Comparar'}
              </button>
            )}
            {activeTab === 'scale' && (
              <button
                type="button"
                disabled={isSubmitting}
                onClick={handleRunScale}
                className="rounded-full bg-[#d4af37] px-5 py-1.5 text-xs font-bold text-[#1a1208] hover:bg-[#facc15] disabled:opacity-50 transition-colors cursor-pointer"
              >
                {isSubmitting ? 'Ejecutando...' : 'Generar y Comparar'}
              </button>
            )}
            {activeTab === 'import' && (
              <button
                type="button"
                disabled={isSubmitting || parsedImport.players.length < 3}
                onClick={handleRunImport}
                className="rounded-full bg-[#d4af37] px-5 py-1.5 text-xs font-bold text-[#1a1208] hover:bg-[#facc15] disabled:opacity-50 transition-colors cursor-pointer"
              >
                {isSubmitting ? 'Ejecutando...' : 'Importar y Comparar'}
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
