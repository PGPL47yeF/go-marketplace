// Собственные мемные иллюстрации (inline SVG): никаких внешних файлов и чужих картинок.
import type { ReactNode } from 'react';

const INK = '#2b2b2b';
const FUR = '#f4b860';
const FUR_DARK = '#d9963a';
const PINK = '#f59ab0';

/** Кошачья голова — общая деталь для нескольких мемов. */
function CatHead({ x, y, mood = 'meh' }: { x: number; y: number; mood?: 'meh' | 'smug' | 'shock' | 'sleepy' }) {
  return (
    <g transform={`translate(${x} ${y})`}>
      <path d="M-38 -18 L-30 -52 L-10 -30 Z" fill={FUR} stroke={INK} strokeWidth="3" strokeLinejoin="round" />
      <path d="M38 -18 L30 -52 L10 -30 Z" fill={FUR} stroke={INK} strokeWidth="3" strokeLinejoin="round" />
      <path d="M-30 -40 L-26 -30 L-18 -32 Z" fill={PINK} />
      <path d="M30 -40 L26 -30 L18 -32 Z" fill={PINK} />
      <ellipse cx="0" cy="0" rx="44" ry="36" fill={FUR} stroke={INK} strokeWidth="3" />
      <path d="M-12 -34 Q-8 -24 -12 -16 M0 -36 L0 -20 M12 -34 Q8 -24 12 -16" stroke={FUR_DARK} strokeWidth="3" fill="none" strokeLinecap="round" />
      {mood === 'meh' && (
        <>
          <path d="M-24 -2 h14" stroke={INK} strokeWidth="4" strokeLinecap="round" />
          <path d="M10 -2 h14" stroke={INK} strokeWidth="4" strokeLinecap="round" />
          <circle cx="-17" cy="3" r="3.5" fill={INK} />
          <circle cx="17" cy="3" r="3.5" fill={INK} />
        </>
      )}
      {mood === 'smug' && (
        <>
          <path d="M-26 0 q8 -6 16 0" stroke={INK} strokeWidth="4" fill="none" strokeLinecap="round" />
          <path d="M10 0 q8 -6 16 0" stroke={INK} strokeWidth="4" fill="none" strokeLinecap="round" />
        </>
      )}
      {mood === 'shock' && (
        <>
          <circle cx="-17" cy="-2" r="9" fill="#fff" stroke={INK} strokeWidth="3" />
          <circle cx="17" cy="-2" r="9" fill="#fff" stroke={INK} strokeWidth="3" />
          <circle cx="-17" cy="-1" r="3" fill={INK} />
          <circle cx="17" cy="-1" r="3" fill={INK} />
        </>
      )}
      {mood === 'sleepy' && (
        <>
          <path d="M-26 0 q8 6 16 0" stroke={INK} strokeWidth="4" fill="none" strokeLinecap="round" />
          <path d="M10 0 q8 6 16 0" stroke={INK} strokeWidth="4" fill="none" strokeLinecap="round" />
        </>
      )}
      <path d="M-4 10 L4 10 L0 15 Z" fill={PINK} stroke={INK} strokeWidth="2" strokeLinejoin="round" />
      {mood === 'shock' ? (
        <ellipse cx="0" cy="24" rx="6" ry="8" fill={INK} />
      ) : mood === 'smug' ? (
        <path d="M-10 19 q10 8 20 -2" stroke={INK} strokeWidth="3" fill="none" strokeLinecap="round" />
      ) : (
        <path d="M-8 20 q4 4 8 0 q4 4 8 0" stroke={INK} strokeWidth="3" fill="none" strokeLinecap="round" />
      )}
      <path d="M-20 14 L-52 8 M-20 18 L-52 20 M20 14 L52 8 M20 18 L52 20" stroke={INK} strokeWidth="2" strokeLinecap="round" />
    </g>
  );
}

