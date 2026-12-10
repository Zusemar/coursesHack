import * as api from './api/index.js';
import {
  esc, time, longDate, shortDate, timeRange, dayLabel, weekdayShort, weekdayLong, month,
  dayKey, todayKey, keyToIso, addDays, weekStart, minutesOfDay, dayNumber, rangeLabel, countLabel, plural,
} from './format.js';
import { icons } from './icons.js';
import { art, checkMark } from './art.js';
import { initTelegram, setBackButton, haptic, openExternal, canScanQr, scanQr } from './telegram.js';

const root = document.querySelector('#app');
const TABS = [
  { id: 'home', href: '#/', label: 'Главная', icon: 'home' },
  { id: 'catalog', href: '#/catalog', label: 'Каталог', icon: 'grid' },
  { id: 'my', href: '#/my', label: 'Расписание', icon: 'calendar' },
  { id: 'profile', href: '#/profile', label: 'Профиль', icon: 'user' },
];
const KIND_LABEL = { course: 'Курс', hackathon: 'Хакатон', internship: 'Стажировка', meetup: 'Митап', club: 'Клуб' };
const CAL_VIEWS = [
  { id: 'week', label: 'Неделя', days: 7 },
  { id: '3day', label: '3 дня', days: 3 },
  { id: 'day', label: 'День', days: 1 },
  { id: 'list', label: 'Список', days: 14 },
];

const ui = {
  tab: 'home',
  depth: 0,
  token: 0,
  catalogQuery: '',
  catalogType: '',
  cal: { view: 'week', anchor: todayKey(), showPublic: true },
  statsPeriod: 'semester',
};

// ---------- Навигация ----------

function go(hash, { replace = false } = {}) {
  if (location.hash === hash) return render();
  if (replace) location.replace(hash);
  else {
    ui.depth += 1;
    location.hash = hash;
  }
}

function back() {
  if (ui.depth > 0) {
    ui.depth -= 1;
    history.back();
  } else {
    location.replace(TABS.find(tab => tab.id === ui.tab)?.href ?? '#/');
  }
}

// ---------- Общие куски ----------

// Шапка как в ITAM.Bot: логотип и кнопка «Чекин», которая открывает отметку на ближайшем занятии.
const checkinButton = `<button class="checkin-btn" type="button" data-action="checkin">${icons.qr(20)}<span>Чекин</span></button>`;
const mainBar = () => `<header class="bar"><a class="logo" href="#/" data-tab aria-label="ITAM, на главную">it:am</a>${checkinButton}</header>`;
const innerBar = (label = 'ITAM') => `<header class="bar"><button class="bar-back" type="button" data-action="back">${icons.arrowLeft(22)}<span>${esc(label)}</span></button>${checkinButton}</header>`;
const pageHead = (eyebrow, title, subtitle = '') => `
  <div class="page-head"><span class="eyebrow">${esc(eyebrow)}</span><h1 class="title">${esc(title)}</h1>${subtitle ? `<p>${esc(subtitle)}</p>` : ''}</div>`;

const MONTH_SHORT = ['янв', 'фев', 'мар', 'апр', 'май', 'июн', 'июл', 'авг', 'сен', 'окт', 'ноя', 'дек'];
function dateTile(session) {
  const a = dayKey(session.startsAt);
  const b = dayKey(session.endsAt);
  const multi = a !== b;
  return `<span class="date-tile ${multi ? 'span' : ''}"><strong>${multi ? `${dayNumber(a)}–${dayNumber(b)}` : dayNumber(a)}</strong><span>${MONTH_SHORT[Number(a.slice(5, 7)) - 1]}</span></span>`;
}

// Статус под названием, как бейджи «По заявке · осталось 5» в ITAM.Bot.
function statusBadge(item) {
  if (!item?.viewer) return '';
  if (item.viewer.attendance) return `<span class="status ok">${icons.check(12)}Присутствие отмечено</span>`;
  if (item.viewer.registration) return `<span class="status ok">${icons.check(12)}Вы записаны</span>`;
  if (item.seatsLeft != null) return `<span class="status warn">${item.byApplication ? 'По заявке · ' : ''}осталось ${countLabel(item.seatsLeft, 'место', 'места', 'мест')}</span>`;
  if (item.byApplication) return '<span class="status warn">По заявке</span>';
  return '';
}

function tabbar() {
  return `<nav class="tabbar" aria-label="Разделы">${TABS.map(tab => `
    <a href="${tab.href}" class="${tab.id === ui.tab ? 'active' : ''}" ${tab.id === ui.tab ? 'aria-current="page"' : ''} data-tab>
      ${icons[tab.icon](22)}<span>${tab.label}</span>
    </a>`).join('')}</nav>`;
}

function place(session, { short = false } = {}) {
  if (!session.room) return session.building;
  const letter = session.building.startsWith('Корпус ') ? session.building.slice(7) : null;
  if (short && letter) return `${letter}-${session.room}`;
  return `${session.building}, ауд. ${session.room}`;
}

function thumb(item) {
  return `<span class="thumb ${esc(item.color)}">${art(item.art, { strokeWidth: 2.2 })}</span>`;
}

// У событий с датой слева плитка даты, у клубов и стажировок — обложка.
function row({ href, item, title, meta, action, tag = '' }) {
  if (meta === undefined) meta = itemMeta(item, { tile: Boolean(item.session) });
  const attrs = href ? `href="${esc(href)}"` : `role="button" tabindex="0" data-action="${esc(action)}"`;
  const lead = item.session?.startsAt ? dateTile(item.session) : thumb(item);
  return `<a class="row" ${attrs}>${lead}<span class="row-body">${tag}<strong>${esc(title)}</strong><small>${meta}</small>${statusBadge(item)}</span>${icons.arrowRight(18)}</a>`;
}

const capitalize = text => text.slice(0, 1).toLocaleUpperCase('ru') + text.slice(1);
const dot = '<i class="dot">·</i>';
const join = parts => parts.filter(Boolean).map(esc).join(` ${dot} `);
const isMultiDay = s => dayKey(s.startsAt) !== dayKey(s.endsAt);

function dateSpan(s) {
  if (!isMultiDay(s)) return shortDate(s.startsAt);
  const a = dayKey(s.startsAt);
  const b = dayKey(s.endsAt);
  return a.slice(0, 7) === b.slice(0, 7) ? `${dayNumber(a)}–${shortDate(s.endsAt)}` : `${shortDate(s.startsAt)} – ${shortDate(s.endsAt)}`;
}

// Короткая строка под названием, своя для каждой категории.
// tile: дата уже показана плиткой слева, в строке остаются время, место и сроки.
function itemMeta(item, { withTime = true, tile = false } = {}) {
  const external = item.external ? ` <span class="ext">${icons.arrowUpRight(12)}</span>` : '';
  const s = item.session;
  let parts;
  if (item.kind === 'internship') parts = [`Заявки до ${shortDate(item.deadline)}`, item.format];
  else if (item.kind === 'hackathon') parts = [!tile && dateSpan(s), tile && item.format, item.deadline && new Date(item.deadline) > new Date() ? `заявки до ${shortDate(item.deadline)}` : item.format];
  else parts = [!tile && shortDate(s.startsAt), withTime && time(s.startsAt), item.external ? 'У организатора' : (item.organizer === 'ITAM' && s.room ? place(s, { short: true }) : item.organizer)];
  return join(parts) + external;
}

