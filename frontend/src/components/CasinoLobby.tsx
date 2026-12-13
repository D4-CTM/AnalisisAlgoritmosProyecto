import { useState } from 'react';

export type BackendConnectionStatus = 'checking' | 'online' | 'offline';
type PendingTableId = 'hipodromo' | 'banca';

interface CasinoLobbyProps {
  backendStatus: BackendConnectionStatus;
  onSelectVipTable: () => void;
  onRetryConnection: () => void;
}

function HipodromoTableArt() {
  return (
    <svg
      viewBox="0 0 280 176"
      className="w-full h-40 select-none"
      aria-hidden="true"
    >
      {/* Soft shadow */}
      <ellipse cx="140" cy="93" rx="122" ry="68" fill="#030c08" opacity="0.55" />

      {/* Outer mahogany frame */}
      <rect
        x="20"
        y="20"
        width="240"
        height="136"
        rx="68"
        fill="#4e2e18"
        stroke="#734627"
        strokeWidth="2.5"
      />

      {/* Outer turf */}
      <rect
        x="29"
        y="29"
        width="222"
        height="118"
        rx="59"
        fill="#14532d"
      />

      {/* Oval dirt track */}
      <rect
        x="40"
        y="38"
        width="200"
        height="100"
        rx="50"
        fill="#8f5b34"
        stroke="#d6c5a9"
        strokeWidth="1.4"
        strokeOpacity="0.65"
      />

      {/* Middle lane line */}
      <rect
        x="52"
        y="50"
        width="176"
        height="76"
        rx="38"
        fill="none"
        stroke="#faf6eb"
        strokeWidth="1"
        strokeDasharray="5 5"
        strokeOpacity="0.55"
      />

      {/* Inner green infield */}
      <rect
        x="65"
        y="62"
        width="150"
        height="52"
        rx="26"
        fill="#196e41"
        stroke="#faf6eb"
        strokeWidth="1.4"
        strokeOpacity="0.7"
      />

      {/* Decorative brass inlay in infield */}
      <polygon
        points="140,80 148,88 140,96 132,88"
        fill="none"
        stroke="#d4af37"
        strokeWidth="1.3"
        opacity="0.7"
      />

      {/* Finish line strips at bottom straight */}
      <line
        x1="140"
        y1="114"
        x2="140"
        y2="138"
        stroke="#faf6eb"
        strokeWidth="3"
      />
      <line
        x1="140"
        y1="114"
        x2="140"
        y2="138"
        stroke="#18181b"
        strokeWidth="3"
        strokeDasharray="3 3"
      />

      {/* Mini checkered finish flag on pole */}
      <g transform="translate(143, 102)">
        <line x1="0" y1="0" x2="0" y2="15" stroke="#d4af37" strokeWidth="1.6" />
        <rect x="0.8" y="0" width="12" height="8" fill="#faf6eb" stroke="#18181b" strokeWidth="0.6" />
        <rect x="0.8" y="0" width="3" height="4" fill="#18181b" />
        <rect x="6.8" y="0" width="3" height="4" fill="#18181b" />
        <rect x="3.8" y="4" width="3" height="4" fill="#18181b" />
        <rect x="9.8" y="4" width="3" height="4" fill="#18181b" />
      </g>

      {/* 3 racing jockey silk tokens rounding the track */}
      <g transform="translate(96, 46)">
        <circle cx="0" cy="0" r="5.5" fill="#ef4444" stroke="#faf6eb" strokeWidth="1.4" />
        <circle cx="0" cy="0" r="1.8" fill="#faf6eb" />
      </g>
      <g transform="translate(115, 55)">
        <circle cx="0" cy="0" r="5.5" fill="#eab308" stroke="#faf6eb" strokeWidth="1.4" />
        <circle cx="0" cy="0" r="1.8" fill="#1c1917" />
      </g>
      <g transform="translate(82, 57)">
        <circle cx="0" cy="0" r="5.5" fill="#3b82f6" stroke="#faf6eb" strokeWidth="1.4" />
        <circle cx="0" cy="0" r="1.8" fill="#faf6eb" />
      </g>
    </svg>
  );
}