/** «Ничего не нашлось» — кот разводит лапами. */
export function ShrugCat() {
  return (
    <svg viewBox="0 0 240 190" className="meme-svg" role="img" aria-label="Кот разводит лапами">
      <ellipse cx="120" cy="176" rx="70" ry="8" fill="#000" opacity="0.06" />
      <path d="M78 170 Q72 112 120 108 Q168 112 162 170 Z" fill={FUR} stroke={INK} strokeWidth="3" />
      <path d="M84 126 Q52 118 40 92" stroke={INK} strokeWidth="3" fill="none" strokeLinecap="round" />
      <path d="M156 126 Q188 118 200 92" stroke={INK} strokeWidth="3" fill="none" strokeLinecap="round" />
      <circle cx="38" cy="88" r="9" fill={FUR} stroke={INK} strokeWidth="3" />
      <circle cx="202" cy="88" r="9" fill={FUR} stroke={INK} strokeWidth="3" />
      <ellipse cx="120" cy="150" rx="22" ry="16" fill="#fbe1b6" />
      <CatHead x={120} y={78} mood="meh" />
      <text x="22" y="62" fontSize="22" fill={INK} fontWeight="700">¯\_</text>
      <text x="186" y="62" fontSize="22" fill={INK} fontWeight="700">_/¯</text>
    </svg>
  );
}

/** «Мои товары» пусты — в коробке только кот. */
export function BoxCat() {
  return (
    <svg viewBox="0 0 240 190" className="meme-svg" role="img" aria-label="Кот в пустой коробке">
      <ellipse cx="120" cy="178" rx="84" ry="8" fill="#000" opacity="0.06" />
      <CatHead x={120} y={92} mood="smug" />
      <path d="M48 112 L192 112 L184 172 L56 172 Z" fill="#d6a86a" stroke={INK} strokeWidth="3" strokeLinejoin="round" />
      <path d="M48 112 L24 92 L76 98 Z" fill="#e8bf85" stroke={INK} strokeWidth="3" strokeLinejoin="round" />
      <path d="M192 112 L216 92 L164 98 Z" fill="#e8bf85" stroke={INK} strokeWidth="3" strokeLinejoin="round" />
      <rect x="92" y="130" width="56" height="22" rx="4" fill="#fff" stroke={INK} strokeWidth="2" />
      <text x="120" y="146" fontSize="12" textAnchor="middle" fill={INK} fontWeight="700">НЕ ПРОДАЁТСЯ</text>
    </svg>
  );
}

/** Пустое избранное — сердечко с пластырем. */
export function LonelyHeart() {
  return (
    <svg viewBox="0 0 240 190" className="meme-svg" role="img" aria-label="Одинокое сердечко">
      <ellipse cx="120" cy="176" rx="60" ry="7" fill="#000" opacity="0.06" />
      <path
        d="M120 160 C60 120 40 92 52 66 C64 40 100 40 120 66 C140 40 176 40 188 66 C200 92 180 120 120 160 Z"
        fill="#f7a8b8"
        stroke={INK}
        strokeWidth="3"
        strokeLinejoin="round"
      />
      <g transform="rotate(-30 150 76)">
        <rect x="128" y="68" width="46" height="16" rx="8" fill="#f9e2b8" stroke={INK} strokeWidth="2" />
        <circle cx="146" cy="76" r="1.5" fill={INK} />
        <circle cx="156" cy="76" r="1.5" fill={INK} />
      </g>
      <circle cx="98" cy="96" r="4" fill={INK} />
      <circle cx="138" cy="96" r="4" fill={INK} />
      <path d="M108 118 q10 -8 20 0" stroke={INK} strokeWidth="3" fill="none" strokeLinecap="round" />
      <path d="M92 104 q-2 10 2 14" stroke="#6bb6f0" strokeWidth="4" fill="none" strokeLinecap="round" />
    </svg>
  );
}