function loading() {
  return '<div class="loading" aria-busy="true"><span></span><span></span><span></span></div>';
}

let toastTimer;
function toast(message, { actionLabel, onAction } = {}) {
  let node = document.querySelector('.toast');
  if (!node) {
    node = Object.assign(document.createElement('div'), { className: 'toast' });
    node.setAttribute('role', 'status');
    document.body.append(node);
  }
  node.innerHTML = `<span>${esc(message)}</span>${actionLabel ? `<button type="button">${esc(actionLabel)}</button>` : ''}`;
  node.querySelector('button')?.addEventListener('click', () => {
    node.classList.remove('show');
    onAction?.();
  });
  node.classList.add('show');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => node.classList.remove('show'), actionLabel ? 6000 : 2400);
}

function page(content, { inner = false, className = '' } = {}) {
  root.innerHTML = `<div class="screen ${inner ? 'inner' : ''} ${className}">${content}</div>${tabbar()}`;
}

function section(title, { more, count } = {}) {
  return `<div class="section-head"><h2>${esc(title)}</h2>${more ? `<button class="more" type="button" ${more}>Все${count ? ` ${count}` : ''} ${icons.arrowRight(16)}</button>` : ''}</div>`;
}

// ---------- Рекомендации ----------

const REASON_ICON = { interest: 'sparkle', history: 'check', deadline: 'flag', soon: 'clock', popular: 'users' };
const recCache = new Map();

function recCard(rec) {
  const item = rec.activity;
  recCache.set(item.id, rec);
  const reason = rec.reasons[0];
  return `
    <article class="rec">
      <a class="rec-link" href="#/activity/${esc(item.id)}">
        <span class="rec-art ${esc(item.color)}">${art(item.art, { strokeWidth: 1.6 })}<span class="mono">${esc(KIND_LABEL[item.kind])}</span></span>
        <span class="rec-body">
          <strong>${esc(item.title)}</strong>
          <small>${itemMeta(item, { withTime: false })}</small>
          <span class="why">${icons[REASON_ICON[reason.type]](14)}<span>${esc(reason.text)}</span></span>
        </span>
      </a>
      <button class="rec-more" type="button" data-action="rec-menu" data-id="${esc(item.id)}" aria-label="Почему в подборке и настройки">${icons.more(20)}</button>
    </article>`;
}

function recsBlock(recs, { title = 'Подобрали для вас' } = {}) {
  if (!recs.length) {
    return `${section(title)}
      <div class="cold">
        ${icons.sparkle(22)}
        <span><strong>Подборка пока пустая</strong><small>Отметь интересы, и здесь появятся курсы, хакатоны и митапы по ним.</small></span>
        <button class="chip on" type="button" data-action="interests">Выбрать интересы</button>
      </div>`;
  }
  return `${section(title)}
    <p class="muted small sub">Подборка по интересам и посещениям. Нажми ${icons.more(14)}, чтобы узнать почему.</p>
    <div class="recs">${recs.map(recCard).join('')}</div>`;
}

function openRecMenu(id) {
  const rec = recCache.get(id);
  if (!rec) return;
  const dialog = openSheet(`
    <div class="sheet-body">
      <div class="sheet-head"><strong>Почему это в подборке</strong><button class="icon" type="button" data-close aria-label="Закрыть">${icons.close(20)}</button></div>
      <p class="muted">${esc(rec.activity.title)}</p>
      <ul class="reasons">${rec.reasons.map(reason => `<li>${icons[REASON_ICON[reason.type]](18)}<span>${esc(reason.text)}</span></li>`).join('')}</ul>
      <button class="btn ghost" type="button" data-hide>Не интересно ${icons.close(20)}</button>
      <button class="btn ghost" type="button" data-tune>Изменить интересы ${icons.sparkle(20)}</button>
      <p class="hint small">Скрытая карточка больше не появится, похожие по теме будут реже.</p>
    </div>`);
  dialog.querySelector('[data-hide]').addEventListener('click', async () => {
    await api.sendRecommendationFeedback(id, 'not_interested');
    dialog.close();
    haptic('light');
    render();
    toast('Скрыли из подборки', {
      actionLabel: 'Вернуть',
      onAction: () => api.sendRecommendationFeedback(id, 'undo').then(render),
    });
  });
  dialog.querySelector('[data-tune]').addEventListener('click', () => { dialog.close(); openInterests(); });
}

// ---------- 01 / 08 Главная ----------

async function renderHome(token) {
  const home = await api.getHome();
  if (token !== ui.token) return;
  const { upcoming, featured } = home;

  let hero = '';
  if (upcoming) {
    const s = upcoming.session;
    const where = s.previousRoom ? `Новая аудитория ${place(s, { short: true })}` : place(s, { short: true });
    hero = `
      <a class="hero ${esc(upcoming.color)}" href="#/my" data-tab>
        <span class="mono">Ближайшее занятие</span>
        ${art(upcoming.art, { className: 'hero-art' })}
        <span class="hero-time">${time(s.startsAt)}</span>
        <span class="hero-title small">${esc(upcoming.title)}</span>
        <span class="hero-foot"><b>${join([dayLabel(s.startsAt), where])}</b></span>
      </a>`;
  } else if (featured) {
    const s = featured.session;
    hero = `
      <a class="hero ${esc(featured.color)}" href="#/activity/${esc(featured.id)}">
        <span class="mono">Курс <i>/</i> ${esc(featured.topic)}</span>
        ${art(featured.art, { className: 'hero-art' })}
        <span class="hero-title">${esc(featured.title).replace(' ', '<br>')}</span>
        <span class="hero-foot"><b>${join([s.label, `${shortDate(s.startsAt)}, ${time(s.startsAt)}`])}</b>${icons.arrowRight(22)}</span>
      </a>`;
  }

  const services = home.services.map(service => `
    <a class="tile" ${service.route ? `href="${esc(service.route)}"` : `role="button" tabindex="0" data-action="open-url" data-url="${esc(service.url)}"`}>
      <span class="tile-icon ${esc(service.icon)}">${icons[service.icon](22)}</span><strong>${esc(service.title)}</strong>
    </a>`).join('');

  const fresh = upcoming ? '' : `
    <h2>Новые события</h2>
    <div class="rows">${home.newEvents.map(item => row({ href: `#/activity/${item.id}`, item, title: item.title })).join('')}</div>`;

  page(`
    ${mainBar()}
    ${pageHead('ITAM · МИСИС', 'Для вас', 'Ближайшее занятие, сервисы и подборка по интересам')}
    ${hero}
    <h2>Сервисы ITAM</h2>
    <div class="tiles">${services}</div>
    ${recsBlock(home.recommendations)}
    ${fresh}`);
}

// ---------- 02 Каталог ----------