function VipPokerTableArt() {
  const seatAngles = [-2.45, -1.9, -1.25, -0.7, 0.7, 1.25, 1.9, 2.45];

  return (
    <svg
      viewBox="0 0 320 196"
      className="w-full h-44 select-none"
      aria-hidden="true"
    >
      <defs>
        <radialGradient id="lobbyVipFelt" cx="50%" cy="48%" r="55%">
          <stop offset="0%" stopColor="#21834c" />
          <stop offset="70%" stopColor="#166038" />
          <stop offset="100%" stopColor="#10492a" />
        </radialGradient>
      </defs>

      {/* Floor drop shadow */}
      <ellipse cx="160" cy="105" rx="138" ry="76" fill="#020906" opacity="0.65" />

      {/* 8 subtle chairs tucked around the table */}
      {seatAngles.map((angle, idx) => {
        const x = 160 + 129 * Math.cos(angle);
        const y = 98 + 69 * Math.sin(angle);
        const deg = (angle * 180) / Math.PI + 90;
        return (
          <g key={idx} transform={`translate(${x}, ${y}) rotate(${deg})`}>
            <rect
              x="-11"
              y="-5"
              width="22"
              height="9"
              rx="4"
              fill="#3a2010"
              stroke="#6e4226"
              strokeWidth="1.2"
            />
          </g>
        );
      })}

      {/* Mahogany wood rail */}
      <ellipse
        cx="160"
        cy="98"
        rx="126"
        ry="67"
        fill="#4e2e18"
        stroke="#734627"
        strokeWidth="2.5"
      />

      {/* Brass studs on wood rail */}
      {[0, 45, 90, 135, 180, 225, 270, 315].map((deg) => {
        const rad = (deg * Math.PI) / 180;
        const sx = 160 + 119 * Math.cos(rad);
        const sy = 98 + 60 * Math.sin(rad);
        return <circle key={deg} cx={sx} cy={sy} r="1.9" fill="#d4af37" />;
      })}

      {/* Dark leather padded rim */}
      <ellipse cx="160" cy="98" rx="113" ry="54" fill="#1b1410" />

      {/* Lush green baize felt */}
      <ellipse cx="160" cy="98" rx="108" ry="49" fill="url(#lobbyVipFelt)" />

      {/* Gold betting line */}
      <ellipse
        cx="160"
        cy="98"
        rx="86"
        ry="34"
        fill="none"
        stroke="#d4af37"
        strokeWidth="1.1"
        strokeOpacity="0.45"
      />

      {/* Top dealer chip tray */}
      <g transform="translate(142, 47)">
        <rect
          x="0"
          y="0"
          width="36"
          height="10"
          rx="2.5"
          fill="#26170e"
          stroke="#c9a227"
          strokeWidth="0.9"
        />
        <rect x="4" y="2" width="6" height="6" rx="1" fill="#ef4444" />
        <rect x="12" y="2" width="6" height="6" rx="1" fill="#3b82f6" />
        <rect x="20" y="2" width="6" height="6" rx="1" fill="#eab308" />
        <rect x="28" y="2" width="5" height="6" rx="1" fill="#10b981" />
      </g>

      {/* 5 fanned ivory playing cards in center */}
      {[
        { dx: -30, dy: 4, rot: -18, suit: 'diamond', color: '#dc2626' },
        { dx: -15, dy: 1, rot: -9, suit: 'spade', color: '#18181b' },
        { dx: 0, dy: 0, rot: 0, suit: 'diamond', color: '#d97706' },
        { dx: 15, dy: 1, rot: 9, suit: 'spade', color: '#18181b' },
        { dx: 30, dy: 4, rot: 18, suit: 'diamond', color: '#dc2626' },
      ].map((card, idx) => (
        <g
          key={idx}
          transform={`translate(${154 + card.dx}, ${98 + card.dy}) rotate(${card.rot})`}
        >
          <rect
            x="-9"
            y="-13"
            width="18"
            height="26"
            rx="2.6"
            fill="#faf6eb"
            stroke="#c9a227"
            strokeWidth="0.9"
          />
          {card.suit === 'diamond' ? (
            <polygon
              points="0,-5 3.8,0 0,5 -3.8,0"
              fill={card.color}
            />
          ) : (
            <path
              d="M 0 -5 C -4.2 -1.2 -4.8 2.4 -2 2.8 C -0.9 3 -0.4 2.2 0 1.5 C 0.4 2.2 0.9 3 2 2.8 C 4.8 2.4 4.2 -1.2 0 -5 Z M -1.6 4.6 L 1.6 4.6 L 0.6 2 L -0.6 2 Z"
              fill={card.color}
            />
          )}
        </g>
      ))}

      {/* Gold & red poker chip stacks beside the cards */}
      <g transform="translate(212, 104)">
        <circle cx="0" cy="3" r="7" fill="#b45309" />
        <circle cx="0" cy="0" r="7" fill="#facc15" stroke="#fffbeb" strokeWidth="1.4" strokeDasharray="2.5 2.5" />
      </g>
      <g transform="translate(103, 105)">
        <circle cx="0" cy="2.5" r="6.5" fill="#991b1b" />
        <circle cx="0" cy="0" r="6.5" fill="#ef4444" stroke="#faf6eb" strokeWidth="1.3" strokeDasharray="2.4 2.4" />
      </g>
    </svg>
  );
}