/** 404 — призрак со стаканом, которого «тут нет». */
export function Ghost404() {
  return (
    <svg viewBox="0 0 260 200" className="meme-svg meme-float" role="img" aria-label="Растерянный призрак">
      <ellipse cx="130" cy="188" rx="56" ry="7" fill="#000" opacity="0.07" />
      <path
        d="M80 170 L80 90 Q80 36 130 36 Q180 36 180 90 L180 170 L166 158 L152 170 L138 158 L124 170 L110 158 L96 170 Z"
        fill="#fff"
        stroke={INK}
        strokeWidth="3"
        strokeLinejoin="round"
      />
      <ellipse cx="112" cy="88" rx="7" ry="10" fill={INK} />
      <ellipse cx="148" cy="88" rx="7" ry="10" fill={INK} />
      <ellipse cx="130" cy="118" rx="8" ry="10" fill={INK} />
      <ellipse cx="100" cy="106" rx="8" ry="4" fill={PINK} opacity="0.7" />
      <ellipse cx="160" cy="106" rx="8" ry="4" fill={PINK} opacity="0.7" />
      <text x="40" y="62" fontSize="30" fontWeight="800" fill="#2f855a">4</text>
      <text x="200" y="62" fontSize="30" fontWeight="800" fill="#2f855a">4</text>
      <text x="206" y="120" fontSize="26" fill={INK}>?</text>
      <text x="36" y="132" fontSize="20" fill={INK}>?</text>
    </svg>
  );
}

/** Вход — кот-охранник: «без пароля не пущу». */
export function GuardCat() {
  return (
    <svg viewBox="0 0 240 170" className="meme-svg" role="img" aria-label="Кот-охранник">
      <ellipse cx="120" cy="160" rx="70" ry="7" fill="#000" opacity="0.06" />
      <path d="M76 156 Q72 104 120 100 Q168 104 164 156 Z" fill={FUR} stroke={INK} strokeWidth="3" />
      <path d="M104 104 L120 126 L136 104" fill="none" stroke={INK} strokeWidth="3" strokeLinejoin="round" />
      <rect x="110" y="122" width="20" height="10" rx="2" fill="#2f855a" />
      <text x="120" y="130" fontSize="7" textAnchor="middle" fill="#fff" fontWeight="700">SECURITY</text>
      <CatHead x={120} y={70} mood="meh" />
      <g transform="translate(120 40)">
        <rect x="-32" y="-34" width="64" height="12" rx="3" fill={INK} />
        <rect x="-20" y="-44" width="40" height="14" rx="4" fill={INK} />
      </g>
      <rect x="92" y="62" width="24" height="12" rx="4" fill={INK} />
      <rect x="124" y="62" width="24" height="12" rx="4" fill={INK} />
      <path d="M116 68 h8" stroke={INK} strokeWidth="3" />
    </svg>
  );
}

/** Маскот главной страницы — пакет в тёмных очках. */
export function SwagBag() {
  return (
    <svg viewBox="0 0 200 200" className="meme-svg meme-float" role="img" aria-label="Пакет в тёмных очках">
      <ellipse cx="100" cy="190" rx="52" ry="7" fill="#000" opacity="0.07" />
      <path d="M72 62 Q72 26 100 26 Q128 26 128 62" fill="none" stroke={INK} strokeWidth="5" strokeLinecap="round" />
      <path d="M44 60 L156 60 L166 180 L34 180 Z" fill="#7fc79a" stroke={INK} strokeWidth="3" strokeLinejoin="round" />
      <path d="M58 96 L94 96 L90 114 Q76 120 62 114 Z" fill={INK} />
      <path d="M106 96 L142 96 L138 114 Q124 120 110 114 Z" fill={INK} />
      <path d="M94 100 h12" stroke={INK} strokeWidth="4" />
      <path d="M64 101 l10 0" stroke="#fff" strokeWidth="3" strokeLinecap="round" opacity="0.7" />
      <path d="M112 101 l10 0" stroke="#fff" strokeWidth="3" strokeLinecap="round" opacity="0.7" />
      <path d="M78 138 Q100 156 124 136" stroke={INK} strokeWidth="4" fill="none" strokeLinecap="round" />
      <path d="M40 120 Q18 110 20 86" stroke={INK} strokeWidth="4" fill="none" strokeLinecap="round" />
      <path d="M160 120 Q182 110 182 90" stroke={INK} strokeWidth="4" fill="none" strokeLinecap="round" />
      <text x="8" y="80" fontSize="20">💸</text>
      <text x="170" y="84" fontSize="20">✨</text>
    </svg>
  );
}