function renderCatalog(category = '') {
  ui.catalogType = category;
  page(`
    ${mainBar()}
    ${pageHead('Афиша ITAM', 'Каталог', 'Курсы, хакатоны, стажировки, митапы и клубы')}
    <label class="search">
      ${icons.search(22)}
      <span class="sr-only">Поиск по каталогу</span>
      <input id="catalog-query" type="search" placeholder="Название, тема или формат" autocomplete="off" enterkeyhint="search" value="${esc(ui.catalogQuery)}">
    </label>
    <div class="chips" role="group" aria-label="Категория" id="catalog-chips"></div>
    <div id="catalog-results">${loading()}</div>`);

  const input = document.querySelector('#catalog-query');
  input.addEventListener('input', () => {
    ui.catalogQuery = input.value;
    clearTimeout(input.timer);
    input.timer = setTimeout(updateCatalog, 120);
  });
  input.addEventListener('keydown', event => { if (event.key === 'Enter') input.blur(); });
  updateCatalog();
}

function setCatalogType(type) {
  ui.catalogType = type;
  history.replaceState(null, '', type ? `#/catalog/${type}` : '#/catalog');
  updateCatalog();
  window.scrollTo(0, 0);
}

function teamFinderPromo(teamFinder) {
  return `
    <a class="promo" role="button" tabindex="0" data-action="open-url" data-url="${esc(teamFinder.url)}">
      <span class="promo-icon">${icons.users(24)}</span>
      <span class="promo-body"><strong>Ищешь команду? ${esc(teamFinder.title)}</strong><small>${esc(teamFinder.description)}</small></span>
      ${icons.arrowUpRight(20)}
    </a>`;
}

let catalogToken = 0;
async function updateCatalog() {
  const token = ++catalogToken;
  const { categories, counts, sections, teamFinder } = await api.getCatalog({ query: ui.catalogQuery, category: ui.catalogType });
  const target = document.querySelector('#catalog-results');
  const chips = document.querySelector('#catalog-chips');
  if (token !== catalogToken || !target) return;

  const total = Object.values(counts).reduce((sum, n) => sum + n, 0);
  chips.innerHTML = [{ id: '', short: 'Все' }, ...categories].map(type => {
    const on = ui.catalogType === type.id;
    const n = type.id ? counts[type.id] : total;
    return `<button class="chip ${on ? 'on' : ''}" type="button" data-action="catalog-type" data-type="${type.id}" aria-pressed="${on}">${esc(type.short)}<span class="count">${n}</span></button>`;
  }).join('');
  chips.querySelector('.on')?.scrollIntoView({ inline: 'nearest', block: 'nearest' });

  const all = !ui.catalogType;
  const limit = all ? 3 : Infinity;
  const head = s => (all ? section(s.title, { more: `data-action="catalog-type" data-type="${s.id}"`, count: s.items.length > limit ? s.items.length : 0 }) : '');

  const parts = sections.map(s => {
    if (s.id === 'course') {
      return `${head(s)}<div class="courses">${s.items.map(item => `
        <a class="course" href="#/activity/${esc(item.id)}">
          <span class="course-art ${esc(item.color)}">${art(item.art, { strokeWidth: 1.6 })}</span>
          <span class="course-body"><strong>${esc(item.title)}</strong><small>${join([item.level, item.topic])}</small><small>${esc(`${shortDate(item.session.startsAt)}, ${time(item.session.startsAt)}`)}</small></span>
        </a>`).join('')}</div>`;
    }
    const list = s.items.slice(0, limit);
    const rows = s.id === 'club'
      ? list.map(club => row({ href: `#/club/${club.id}`, item: club, title: club.title, meta: esc(club.summary) }))
      : list.map(item => row({ href: `#/activity/${item.id}`, item, title: item.title }));
    const promo = s.id === 'hackathon' ? teamFinderPromo(teamFinder) : '';
    const note = s.id === 'internship' && !all ? '<p class="hint small">Стажировки не попадают в расписание: ориентируйся на дедлайн заявки.</p>' : '';
    return `${head(s)}${!all ? promo : ''}${note}<div class="rows">${rows.join('')}</div>${all ? promo : ''}`;
  });

  // В «Хакатонах» TeamFinder виден даже без результатов поиска.
  if (!sections.length && ui.catalogType === 'hackathon') parts.push(teamFinderPromo(teamFinder));
  target.innerHTML = parts.join('') || `<p class="empty">Ничего не нашлось. Попробуй другое слово или категорию «Все».</p>`;
  if (!sections.length && ui.catalogType === 'hackathon') target.insertAdjacentHTML('afterbegin', '<p class="empty">По запросу хакатонов нет.</p>');
}

// ---------- 03 Карточка занятия ----------

async function renderActivity(id, token) {
  const [activity, similar] = await Promise.all([api.getActivity(id).catch(() => null), api.getSimilar(id)]);
  if (token !== ui.token) return;
  if (!activity) {
    page(`${innerBar()}<p class="empty">Занятие не найдено.</p>`, { inner: true });
    return;
  }
  const s = activity.session;
  const { registration, attendance } = activity.viewer;
  const [kind, stage] = activity.eyebrow.split(' / ');
  const deadlinePassed = activity.deadline && new Date(activity.deadline) < new Date();

  let action;
  if (activity.external) {
    const label = activity.kind === 'internship' ? 'Откликнуться у работодателя' : 'Перейти к организатору';
    action = activity.externalUrl
      ? `<button class="btn orange" type="button" data-action="open-url" data-url="${esc(activity.externalUrl)}">${label} ${icons.arrowUpRight(20)}</button>`
      : `<button class="btn ghost" type="button" disabled>Ссылка организатора появится позже</button><p class="hint">${activity.kind === 'internship' ? 'Отклик проходит на странице работодателя.' : 'Регистрация на внешние события проходит у организатора.'}</p>`;
  } else if (attendance) {
    action = `<a class="btn mint" href="#/visit/${esc(activity.id)}">Присутствие отмечено ${icons.arrowRight(20)}</a>`;
  } else if (registration) {
    action = `<a class="btn orange" href="#/my" data-tab data-action="show-in-calendar" data-day="${esc(dayKey(s.startsAt))}">Вы записаны · В расписании ${icons.arrowRight(20)}</a>
      <button class="link" type="button" data-action="cancel" data-id="${esc(activity.id)}">Отменить запись</button>`;
  } else if (deadlinePassed) {
    action = '<button class="btn ghost" type="button" disabled>Приём заявок закрыт</button>';
  } else {
    const label = { course: 'Записаться на занятие', hackathon: 'Зарегистрироваться' }[activity.kind] ?? 'Записаться на встречу';
    action = `<button class="btn orange" type="button" data-action="register" data-id="${esc(activity.id)}">${label} ${icons.arrowRight(20)}</button>`;
  }
  if (activity.teamFinder) {
    action += `<button class="btn lavender" type="button" data-action="open-url" data-url="${esc(activity.teamFinder.url)}">Найти команду в ${esc(activity.teamFinder.title)} ${icons.users(20)}</button>`;
  }

  const facts = [];
  if (s) {
    const when = isMultiDay(s)
      ? `${longDate(s.startsAt)}, ${time(s.startsAt)} – ${longDate(s.endsAt)}, ${time(s.endsAt)}`
      : `${longDate(s.startsAt)}, ${timeRange(s.startsAt, s.endsAt)}`;
    facts.push(`<li>${icons.calendar(22)}<span><small>Когда</small>${when}</span></li>`);
    facts.push(`<li>${icons.pin(22)}<span><small>Где</small>${esc(place(s))}${s.previousRoom ? `<em>Перенесли из ауд. ${esc(s.previousRoom)}</em>` : ''}</span></li>`);
  }
  if (activity.deadline) facts.push(`<li>${icons.flag(22)}<span><small>Заявки до</small>${longDate(activity.deadline)}, ${time(activity.deadline)}${deadlinePassed ? '<em>Приём закрыт</em>' : ''}</span></li>`);
  if (activity.teamSize) facts.push(`<li>${icons.users(22)}<span><small>Команда</small>${esc(activity.teamSize)}</span></li>`);
  if (activity.format && activity.kind !== 'hackathon') facts.push(`<li>${icons.briefcase(22)}<span><small>Формат</small>${esc(activity.format)}</span></li>`);
  if (activity.startLabel) facts.push(`<li>${icons.clock(22)}<span><small>Старт</small>${esc(activity.startLabel)}</span></li>`);
  if (!activity.teamSize) facts.push(`<li>${icons.user(22)}<span><small>Для кого</small>${esc(activity.audience)}</span></li>`);

  page(`
    ${innerBar()}
    <div class="poster ${esc(activity.color)}">
      <span class="mono">${esc(activity.series)}</span>
      ${art(activity.art, { className: 'poster-art' })}
      <span class="poster-number">${esc(activity.number)}</span>
    </div>
    <p class="mono accent">${esc(kind)} <i>/</i> ${esc(stage)}</p>
    <h1 class="title tight">${esc(activity.title)}</h1>
    <p class="lead">${esc(activity.description)}</p>
    <ul class="facts">${facts.join('')}</ul>
    <div class="actions">${action}</div>
    ${similar.length ? `<h2>Похожее</h2><div class="rows">${similar.map(item => row({ href: `#/activity/${item.id}`, item, title: item.title })).join('')}</div>` : ''}`, { inner: true });
}

