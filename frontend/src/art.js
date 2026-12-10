// Линейная графика из макета, нарисованная кодом: «C» из квадратов, розетка из эллипсов
// и стопка квадратов. Цвет линий задаётся через currentColor.

const round = value => Math.round(value * 10) / 10;

function arc() {
  const parts = [];
  const count = 34;
  for (let i = 0; i < count; i += 1) {
    const t = i / (count - 1);
    const deg = 40 + t * 280;
    const angle = deg * (Math.PI / 180);
    const radius = 58;
    const size = 16 + Math.sin(t * Math.PI) * 24;
    const x = 100 + radius * Math.cos(angle);
    const y = 100 + radius * Math.sin(angle);
    parts.push(`<rect x="${round(x - size / 2)}" y="${round(y - size / 2)}" width="${round(size)}" height="${round(size)}" transform="rotate(${round(deg * 0.5)} ${round(x)} ${round(y)})"/>`);
  }
  return parts.join('');
}

function rosette(hole = true) {
  const parts = [];
  const count = 12;
  for (let i = 0; i < count; i += 1) {
    parts.push(`<ellipse cx="100" cy="100" rx="78" ry="30" transform="rotate(${round((180 / count) * i)} 100 100)"/>`);
  }
  if (hole) parts.push('<circle cx="100" cy="100" r="24" fill="var(--art-bg, transparent)"/>');
  return parts.join('');
}

function squares() {
  const parts = [];
  for (let i = 0; i < 9; i += 1) {
    const offset = 46 + i * 6;
    parts.push(`<rect x="${offset}" y="${offset - 8}" width="66" height="66"/>`);
  }
  return parts.join('');
}

const shapes = { arc, rosette, squares };

export function art(kind, { className = '', strokeWidth = 1.3 } = {}) {
  const draw = shapes[kind] ?? arc;
  return `<svg class="art ${className}" viewBox="0 0 200 200" fill="none" stroke="currentColor" stroke-width="${strokeWidth}" aria-hidden="true">${draw()}</svg>`;
}

export function checkMark() {
  return '<svg class="check-art" viewBox="0 0 64 64" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="32" cy="32" r="29"/><path d="M19 33l9 9 18-19"/></svg>';
}