/* ---------- Мемные иконки товаров по категориям (если у товара нет фото) ---------- */

const S = { stroke: INK, strokeWidth: 3, strokeLinejoin: 'round' as const, strokeLinecap: 'round' as const };

function DeadPhone() {
  return (
    <g>
      <rect x="54" y="14" width="52" height="92" rx="9" fill="#3a3f4b" {...S} />
      <rect x="60" y="24" width="40" height="70" rx="3" fill="#cfe3f5" />
      <path d="M64 30 L78 52 L70 60 L90 88" stroke="#fff" strokeWidth="2" fill="none" />
      <path d="M68 50 q4 -4 8 0 M84 50 q4 -4 8 0" stroke={INK} strokeWidth="2.5" fill="none" strokeLinecap="round" />
      <path d="M70 74 q10 -8 20 0" stroke={INK} strokeWidth="2.5" fill="none" strokeLinecap="round" />
      <rect x="112" y="30" width="26" height="12" rx="2" fill="#fff" {...S} strokeWidth={2} />
      <rect x="114" y="32" width="3" height="8" fill="#e53e3e" />
      <text x="125" y="58" fontSize="11" textAnchor="middle" fontWeight="800" fill="#e53e3e">1%</text>
      <path d="M108 22 q4 7 0 9 q-4 -2 0 -9 Z" fill="#6bb6f0" />
    </g>
  );
}

function LonelySock() {
  return (
    <g>
      <path d="M64 12 L100 12 L100 70 Q100 82 112 86 L124 90 Q136 96 130 106 Q124 114 108 108 L76 96 Q62 90 64 74 Z" fill="#f6ad55" {...S} />
      <path d="M64 24 h36 M64 34 h36" stroke="#fff" strokeWidth="5" />
      <circle cx="74" cy="56" r="8" fill="#fff" {...S} strokeWidth={2} />
      <circle cx="92" cy="58" r="10" fill="#fff" {...S} strokeWidth={2} />
      <circle cx="76" cy="58" r="3" fill={INK} />
      <circle cx="90" cy="62" r="4" fill={INK} />
      <path d="M78 76 q6 -4 12 0" stroke={INK} strokeWidth="2.5" fill="none" strokeLinecap="round" />
      <text x="20" y="40" fontSize="11" fill={INK} fontWeight="700">где</text>
      <text x="16" y="54" fontSize="11" fill={INK} fontWeight="700">второй?</text>
    </g>
  );
}

function DramaPlant() {
  return (
    <g>
      <path d="M58 76 L102 76 L96 110 L64 110 Z" fill="#c97b4a" {...S} />
      <rect x="54" y="68" width="52" height="12" rx="3" fill="#d98c5a" {...S} />
      <path d="M80 68 Q78 40 70 30 Q60 22 50 34" fill="none" stroke="#48a868" strokeWidth="4" strokeLinecap="round" />
      <path d="M50 34 Q40 40 44 52 Q56 46 50 34 Z" fill="#7fc79a" {...S} strokeWidth={2} />
      <path d="M80 68 Q84 44 104 40 Q118 40 116 56" fill="none" stroke="#48a868" strokeWidth="4" strokeLinecap="round" />
      <path d="M116 56 Q126 64 118 74 Q108 66 116 56 Z" fill="#7fc79a" {...S} strokeWidth={2} />
      <path d="M70 90 l6 4 M76 90 l-6 4 M84 90 l6 4 M90 90 l-6 4" stroke={INK} strokeWidth="2" strokeLinecap="round" />
      <path d="M74 102 q6 -4 12 0" stroke={INK} strokeWidth="2" fill="none" strokeLinecap="round" />
      <text x="112" y="26" fontSize="11" fill={INK} fontWeight="700">полей</text>
      <text x="116" y="38" fontSize="11" fill={INK} fontWeight="700">меня</text>
    </g>
  );
}