function BancaTableArt() {
  const pocketCount = 12;

  return (
    <svg
      viewBox="0 0 280 176"
      className="w-full h-40 select-none"
      aria-hidden="true"
    >
      {/* Floor shadow */}
      <rect x="20" y="25" width="240" height="134" rx="28" fill="#030c08" opacity="0.55" />

      {/* Mahogany betting table rim */}
      <rect
        x="20"
        y="20"
        width="240"
        height="134"
        rx="26"
        fill="#4e2e18"
        stroke="#734627"
        strokeWidth="2.5"
      />

      {/* Inner baize felt */}
      <rect
        x="30"
        y="30"
        width="220"
        height="114"
        rx="18"
        fill="#155e37"
        stroke="#1b1410"
        strokeWidth="2"
      />

      {/* Roulette wheel on left */}
      <g transform="translate(86, 87)">
        <circle cx="0" cy="0" r="37" fill="#4a2c18" stroke="#c9a227" strokeWidth="1.6" />
        <circle cx="0" cy="0" r="29" fill="#18181b" stroke="#d4af37" strokeWidth="1" />
        {Array.from({ length: pocketCount }).map((_, idx) => {
          const a1 = (idx * 2 * Math.PI) / pocketCount;
          const a2 = ((idx + 1) * 2 * Math.PI) / pocketCount;
          const r = 27;
          const x1 = r * Math.cos(a1);
          const y1 = r * Math.sin(a1);
          const x2 = r * Math.cos(a2);
          const y2 = r * Math.sin(a2);
          const fill = idx === 0 ? '#16a34a' : idx % 2 === 0 ? '#dc2626' : '#18181b';
          return (
            <polygon
              key={idx}
              points={`0,0 ${x1},${y1} ${x2},${y2}`}
              fill={fill}
            />
          );
        })}
        <circle cx="0" cy="0" r="14" fill="#166534" stroke="#d4af37" strokeWidth="1.3" />
        <line x1="-8" y1="0" x2="8" y2="0" stroke="#d4af37" strokeWidth="1.5" />
        <line x1="0" y1="-8" x2="0" y2="8" stroke="#d4af37" strokeWidth="1.5" />
        <circle cx="0" cy="0" r="3.2" fill="#facc15" />
      </g>

      {/* Gold betting grid on right */}
      <g transform="translate(136, 52)">
        <rect
          x="0"
          y="0"
          width="94"
          height="70"
          rx="4"
          fill="#134e2e"
          stroke="#d4af37"
          strokeWidth="1.2"
          strokeOpacity="0.65"
        />
        <line x1="31" y1="0" x2="31" y2="70" stroke="#d4af37" strokeWidth="0.9" strokeOpacity="0.5" />
        <line x1="62" y1="0" x2="62" y2="70" stroke="#d4af37" strokeWidth="0.9" strokeOpacity="0.5" />
        <line x1="0" y1="23" x2="94" y2="23" stroke="#d4af37" strokeWidth="0.9" strokeOpacity="0.5" />
        <line x1="0" y1="47" x2="94" y2="47" stroke="#d4af37" strokeWidth="0.9" strokeOpacity="0.5" />

        {/* Betting chips placed on pairs */}
        <circle cx="31" cy="23" r="6" fill="#eab308" stroke="#faf6eb" strokeWidth="1.2" strokeDasharray="2 2" />
        <circle cx="62" cy="47" r="6" fill="#3b82f6" stroke="#faf6eb" strokeWidth="1.2" strokeDasharray="2 2" />

        {/* Pair betting ivory tickets */}
        <g transform="translate(76, 14) rotate(10)">
          <rect x="-8" y="-5" width="16" height="10" rx="1.5" fill="#faf6eb" stroke="#c9a227" strokeWidth="0.8" />
          <line x1="-5" y1="-1.5" x2="5" y2="-1.5" stroke="#78350f" strokeWidth="1" />
          <line x1="-5" y1="1.8" x2="2" y2="1.8" stroke="#78350f" strokeWidth="1" />
        </g>
      </g>
    </svg>
  );
}

