import type {
  CasinoPlayer,
  TimelineFrame,
  TraceApiResponse,
} from '../types/clique';

const LIVE_GUEST_NAMES: readonly string[] = [
  'Nico',
  'Elena',
  'Mateo',
  'Sofia',
  'Lucas',
  'Clara',
  'Bruno',
  'Valeria',
  'Diego',
  'Lucia',
  'Marco',
  'Camila',
  'Hugo',
  'Paula',
  'Leo',
  'Sara',
  'Gael',
  'Nora',
  'Ivan',
  'Alma',
  'Raul',
  'Ines',
  'Tomas',
  'Eva',
];

export function shortenRawName(rawName: string, fallbackId: number): string {
  const trimmed = rawName.trim();
  if (trimmed.length === 0) {
    return LIVE_GUEST_NAMES[fallbackId % LIVE_GUEST_NAMES.length] ?? `J${fallbackId + 1}`;
  }

  // Convert generic "Player 01" / "Player 1" names into warm human guest names.
  const genericMatch = /^Player\s+(\d+)$/i.exec(trimmed);
  if (genericMatch) {
    const parsed = Number.parseInt(genericMatch[1] ?? '1', 10);
    const idx = Number.isFinite(parsed) && parsed >= 1 ? parsed - 1 : fallbackId;
    if (idx < LIVE_GUEST_NAMES.length) {
      return LIVE_GUEST_NAMES[idx] ?? `J${idx + 1}`;
    }
    return `J${idx + 1}`;
  }

  // If separated by spaces (e.g. custom player names like "Daniel David"), keep the first name.
  if (/\s/.test(trimmed)) {
    const first = trimmed.split(/\s+/)[0] ?? trimmed;
    return first.slice(0, 10);
  }

  // Extract trailing CamelCase given name: "BluffBella" -> "Bella", "PitBossPaul" -> "Paul".
  const camelMatch = /([A-Z][a-z]{2,})$/.exec(trimmed);
  if (camelMatch && camelMatch[1]) {
    return camelMatch[1];
  }

  return trimmed.slice(0, 10);
}

export function getShortPlayerName(players: CasinoPlayer[], id: number): string {
  const found = players[id];
  if (!found) {
    return LIVE_GUEST_NAMES[id % LIVE_GUEST_NAMES.length] ?? `J${id + 1}`;
  }
  return shortenRawName(found.name, found.id);
}

export function getPlayerInitial(shortName: string): string {
  const clean = shortName.trim();
  if (clean.length === 0) {
    return 'J';
  }
  return clean.slice(0, 1).toUpperCase();
}

export function formatGameClock(ms: number): string {
  const clampedSeconds = Math.max(0, Math.floor(ms / 1000));
  const minutes = Math.floor(clampedSeconds / 60);
  const seconds = clampedSeconds % 60;
  return `${minutes}:${String(seconds).padStart(2, '0')}`;
}

export function formatChipDuration(ns: number): string {
  if (!Number.isFinite(ns) || ns < 0) {
    return '0.0 us';
  }
  if (ns < 1000) {
    return `${(ns / 1000).toFixed(1)} us`;
  }
  const us = ns / 1000;
  if (us < 1000) {
    return `${us.toFixed(1)} us`;
  }
  const ms = us / 1000;
  return `${ms.toFixed(1)} ms`;
}

export interface CenterPlaqueCopy {
  topLabel: string;
  caption: string;
  tone: 'neutral' | 'gold' | 'clean' | 'alert';
}

export function getCenterPlaqueCopy(
  frame: TimelineFrame,
  data: TraceApiResponse,
  totalFrames: number,
): CenterPlaqueCopy {
  const { trace, players, k } = data;
  const stepText = `PASO ${frame.index + 1} DE ${Math.max(1, totalFrames)}`;
  const defaultTop = `BUSCANDO BANDA DE ${k} TRAMPOSOS  |  ${stepText}`;

  switch (frame.kind) {
    case 'intro':
      return {
        topLabel: defaultTop,
        caption: 'Jugadores en sus asientos. Observando senas...',
        tone: 'neutral',
      };

    case 'kcore': {
      const prunedCount = trace.corePruned.length;
      if (prunedCount === 1) {
        return {
          topLabel: defaultTop,
          caption: 'Se retira 1 jugador sin suficientes contactos',
          tone: 'neutral',
        };
      }
      if (prunedCount > 1) {
        return {
          topLabel: defaultTop,
          caption: `Se retiran ${prunedCount} jugadores sin suficientes contactos`,
          tone: 'neutral',
        };
      }
      return {
        topLabel: defaultTop,
        caption: 'Nadie se retira: todos tienen varios contactos',
        tone: 'neutral',
      };
    }

    case 'triangles':
      return {
        topLabel: defaultTop,
        caption: 'Detectando quienes cruzan mas senas entre si...',
        tone: 'gold',
      };

    case 'coloring': {
      const rejected = trace.colorsUsed < k;
      return {
        topLabel: defaultTop,
        caption: rejected
          ? `Separados en ${trace.colorsUsed} colores de ficha: imposible hacer trampa`
          : 'Repartiendo fichas por grupo de sospecha...',
        tone: rejected ? 'clean' : 'gold',
      };
    }

    case 'greedy': {
      const chosenId = frame.greedyStep?.chosen ?? frame.highlightedIds[0] ?? 0;
      const chosenName = getShortPlayerName(players, chosenId);
      return {
        topLabel: defaultTop,
        caption: `Siguiendo las senas de ${chosenName}...`,
        tone: 'gold',
      };
    }

    case 'repair': {
      const evictedId = frame.evictedId ?? frame.repairStep?.evicted ?? 0;
      const insertedId = frame.insertedId ?? frame.repairStep?.inserted ?? 0;
      const evictedName = getShortPlayerName(players, evictedId);
      const insertedName = getShortPlayerName(players, insertedId);
      return {
        topLabel: defaultTop,
        caption: `Pista falsa: sale ${evictedName}, entra ${insertedName}`,
        tone: 'alert',
      };
    }

    case 'verdict': {
      if (trace.found) {
        const suspectNames = trace.clique.map((id) => getShortPlayerName(players, id));
        return {
          topLabel: `RONDA TERMINADA  |  ${k} COMPLICES EN LA MESA`,
          caption: `ATRAPADOS: ${suspectNames.join(' - ')}`,
          tone: 'gold',
        };
      }
      return {
        topLabel: `RONDA TERMINADA  |  ${stepText}`,
        caption: 'MESA LIMPIA - NADIE HACE TRAMPA',
        tone: 'clean',
      };
    }
  }
}