function SmartBook() {
  return (
    <g>
      <path d="M40 30 Q60 22 80 30 L80 104 Q60 96 40 104 Z" fill="#90cdf4" {...S} />
      <path d="M80 30 Q100 22 120 30 L120 104 Q100 96 80 104 Z" fill="#63b3ed" {...S} />
      <circle cx="66" cy="56" r="10" fill="#fff" {...S} strokeWidth={2.5} />
      <circle cx="94" cy="56" r="10" fill="#fff" {...S} strokeWidth={2.5} />
      <path d="M76 56 h8" stroke={INK} strokeWidth="2.5" />
      <path d="M61 57 q5 -4 10 0 M89 57 q5 -4 10 0" stroke={INK} strokeWidth="2.5" fill="none" strokeLinecap="round" />
      <path d="M70 78 q12 8 22 -2" stroke={INK} strokeWidth="2.5" fill="none" strokeLinecap="round" />
      <text x="124" y="28" fontSize="12" fill={INK} fontWeight="700">ну</text>
      <text x="124" y="42" fontSize="12" fill={INK} fontWeight="700">вообще-то</text>
    </g>
  );
}

function TiredDumbbell() {
  return (
    <g>
      <rect x="22" y="40" width="22" height="50" rx="5" fill="#4a5568" {...S} />
      <rect x="116" y="40" width="22" height="50" rx="5" fill="#4a5568" {...S} />
      <rect x="44" y="56" width="72" height="18" rx="4" fill="#a0aec0" {...S} />
      <path d="M64 62 l6 4 M70 62 l-6 4 M90 62 l6 4 M96 62 l-6 4" stroke={INK} strokeWidth="2" strokeLinecap="round" />
      <path d="M74 72 q6 -3 12 0" stroke={INK} strokeWidth="2" fill="none" strokeLinecap="round" />
      <path d="M50 46 q4 7 0 9 q-4 -2 0 -9 Z M110 44 q4 7 0 9 q-4 -2 0 -9 Z" fill="#6bb6f0" />
      <text x="80" y="112" fontSize="12" textAnchor="middle" fill={INK} fontWeight="700">с понедельника</text>
    </g>
  );
}

function CoolDuck() {
  return (
    <g>
      <ellipse cx="86" cy="86" rx="42" ry="24" fill="#fbd34d" {...S} />
      <path d="M118 74 Q140 70 134 92 Q126 84 118 88" fill="#fbd34d" {...S} />
      <circle cx="66" cy="52" r="24" fill="#fbd34d" {...S} />
      <path d="M40 54 Q28 54 30 62 Q40 66 46 60 Z" fill="#f6ad55" {...S} strokeWidth={2.5} />
      <path d="M50 42 L66 42 L64 52 Q57 56 51 52 Z M70 42 L86 42 L84 52 Q77 56 71 52 Z" fill={INK} />
      <path d="M64 44 h8" stroke={INK} strokeWidth="3" />
      <path d="M86 92 q12 -8 20 2" stroke={INK} strokeWidth="2.5" fill="none" strokeLinecap="round" />
      <text x="110" y="34" fontSize="16">😎</text>
    </g>
  );
}