export function CasinoLobby({
  backendStatus,
  onSelectVipTable,
  onRetryConnection,
}: CasinoLobbyProps) {
  const [activeNotice, setActiveNotice] = useState<PendingTableId | null>(null);

  const handleToggleNotice = (tableId: PendingTableId) => {
    setActiveNotice((prev) => (prev === tableId ? null : tableId));
  };

  return (
    <main className="min-h-screen casino-room-bg flex flex-col items-center justify-center px-5 py-10">
      <div className="w-full max-w-6xl animate-lobby-in flex flex-col items-center">
        {/* Minimal Warm Brass & Ivory Header */}
        <header className="text-center mb-10">
          <div className="flex items-center justify-center gap-3 mb-2">
            <span className="h-px w-10 bg-gradient-to-r from-transparent to-[#c9a227]/70" />
            <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true">
              <polygon
                points="8,1 14,8 8,15 2,8"
                fill="#d4af37"
                stroke="#fffbeb"
                strokeWidth="0.8"
              />
            </svg>
            <span className="h-px w-10 bg-gradient-to-l from-transparent to-[#c9a227]/70" />
          </div>

          <h1 className="text-3xl sm:text-4xl font-semibold tracking-[0.22em] text-[#f5efe0]">
            CASINO ROYAL
          </h1>
          <p className="mt-2 text-sm tracking-[0.14em] uppercase text-[#d4af37]/85">
            Selecciona una mesa
          </p>

          {backendStatus === 'offline' && (
            <div className="mt-4 inline-flex flex-wrap items-center justify-center gap-3 rounded-full border border-[#d4af37]/45 bg-[#1a120b]/90 px-4 py-1.5 text-xs text-[#fde68a] shadow-lg">
              <span>
                Enciende el servidor del casino: cd backend &amp;&amp; make run web
              </span>
              <button
                type="button"
                onClick={onRetryConnection}
                className="rounded-full bg-[#d4af37] px-3 py-0.5 text-xs font-semibold text-[#1c140d] hover:bg-[#eab308] transition-colors cursor-pointer"
              >
                Reintentar
              </button>
            </div>
          )}
        </header>

        {/* 3 Casino Tables Side-by-Side */}
        <section
          aria-label="Mesas del casino"
          className="w-full grid grid-cols-1 lg:grid-cols-3 gap-6 lg:gap-7 items-center"
        >
          {/* Mesa 1: Hipodromo */}
          <div className="flex flex-col">
            <button
              type="button"
              onClick={() => handleToggleNotice('hipodromo')}
              className="group relative w-full text-left rounded-3xl border border-[#c9a227]/25 bg-[#0b2419]/85 p-6 shadow-xl transition-all duration-300 hover:-translate-y-1 hover:border-[#c9a227]/55 hover:bg-[#0e2c1f] cursor-pointer"
            >
              <div className="flex items-center justify-between text-[11px] uppercase tracking-[0.15em] text-[#d4af37]/75 mb-2">
                <span>Mesa 1</span>
                <span>Pista de Cesped</span>
              </div>

              <HipodromoTableArt />

              <div className="mt-3 text-center">
                <h2 className="text-xl font-semibold text-[#f5efe0] tracking-wide">
                  Hipodromo
                </h2>
                <p className="mt-0.5 text-sm text-[#f5efe0]/70">
                  Carrera de Caballos
                </p>
              </div>
            </button>

            {activeNotice === 'hipodromo' && (
              <div
                role="status"
                className="mt-3 animate-banner-pop flex items-center justify-between gap-2 rounded-2xl border border-[#c9a227]/40 bg-[#122d20] px-4 py-2.5 text-xs text-[#fef3c7] shadow-md"
              >
                <span>Mesa en preparacion por el equipo - proximamente</span>
                <button
                  type="button"
                  onClick={() => setActiveNotice(null)}
                  className="shrink-0 rounded-full border border-[#c9a227]/40 px-2.5 py-0.5 text-[11px] text-[#fde68a] hover:bg-[#c9a227]/20 cursor-pointer"
                >
                  Cerrar
                </button>
              </div>
            )}
          </div>

          {/* Mesa 2: Salon VIP (Featured Center Card) */}
          <div className="flex flex-col lg:scale-105 z-10">
            <div
              onClick={onSelectVipTable}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  onSelectVipTable();
                }
              }}
              role="button"
              tabIndex={0}
              className="group relative w-full rounded-3xl border-2 border-[#d4af37]/65 bg-gradient-to-b from-[#103524] to-[#0a2317] p-7 shadow-[0_20px_50px_rgba(0,0,0,0.55)] transition-all duration-300 hover:-translate-y-1.5 hover:border-[#facc15] hover:shadow-[0_24px_60px_rgba(212,175,55,0.18)] cursor-pointer"
            >
              <div className="flex items-center justify-between text-[11px] uppercase tracking-[0.16em] text-[#facc15] mb-2">
                <span>Mesa 2</span>
                <span>Poker de Salon</span>
              </div>

              <div className="transition-transform duration-300 group-hover:scale-[1.03]">
                <VipPokerTableArt />
              </div>

              <div className="mt-3 text-center">
                <h2 className="text-2xl font-semibold text-[#fffbeb] tracking-wide">
                  Salon VIP
                </h2>
                <p className="mt-0.5 text-sm text-[#fde68a]/85">
                  Cazador de Tramposos
                </p>

                <div className="mt-5">
                  <span className="inline-flex items-center justify-center gap-2 rounded-full bg-gradient-to-b from-[#e5c148] to-[#c9a227] px-6 py-2.5 text-xs font-bold tracking-[0.16em] text-[#1a1209] shadow-md transition-all duration-200 group-hover:from-[#fde047] group-hover:to-[#d4af37] group-hover:shadow-lg">
                    ENTRAR A LA MESA
                  </span>
                </div>
              </div>
            </div>
          </div>

          {/* Mesa 3: Banca Cruzada */}
          <div className="flex flex-col">
            <button
              type="button"
              onClick={() => handleToggleNotice('banca')}
              className="group relative w-full text-left rounded-3xl border border-[#c9a227]/25 bg-[#0b2419]/85 p-6 shadow-xl transition-all duration-300 hover:-translate-y-1 hover:border-[#c9a227]/55 hover:bg-[#0e2c1f] cursor-pointer"
            >
              <div className="flex items-center justify-between text-[11px] uppercase tracking-[0.15em] text-[#d4af37]/75 mb-2">
                <span>Mesa 3</span>
                <span>Ruleta y Fichas</span>
              </div>

              <BancaTableArt />

              <div className="mt-3 text-center">
                <h2 className="text-xl font-semibold text-[#f5efe0] tracking-wide">
                  Banca Cruzada
                </h2>
                <p className="mt-0.5 text-sm text-[#f5efe0]/70">
                  Apuestas en Pareja
                </p>
              </div>
            </button>

            {activeNotice === 'banca' && (
              <div
                role="status"
                className="mt-3 animate-banner-pop flex items-center justify-between gap-2 rounded-2xl border border-[#c9a227]/40 bg-[#122d20] px-4 py-2.5 text-xs text-[#fef3c7] shadow-md"
              >
                <span>Mesa en preparacion por el equipo - proximamente</span>
                <button
                  type="button"
                  onClick={() => setActiveNotice(null)}
                  className="shrink-0 rounded-full border border-[#c9a227]/40 px-2.5 py-0.5 text-[11px] text-[#fde68a] hover:bg-[#c9a227]/20 cursor-pointer"
                >
                  Cerrar
                </button>
              </div>
            )}
          </div>
        </section>
      </div>
    </main>
  );
}