async function doRegister(id, button) {
  button.disabled = true;
  try {
    await api.register(id);
    const activity = await api.getActivity(id);
    haptic('success');
    toast('Вы записаны');
    ui.tab = 'my';
    if (activity.session) ui.cal.anchor = dayKey(activity.session.startsAt);
    go('#/my');
  } catch (error) {
    haptic('error');
    toast(error.message);
    button.disabled = false;
  }
}

// ---------- 04 Расписание ----------

function calRange() {
  const { view, anchor } = ui.cal;
  if (view === 'week' || view === 'list') {
    const from = weekStart(anchor);
    return { from, to: addDays(from, view === 'list' ? 13 : 6) };
  }
  const days = CAL_VIEWS.find(item => item.id === view).days;
  return { from: anchor, to: addDays(anchor, days - 1) };
}

function shiftCalendar(direction) {
  const { view } = ui.cal;
  const step = { week: 7, '3day': 3, day: 1, list: 14 }[view];
  ui.cal.anchor = addDays(view === 'week' || view === 'list' ? weekStart(ui.cal.anchor) : ui.cal.anchor, direction * step);
  updateCalendar();
}

async function renderMy(token) {
  page(`
    ${mainBar()}
    ${pageHead('Моё расписание', 'Расписание', 'Занятия и мероприятия, на которые ты записался, и афиша ITAM')}
    <div id="cal-next"></div>
    <div class="cal-controls">
      <div class="segmented" role="tablist" aria-label="Вид расписания">
        ${CAL_VIEWS.map(view => `<button type="button" role="tab" data-action="cal-view" data-view="${view.id}" aria-selected="${ui.cal.view === view.id}">${view.label}</button>`).join('')}
      </div>
      <div class="cal-nav">
        <button class="icon" type="button" data-action="cal-shift" data-dir="-1" aria-label="Назад">${icons.chevronLeft(20)}</button>
        <strong id="cal-range"></strong>
        <button class="icon" type="button" data-action="cal-shift" data-dir="1" aria-label="Вперёд">${icons.chevronRight(20)}</button>
        <button class="chip" type="button" data-action="cal-today">Сегодня</button>
      </div>
      <div class="cal-legend">
        <span><i class="sw mine"></i>Мои записи</span>
        <button class="toggle" type="button" data-action="cal-public" aria-pressed="${ui.cal.showPublic}"><i class="sw public"></i>Афиша ITAM</button>
        <span><i class="sw deadline"></i>Дедлайн</span>
      </div>
    </div>
    <div id="cal-body">${loading()}</div>`, { className: 'wide' });
  if (token === ui.token) await updateCalendar();
}

let calToken = 0;
async function updateCalendar() {
  const token = ++calToken;
  const { from, to } = calRange();
  const data = await api.getCalendar({ from, to });
  const body = document.querySelector('#cal-body');
  if (token !== calToken || !body) return;

  document.querySelector('#cal-range').textContent = rangeLabel(from, to);
  document.querySelectorAll('[data-action="cal-view"]').forEach(button => button.setAttribute('aria-selected', String(button.dataset.view === ui.cal.view)));
  document.querySelector('[data-action="cal-public"]').setAttribute('aria-pressed', String(ui.cal.showPublic));
  document.querySelector('#cal-next').innerHTML = nextCard(data.next);

  const items = data.items.filter(item => item.mine || ui.cal.showPublic);
  const deadlines = data.deadlines.filter(item => item.mine || ui.cal.showPublic);
  const days = [];
  for (let key = from; key <= to; key = addDays(key, 1)) days.push(key);

  body.innerHTML = ui.cal.view === 'list' ? agenda(days, items, deadlines) : grid(days, items, deadlines);
  const mineCount = data.items.filter(item => item.mine).length;
  if (!mineCount && ui.cal.view !== 'list') {
    body.insertAdjacentHTML('beforeend', `<p class="hint cal-hint">В эти дни у тебя нет записей. ${ui.cal.showPublic ? 'Пунктиром показана афиша ITAM: нажми на событие, чтобы записаться.' : 'Включи «Афиша ITAM», чтобы увидеть, что проходит.'}</p>`);
  }
}

function nextCard(next) {
  if (!next) return '';
  const s = next.session;
  return `
    ${s.previousRoom ? `<div class="notice">${icons.pin(22)}<span><strong>Изменилась аудитория</strong><small>${esc(`${place({ ...s, room: s.previousRoom }, { short: true })} → ${place(s, { short: true })}`)}</small></span></div>` : ''}
    <div class="next">
      <a class="next-body" href="#/activity/${esc(next.id)}">
        <span class="badge mint">Вы записаны</span>
        <strong>${esc(next.title)}</strong>
        <small>${join([dayLabel(s.startsAt), time(s.startsAt), place(s, { short: true })])}</small>
      </a>
      <button class="btn orange qr" type="button" data-action="scan" data-id="${esc(next.id)}" aria-label="Сканировать QR на месте">${icons.qr(24)}<span>QR</span></button>
    </div>`;
}