function SadCar() {
  return (
    <g>
      <path d="M24 84 L30 62 Q34 52 46 50 L60 36 Q66 30 76 30 L104 30 Q114 30 120 38 L132 52 Q142 54 140 66 L138 84 Z" fill="#fc8181" {...S} />
      <path d="M64 50 L72 38 L98 38 L108 50 Z" fill="#cfe3f5" {...S} strokeWidth={2.5} />
      <circle cx="50" cy="88" r="14" fill="#4a5568" {...S} />
      <ellipse cx="114" cy="96" rx="17" ry="7" fill="#4a5568" {...S} />
      <circle cx="46" cy="66" r="3" fill={INK} />
      <circle cx="124" cy="64" r="3" fill={INK} />
      <path d="M76 74 q10 -6 20 0" stroke={INK} strokeWidth="2.5" fill="none" strokeLinecap="round" />
      <text x="156" y="22" fontSize="12" textAnchor="end" fill={INK} fontWeight="700">пшшш…</text>
      <path d="M130 100 q6 -4 12 -2 M134 106 q6 -2 12 2" stroke="#9aa5b1" strokeWidth="2" fill="none" strokeLinecap="round" />
    </g>
  );
}

function CatInBag() {
  return (
    <g>
      <g transform="translate(80 58) scale(0.62)">
        <CatHead x={0} y={0} mood="smug" />
      </g>
      <path d="M38 70 L122 70 L130 110 L30 110 Z" fill="#d6b88a" {...S} />
      <path d="M40 70 Q80 62 120 70" stroke="#a8875a" strokeWidth="5" fill="none" />
      <text x="80" y="96" fontSize="11" textAnchor="middle" fill={INK} fontWeight="800">КОТ В МЕШКЕ</text>
    </g>
  );
}

const productMemes: Record<string, { art: () => ReactNode; bg: string; caption: string }> = {
  electronics: { art: DeadPhone, bg: '#e6f0fb', caption: 'заряд на исходе, как и терпение' },
  clothes: { art: LonelySock, bg: '#fdf1e3', caption: 'ищет пару, вторую неделю' },
  home: { art: DramaPlant, bg: '#e8f4ec', caption: 'драма-фикус, характер в комплекте' },
  books: { art: SmartBook, bg: '#e9f2fb', caption: 'прочитай меня, я же умная' },
  sport: { art: TiredDumbbell, bg: '#eef0f4', caption: 'спорт — это с понедельника' },
  toys: { art: CoolDuck, bg: '#fdf6dc', caption: 'слишком крут для ванной' },
  auto: { art: SadCar, bg: '#fdeceb', caption: 'бит, крашен, но в душе молод' },
  other: { art: CatInBag, bg: '#f4efe6', caption: 'фото нет, бери на удачу' },
};

/** Мемная иконка товара: показывается, пока продавец не загрузил настоящее фото. */
export function ProductMeme({ category, withCaption = true }: { category: string; withCaption?: boolean }) {
  const meme = productMemes[category] ?? productMemes.other;
  const Art = meme.art;
  return (
    <div className="product-meme" style={{ background: meme.bg }}>
      <svg viewBox="0 0 160 120" role="img" aria-label={meme.caption}>
        <Art />
      </svg>
      {withCaption && <span className="product-meme-caption">{meme.caption}</span>}
    </div>
  );
}

const loadingPhrases = [
  'Будим хомяков в серверной…',
  'Торгуемся с базой данных…',
  'Ищем скидки под диваном…',
  'Кот проверяет каждую строку…',
  'Сдуваем пыль с MinIO…',
];

export function Loading() {
  const phrase = loadingPhrases[Math.floor(Date.now() / 1000) % loadingPhrases.length];
  return (
    <div className="empty">
      <div className="spinner" />
      {phrase}
    </div>
  );
}

export function MemeState({ art, title, children }: { art: ReactNode; title: string; children?: ReactNode }) {
  return (
    <div className="meme-state">
      {art}
      <div className="meme-title">{title}</div>
      {children && <div className="meme-text">{children}</div>}
    </div>
  );
}
