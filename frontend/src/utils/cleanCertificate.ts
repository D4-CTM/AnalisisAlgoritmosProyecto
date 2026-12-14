import type { BankGraph } from '../types/hamiltonian';

// A simple, checkable reason why a bank has no laundering ring (Hamiltonian cycle).
export type CleanCertificate =
  // Removing `cut` splits the bank into `groups`: a ring would have to pass through `cut` twice.
  | { kind: 'cut'; cut: number; groups: number[][] }
  // Every account in `forced` has only 2 transfers, one of them to `hub`: a ring must use all of them, so `hub` would
  // take 3 or more ring transfers instead of exactly 2.
  | { kind: 'forced'; hub: number; forced: number[] };

function neighborLists(graph: BankGraph): number[][] {
  const adj: number[][] = Array.from({ length: graph.verts }, () => []);
  for (const [a, b] of graph.edges) {
    adj[a].push(b);
    adj[b].push(a);
  }
  return adj;
}

// Connected groups left once `removed` is taken out of the bank.
function groupsWithout(adj: number[][], removed: number): number[][] {
  const seen = new Array<boolean>(adj.length).fill(false);
  seen[removed] = true;
  const groups: number[][] = [];
  for (let start = 0; start < adj.length; start++) {
    if (seen[start]) {
      continue;
    }
    seen[start] = true;
    const group = [start];
    for (let i = 0; i < group.length; i++) {
      for (const u of adj[group[i]]) {
        if (!seen[u]) {
          seen[u] = true;
          group.push(u);
        }
      }
    }
    groups.push(group);
  }
  return groups;
}

// Looks for a certificate that `graph` has no Hamiltonian cycle: a cut vertex first (the one whose smallest group is
// largest, so the split is easiest to see), then a vertex with 3 or more degree-2 neighbours. Returns null when
// neither holds; the bank may still be clean, but the proof is the search itself.
//
// Function created by claude
export function findCleanCertificate(graph: BankGraph): CleanCertificate | null {
  const adj = neighborLists(graph);

  let best: CleanCertificate | null = null;
  let bestSmallest = 0;
  for (let v = 0; v < graph.verts; v++) {
    const groups = groupsWithout(adj, v);
    if (groups.length < 2) {
      continue;
    }
    const smallest = Math.min(...groups.map((g) => g.length));
    if (smallest > bestSmallest) {
      best = { kind: 'cut', cut: v, groups };
      bestSmallest = smallest;
    }
  }
  if (best) {
    return best;
  }

  for (let v = 0; v < graph.verts; v++) {
    const forced = adj[v].filter((u) => adj[u].length === 2);
    if (forced.length >= 3) {
      return { kind: 'forced', hub: v, forced };
    }
  }

  return null;
}