// Раскладка пересекающихся событий по колонкам (как в Google Календаре).
function layoutDay(events) {
  const sorted = events.slice().sort((a, b) => a.start - b.start || b.end - a.end);
  const placed = [];
  let cluster = [];
  let clusterEnd = -1;
  const flush = () => {
    const lanes = Math.max(...cluster.map(item => item.lane)) + 1;
    cluster.forEach(item => { item.lanes = lanes; });
    cluster = [];
  };
  for (const event of sorted) {
    if (cluster.length && event.start >= clusterEnd) flush();
    const used = new Set(cluster.filter(item => item.end > event.start).map(item => item.lane));
    let lane = 0;
    while (used.has(lane)) lane += 1;
    event.lane = lane;
    cluster.push(event);
    placed.push(event);
    clusterEnd = Math.max(clusterEnd, event.end);
  }
  if (cluster.length) flush();
  return placed;
}

const isAllDay = item => isMultiDay(item) || (new Date(item.endsAt) - new Date(item.startsAt)) >= 12 * 3.6e6;

function evClass(item) {
  return ['ev', item.mine ? `mine ${item.color}` : 'public', item.status ?? ''].join(' ');
}

function evTag(item, inner, extra = '') {
  const label = esc(`${item.title}, ${timeRange(item.startsAt, item.endsAt)}${item.status === 'attended' ? ', посещено' : item.status === 'missed' ? ', пропущено' : item.mine ? ', вы записаны' : ''}`);
  return item.activityId
    ? `<a class="${evClass(item)}" href="#/activity/${esc(item.activityId)}" aria-label="${label}" ${extra}>${inner}</a>`
    : `<span class="${evClass(item)}" role="button" tabindex="0" data-action="history-item" data-title="${label}" aria-label="${label}" ${extra}>${inner}</span>`;
}

function grid(days, items, deadlines) {
  const today = todayKey();
  const HOUR = 48;
  const timed = items.filter(item => !isAllDay(item));
  const allDay = items.filter(isAllDay);

  // Окно часов подстраивается под события: час до первого и час после последнего, минимум 8 часов.
  let startHour = timed.length ? 24 : 10;
  let endHour = timed.length ? 0 : 20;
  timed.forEach(item => {
    startHour = Math.min(startHour, Math.max(0, Math.floor(minutesOfDay(item.startsAt) / 60) - 1));
    endHour = Math.max(endHour, Math.min(24, (Math.ceil(minutesOfDay(item.endsAt) / 60) || 24) + 1));
  });
  if (days.includes(today)) {
    const nowHour = Math.floor(minutesOfDay(new Date().toISOString()) / 60);
    if (nowHour >= 8) { startHour = Math.min(startHour, nowHour); endHour = Math.max(endHour, Math.min(24, nowHour + 1)); }
  }
  startHour = Math.max(0, Math.min(startHour, endHour - 8));
  const hours = [];
  for (let h = startHour; h < endHour; h += 1) hours.push(h);
  const height = hours.length * HOUR;
  const toY = minutes => ((minutes - startHour * 60) / 60) * HOUR;
  const compact = days.length === 7;

  const head = days.map(key => `
    <div class="cal-day ${key === today ? 'today' : ''}">
      <span>${esc(weekdayShort(keyToIso(key)))}</span><b>${dayNumber(key)}</b>
    </div>`).join('');

  // Многодневные события и дедлайны — в полосе «весь день» над сеткой.
  const strip = [
    ...allDay.map(item => {
      const startIndex = days.indexOf(dayKey(item.startsAt));
      const a = startIndex === -1 ? 0 : startIndex;
      const endIndex = days.indexOf(dayKey(item.endsAt));
      const b = endIndex === -1 ? days.length - 1 : endIndex;
      return evTag(item, `<span>${esc(item.title)}</span>`, `style="grid-column:${a + 1}/${b + 2}"`);
    }),
    ...deadlines.map(item => {
      const col = days.indexOf(dayKey(item.date)) + 1;
      return `<a class="ev deadline" href="#/activity/${esc(item.activityId)}" style="grid-column:${col}" aria-label="${esc(`Дедлайн: ${item.title}, до ${time(item.date)}`)}">${icons.flag(12)}${compact ? '' : `<span>${esc(`Заявки: ${item.title}`)}</span>`}</a>`;
    }),
  ];

  const columns = days.map(key => {
    const events = layoutDay(timed.filter(item => dayKey(item.startsAt) === key).map(item => ({
      item, start: minutesOfDay(item.startsAt), end: Math.max(minutesOfDay(item.startsAt) + 20, minutesOfDay(item.endsAt) || 24 * 60),
    })));
    const blocks = events.map(({ item, start, end, lane, lanes }) => {
      const top = toY(start);
      const h = Math.max(22, toY(end) - top - 2);
      // В узкой неделе пересечения не делят колонку, а сдвигаются внахлёст, как в Google Календаре.
      const style = compact
        ? `style="top:${top}px;height:${h}px;left:${lane * 28}%;width:calc(${100 - lane * 28}% - 2px);z-index:${lane + 1}"`
        : `style="top:${top}px;height:${h}px;left:calc(${(lane / lanes) * 100}% + 1px);width:calc(${100 / lanes}% - 2px)"`;
      const status = item.status === 'attended' ? icons.check(12) : '';
      const inner = `<span class="ev-time">${status}${time(item.startsAt)}</span><span class="ev-title">${esc(item.title)}</span>${!compact && item.room ? `<span class="ev-place">${esc(place(item, { short: true }))}</span>` : ''}`;
      return evTag(item, inner, style);
    }).join('');
    let nowLine = '';
    if (key === today) {
      const minutes = minutesOfDay(new Date().toISOString());
      if (minutes >= startHour * 60 && minutes <= endHour * 60) nowLine = `<i class="now" style="top:${toY(minutes)}px"></i>`;
    }
    return `<div class="cal-col ${key === today ? 'today' : ''}">${blocks}${nowLine}</div>`;
  }).join('');

  return `
    <div class="cal ${compact ? 'compact' : ''}" style="--days:${days.length}">
      <div class="cal-head"><span class="cal-gutter"></span>${head}</div>
      ${strip.length ? `<div class="cal-strip"><span class="cal-gutter">весь<br>день</span><div class="cal-strip-grid">${strip.join('')}</div></div>` : ''}
      <div class="cal-grid" style="height:${height}px">
        <div class="cal-hours">${hours.map(h => `<span style="top:${(h - startHour) * HOUR}px">${String(h).padStart(2, '0')}:00</span>`).join('')}</div>
        <div class="cal-cols">${columns}</div>
      </div>
    </div>`;
}

