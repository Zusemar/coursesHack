const TZ = 'Europe/Moscow';
const fmt = options => new Intl.DateTimeFormat('ru-RU', { timeZone: TZ, ...options });
const dayLong = fmt({ day: 'numeric', month: 'long' });
const calendarDay = fmt({ day: 'numeric', month: 'long', year: 'numeric' });
export const calendarDate = key => calendarDay.format(new Date(keyToIso(key)));

export function internshipTerm({ deadline, deadlineOn, startsOn }) {
  if (deadline || deadlineOn) return `Заявки до ${shortDate(deadline || keyToIso(deadlineOn))}`;
  if (startsOn) return `Старт ${shortDate(keyToIso(startsOn))}`;
  return 'Срок подачи не указан';
}

const dayShort = fmt({ day: 'numeric', month: 'short' });
const weekday = fmt({ weekday: 'short' });
const weekdayFull = fmt({ weekday: 'long' });
const hm = fmt({ hour: '2-digit', minute: '2-digit' });
const ymd = fmt({ year: 'numeric', month: '2-digit', day: '2-digit' });
const monthName = fmt({ month: 'long' });

export const time = iso => hm.format(new Date(iso));
export const longDate = iso => dayLong.format(new Date(iso)); // 12 декабря
export const shortDate = iso => dayShort.format(new Date(iso)).replace('.', ''); // 12 дек
export const timeRange = (start, end) => `${time(start)}–${time(end)}`;
export const isToday = iso => ymd.format(new Date(iso)) === ymd.format(new Date());
export const dayLabel = iso => (isToday(iso) ? 'Сегодня' : shortDate(iso));
export const weekdayLine = iso => `${weekday.format(new Date(iso)).replace('.', '')} / ${longDate(iso)}`.toLocaleUpperCase('ru');
export const weekdayShort = iso => weekday.format(new Date(iso)).replace('.', '');
export const weekdayLong = iso => weekdayFull.format(new Date(iso));
export const month = iso => monthName.format(new Date(iso));

// ---- Календарная арифметика в московском времени (UTC+3 без перехода на летнее) ----
// День задаётся ключом 'YYYY-MM-DD'. Внутри ключ — это полдень UTC, чтобы не ловить сдвиги.

const MSK_OFFSET = 3 * 60 * 60 * 1000;
const DAY = 24 * 60 * 60 * 1000;

const msk = iso => new Date(new Date(iso).getTime() + MSK_OFFSET);
export const dayKey = iso => msk(iso).toISOString().slice(0, 10);
// Exclude exact midnight without rounding PostgreSQL fractions down to it.
export const lastEventDay = endsAt => {
  const end = Date.parse(endsAt);
  const fraction = endsAt.match(/\.(\d+)/)?.[1] ?? '';
  return dayKey(/[1-9]/.test(fraction) ? end : end - 1);
};
export const todayKey = () => dayKey(new Date().toISOString());
export const keyToIso = key => `${key}T12:00:00+03:00`;
export const addDays = (key, n) => new Date(Date.parse(`${key}T12:00:00Z`) + n * DAY).toISOString().slice(0, 10);
export const diffDays = (a, b) => Math.round((Date.parse(`${a}T12:00:00Z`) - Date.parse(`${b}T12:00:00Z`)) / DAY);
// Понедельник недели, в которую попадает день.
export const weekStart = key => addDays(key, -((new Date(`${key}T12:00:00Z`).getUTCDay() + 6) % 7));
// Минуты от полуночи по Москве.
export const minutesOfDay = iso => { const d = msk(iso); return d.getUTCHours() * 60 + d.getUTCMinutes(); };
export const dayNumber = key => Number(key.slice(8, 10));

// Диапазон недели: «7–13 декабря» или «29 ноября – 5 декабря».
export function rangeLabel(fromKey, toKey) {
  const a = keyToIso(fromKey);
  const b = keyToIso(toKey);
  if (fromKey === toKey) return longDate(a);
  if (fromKey.slice(0, 7) === toKey.slice(0, 7)) return `${dayNumber(fromKey)}–${longDate(b)}`;
  return `${longDate(a)} – ${longDate(b)}`;
}

export const plural = (n, one, few, many) => {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return one;
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few;
  return many;
};
export const countLabel = (n, one, few, many) => `${n} ${plural(n, one, few, many)}`;

const ESCAPES = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
export const esc = value => String(value ?? '').replace(/[&<>"']/g, char => ESCAPES[char]);
