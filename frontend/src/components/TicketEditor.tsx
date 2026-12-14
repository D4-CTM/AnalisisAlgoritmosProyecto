import type { BetOrder } from '../types/pairBetting';
import { DOLLARS_PER_UNIT, horseOf } from '../utils/pairBetting';

// Most units one ticket may buy, the same cap the backend's generators use (MAX_QUANTITY).
export const MAX_TICKET_UNITS = 10;

// Most tickets an edited market may hold, so the exact house (2^tickets subsets) still answers at once.
export const MAX_TICKETS = 20;

interface TicketEditorProps {
  horses: number;
  orders: BetOrder[];
  onChange: (orders: BetOrder[]) => void;
}

// Clamps `value` to an integer in [`lo`, `hi`]; NaN gives `lo`.
export function clampInt(value: number, lo: number, hi: number): number {
  if (Number.isNaN(value)) {
    return lo;
  }
  return Math.min(hi, Math.max(lo, Math.round(value)));
}

const FIELD_CLS =
  'rounded-md border border-[#c9a227]/30 bg-[#0b2419] px-1 py-0.5 text-xs text-[#f5efe0] tabular-nums focus:border-[#d4af37] focus:outline-none';

// Editable list of the market's tickets: who finishes first, price per unit in dollars and units bought.
export function TicketEditor({ horses, orders, onChange }: TicketEditorProps) {
  const update = (i: number, patch: Partial<BetOrder>) => {
    onChange(orders.map((o, j) => (j === i ? { ...o, ...patch } : o)));
  };

  const horseOptions = Array.from({ length: horses }, (_, h) => (
    <option key={h} value={h}>
      {h + 1} {horseOf(h).name}
    </option>
  ));

  return (
    <>
      <ul className="flex-1 min-h-0 overflow-y-auto flex flex-col gap-1.5 pr-1 [scrollbar-width:thin] [scrollbar-color:#c9a22766_transparent]">
        {orders.map((order, i) => (
          <li
            key={i}
            className={`flex items-center gap-1.5 rounded-xl border px-2 py-1.5 text-xs ${
              order.first === order.second ? 'border-[#f87171]/60 bg-[#3b1414]' : 'border-[#c9a227]/35 bg-[#103322]'
            }`}
          >
            <span className="w-4 text-right tabular-nums text-[#f5efe0]/45">{i + 1}</span>
            <select
              aria-label={`Boleto ${i + 1}: caballo que llega primero`}
              value={order.first}
              onChange={(e) => update(i, { first: Number(e.target.value) })}
              className={`${FIELD_CLS} w-[88px]`}
            >
              {horseOptions}
            </select>
            <span className="text-[#f5efe0]/55">&gt;</span>
            <select
              aria-label={`Boleto ${i + 1}: caballo que llega despues`}
              value={order.second}
              onChange={(e) => update(i, { second: Number(e.target.value) })}
              className={`${FIELD_CLS} w-[88px]`}
            >
              {horseOptions}
            </select>
            <span className="text-[#f5efe0]/55">$</span>
            <input
              type="number"
              aria-label={`Boleto ${i + 1}: precio por unidad en dolares`}
              title="Precio por unidad (paga $100 si gana)"
              min={0}
              max={DOLLARS_PER_UNIT}
              value={Math.round(order.price * DOLLARS_PER_UNIT)}
              onChange={(e) =>
                update(i, { price: clampInt(e.target.valueAsNumber, 0, DOLLARS_PER_UNIT) / DOLLARS_PER_UNIT })
              }
              className={`${FIELD_CLS} w-12`}
            />
            <span className="text-[#f5efe0]/55">x</span>
            <input
              type="number"
              aria-label={`Boleto ${i + 1}: unidades`}
              min={1}
              max={MAX_TICKET_UNITS}
              value={order.quantity}
              onChange={(e) => update(i, { quantity: clampInt(e.target.valueAsNumber, 1, MAX_TICKET_UNITS) })}
              className={`${FIELD_CLS} w-10`}
            />
            <button
              type="button"
              aria-label={`Quitar boleto ${i + 1}`}
              onClick={() => onChange(orders.filter((_, j) => j !== i))}
              className="ml-auto rounded-full px-1.5 text-sm leading-none text-[#fca5a5] hover:bg-[#7f1d1d]/50 cursor-pointer"
            >
              ×
            </button>
          </li>
        ))}
      </ul>

      <button
        type="button"
        disabled={orders.length >= MAX_TICKETS}
        onClick={() => onChange([...orders, { first: 0, second: 1, price: 0.5, quantity: 1 }])}
        className="rounded-full border border-dashed border-[#c9a227]/50 py-1 text-xs font-semibold text-[#fde68a] hover:bg-[#14452c] disabled:opacity-50 cursor-pointer disabled:cursor-default"
      >
        + Agregar boleto ({orders.length}/{MAX_TICKETS})
      </button>
    </>
  );
}