function agenda(days, items, deadlines) {
  const today = todayKey();
  const blocks = days.map(key => {
    const dayItems = items.filter(item => dayKey(item.startsAt) <= key && dayKey(item.endsAt) >= key);
    const dayDeadlines = deadlines.filter(item => dayKey(item.date) === key);
    if (!dayItems.length && !dayDeadlines.length) return '';
    const rows = [
      ...dayDeadlines.map(item => `<a class="agenda-row deadline" href="#/activity/${esc(item.activityId)}"><span class="agenda-time">до ${time(item.date)}</span><span><strong>${esc(item.title)}</strong><small>Дедлайн заявки</small></span></a>`),
      ...dayItems.map(item => {
        const timeLabel = isAllDay(item) ? 'весь день' : time(item.startsAt);
        const statusText = { attended: 'Посещено', missed: 'Пропущено', registered: 'Вы записаны' }[item.status] ?? 'Афиша ITAM';
        const inner = `<span class="agenda-time">${timeLabel}</span><span><strong>${esc(item.title)}</strong><small>${join([statusText, item.room ? place(item, { short: true }) : item.building])}</small></span>`;
        const cls = `agenda-row ${item.mine ? `mine ${item.color}` : 'public'} ${item.status ?? ''}`;
        return item.activityId ? `<a class="${cls}" href="#/activity/${esc(item.activityId)}">${inner}</a>` : `<span class="${cls}">${inner}</span>`;
      }),
    ];
    return `<section class="agenda-day ${key === today ? 'today' : ''}"><h3>${esc(key === today ? `Сегодня, ${longDate(keyToIso(key))}` : capitalize(`${weekdayLong(keyToIso(key))}, ${longDate(keyToIso(key))}`))}</h3>${rows.join('')}</section>`;
  }).join('');
  return blocks || `<p class="empty">За эти две недели ничего нет. ${ui.cal.showPublic ? '' : 'Включи «Афиша ITAM» или '}<a class="inline-link" href="#/catalog" data-tab>загляни в каталог</a>.</p>`;
}

// ---------- Сканирование ----------

// Кнопка «Чекин» в шапке: отметка на ближайшем занятии, на которое ты записан.
async function quickCheckin() {
  const items = await api.getSchedule();
  const next = items.find(item => item.session && !item.viewer.attendance && new Date(item.session.endsAt) > new Date());
  if (!next) {
    toast('Нет записей для отметки. Запишись на занятие в каталоге');
    return;
  }
  startScan(next.id);
}

async function startScan(activityId) {
  if (canScanQr) {
    const value = await scanQr('Наведи камеру на QR-код организатора');
    if (!value) return;
    // Формат QR в демо: itam-checkin:<activityId>:<code>
    const [prefix, scannedId, code] = value.split(':');
    if (prefix !== 'itam-checkin' || scannedId !== activityId) {
      toast('Этот QR не от этого занятия');
      return;
    }
    submitCheckin(activityId, code);
    return;
  }
  openCodeSheet(activityId);
}

function openSheet(html) {
  document.querySelector('dialog.sheet')?.remove();
  const dialog = document.createElement('dialog');
  dialog.className = 'sheet';
  dialog.innerHTML = html;
  document.body.append(dialog);
  dialog.addEventListener('close', () => dialog.remove());
  dialog.addEventListener('click', event => {
    if (event.target === dialog || event.target.closest('[data-close]')) dialog.close();
  });
  dialog.showModal();
  return dialog;
}

function openCodeSheet(activityId) {
  const demoCode = api.isMock ? api.getDemoCheckinCode(activityId) : null;
  const dialog = openSheet(`
    <form class="sheet-body" method="dialog" novalidate>
      <div class="sheet-head"><strong>Отметка на занятии</strong><button class="icon" type="button" data-close aria-label="Закрыть">${icons.close(20)}</button></div>
      <p class="muted">Камера для QR работает в мобильном Telegram. Здесь можно ввести код, который показывает организатор.</p>
      <input id="code" class="code-input" inputmode="numeric" maxlength="4" autocomplete="one-time-code" placeholder="••••" aria-label="Код занятия">
      <p class="error" id="code-error" role="alert" hidden></p>
      ${demoCode ? `<p class="demo-hint">Демо: код <b>${esc(demoCode)}</b> <button class="link" type="button" data-fill="${esc(demoCode)}">Подставить</button></p>` : ''}
      <button class="btn orange" type="submit">Отметиться ${icons.arrowRight(20)}</button>
    </form>`);
  const input = dialog.querySelector('#code');
  input.addEventListener('input', () => { input.value = input.value.replace(/\D/g, '').slice(0, 4); });
  dialog.querySelector('[data-fill]')?.addEventListener('click', event => { input.value = event.currentTarget.dataset.fill; });
  dialog.querySelector('form').addEventListener('submit', event => {
    event.preventDefault();
    submitCheckin(activityId, input.value, dialog);
  });
  setTimeout(() => input.focus(), 50);
}

async function submitCheckin(activityId, code, dialog) {
  const error = dialog?.querySelector('#code-error');
  if (!/^\d{4}$/.test(code)) {
    if (error) { error.textContent = 'Код из четырёх цифр'; error.hidden = false; }
    return;
  }
  try {
    await api.checkIn({ activityId, code });
    haptic('success');
    dialog?.close();
    go(`#/visit/${activityId}`);
  } catch (failure) {
    haptic('error');
    if (error) { error.textContent = failure.message; error.hidden = false; } else toast(failure.message);
  }
}

// ---------- 05 После сканирования QR ----------

async function renderVisit(id, token) {
  const [activity, clubs] = await Promise.all([api.getActivity(id).catch(() => null), api.getSuggestions()]);
  if (token !== ui.token) return;
  if (!activity?.viewer.attendance) {
    go(`#/activity/${id}`, { replace: true });
    return;
  }
  const s = activity.session;
  const club = clubs.find(item => item.id === activity.clubId) ?? clubs[0];
  page(`
    ${innerBar()}
    <div class="visit">
      ${checkMark()}
      ${art('rosette', { className: 'visit-art', strokeWidth: 1.4 })}
      <span class="mono">ITAM <i>/</i> Посещение</span>
      <strong class="visit-title">Вы на занятии</strong>
      <span>Отметка сохранена в профиле.</span>
    </div>
    <h2 class="flush">${esc(activity.title)}</h2>
    <p class="meta-line">${join([longDate(s.startsAt), time(s.startsAt), place(s, { short: true })])}</p>
    <hr>
    ${club ? `<h2 class="flush">Что дальше</h2>
      <div class="rows">${row({ href: `#/club/${club.id}`, item: club, title: 'Клуб по вашему интересу', meta: join([club.title, club.chatLabel]) })}</div>` : ''}
    <a class="btn orange" href="#/profile" data-tab>Открыть профиль ${icons.arrowRight(20)}</a>`, { inner: true });
}

// ---------- 06 Профиль и аналитика ----------

function statTiles(stats) {
  const rate = stats.planned ? Math.round((stats.visits / stats.planned) * 100) : 0;
  return `
    <div class="stats">
      <div class="stat"><b>${stats.visits}</b><small>${plural(stats.visits, 'посещение', 'посещения', 'посещений')}</small></div>
      <div class="stat"><b>${stats.hours}</b><small>${plural(stats.hours, 'час', 'часа', 'часов')} на занятиях</small></div>
      <div class="stat"><b>${stats.streakWeeks}</b><small>${plural(stats.streakWeeks, 'неделя', 'недели', 'недель')} подряд</small></div>
      <div class="stat"><b>${rate}%</b><small>доходишь из ${countLabel(stats.planned, 'записи', 'записей', 'записей')}</small></div>
    </div>`;
}

function goalBar(goal) {
  const pct = Math.min(100, Math.round((goal.done / goal.target) * 100));
  const left = Math.max(0, goal.target - goal.done);
  return `
    <div class="goal">
      <div class="goal-head"><strong>Цель на ${esc(month(new Date().toISOString()))}</strong><span>${goal.done} из ${goal.target}</span></div>
      <div class="meter" role="meter" aria-valuemin="0" aria-valuemax="${goal.target}" aria-valuenow="${goal.done}" aria-label="Посещения за месяц"><i style="width:${pct}%"></i></div>
      <small>${left ? `Ещё ${countLabel(left, 'посещение', 'посещения', 'посещений')} до цели` : 'Цель месяца выполнена'}</small>
    </div>`;
}

function heatmap({ from, weeks, days }) {
  const today = todayKey();
  const level = n => (n >= 3 ? 3 : n);
  const cols = [];
  const months = [];
  for (let w = 0; w < weeks; w += 1) {
    const start = addDays(from, w * 7);
    // Подпись месяца над неделей, в которую попадает его первое число.
    const first = [0, 1, 2, 3, 4, 5, 6].map(d => addDays(start, d)).find(key => dayNumber(key) === 1);
    months.push(first ? `<span style="grid-column:${w + 1}">${esc(month(keyToIso(first)).slice(0, 3))}</span>` : '');
    const cells = [];
    for (let d = 0; d < 7; d += 1) {
      const key = addDays(start, d);
      const n = days[key] ?? 0;
      const future = key > today;
      const label = `${longDate(keyToIso(key))}: ${n ? countLabel(n, 'посещение', 'посещения', 'посещений') : 'нет посещений'}`;
      cells.push(future ? '<i class="cell future"></i>' : `<i class="cell l${level(n)}" role="button" tabindex="0" data-action="heat-cell" data-title="${esc(label)}" title="${esc(label)}"></i>`);
    }
    cols.push(`<span class="heat-col">${cells.join('')}</span>`);
  }
  return `
    <figure class="heat">
      <figcaption>Посещения по дням, последние ${weeks} недель</figcaption>
      <div class="heat-months" style="--weeks:${weeks}">${months.join('')}</div>
      <div class="heat-grid" style="--weeks:${weeks}">${cols.join('')}</div>
      <div class="heat-legend"><span>Меньше</span><i class="cell l0"></i><i class="cell l1"></i><i class="cell l2"></i><i class="cell l3"></i><span>Больше</span></div>
    </figure>`;
}

function bars(list, { labelKey, valueKey = 'count' }) {
  const max = Math.max(1, ...list.map(item => item[valueKey]));
  return `<div class="bars">${list.map(item => `
    <div class="bar-row">
      <span class="bar-label">${esc(item[labelKey])}</span>
      <span class="bar-track"><i style="width:${(item[valueKey] / max) * 100}%"></i></span>
      <b>${item[valueKey]}</b>
    </div>`).join('')}</div>`;
}

async function renderProfile(token) {
  const [user, attendances, clubs, stats] = await Promise.all([api.getMe(), api.listAttendances(), api.getSuggestions(), api.getStats({ period: 'semester' })]);
  if (token !== ui.token) return;
  const recent = attendances.slice(0, 3);
  page(`
    ${mainBar()}
    ${pageHead('Профиль участника', 'Профиль')}
    <div class="person">
      <span class="avatar">${esc(user.firstName.slice(0, 1).toLocaleUpperCase('ru'))}</span>
      <span><strong>${esc(`${user.firstName} ${user.lastName}`.trim())}</strong><small>${esc(user.role)}</small></span>
    </div>
    <div class="section-head"><h2>Моя активность</h2>${stats.isDemo ? '<span class="demo-tag">демо</span>' : ''}</div>
    <p class="muted small sub">За семестр. Считаются только отметки по QR, запись без отметки не засчитывается.</p>
    ${statTiles(stats)}
    ${goalBar(stats.goal)}
    <a class="btn ghost" href="#/stats">Подробная статистика ${icons.chart(20)}</a>
    <h2>Мои интересы</h2>
    <div class="chips wrap">
      ${user.interests.map(item => `<span class="chip lavender">${esc(item)}</span>`).join('')}
      <button class="chip" type="button" data-action="interests">+ Добавить</button>
    </div>
    <p class="muted small">По этим темам собирается подборка на главной.</p>
    <div class="section-head"><h2>Посещения</h2>${attendances.length > 3 ? `<a class="more" href="#/stats">Все ${attendances.length} ${icons.arrowRight(16)}</a>` : ''}</div>
    ${recent.length
      ? `<div class="rows">${recent.map(item => attendanceRow(item)).join('')}</div>`
      : '<p class="muted">Пока посещений нет. Отметься на занятии через QR, и оно появится здесь.</p>'}
    ${clubs.length ? `<h2>Попробовать дальше</h2>
      <div class="rows">${clubs.map(club => row({ href: `#/club/${club.id}`, item: club, title: club.title, meta: esc(club.summary) })).join('')}</div>` : ''}
    ${api.isMock ? '<button class="link center" type="button" data-action="reset">Сбросить демо-данные</button>' : ''}`);
}

function attendanceRow(item) {
  const meta = join([longDate(item.startsAt), 'Присутствие отмечено']);
  if (item.activityId) return row({ href: `#/visit/${item.activityId}`, item, title: item.title, meta });
  return `<div class="row static"><span class="thumb history">${icons.check(22)}</span><span class="row-body"><strong>${esc(item.title)}</strong><small>${meta}</small></span></div>`;
}

async function renderStats(token) {
  const period = ui.statsPeriod;
  const [stats, attendances] = await Promise.all([api.getStats({ period }), api.listAttendances()]);
  if (token !== ui.token) return;
  const periods = [['month', 'Месяц'], ['semester', 'Семестр'], ['all', 'Всё время']];
  const visible = attendances.filter(item => dayKey(item.startsAt) >= stats.from);
  const byMonth = visible.reduce((acc, item) => {
    const key = month(item.startsAt);
    (acc[key] ??= []).push(item);
    return acc;
  }, {});

  page(`
    ${innerBar('Профиль')}
    <div class="section-head"><h1 class="title tight">Моя статистика</h1>${stats.isDemo ? '<span class="demo-tag">демо-данные</span>' : ''}</div>
    <div class="chips" role="group" aria-label="Период">
      ${periods.map(([id, label]) => `<button class="chip ${period === id ? 'on' : ''}" type="button" data-action="stats-period" data-period="${id}" aria-pressed="${period === id}">${label}</button>`).join('')}
    </div>
    ${statTiles(stats)}
    ${heatmap(stats.heatmap)}
    ${goalBar(stats.goal)}
    ${stats.byTopic.length ? `<h2>По темам</h2>${bars(stats.byTopic, { labelKey: 'topic' })}` : ''}
    ${stats.byKind.length ? `<h2>По форматам</h2>${bars(stats.byKind, { labelKey: 'title' })}` : ''}
    <h2>Достижения</h2>
    <div class="badges">${stats.achievements.map(item => `<span class="ach ${item.done ? 'done' : ''}">${item.done ? icons.trophy(20) : icons.clock(20)}<span>${esc(item.title)}</span></span>`).join('')}</div>
    <h2>История посещений</h2>
    ${visible.length ? Object.entries(byMonth).map(([name, list]) => `<h3 class="month">${esc(name)}</h3><div class="rows">${list.map(attendanceRow).join('')}</div>`).join('') : '<p class="muted">За этот период посещений нет.</p>'}
  `, { inner: true });
}

async function openInterests() {
  const [user, options] = await Promise.all([api.getMe(), api.listInterestOptions()]);
  const selected = new Set(user.interests);
  const dialog = openSheet(`
    <div class="sheet-body">
      <div class="sheet-head"><strong>Мои интересы</strong><button class="icon" type="button" data-close aria-label="Закрыть">${icons.close(20)}</button></div>
      <p class="muted">Выбери темы, по ним соберём подборку на главной.</p>
      <div class="chips wrap">${options.map(item => `<button class="chip ${selected.has(item) ? 'lavender' : ''}" type="button" data-interest="${esc(item)}" aria-pressed="${selected.has(item)}">${esc(item)}</button>`).join('')}</div>
      <button class="btn orange" type="button" data-save>Сохранить</button>
    </div>`);
  dialog.querySelectorAll('[data-interest]').forEach(button => button.addEventListener('click', () => {
    const value = button.dataset.interest;
    if (selected.has(value)) selected.delete(value);
    else selected.add(value);
    button.classList.toggle('lavender', selected.has(value));
    button.setAttribute('aria-pressed', String(selected.has(value)));
  }));
  dialog.querySelector('[data-save]').addEventListener('click', async () => {
    await api.setInterests([...selected]);
    dialog.close();
    render();
  });
}

// ---------- 07 Клуб ----------

async function renderClub(id, token) {
  const club = await api.getClub(id).catch(() => null);
  if (token !== ui.token) return;
  if (!club) {
    page(`${innerBar()}<p class="empty">Клуб не найден.</p>`, { inner: true });
    return;
  }
  const next = club.nextEvent;
  page(`
    ${innerBar()}
    <div class="poster ${esc(club.color)} club">
      <span class="mono">${club.eyebrow.split(' / ').map(esc).join(' <i>/</i> ')}</span>
      ${art(club.art, { className: 'poster-art' })}
      <span class="poster-name">${esc(club.title).replace('-', '-<br>')}</span>
    </div>
    <h2>Чем занимается клуб</h2>
    <p class="lead">${esc(club.about)}</p>
    <button class="btn lavender" type="button" data-action="open-url" data-url="${esc(club.chatUrl)}">Открыть чат в Telegram ${icons.arrowUpRight(20)}</button>
    ${next ? `<h2>Ближайшая встреча</h2>
      <div class="rows">${row({ href: `#/activity/${next.id}`, item: next, title: next.title })}</div>` : ''}`, { inner: true });
}

// ---------- Роутер ----------

async function render() {
  const token = ++ui.token;
  const [section = '', id] = location.hash.replace(/^#\/?/, '').split('/');
  const tabRoutes = { '': 'home', catalog: 'catalog', my: 'my', profile: 'profile' };
  const isTab = section in tabRoutes;
  if (isTab) ui.tab = tabRoutes[section];
  if (section === 'visit') ui.tab = 'my';
  if (section === 'stats') ui.tab = 'profile';
  document.body.dataset.screen = section || 'home';
  setBackButton(!isTab, back);
  window.scrollTo(0, 0);

  try {
    if (section === '') await renderHome(token);
    else if (section === 'catalog') renderCatalog(id ?? '');
    else if (section === 'my') await renderMy(token);
    else if (section === 'profile') await renderProfile(token);
    else if (section === 'stats') await renderStats(token);
    else if (section === 'activity') await renderActivity(id, token);
    else if (section === 'visit') await renderVisit(id, token);
    else if (section === 'club') await renderClub(id, token);
    else location.replace('#/');
  } catch (error) {
    console.error(error);
    page(`${mainBar()}<p class="empty">Не удалось загрузить данные.</p><button class="btn ghost" type="button" data-action="retry">Повторить</button>`);
  }
}

root.addEventListener('click', event => {
  const link = event.target.closest('a[href^="#"]');
  if (link) {
    event.preventDefault();
    if (link.dataset.action === 'show-in-calendar') ui.cal.anchor = link.dataset.day;
    const href = link.getAttribute('href');
    // Переход по вкладке начинает новую историю раздела.
    if (link.hasAttribute('data-tab')) {
      ui.depth = 0;
      location.replace(href);
      if (location.hash === href) render();
    } else go(href);
    return;
  }
  const control = event.target.closest('[data-action]');
  if (!control || control.disabled) return;
  const { action } = control.dataset;
  if (action === 'back') back();
  else if (action === 'open-url') openExternal(control.dataset.url);
  else if (action === 'register') doRegister(control.dataset.id, control);
  else if (action === 'cancel') {
    if (confirm('Отменить запись на занятие?')) api.cancelRegistration(control.dataset.id).then(() => { toast('Запись отменена'); render(); });
  } else if (action === 'scan') startScan(control.dataset.id);
  else if (action === 'checkin') quickCheckin();
  else if (action === 'interests') openInterests();
  else if (action === 'retry') render();
  else if (action === 'rec-menu') openRecMenu(control.dataset.id);
  else if (action === 'catalog-type') setCatalogType(control.dataset.type);
  else if (action === 'cal-view') { ui.cal.view = control.dataset.view; updateCalendar(); }
  else if (action === 'cal-shift') shiftCalendar(Number(control.dataset.dir));
  else if (action === 'cal-today') { ui.cal.anchor = todayKey(); updateCalendar(); }
  else if (action === 'cal-public') { ui.cal.showPublic = !ui.cal.showPublic; updateCalendar(); }
  else if (action === 'history-item') toast(control.dataset.title);
  else if (action === 'heat-cell') toast(control.dataset.title);
  else if (action === 'stats-period') { ui.statsPeriod = control.dataset.period; render(); }
  else if (action === 'reset') {
    if (confirm('Удалить демо-записи и посещения из этого браузера?')) api.resetDemo().then(() => { toast('Демо-данные сброшены'); render(); });
  }
});

root.addEventListener('keydown', event => {
  if ((event.key === 'Enter' || event.key === ' ') && event.target.matches('[role="button"][data-action]')) {
    event.preventDefault();
    event.target.click();
  }
});

// Линия «сейчас» в расписании сдвигается раз в минуту.
setInterval(() => { if (document.body.dataset.screen === 'my' && ui.cal.view !== 'list') updateCalendar(); }, 60_000);

window.addEventListener('hashchange', render);
initTelegram();
render();
