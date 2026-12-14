import { observeReach } from './reach.js';
import { clubLogoUrl, courseCover, warmCatalogArt } from './catalog-art.js';
import { checkinOptions, parseCheckinQR } from './checkin.js';
import { reportForm, bindReport } from './report.js';
import * as api from './api/index.js';
import {
  esc, time, longDate, shortDate, calendarDate, internshipTerm, timeRange, dayLabel, weekdayShort, weekdayLong, month,
  dayKey, lastEventDay, todayKey, keyToIso, addDays, weekStart, dayNumber, rangeLabel, countLabel, plural,
} from './format.js';
import { icons } from './icons.js';
import { art, checkMark } from './art.js';
import { inTelegram, initTelegram, setBackButton, haptic, openExternal, canScanQr, scanQr, startParam, requestWriteAccess } from './telegram.js';

const root = document.querySelector('#app');
const TABS = [
  { id: 'home', href: '#/', label: 'Главная', icon: 'home' },
  { id: 'catalog', href: '#/catalog', label: 'Каталог', icon: 'grid' },
  { id: 'my', href: '#/my', label: 'Расписание', icon: 'calendar' },
  { id: 'profile', href: '#/profile', label: 'Профиль', icon: 'user' },
];
const guest = !api.isMock && !inTelegram;
const mainRoute = guest ? '#/catalog' : '#/';
const HTTP_SCREENS = ['', 'catalog', 'my', 'profile', 'activity', 'club', 'course', 'homework', 'visit', 'stats', 'mentors', 'mentor', 'mentor-request', 'credits'];
const KIND_LABEL = { course: 'Урок курса', hackathon: 'Хакатон', internship: 'Стажировка', meetup: 'Митап', club: 'Клуб' };
// Где проходит: редкий фильтр, поэтому не отдельный переключатель, а первый чип ряда со шторкой.
const SCOPES = [
  { id: '', label: 'Неважно', hint: 'В МИСИС и у других организаторов' },
  { id: 'misis', label: 'В МИСИС', hint: 'Курсы, клубы и события ITAM в кампусе' },
  { id: 'external', label: 'Вне вуза', hint: 'Хакатоны и митапы у других организаторов' },
];
// Расписание: месяц с точками по дням и список дня под ним, либо список на две недели.
// Недельная сетка по часам убрана после чекпоинта 2: на телефоне её было не прочитать.
const CAL_VIEWS = [
  { id: 'month', label: 'Месяц' },
  { id: 'list', label: 'Список', days: 14 },
];
const WEEKDAYS = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'];
const monthStart = key => `${key.slice(0, 7)}-01`;
const shiftMonth = (key, n) => { const [y, m] = key.split('-').map(Number); return new Date(Date.UTC(y, m - 1 + n, 1, 12)).toISOString().slice(0, 10); };
const monthTitle = key => capitalize(new Intl.DateTimeFormat('ru', { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(new Date(`${key}T12:00:00Z`)).replace(/\s*г\.$/, ''));

const ui = {
  tab: guest ? 'catalog' : 'home',
  depth: 0,
  token: 0,
  catalogQuery: '',
  catalogType: '',
  catalogScope: '',
  cal: { view: 'month', anchor: todayKey(), selected: todayKey(), showPublic: false },
  statsPeriod: 'semester',
  onboarded: null,
  httpUser: null,
  mentorDirection: '',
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
    location.replace(TABS.find(tab => tab.id === ui.tab)?.href ?? mainRoute);
  }
}

// ---------- Общие куски ----------

// Шапка как в ITAM.Bot: логотип и кнопка «Чекин», которая открывает выбор занятия.
const checkinButton = !guest ? `<button class="checkin-btn" type="button" data-action="checkin">${icons.qr(20)}<span>Чекин</span></button>` : '';
const mainBar = () => `<header class="bar"><a class="logo" href="${mainRoute}" data-tab aria-label="${guest ? 'ITAM, в каталог' : 'ITAM, на главную'}"><img src="./assets/catalog/itam.svg" alt="" width="70" height="22"></a>${checkinButton}</header>`;
const innerBar = (label = 'ITAM') => `<header class="bar"><button class="bar-back" type="button" data-action="back">${icons.arrowLeft(22)}<span>${esc(label)}</span></button>${checkinButton}</header>`;
// Первый аргумент — раздел; капс-надзаголовком он больше не выводится, заголовок и так говорит, где ты.
const pageHead = (_section, title, subtitle = '') => `
  <div class="page-head"><h1 class="title">${esc(title)}</h1>${subtitle ? `<p>${esc(subtitle)}</p>` : ''}</div>`;

const MONTH_SHORT = ['янв', 'фев', 'мар', 'апр', 'май', 'июн', 'июл', 'авг', 'сен', 'окт', 'ноя', 'дек'];
function dateTile(session) {
  const a = dayKey(session.startsAt);
  const b = lastEventDay(session.endsAt);
  const multi = a !== b;
  return `<span class="date-tile ${multi ? 'span' : ''}"><strong>${multi ? `${dayNumber(a)}–${dayNumber(b)}` : dayNumber(a)}</strong><span>${MONTH_SHORT[Number(a.slice(5, 7)) - 1]}</span></span>`;
}

// Статус под названием, как бейджи «По заявке · осталось 5» в ITAM.Bot.
function statusBadge(item) {
  if (!item?.viewer) return '';
  if (item.viewer.attendance) return `<span class="status ok">${icons.check(12)}Присутствие отмечено</span>`;
  if (item.viewer.registration) return `<span class="status ok">${icons.check(12)}Вы записаны</span>`;
  if (item.viewer.planned) return `<span class="status accent">${icons.bookmark(12)}В планах</span>`;
  if (item.origin?.scope === 'external') return `<span class="status">${icons.arrowUpRight(12)}Вне МИСИС</span>`;
  if (api.isMock && ['closed', 'unknown'].includes(item.access?.status)) return `<span class="status">${esc(item.access.label.replace('Только для студентов', 'Только'))}</span>`;
  if (api.isMock && item.access?.status === 'yours') return `<span class="status accent">${icons.home(12)}Твой институт</span>`;
  if (api.isMock && item.access?.status === 'priority') return `<span class="status accent">${esc(item.access.label)}</span>`;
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
  if (!session.room) return session.building ?? '';
  if (!session.building) return `ауд. ${session.room}`;
  const letter = session.building.startsWith('Корпус ') ? session.building.slice(7) : null;
  if (short && letter) return `${letter}-${session.room}`;
  return `${session.building}, ауд. ${session.room}`;
}

function clubLogo(id, className = 'club-logo') {
  const src = clubLogoUrl(id);
  return src ? `<img class="${className}" src="${src}" alt="">` : '';
}

// До загрузки или при ошибке остаётся видна подпись. Логотипы могут быть прозрачными.
root.addEventListener('load', event => {
  if (event.target.matches('.thumb .club-logo, .thumb .cover-img, .cover-main')) event.target.parentElement?.classList.add('art-ready');
}, true);

function fitCover(src, label) {
  return `<span class="cover-fit">
    <span class="cover-word" aria-hidden="true">${esc(label)}</span>
    <img class="cover-bg" src="${esc(src)}" alt="" aria-hidden="true">
    <img class="cover-main" src="${esc(src)}" alt="">
  </span>`;
}

const pills = list => `<span class="pills">${list.filter(Boolean).map(text => `<span class="pill">${esc(text)}</span>`).join('')}</span>`;

const demoMark = item => {
  const demo = api.withImports ? item.external && item.isDemo !== false : !api.isMock && item.isDemo;
  return demo ? '<span class="demo-tag">демо</span>' : '';
};

function thumb(item) {
  const photo = courseCover(item.id) || item.cover;
  const image = photo ? `<img class="cover-img" src="${esc(photo)}" alt="">` : clubLogo(item.id);
  const letter = (item.topic || item.title || '').trim().slice(0, 1);
  return `<span class="thumb ${esc(item.color)} ${photo ? 'photo' : ''}">
    <span class="monogram" aria-hidden="true">${esc(letter)}</span>${image}
  </span>`;
}

// У событий с датой слева плитка даты, у клубов и стажировок — обложка.
function row({ href, item, title, meta, action, tag = '' }) {
  // У внешних событий в строке есть плашка «Вне МИСИС», стрелка в мета-строке не нужна.
  if (meta === undefined) meta = itemMeta(item, { tile: Boolean(item.session), extMark: !item.origin });
  const attrs = href ? `href="${esc(href)}"` : `role="button" tabindex="0" data-action="${esc(action)}"`;
  const lead = item.session?.startsAt ? dateTile(item.session) : thumb(item);
  return `<a class="row" ${attrs}>${lead}<span class="row-body">${tag}<strong>${esc(title)}</strong><small>${meta}</small>${statusBadge(item)}${demoMark(item)}</span>${icons.arrowRight(18)}</a>`;
}

const capitalize = text => text.slice(0, 1).toLocaleUpperCase('ru') + text.slice(1);
const dot = '<i class="dot">·</i>';
const join = parts => [...new Set(parts.filter(Boolean))].map(esc).join(', ');
const isMultiDay = s => dayKey(s.startsAt) !== lastEventDay(s.endsAt);

function dateSpan(s) {
  if (!isMultiDay(s)) return shortDate(s.startsAt);
  const a = dayKey(s.startsAt);
  const b = lastEventDay(s.endsAt);
  return a.slice(0, 7) === b.slice(0, 7) ? `${dayNumber(a)}–${shortDate(keyToIso(b))}` : `${shortDate(s.startsAt)} – ${shortDate(keyToIso(b))}`;
}

// Короткая строка под названием, своя для каждой категории.
// tile: дата уже показана плиткой слева, в строке остаются время, место и сроки.
function itemMeta(item, { withTime = true, tile = false, extMark = true } = {}) {
  const external = item.external && extMark ? ` <span class="ext">${icons.arrowUpRight(12)}</span>` : '';
  const s = item.session;
  let parts;
  if (item.kind === 'internship') parts = [internshipTerm(item), item.organizer, item.format];
  else if (!s && item.kind === 'hackathon' && (item.deadlineOn || item.startsOn)) parts = [internshipTerm(item), item.format];
  else if (!s) parts = [item.deadline && `Заявки до ${shortDate(item.deadline)}`, item.organizer];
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

function page(content, { inner = false, className = '', bare = false } = {}) {
  const withoutTabs = bare || guest;
  root.innerHTML = `<div class="screen ${inner ? 'inner' : ''} ${withoutTabs ? 'bare' : ''} ${className}">${content}</div>${withoutTabs ? '' : tabbar()}`;
}

// Карусели листают пальцем: Mini App открывают с телефона, стрелки не нужны.
function section(title, { more, href, count } = {}) {
  const all = `Все${count ? ` ${count}` : ''}`;
  const link = href ? `<a class="more" href="${esc(href)}" data-tab>${all}</a>` : more ? `<button class="more" type="button" ${more}>${all}</button>` : '';
  return `<div class="section-head"><h2>${esc(title)}</h2>${link}</div>`;
}

// Карточка курса с настоящей обложкой — в каталоге и на главной.
function courseCard(item) {
  const photo = courseCover(item.id) || item.cover;
  return `
    <a class="course" href="#/course/${esc(item.id)}">
      <span class="course-art ${esc(item.color)} ${photo ? 'photo' : ''}">${photo ? fitCover(photo, item.topic || item.title) : `<span class="cover-word">${esc(item.topic)}</span>`}</span>
      <span class="course-body"><strong>${esc(item.title)}</strong><small>${join([item.level, item.topic])}</small>${courseStatus(item)}${demoMark(item)}</span>
    </a>`;
}

// ---------- Рекомендации ----------

const REASON_ICON = { interest: 'sparkle', institute: 'home', history: 'check', deadline: 'flag', soon: 'clock', popular: 'users', explore: 'sparkle' };
const recCache = new Map();

function recCard(rec) {
  const item = rec.activity;
  recCache.set(item.id, rec);
  const reason = rec.reasons[0];
  // Обложка как пост ITAM: тёмная со свечением; у урока курса — настоящая обложка, если она пришла.
  const photo = item.cover || courseCover(item.course?.id ?? item.courseId) || item.course?.cover;
  const art = photo
    ? fitCover(photo, item.course?.title || item.title)
    : clubLogo(item.clubId ?? item.id, 'pick-logo');
  return `
    <article class="pick">
      <a class="pick-link" href="#/activity/${esc(item.id)}">
        <span class="pick-cover ${photo ? 'photo' : ''}">${art}<span class="pick-kind">${esc(KIND_LABEL[item.kind])}</span></span>
        <span class="pick-body">
          <strong>${esc(item.title)}</strong>
          <small>${itemMeta(item, { withTime: false })}</small>
          ${item.viewer?.registration || item.viewer?.planned ? statusBadge(item) : ''}
          ${reason ? `<span class="pick-why">${esc(reason.text)}</span>` : ''}${demoMark(item)}
        </span>
      </a>
      <button class="pick-more" type="button" data-action="rec-menu" data-id="${esc(item.id)}" aria-label="Почему в подборке и настройки">${icons.more(20)}</button>
    </article>`;
}

// Интересы для подписи под подборкой; запоминаем, чтобы обновление подборки не теряло подпись.
let recInterests = [];
const recsNote = () => (recInterests.length
  ? `<p class="recs-note">По интересам: ${esc(recInterests.slice(0, 4).join(', '))}${recInterests.length > 4 ? ' и др.' : ''} · <button class="link" type="button" data-action="interests">изменить</button></p>`
  : `<p class="recs-note">По вашим посещениям и популярному в ITAM · <button class="link" type="button" data-action="interests">выбрать интересы</button></p>`);

function recsBlock(recs, { title = 'Подобрали для вас' } = {}) {
  recCache.clear();
  if (!recs.length) {
    return `${section(title)}
      <div class="cold">
        ${icons.sparkle(22)}
        <span><strong>Подборка пока пустая</strong><small>Отметь интересы, и здесь появятся курсы, хакатоны и митапы по ним.</small></span>
        <button class="chip on" type="button" data-action="interests">Выбрать интересы</button><a class="more" href="#/catalog" data-tab>Открыть каталог</a>
      </div>`;
  }
  return `${section(title)}${recsNote()}
    <div class="picks" id="picks">${recs.map(recCard).join('')}</div>`;
}

let recRefreshToken = 0;
async function refreshRecommendations() {
  const target = document.querySelector('#home-recommendations');
  if (!target) return;
  const token = ++recRefreshToken;
  try {
    const recs = await api.getRecommendations();
    if (token === recRefreshToken && target.isConnected) target.innerHTML = recsBlock(recs);
  } catch {
    if (token === recRefreshToken && target.isConnected) await render();
  }
}

function openRecMenu(id) {
  const rec = recCache.get(id);
  if (!rec) return;
  const dialog = openSheet(`
    <div class="sheet-body">
      <div class="sheet-head"><strong>Почему это в подборке</strong><button class="icon" type="button" data-close aria-label="Закрыть">${icons.close(20)}</button></div>
      <p class="muted">${esc(rec.activity.title)}</p>
      <ul class="reasons">${rec.reasons.map(reason => `<li>${icons[REASON_ICON[reason.type] ?? 'sparkle'](18)}<span>${esc(reason.text)}</span></li>`).join('')}</ul>
      <p class="hint" role="alert" hidden></p>
      <button class="btn ghost" type="button" data-hide>Не интересно ${icons.close(20)}</button>
      <button class="btn ghost" type="button" data-tune>Изменить интересы ${icons.sparkle(20)}</button>
    </div>`);
  dialog.querySelector('[data-hide]').addEventListener('click', async event => {
    const button = event.currentTarget;
    const notice = dialog.querySelector('[role="alert"]');
    button.disabled = true;
    notice.hidden = true;
    try {
      await api.sendRecommendationFeedback(id, 'not_interested');
    } catch (error) {
      notice.textContent = error.message;
      notice.hidden = false;
      button.disabled = false;
      return;
    }
    dialog.close();
    haptic('light');
    await refreshRecommendations();
    const undo = async () => {
      try {
        await api.sendRecommendationFeedback(id, 'undo');
        await refreshRecommendations();
      } catch (error) {
        toast(error.message, { actionLabel: 'Вернуть', onAction: undo });
      }
    };
    toast('Скрыли из подборки', { actionLabel: 'Вернуть', onAction: undo });
  });
  dialog.querySelector('[data-tune]').addEventListener('click', () => {
    dialog.close();
    openInterests().catch(error => toast(error.message));
  });
}

// ---------- 01 / 08 Главная ----------

// Карточка крупного события. Без своей картинки — обложка из вида события и дат в цвете события.
function featureCard(item) {
  const s = item.session;
  const started = new Date(s.startsAt) <= new Date() && new Date() < new Date(s.endsAt);
  const closes = item.deadline && new Date(item.deadline) > new Date() ? `Заявки до ${shortDate(item.deadline)}` : '';
  const seats = item.byApplication ? `По заявке${item.seatsLeft ? ` · осталось ${item.seatsLeft}` : ''}` : '';
  const note = item.viewer?.registration || item.viewer?.planned ? statusBadge(item)
    : started ? '<span class="badge mint">Идёт сейчас</span>'
      : closes || seats ? `<span class="hero-note">${esc(closes || seats)}</span>` : '';
  const [kind] = (item.eyebrow ?? '').split(' / ');
  const cover = item.cover
    ? `<img class="feature-cover" draggable="false" src="${esc(item.cover)}" alt="">`
    : `<span class="feature-cover feature-art ${esc(item.color ?? 'lavender')}" aria-hidden="true"><span>${esc(kind || 'Событие')}</span><b>${esc(dateSpan(s))}</b></span>`;
  const when = isMultiDay(s) ? dateSpan(s) : `${capitalize(dayLabel(s.startsAt))}, ${time(s.startsAt)}`;
  return `
    <a class="feature" draggable="false" href="#/activity/${esc(item.id)}">
      ${cover}
      <span class="feature-body">
        <strong class="feature-title">${esc(item.title)}</strong>
        <span class="feature-meta"><small>${join([when, place(s, { short: true })])}</small>${note}</span>
      </span>
    </a>`;
}

function featureCarousel(cards) {
  if (!cards.length) return '';
  const controls = cards.length > 1 ? `
    <div class="feature-dots" aria-hidden="true">
      ${cards.map((_, i) => `<span class="${i === 0 ? 'current' : ''}"></span>`).join('')}
    </div>
    <span class="sr-only" aria-live="polite" aria-atomic="true">Событие 1 из ${cards.length}</span>` : '';
  return `${pageHead('', 'Скоро')}
    <section class="feature-carousel" aria-label="Скоро">
      <div class="features" id="home-features">${cards.join('')}</div>
      ${controls}
    </section>`;
}

function bindFeatureCarousel(carousel) {
  const track = carousel.querySelector('.features');
  const dots = carousel.querySelectorAll('.feature-dots span');
  const status = carousel.querySelector('[aria-live]');
  let current = 0;
  function update() {
    if (!track.clientWidth) return;
    const index = Math.max(0, Math.min(dots.length - 1, Math.round(track.scrollLeft / track.clientWidth)));
    if (index === current) return;
    dots[current].classList.remove('current');
    dots[index].classList.add('current');
    current = index;
    status.textContent = `Событие ${index + 1} из ${dots.length}`;
  }
  function move(delta) {
    const behavior = matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth';
    track.scrollTo({ left: (current + delta) * track.clientWidth, behavior });
  }
  track.addEventListener('scroll', update, { passive: true });
  carousel.addEventListener('keydown', event => {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
    event.preventDefault();
    const delta = event.key === 'ArrowLeft' ? -1 : 1;
    const slide = track.children[current + delta];
    if (slide) {
      slide.focus({ preventScroll: true });
      move(delta);
    }
  });
}

async function renderHome(token) {
  const [home, me] = await Promise.all([api.getHome(), api.getMe().catch(() => null)]);
  if (token !== ui.token) return;
  recInterests = me?.interests ?? [];
  const { upcoming } = home;
  // Как в ITAM.Bot: наверху — крупные события ITAM каруселью. Нет крупных событий — блока нет.
  const highlights = home.highlights ?? (home.highlight ? [home.highlight] : []);
  const cards = highlights.filter(item => item.session).map(featureCard);
  const soon = featureCarousel(cards);
  const nextLesson = upcoming?.session
    ? `<h2>Ближайшее занятие</h2><div class="rows">${row({ href: `#/activity/${upcoming.id}`, item: upcoming, title: upcoming.title })}</div>` : '';

  const services = home.services.filter(service => service.route || service.url).map(service => `
    <a class="tile" ${service.route ? `href="${esc(service.route)}"` : `role="button" tabindex="0" data-action="open-url" data-url="${esc(service.url)}"`}>
      <span class="tile-icon ${esc(service.icon)}">${icons[service.icon](22)}</span><strong>${esc(service.title)}</strong>
    </a>`).join('');

  const courses = home.courses?.length ? `
    ${section('Курсы', { href: '#/catalog/course', count: home.courses.length })}
    <div class="courses" id="home-courses">${home.courses.map(courseCard).join('')}</div>` : '';
  const fresh = home.newEvents.length ? `
    ${section('Ещё события', { href: '#/catalog' })}
    <div class="rows">${home.newEvents.map(item => row({ href: `#/activity/${item.id}`, item, title: item.title })).join('')}</div>` : '';

  page(`
    ${mainBar()}
    ${soon}
    <nav class="tiles" aria-label="Сервисы ITAM">${services}</nav>
    <div class="home-recommendations" id="home-recommendations">${recsBlock(home.recommendations)}</div>
    ${nextLesson}
    ${home.homework.length ? `<h2>Задания</h2><div class="rows">${home.homework.map(homeworkRow).join('')}</div>` : ''}
    ${courses}
    ${fresh}`);
  if (cards.length > 1) bindFeatureCarousel(root.querySelector('.feature-carousel'));
}

// ---------- 02 Каталог ----------

function renderCatalog(category = '') {
  ui.catalogType = category;
  page(`
    ${mainBar()}
    ${pageHead('', 'Каталог')}
    ${guest ? `<nav class="tiles" aria-label="Сервисы ITAM"><a class="tile" href="#/mentors"><span class="tile-icon chat">${icons.chat(22)}</span><strong>Менторы</strong></a></nav>` : ''}
    <label class="search">
      ${icons.search(22)}
      <span class="sr-only">Поиск по каталогу</span>
      <input id="catalog-query" type="search" placeholder="Название, тема или формат" autocomplete="off" enterkeyhint="search" value="${esc(ui.catalogQuery)}">
    </label>
    <div class="chips" role="group" aria-label="Фильтры каталога" id="catalog-chips">${catalogScopeChip()}</div>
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

// Победы участников с itatmisis.ru и путь к перезачёту своей.
function winsCard(wins, fromMisis) {
  if (!wins) return '';
  const medal = place => ['', '1 место', '2 место', '3 место'][place] ?? `${place} место`;
  return `
    <section class="wins">
      <div class="wins-head"><span class="tile-icon">${icons.trophy(22)}</span><span><strong>${wins.prizeResults} призовых результатов</strong><small>у участников ITAM с ${wins.since} года</small></span></div>
      <ul>${wins.latest.map(w => `<li><b>${esc(medal(w.place))}</b><span>${esc(w.team)} · ${esc(w.event)}<small>${esc(w.track)}</small></span></li>`).join('')}</ul>
      ${fromMisis && !guest ? `<a class="btn ghost" href="#/credits/new">Засчитать свою победу в учёбу ${icons.arrowRight(20)}</a>` : ''}
    </section>`;
}

function teamFinderPromo(teamFinder) {
  if (!teamFinder?.url) return '';
  return `
    <a class="promo" role="button" tabindex="0" data-action="open-url" data-url="${esc(teamFinder.url)}">
      <span class="promo-icon">${icons.users(24)}</span>
      <span class="promo-body"><strong>Ищешь команду? ${esc(teamFinder.title)}</strong><small>${esc(teamFinder.description)}</small></span>
      ${icons.arrowUpRight(20)}
    </a>`;
}

function catalogScopeChip() {
  const scope = SCOPES.find(item => item.id === ui.catalogScope) ?? SCOPES[0];
  return `<button class="chip scope ${scope.id ? 'set' : ''}" type="button" data-action="catalog-scope-menu" aria-haspopup="dialog" aria-label="Где проходит: ${scope.label}">${scope.id ? scope.label : 'Где проходит'}${icons.chevronDown(16)}</button><span class="chips-sep" aria-hidden="true"></span>`;
}

let catalogToken = 0;
async function updateCatalog() {
  const token = ++catalogToken;
  const target = document.querySelector('#catalog-results');
  const chips = document.querySelector('#catalog-chips');
  if (!target) return;
  const data = await api.getCatalog({ query: ui.catalogQuery, category: ui.catalogType, scope: ui.catalogScope }).catch(error => {
    if (token === catalogToken && target.isConnected) {
      target.innerHTML = `<p class="empty">${esc(error.message)}</p><button class="btn ghost" type="button" data-action="retry">Повторить</button>`;
    }
    return null;
  });
  if (!data || token !== catalogToken || !target.isConnected) return;
  const { categories, counts, sections, teamFinder, wins, fromMisis } = data;
  chips.innerHTML = catalogScopeChip() + [{ id: '', short: 'Все' }, ...categories.filter(type => counts[type.id] || ui.catalogType === type.id)].map(type => {
    const on = ui.catalogType === type.id;
    return `<button class="chip ${on ? 'on' : ''}" type="button" data-action="catalog-type" data-type="${type.id}" aria-pressed="${on}">${esc(type.short)}</button>`;
  }).join('');
  chips.querySelector('.on')?.scrollIntoView({ inline: 'nearest', block: 'nearest' });

  // Рекомендации в каталоге: в каждом разделе подходящее по интересам стоит выше, дальше — всё остальное.
  const recs = await api.getRecommendations({ limit: 20 }).catch(() => []);
  if (token !== catalogToken || !target.isConnected) return;
  const reasonById = new Map(recs.map(rec => [rec.activity.id, rec.reasons[0]?.text ?? 'Подходит по интересам']));
  const recTag = item => (reasonById.has(item.id) ? `<span class="rec-tag">${icons.sparkle(12)}${esc(reasonById.get(item.id))}</span>` : '');
  const byRec = items => items.map((item, i) => [item, i]).sort(([a, i], [b, j]) => (reasonById.has(b.id) - reasonById.has(a.id)) || i - j).map(([item]) => item);

  const all = !ui.catalogType;
  const limit = all ? 3 : Infinity;
  const head = s => (all ? section(s.title, { more: `data-action="catalog-type" data-type="${s.id}"`, count: s.items.length > limit || s.id === 'course' ? s.items.length : 0, nav: s.id === 'course' ? 'catalog-courses' : '' }) : '');

  const parts = sections.map(s => {
    if (s.id === 'course') {
      return `${head(s)}<div class="courses ${all ? '' : 'grid'}" id="catalog-courses">${byRec(s.items).map(courseCard).join('')}</div>`;
    }
    const list = (s.id === 'club' ? s.items : byRec(s.items)).slice(0, limit);
    const rows = s.id === 'club'
      ? list.map(club => row({ href: `#/club/${club.id}`, item: club, title: club.title, meta: '' }))
      : list.map(item => row({ href: `#/activity/${item.id}`, item, title: item.title, tag: recTag(item) }));
    const promo = s.id === 'hackathon' ? teamFinderPromo(teamFinder) : '';
    const winsBlock = s.id === 'hackathon' && !all ? winsCard(wins, fromMisis) : '';
    const note = s.id === 'internship' && !all ? '<p class="hint small">Стажировки не попадают в расписание. Уточняй сроки на странице программы.</p>' : '';
    return `${head(s)}${!all ? promo : ''}${note}<div class="rows">${rows.join('')}</div>${all ? promo : ''}${winsBlock}`;
  });

  if (!sections.length && ui.catalogType === 'hackathon' && teamFinder?.url) {
    parts.push('<p class="empty">По запросу хакатонов нет.</p>', teamFinderPromo(teamFinder));
  }
  const scopeNote = ui.catalogScope === 'external' && !ui.catalogType
    ? '<p class="hint small">Регистрация на внешние события — у организатора. Стажировки можно сохранить в планы, но в расписание они не попадут.</p>' : '';
  const warning = data.feedUnavailable && ui.catalogScope !== 'misis'
    ? '<p class="hint small">Не удалось обновить внешние события. Показаны доступные карточки.</p>' : '';
  target.innerHTML = warning + (parts.length ? scopeNote + parts.join('') : '<p class="empty">Ничего не нашлось. Попробуй другое слово или категорию «Все».</p>');
}

// ---------- 03 Карточка занятия ----------

function emptyIfNotFound(error, fallback = null) {
  if (error.code === 'NOT_FOUND' || error.status === 404) return fallback;
  throw error;
}

async function renderActivity(id, token) {
  const [activity, similarResult] = await Promise.all([
    api.getActivity(id).catch(emptyIfNotFound),
    api.getSimilar(id).then(items => ({ items }), error => ({ error })),
  ]);
  const course = activity?.courseId && !activity.viewer.registration
    ? await api.getCourse(activity.courseId).catch(emptyIfNotFound)
    : null;
  if (token !== ui.token) return;
  if (!activity) {
    page(`${innerBar()}<p class="empty">Занятие не найдено.</p>`, { inner: true });
    return;
  }
  trackSignal(activity.courseId ? 'course' : 'activity', activity.courseId || id, 'view');
  const s = activity.session;
  const { registration, attendance } = activity.viewer;
  const [kind] = activity.eyebrow.split(' / ');
  const deadlinePassed = activity.deadline && new Date(activity.deadline) <= new Date();

  let action;
  if (activity.external) {
    const label = activity.kind === 'internship' ? 'Открыть программу' : 'Перейти к организатору';
    action = activity.externalUrl
      ? `<button class="btn orange" type="button" data-action="open-url" data-external-id="${esc(id)}" data-url="${esc(activity.externalUrl)}">${label} ${icons.arrowUpRight(20)}</button>`
      : `<button class="btn ghost" type="button" disabled>Ссылка организатора появится позже</button><p class="hint">${activity.kind === 'internship' ? 'Отклик проходит на странице работодателя.' : 'Регистрация на внешние события проходит у организатора.'}</p>`;
  } else if (attendance) {
    action = `<a class="btn mint" href="#/visit/${esc(activity.id)}">Присутствие отмечено ${icons.arrowRight(20)}</a>`;
  } else if (registration) {
    const status = registration.via === 'course' ? 'Вы на курсе' : 'Вы записаны';
    action = `<a class="btn orange" href="#/my" data-tab data-action="show-in-calendar" data-day="${esc(s ? dayKey(s.startsAt) : todayKey())}">${status} · В расписании ${icons.arrowRight(20)}</a>`;
    if (registration.via !== 'course') {
      action += `<button class="link" type="button" data-action="cancel" data-id="${esc(activity.id)}">Отменить запись</button>`;
    }
  } else if (activity.courseId) {
    action = course?.enrollmentOpen
      ? `<button class="btn orange" type="button" data-action="enroll" data-course="${esc(activity.courseId)}">Записаться на курс ${icons.arrowRight(20)}</button>`
      : '<button class="btn ghost" type="button" disabled>Набор на курс закрыт</button>';
  } else if (activity.registrationState === 'disabled') {
    action = '<button class="btn ghost" type="button" disabled>Запись недоступна</button>';
  } else if (activity.registrationState === 'closed' || deadlinePassed) {
    action = '<button class="btn ghost" type="button" disabled>Приём заявок закрыт</button>';
  } else if (api.isMock && activity.access?.status === 'unknown') {
    action = `<button class="btn orange" type="button" data-action="education">Указать институт ${icons.arrowRight(20)}</button><p class="hint">${esc(activity.access.hint)}.</p>`;
  } else if (api.isMock && activity.access?.status === 'closed') {
    action = `<button class="btn ghost" type="button" disabled>${esc(activity.access.label)}</button>`;
  } else if (activity.registrationState === 'full') {
    action = '<button class="btn ghost" type="button" disabled>Свободных мест нет</button>';
  } else {
    const label = { course: 'Записаться на занятие', hackathon: 'Зарегистрироваться' }[activity.kind] ?? 'Записаться на встречу';
    action = `<button class="btn orange" type="button" data-action="register" data-id="${esc(activity.id)}">${label} ${icons.arrowRight(20)}</button>`;
  }
  for (const other of activity.sessions ?? []) {
    if (other.checkedInAt && other.id !== s?.id) {
      action += `<a class="btn mint" href="#/visit/${esc(activity.id)}/${esc(other.id)}">Посещено · ${shortDate(other.startsAt)} ${time(other.startsAt)}</a>`;
    }
  }
  const planned = activity.viewer.planned;
  const canPlan = planned || !api.isMock || (api.withImports && activity.external && activity.isDemo === false) || (s && ['hackathon', 'meetup'].includes(activity.kind) && !registration && !attendance && !deadlinePassed && !['closed', 'unknown'].includes(activity.access?.status));
  if (canPlan) {
    action += planned
      ? `<button class="btn lavender" type="button" data-action="unplan" data-id="${esc(activity.id)}">В планах · убрать ${icons.bookmark(20)}</button>`
      : `<button class="btn ghost" type="button" data-action="plan" data-id="${esc(activity.id)}">Добавить в планы ${icons.bookmark(20)}</button>`;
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
    const location = place(s);
    if (location || s.previousRoom) facts.push(`<li>${icons.pin(22)}<span><small>Где</small>${esc(location)}${s.previousRoom ? `<em>Перенесли из ауд. ${esc(s.previousRoom)}</em>` : ''}</span></li>`);
  }
  if (activity.guestPass) facts.push(`<li>${icons.user(22)}<span><small>Проход в корпус</small>Нужен гостевой пропуск</span></li>`);
  if (activity.deadline) facts.push(`<li>${icons.flag(22)}<span><small>Заявки до</small>${longDate(activity.deadline)}, ${time(activity.deadline)}${deadlinePassed ? '<em>Приём закрыт</em>' : ''}</span></li>`);
  else if (activity.deadlineOn) facts.push(`<li>${icons.flag(22)}<span><small>Заявки до</small>${calendarDate(activity.deadlineOn)}</span></li>`);
  else if (activity.kind === 'internship') facts.push(`<li>${icons.flag(22)}<span><small>Приём заявок</small>Срок подачи не указан</span></li>`);
  if (activity.teamSize) facts.push(`<li>${icons.users(22)}<span><small>Команда</small>${esc(activity.teamSize)}</span></li>`);
  if (activity.format && (!s || activity.kind !== 'hackathon')) facts.push(`<li>${icons.briefcase(22)}<span><small>Формат</small>${esc(activity.format)}</span></li>`);
  if (activity.startsOn) facts.push(`<li>${icons.clock(22)}<span><small>Старт</small>${calendarDate(activity.startsOn)}</span></li>`);
  else if (activity.startLabel) facts.push(`<li>${icons.clock(22)}<span><small>Старт</small>${esc(activity.startLabel)}</span></li>`);
  if (api.isMock && !activity.external && activity.access) {
    facts.push(`<li>${icons.home(22)}<span><small>Кому доступно</small>${esc(activity.access.label)}${activity.audience ? `<em class="plain">${esc(activity.audience)}</em>` : ''}</span></li>`);
  } else if (!activity.teamSize && activity.audience) facts.push(`<li>${icons.user(22)}<span><small>Для кого</small>${esc(activity.audience)}</span></li>`);
  const sourceOnly = activity.external && activity.sourceName === activity.organizer;
  if (!activity.courseId) facts.push(`<li>${activity.origin.scope === 'external' ? icons.arrowUpRight(22) : icons.home(22)}<span><small>${sourceOnly ? 'Источник' : 'Организатор'}</small>${esc(activity.origin.name)}<em class="plain">${activity.origin.scope === 'external' ? 'Вне МИСИС · условия по ссылке' : 'В МИСИС'}</em></span></li>`);

  page(`
    ${innerBar()}
    <div class="poster ${esc(activity.color)} ${activity.cover ? 'photo' : ''}">
      ${activity.cover ? `<img class="poster-image" src="${esc(activity.cover)}" alt="">` : ''}
      ${pills([kind, s?.startsAt ? shortDate(s.startsAt) : '', activity.clubId ? '' : activity.series])}
      ${activity.cover ? '' : clubLogo(activity.clubId, 'poster-logo')}
      <h1 class="poster-title">${esc(activity.title)} ${demoMark(activity)}</h1>
    </div>
    <p class="lead">${esc(activity.description)}</p>
    <ul class="facts">${facts.join('')}</ul>
    ${activity.course ? `<div class="rows">${linkRow({ href: `#/course/${activity.course.id}`, icon: 'book', title: activity.course.title, meta: 'Все уроки и задания курса' })}</div>` : ''}
    <div class="actions">${action}</div>
    ${similarResult.items?.length ? `<h2>Похожее</h2><div class="rows">${similarResult.items.map(item => row({ href: `#/activity/${item.id}`, item, title: item.title })).join('')}</div>` : ''}
    ${similarResult.error && similarResult.error.code !== 'NOT_FOUND' ? '<p class="hint">Не удалось загрузить похожие события.</p><button class="btn ghost" type="button" data-action="retry">Повторить</button>' : ''}`, { inner: true });
}

async function doRegister(id, button) {
  button.disabled = true;
  try {
    await api.register(id);
    haptic('success');
    toast('Вы записаны');
    if (api.isMock) {
      const activity = await api.getActivity(id);
      ui.tab = 'my';
      if (activity.session) ui.cal.anchor = ui.cal.selected = dayKey(activity.session.startsAt);
      go('#/my');
    } else render();
  } catch (error) {
    haptic('error');
    toast(error.message);
    if (button.isConnected && ['REGISTRATION_FULL', 'REGISTRATION_CLOSED', 'REGISTRATION_DISABLED'].includes(error.code)) render();
    else button.disabled = false;
  }
}

// ---------- 04 Расписание ----------

function calRange() {
  const { view, anchor } = ui.cal;
  if (view === 'list') {
    const from = weekStart(anchor);
    return { from, to: addDays(from, 13) };
  }
  // Месяц целыми неделями: с понедельника первой недели до воскресенья последней.
  const first = monthStart(anchor);
  const last = addDays(shiftMonth(first, 1), -1);
  return { from: weekStart(first), to: addDays(weekStart(last), 6) };
}

function shiftCalendar(direction) {
  if (ui.cal.view === 'list') {
    ui.cal.anchor = addDays(weekStart(ui.cal.anchor), direction * 14);
  } else {
    ui.cal.anchor = shiftMonth(ui.cal.anchor, direction);
    const today = todayKey();
    ui.cal.selected = monthStart(today) === monthStart(ui.cal.anchor) ? today : monthStart(ui.cal.anchor);
  }
  updateCalendar();
}

async function renderMy(token) {
  page(`
    ${mainBar()}
    ${pageHead('', 'Расписание', 'Уроки твоих курсов и события, на которые ты записан. Остальное — в «Афише ITAM»')}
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
        <span><i class="dot-mine"></i>Мои</span>
        <span><i class="dot-deadline"></i>Дедлайны</span>
        <button class="toggle" type="button" data-action="cal-public" aria-pressed="${ui.cal.showPublic}"><i class="dot-public"></i>Афиша ITAM</button>
      </div>
    </div>
    <div id="cal-body">${loading()}</div>`, { className: 'wide' });
  if (token === ui.token) await updateCalendar();
}

let calToken = 0;
async function updateCalendar() {
  const token = ++calToken;
  const body = document.querySelector('#cal-body');
  if (!body) return;
  const { from, to } = calRange();

  document.querySelector('#cal-range').textContent = ui.cal.view === 'list' ? rangeLabel(from, to) : monthTitle(ui.cal.anchor);
  document.querySelectorAll('[data-action="cal-view"]').forEach(button => button.setAttribute('aria-selected', String(button.dataset.view === ui.cal.view)));
  document.querySelector('[data-action="cal-public"]').setAttribute('aria-pressed', String(ui.cal.showPublic));
  const data = await api.getCalendarWindow({ from, to }).catch(error => {
    if (token === calToken && body.isConnected) {
      document.querySelector('#cal-next').replaceChildren();
      body.innerHTML = `<p class="empty">${esc(error.message)}</p><button class="btn ghost" type="button" data-action="retry-calendar">Повторить</button>`;
    }
    return null;
  });
  if (!data || token !== calToken || !body.isConnected) return;
  const items = data.items.filter(item => item.mine || ui.cal.showPublic);
  const deadlines = data.deadlines.filter(item => item.mine || ui.cal.showPublic);
  document.querySelector('#cal-next').innerHTML = roomNotice(data.next);
  const days = [];
  for (let key = from; key <= to; key = addDays(key, 1)) days.push(key);

  body.innerHTML = ui.cal.view === 'list' ? agenda(days, items, deadlines) : monthView(days, items, deadlines);
}

// Перенос аудитории у ближайшего занятия — единственное, что про него важно знать заранее.
function roomNotice(next) {
  const s = next?.session;
  if (!s?.previousRoom) return '';
  return `<div class="notice">${icons.pin(22)}<span><strong>Изменилась аудитория: ${esc(next.title)}</strong><small>${esc(`ауд. ${s.previousRoom} → ${place(s, { short: true })}, ${dayLabel(s.startsAt)}, ${time(s.startsAt)}`)}</small></span></div>`;
}


const isAllDay = item => isMultiDay(item) || (new Date(item.endsAt) - new Date(item.startsAt)) >= 12 * 3.6e6;

// Месяц: сетка дней с точками событий, под ней — список выбранного дня.
function monthView(days, items, deadlines) {
  const today = todayKey();
  const selected = ui.cal.selected ?? today;
  const currentMonth = monthStart(ui.cal.anchor);
  const onDay = key => items.filter(item => dayKey(item.startsAt) <= key && lastEventDay(item.endsAt) >= key);
  const cells = days.map(key => {
    const list = onDay(key);
    const dots = [
      list.some(item => item.mine) ? '<i class="dot-mine"></i>' : '',
      list.some(item => !item.mine) ? '<i class="dot-public"></i>' : '',
      deadlines.some(item => dayKey(item.date) === key) ? '<i class="dot-deadline"></i>' : '',
    ].join('');
    const cls = ['month-day', monthStart(key) !== currentMonth ? 'out' : '', key === today ? 'today' : '', key === selected ? 'selected' : ''].join(' ');
    const label = capitalize(`${weekdayLong(keyToIso(key))}, ${longDate(keyToIso(key))}${list.length ? `, событий: ${list.length}` : ''}`);
    return `<button class="${cls}" type="button" data-action="cal-day" data-day="${key}" aria-label="${esc(label)}" aria-pressed="${key === selected}"><b>${dayNumber(key)}</b><span class="month-dots">${dots}</span></button>`;
  }).join('');
  const dayList = agenda([selected], items, deadlines, { emptyText: 'В этот день ничего нет.' });
  return `
    <div class="month" role="group" aria-label="${esc(monthTitle(ui.cal.anchor))}">
      <div class="month-head">${WEEKDAYS.map(day => `<span>${day}</span>`).join('')}</div>
      <div class="month-grid">${cells}</div>
    </div>
    <div class="month-agenda">${dayList}</div>`;
}

function agenda(days, items, deadlines, { emptyText } = {}) {
  const today = todayKey();
  const blocks = days.map(key => {
    const dayItems = items.filter(item => dayKey(item.startsAt) <= key && lastEventDay(item.endsAt) >= key);
    const dayDeadlines = deadlines.filter(item => dayKey(item.date) === key);
    if (!dayItems.length && !dayDeadlines.length) return '';
    const rows = [
      ...dayDeadlines.map(item => `<a class="agenda-row deadline" href="${esc(item.href)}"><span class="agenda-time">до ${time(item.date)}</span><span><strong>${esc(item.title)}</strong><small>${item.kind === 'homework' ? 'Срок сдачи задания' : 'Дедлайн заявки'}</small></span></a>`),
      ...dayItems.map(item => {
        const timeLabel = isAllDay(item) ? 'весь день' : time(item.startsAt);
        const statusText = { attended: 'Посещено', missed: 'Пропущено', registered: 'Вы записаны', planned: 'В планах' }[item.status] ?? 'Афиша ITAM';
        const inner = `<span class="agenda-time">${timeLabel}</span><span><strong>${esc(item.title)}</strong><small>${join([statusText, item.external && 'Вне МИСИС', item.room ? place(item, { short: true }) : item.building])}</small></span>`;
        const cls = `agenda-row ${item.mine ? `mine ${item.color}` : 'public'} ${item.status ?? ''}`;
        return item.activityId ? `<a class="${cls}" href="#/activity/${esc(item.activityId)}">${inner}</a>` : `<span class="${cls}">${inner}</span>`;
      }),
    ];
    return `<section class="agenda-day ${key === today ? 'today' : ''}"><h3>${esc(key === today ? `Сегодня, ${longDate(keyToIso(key))}` : capitalize(`${weekdayLong(keyToIso(key))}, ${longDate(keyToIso(key))}`))}</h3>${rows.join('')}</section>`;
  }).join('');
  if (!blocks && emptyText) return `<p class="empty">${esc(emptyText)} ${ui.cal.showPublic ? '' : 'Включи «Афиша ITAM» или '}<a class="inline-link" href="#/catalog" data-tab>загляни в каталог</a>.</p>`;
  return blocks || `<p class="empty">За эти две недели ничего нет. ${ui.cal.showPublic ? '' : 'Включи «Афиша ITAM» или '}<a class="inline-link" href="#/catalog" data-tab>загляни в каталог</a>.</p>`;
}

// ---------- Сканирование ----------

// QR сам определяет сессию.
function quickCheckin() {
  const dialog = openSheet(`
    <form class="sheet-body" novalidate>
      <div class="sheet-head"><strong>Отметка на занятии</strong><button class="icon" type="button" data-close aria-label="Закрыть">${icons.close(20)}</button></div>
      ${canScanQr ? `<button class="btn orange" id="scan" type="button">${icons.qr(22)} Сканировать QR</button>` : ''}
      <label class="field">Выбери занятие<select id="session"></select></label>
      <label class="field">Код организатора<input id="code" inputmode="numeric" maxlength="6" autocomplete="one-time-code" placeholder="••••••"></label>
      <p class="error" id="code-error" role="alert" hidden></p>
      ${api.isMock ? '<button class="link" type="button" id="fill"></button>' : ''}
      <button class="btn orange" type="submit">Отметиться ${icons.arrowRight(20)}</button>
    </form>`);
  const select = dialog.querySelector('#session');
  const input = dialog.querySelector('#code');
  const submit = dialog.querySelector('[type=submit]');
  const scan = dialog.querySelector('#scan');
  const fill = dialog.querySelector('#fill');
  const error = dialog.querySelector('#code-error');
  const showError = message => { error.textContent = message; error.hidden = false; };
  function resetCode() {
    input.value = '';
    error.hidden = true;
    if (fill) {
      const demo = api.getDemoCheckinCode(select.selectedOptions[0]?.dataset.activity);
      fill.hidden = !demo;
      fill.textContent = `Подставить демо-код ${demo}`;
      fill.onclick = () => { input.value = demo; };
    }
  }
  async function loadSessions() {
    select.replaceChildren(new Option('Загрузка…', ''));
    submit.disabled = true;
    resetCode();
    try {
      const items = await api.listCheckinOptions();
      if (!dialog.open) return;
      const options = checkinOptions(items).map(item => {
        const option = new Option(`${shortDate(item.startsAt)} ${time(item.startsAt)} · ${item.title} · ${item.id}`, item.id);
        option.dataset.activity = item.activityId;
        return option;
      });
      select.replaceChildren(...options);
      if (!options.length) select.add(new Option('Нет доступных занятий', ''));
      submit.disabled = !options.length;
      resetCode();
    } catch (failure) {
      select.replaceChildren(new Option('Нет данных', ''));
      showError(failure.message);
    }
  }
  async function confirmVisit(payload) {
    submit.disabled = true;
    if (scan) scan.disabled = true;
    try {
      const visit = await api.checkIn(payload);
      haptic('success');
      dialog.close();
      go(`#/visit/${visit.activityId}/${visit.sessionId}`);
    } catch (failure) {
      haptic('error');
      showError(failure.message);
    } finally {
      submit.disabled = !select.value;
      if (scan) scan.disabled = false;
    }
  }
  scan?.addEventListener('click', async () => {
    try {
      const value = await scanQr('Наведи камеру на QR-код организатора');
      if (!value) return;
      const payload = parseCheckinQR(value);
      if (!payload) return showError('QR не распознан. Попробуй ввести код вручную');
      await confirmVisit(payload);
    } catch {
      showError('Камера недоступна. Введи код вручную');
    }
  });
  select.onchange = resetCode;
  input.oninput = () => { input.value = input.value.replace(/\D/g, '').slice(0, 6); };
  dialog.querySelector('form').onsubmit = event => {
    event.preventDefault();
    if (!select.value || submit.disabled) return;
    if (!/^\d{6}$/.test(input.value)) return showError('Введи шесть цифр');
    confirmVisit({ sessionId: select.value, code: input.value });
  };
  loadSessions();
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

// ---------- 05 После сканирования QR ----------

async function renderVisit(id, token, sessionId) {
  const [activity, clubs] = await Promise.all([api.getActivity(id), api.isMock ? api.getSuggestions() : []]);
  if (token !== ui.token) return;
  const s = sessionId && !api.isMock ? activity?.sessions.find(item => item.id === sessionId) : activity?.session;
  if (!s || !(api.isMock ? activity.viewer.attendance : s.checkedInAt)) {
    go(`#/activity/${id}`, { replace: true });
    return;
  }
  const club = clubs.find(item => item.id === activity.clubId) ?? clubs[0];
  page(`
    ${innerBar()}
    <div class="visit">
      ${checkMark()}
      ${art('rosette', { className: 'visit-art', strokeWidth: 1.4 })}
      <span class="mono">ITAM <i>/</i> Посещение</span>
      <strong class="visit-title">Вы на занятии</strong>
      <span>Отметка сохранена в профиле.${activity.isDemo ? ' Демо-занятие.' : ''}</span>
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


function heatmap({ from, weeks, days }, { caption = 'Активность', words = ['действие', 'действия', 'действий'], none = 'нет активности' } = {}) {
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
      const label = `${longDate(keyToIso(key))}: ${n ? countLabel(n, ...words) : none}`;
      cells.push(future ? '<i class="cell future"></i>' : `<i class="cell l${level(n)}" role="button" tabindex="0" data-action="heat-cell" data-title="${esc(label)}" title="${esc(label)}"></i>`);
    }
    cols.push(`<span class="heat-col">${cells.join('')}</span>`);
  }
  return `
    <figure class="heat">
      <figcaption>${esc(caption)}</figcaption>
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

// Профиль: короткий список разделов, детали — на отдельных экранах.
async function renderProfile(token) {
  const [user, courses, stats, credits, requests, notifications, access] = await Promise.all([
    api.getMe(), api.listMyCourses(),
    api.getStats({ period: 'semester' }).catch(() => null),
    guest ? [] : api.listCreditApplications().catch(() => []),
    guest ? [] : api.listMentorRequests().catch(() => []),
    api.getNotificationSettings().catch(() => null),
    inTelegram && (!api.isMock || api.withImports) ? api.analyticsAccess().catch(() => null) : null,
  ]);
  if (token !== ui.token) return;
  const creditNote = credits.some(item => item.status === 'changes')
    ? 'Комиссия просит правки по заявке'
    : credits.length ? countLabel(credits.length, 'заявка', 'заявки', 'заявок') : 'Победы на соревнованиях засчитываются в учёбу';
  const activeRequest = requests.find(item => item.status === 'review');
  page(`
    ${mainBar()}
    <div class="person">
      <span class="avatar">${esc(user.firstName.slice(0, 1).toLocaleUpperCase('ru'))}</span>
      <span><strong>${esc(`${user.firstName} ${user.lastName}`.trim())}</strong><small>${esc(user.role)}</small></span>
    </div>

    ${access?.export ? reportForm() : ''}
    ${stats && !api.isMock ? `<a class="summary" href="#/stats">
      <span class="summary-head"><strong>Семестр · ${countLabel(stats.visits, 'посещение', 'посещения', 'посещений')}${stats.demoContent ? " · есть демо" : ""}</strong>${icons.arrowRight(18)}</span>
      <span class="summary-nums">
        <span><b>${stats.registrations}</b><small>${plural(stats.registrations, 'запись', 'записи', 'записей')}</small></span>
        <span><b>${stats.courses}</b><small>${plural(stats.courses, 'курс', 'курса', 'курсов')}</small></span>
        <span><b>${stats.saves}</b><small>в планах</small></span>
      </span>
    </a>` : ''}
    ${stats && api.isMock ? `<a class="summary" href="#/stats">
      <span class="summary-head"><strong>Моя активность · демо</strong>${icons.arrowRight(18)}</span>
      <span class="summary-nums">
        <span><b>${stats.visits}</b><small>${plural(stats.visits, 'посещение', 'посещения', 'посещений')}</small></span>
        <span><b>${stats.hours}</b><small>${plural(stats.hours, 'час', 'часа', 'часов')}</small></span>
        <span><b>${stats.streakWeeks}</b><small>${plural(stats.streakWeeks, 'неделя', 'недели', 'недель')} подряд</small></span>
      </span>
    </a>` : ''}

    <div class="section-head"><h2>Мои курсы</h2><a class="more" href="#/catalog/course" data-tab>Все курсы ${icons.arrowRight(16)}</a></div>
    ${courses.length ? `<div class="rows">${courses.map(courseRow).join('')}</div>` : '<p class="muted">Вы пока не записаны на курсы ITAM Education.</p>'}

    <h2>Учёба и развитие</h2>
    <div class="rows">
      ${user.fromMisis ? linkRow({ href: '#/credits', icon: 'trophy', title: 'Перезачёт предметов', meta: creditNote }) : ''}
      ${linkRow({ href: '#/mentors', icon: 'chat', title: 'Менторство', meta: activeRequest ? `${activeRequest.mentorName ? `Запрос: ${activeRequest.mentorName}` : 'Подбор ментора'} — у координатора` : api.isMock ? 'Выпускники ITAM помогут с проектом и карьерой' : 'Направления и профили менторов' })}
    </div>

    <div class="section-head"><h2>Интересы</h2><button class="more" type="button" data-action="interests">Изменить ${icons.arrowRight(16)}</button></div>
    <div class="chips wrap">${user.interests.length ? user.interests.map(item => `<span class="chip lavender">${esc(item)}</span>`).join('') : '<button class="chip" type="button" data-action="interests">+ Добавить</button>'}</div>
    <div class="section-head"><h2>Где учусь</h2><button class="more" type="button" data-action="education">Изменить ${icons.arrowRight(16)}</button></div>
    <p class="muted">${user.fromMisis ? 'В профиле указано: НИТУ МИСИС' : esc(user.university || 'Другой вуз')}${user.institute ? ` · ${esc(user.institute.title)}` : ''}${user.group ? ` · группа ${esc(user.group)}` : ''}</p>
    ${notifications ? `<h2>Уведомления</h2>
    <div class="rows"><a class="row" role="button" tabindex="0" data-action="notifications"><span class="thumb icon">${icons.bell(22)}</span><span class="row-body"><strong>Сообщения от бота</strong><small>${notifications.enabled ? 'Включены: занятия, переносы, дедлайны, новое по интересам' : 'Выключены'}</small></span>${icons.arrowRight(18)}</a></div>` : ''}
    <div class="rows"><a class="row" role="button" tabindex="0" data-action="feedback" data-type="idea"><span class="thumb icon">${icons.sparkle(22)}</span><span class="row-body"><strong>Обратная связь</strong><small>Идея, ошибка или спорное посещение</small></span>${icons.arrowRight(18)}</a></div>
    ${api.isMock ? '<button class="link center" type="button" data-action="reset">Сбросить данные</button>' : ''}`);
  if (access?.export) bindReport(root.querySelector('#export-analytics'));
}

function attendanceRow(item) {
  const meta = join([longDate(item.startsAt), item.isDemo ? 'Демо · присутствие отмечено' : 'Присутствие отмечено']);
  if (item.activityId) return row({ href: `#/visit/${item.activityId}/${item.sessionId}`, item, title: item.title, meta });
  return `<div class="row static"><span class="thumb history">${icons.check(22)}</span><span class="row-body"><strong>${esc(item.title)}</strong><small>${meta}</small></span></div>`;
}

const STATS_PERIODS = [['month', 'Месяц'], ['semester', 'Семестр'], ['all', 'Всё время']];

const periodChips = period => `
    <div class="chips" role="group" aria-label="Период">
      ${STATS_PERIODS.map(([id, label]) => `<button class="chip ${period === id ? 'on' : ''}" type="button" data-action="stats-period" data-period="${id}" aria-pressed="${period === id}">${label}</button>`).join('')}
    </div>`;

async function renderServerStats(token) {
  const period = ui.statsPeriod;
  const [stats, visits] = await Promise.all([api.getStats({ period }), api.listAttendances()]);
  const visible = visits.filter(v => dayKey(v.checkedInAt) >= stats.from && dayKey(v.checkedInAt) <= stats.to);
  if (token !== ui.token) return;
  const total = stats.registrations + stats.courses + stats.saves + stats.visits;
  page(`
    ${innerBar('Профиль')}
    <div class="section-head"><h1 class="title tight">Моя активность</h1></div>
    ${periodChips(period)}
    <div class="stats">
      <div class="stat"><b>${stats.registrations}</b><small>${plural(stats.registrations, 'запись', 'записи', 'записей')} на события</small></div>
      <div class="stat"><b>${stats.courses}</b><small>${plural(stats.courses, 'курс', 'курса', 'курсов')} ITAM Education</small></div>
      <div class="stat"><b>${stats.saves}</b><small>${plural(stats.saves, 'карточка', 'карточки', 'карточек')} в планах</small></div>
      <div class="stat"><b>${stats.activeDays}</b><small>${plural(stats.activeDays, 'день', 'дня', 'дней')} с действиями</small></div>
    </div>
    ${stats.demoContent ? '<p class="hint">Включены действия с демо-карточками</p>' : ''}
    ${stats.topTopic ? `<p class="lead">Чаще всего тебе интересна тема «${esc(stats.topTopic)}».</p>` : ''}
    ${heatmap(stats.heatmap, { caption: 'Активность', words: ['действие', 'действия', 'действий'], none: 'нет действий' })}
    ${total ? '' : `<p class="muted">${period === 'all' ? 'Пока здесь пусто.' : 'За этот период действий нет.'} Запишись на событие или добавь карточку в планы, и она появится в статистике.</p>
      <a class="btn ghost" href="#/catalog" data-tab>Открыть каталог ${icons.arrowRight(20)}</a>`}
    ${stats.byTopic.length ? `<h2>По темам</h2>${bars(stats.byTopic, { labelKey: 'topic' })}` : ''}
    ${stats.byKind.length ? `<h2>По форматам</h2>${bars(stats.byKind, { labelKey: 'title' })}` : ''}
    ${stats.interests.length ? `<h2>Мои интересы</h2><div class="chips wrap">${stats.interests.map(item => `<span class="chip lavender">${esc(item)}</span>`).join('')}</div>` : ''}
    <h2>История посещений · ${stats.visits}</h2>
    ${visible.length ? `<div class="rows">${visible.map(attendanceRow).join('')}</div>` : '<p class="muted">За этот период отметок нет.</p>'}
  `, { inner: true });
}

async function renderStats(token) {
  if (!api.isMock) return renderServerStats(token);
  const period = ui.statsPeriod;
  const [stats, attendances] = await Promise.all([api.getStats({ period }), api.listAttendances()]);
  if (token !== ui.token) return;
  const periods = STATS_PERIODS;
  const visible = attendances.filter(item => dayKey(item.startsAt) >= stats.from);
  const byMonth = visible.reduce((acc, item) => {
    const key = month(item.startsAt);
    (acc[key] ??= []).push(item);
    return acc;
  }, {});

  page(`
    ${innerBar('Профиль')}
    <div class="section-head"><h1 class="title tight">Моя статистика · демо</h1></div>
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

const NOTIFICATION_KINDS = { reminder: 'Напоминание', change: 'Перенос', deadline: 'Дедлайн', new_activity: 'Новое' };

async function openNotifications() {
  let settings = await api.getNotificationSettings();
  const dialog = openSheet('<div class="sheet-body"></div>');
  const body = dialog.querySelector('.sheet-body');
  const draw = () => {
    const note = api.isMock
      ? 'Настройка сохранится. Сообщения от бота пока не приходят.'
      : settings.available ? '' : 'Сервер сейчас не отправляет сообщения: бот не подключён. Настройка сохранится.';
    body.innerHTML = `
      <div class="sheet-head"><strong>Уведомления</strong><button class="icon" type="button" data-close aria-label="Закрыть">${icons.close(20)}</button></div>
      <p class="muted">Бот напишет за сутки до занятия, на которое есть запись или которое в планах, сообщит о переносе времени или аудитории, о дедлайне заявки за двое суток и о новых событиях по твоим интересам. Время — московское.</p>
      <button class="toggle" type="button" data-toggle aria-pressed="${settings.enabled}">${icons.bell(18)}<span>${settings.enabled ? 'Сообщения включены' : 'Сообщения выключены'}</span></button>
      ${note ? `<p class="hint">${esc(note)}</p>` : ''}
      ${settings.recent.length ? `<h3 class="month">Последние сообщения</h3><div class="rows">${settings.recent.map(item => `
        <div class="row static"><span class="row-body"><strong>${esc(NOTIFICATION_KINDS[item.kind] ?? item.kind)}</strong><small>${esc(item.text.split('\n')[0])}</small><small>${join([longDate(item.createdAt), time(item.createdAt), item.status === 'sent' ? 'доставлено' : item.status === 'pending' ? 'в очереди' : 'не доставлено'])}</small></span></div>`).join('')}</div>` : ''}`;
  };
  draw();
  body.addEventListener('click', async event => {
    const toggle = event.target.closest('[data-toggle]');
    if (!toggle || toggle.disabled) return;
    const next = !settings.enabled;
    toggle.disabled = true;
    try {
      if (next && (await requestWriteAccess()) === false) {
        toast('Без разрешения бот не сможет писать тебе');
        return;
      }
      settings = await api.setNotifications(next);
      draw();
      haptic();
      render();
    } catch (error) {
      toast(error.message);
    } finally {
      toggle.disabled = false;
    }
  });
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
  dialog.querySelector('[data-save]').addEventListener('click', async event => {
    const button = event.currentTarget;
    button.disabled = true;
    try {
      await api.setInterests([...selected]);
      dialog.close();
      render();
    } catch (error) {
      toast(error.message);
      button.disabled = false;
    }
  });
}

// ---------- 07 Клуб ----------

async function renderClub(id, token) {
  const club = await api.getClub(id).catch(emptyIfNotFound);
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
      ${clubLogo(club.id, 'poster-logo')}
      <span class="poster-name">${esc(club.title).replace('-', '-<br>')} ${demoMark(club)}</span>
    </div>
    <h2>Чем занимается клуб</h2>
    <p class="lead">${esc(club.about)}</p>
    ${club.chatUrl ? `<button class="btn lavender" type="button" data-action="open-url" data-url="${esc(club.chatUrl)}">Открыть чат в Telegram ${icons.arrowUpRight(20)}</button>` : ''}
    ${next ? `<h2>Ближайшая встреча</h2>
      <div class="rows">${row({ href: `#/activity/${next.id}`, item: next, title: next.title })}</div>` : ''}`, { inner: true });
}

// ---------- Учёба: курсы, уроки и задания (ITAM Education внутри мини-аппа) ----------

function linkRow({ href, icon, title, meta = '' }) {
  return `<a class="row" href="${esc(href)}"><span class="thumb icon">${icons[icon](22)}</span><span class="row-body"><strong>${esc(title)}</strong>${meta ? `<small>${esc(meta)}</small>` : ''}</span>${icons.arrowRight(18)}</a>`;
}

function courseStatus(course) {
  if (course.enrolled) {
    const progress = course.progress;
    return `<span class="status ok">${icons.check(12)}Вы на курсе${progress ? ` · ${progress.done} из ${progress.total}` : ''}</span>`;
  }
  if (!course.enrollmentOpen) return '<span class="status">Набор закрыт</span>';
  return course.nextLesson ? `<small>Следующий урок ${esc(shortDate(course.nextLesson.session.startsAt))}</small>` : '<small>Набор открыт</small>';
}

function courseRow(course) {
  const next = course.nextLesson ? `Урок ${shortDate(course.nextLesson.session.startsAt)}, ${time(course.nextLesson.session.startsAt)}` : 'Уроков пока нет';
  const hw = course.openHomework ? countLabel(course.openHomework, 'задание', 'задания', 'заданий') : '';
  return `<a class="row" href="#/course/${esc(course.id)}">${thumb(course)}<span class="row-body"><strong>${esc(course.title)}</strong><small>${join([next, hw])}</small>
    <span class="meter thin" aria-label="Пройдено уроков"><i style="width:${(course.progress.total ? Math.round((course.progress.done / course.progress.total) * 100) : 0)}%"></i></span></span>${icons.arrowRight(18)}</a>`;
}

const HW_STATUS = {
  open: ['', 'Нужно сдать'], overdue: ['danger', 'Срок прошёл'], submitted: ['accent', 'На проверке'], graded: ['ok', 'Проверено'],
};
function deadlineText(hw) {
  return hw.deadline ? `до ${shortDate(hw.deadline)}, ${time(hw.deadline)}` : 'без срока';
}
function homeworkRow(hw, { withCourse = true } = {}) {
  const [tone, label] = HW_STATUS[hw.status];
  return `<a class="row" href="#/homework/${esc(hw.id)}"><span class="thumb icon">${icons.book(22)}</span><span class="row-body"><strong>${esc(hw.title)}</strong><small>${join([withCourse && hw.course?.title, deadlineText(hw)])}</small>${hw.status === 'open' ? '' : `<span class="status ${tone}">${esc(hw.submission?.grade ?? label)}</span>`}</span>${icons.arrowRight(18)}</a>`;
}

async function renderCourse(id, token) {
  const course = await api.getCourse(id).catch(emptyIfNotFound);
  if (token !== ui.token) return;
  if (!course) return page(`${innerBar()}<p class="empty">Курс не найден.</p>`, { inner: true });
  trackSignal('course', id, 'view');
  const photo = courseCover(id) || course.cover;
  const upcoming = course.lessons.filter(item => item.session && new Date(item.session.endsAt) > new Date());
  const pct = course.progress.total ? Math.round((course.progress.done / course.progress.total) * 100) : 0;

  let action;
  if (course.enrolled) action = '';
  else if (course.enrollmentOpen) action = `<button class="btn orange" type="button" data-action="enroll" data-course="${esc(course.id)}" data-day="${esc(upcoming[0] ? dayKey(upcoming[0].session.startsAt) : todayKey())}">Записаться на курс ${icons.arrowRight(20)}</button>${api.isMock ? '<p class="hint">Уроки появятся в расписании, дедлайны заданий — там же.</p>' : ''}`;
  else action = '<button class="btn ghost" type="button" disabled>Набор на курс закрыт</button>';

  const past = course.pastLessons.slice().reverse().map(item => `
    <div class="row static"><span class="thumb history">${item.attended === false ? icons.close(20) : icons.check(20)}</span><span class="row-body"><strong>${esc(item.title)}</strong><small>${join([longDate(item.startsAt), item.attended === false ? 'Пропуск' : item.attended ? 'Были на уроке' : 'Прошёл'])}</small></span>${item.attended === false ? `<button class="more" type="button" data-action="feedback" data-type="appeal" data-subject="${esc(`${course.title}: ${item.title}, ${shortDate(item.startsAt)}`)}">Оспорить</button>` : ''}</div>`).join('');

  page(`
    ${innerBar()}
    <div class="poster ${esc(course.color)} ${photo ? 'photo' : ''}">
      ${photo ? `<span class="poster-media">${fitCover(photo, course.title)}</span>` : ''}
      ${pills(['Курс', course.semester, countLabel(course.progress.total, 'урок', 'урока', 'уроков')])}
      <h1 class="poster-title">${esc(course.title)} ${demoMark(course)}</h1>
    </div>
    <p class="lead">${esc(course.about)}</p>
    ${course.enrolled ? `
      <div class="goal">
        <div class="goal-head"><strong>Прогресс</strong><span>${course.progress.done} из ${course.progress.total}</span></div>
        <div class="meter" role="meter" aria-valuemin="0" aria-valuemax="${course.progress.total}" aria-valuenow="${course.progress.done}" aria-label="Пройдено уроков"><i style="width:${pct}%"></i></div>
        ${course.progress.attended == null ? '' : `<small>Были на ${countLabel(course.progress.attended, 'уроке', 'уроках', 'уроках')} по отметкам</small>`}
      </div>` : `
      <ul class="facts">
        <li>${icons.user(22)}<span><small>Уровень</small>${esc(course.level)}</span></li>
        <li>${icons.pin(22)}<span><small>Формат</small>${esc(course.format)}</span></li>
        ${api.isMock ? `<li>${icons.home(22)}<span><small>Кому доступно</small>Студентам всех институтов МИСИС</span></li>` : ''}
      </ul>`}
    ${action ? `<div class="actions">${action}</div>` : ''}
    ${course.homeworks.length ? `<h2>Задания</h2><div class="rows">${course.homeworks.map(hw => homeworkRow(hw, { withCourse: false })).join('')}</div>` : ''}
    ${upcoming.length ? `<h2>Ближайшие уроки</h2><div class="rows">${upcoming.map(item => row({ href: `#/activity/${item.id}`, item, title: item.title })).join('')}</div>` : ''}
    ${past ? `<details class="fold"><summary>Прошедшие уроки <span class="count">${course.pastLessons.length}</span></summary><div class="rows">${past}</div></details>` : ''}
    ${course.platformUrl ? `<button class="link center" type="button" data-action="open-url" data-url="${esc(course.platformUrl)}">Записи и материалы на edu.itatmisis.ru ${icons.arrowUpRight(14)}</button>` : ''}
    ${course.enrolled ? `<button class="link center muted" type="button" data-action="leave-course" data-course="${esc(course.id)}">Покинуть курс</button>` : ''}`, { inner: true });
}

async function doEnroll(control) {
  control.disabled = true;
  try {
    await api.enroll(control.dataset.course);
    haptic('success');
    toast(api.isMock ? 'Вы на курсе. Уроки — в расписании' : 'Вы на курсе');
    render();
  } catch (error) {
    haptic('error');
    toast(error.message);
    control.disabled = false;
  }
}

async function renderHomework(id, token) {
  const hw = await api.getHomework(id).catch(() => null);
  if (token !== ui.token) return;
  if (!hw) return page(`${innerBar()}<p class="empty">Задание не найдено.</p>`, { inner: true });
  const [tone, label] = HW_STATUS[hw.status];
  let body;
  if (hw.submission?.status === 'graded') {
    body = `<div class="note ok"><strong>Оценка: ${esc(hw.submission.grade)}</strong>${hw.submission.feedback ? `<p>${esc(hw.submission.feedback)}</p>` : ''}</div>`;
  } else if (hw.submission) {
    body = `<div class="note accent"><strong>Ответ отправлен</strong><p>${esc(hw.submission.answer)}</p><small>Результат проверки появится здесь.</small></div>`;
  } else if (!hw.enrolled) {
    body = `<a class="btn orange" href="#/course/${esc(hw.courseId)}">Записаться на курс, чтобы сдать ${icons.arrowRight(20)}</a>`;
  } else {
    body = `
      <form class="form" id="hw-form">
        <label class="field"><span>Ответ</span><textarea name="answer" maxlength="4000" rows="4" placeholder="Ссылка на репозиторий, макет или текст ответа" required></textarea></label>
        <button class="btn orange" type="submit">Отправить на проверку ${icons.arrowRight(20)}</button>
      </form>`;
  }
  page(`
    ${innerBar()}
    <p class="mono accent">Задание <i>/</i> ${esc(hw.course.title)}</p>
    <h1 class="title tight">${esc(hw.title)} ${demoMark(hw)}</h1>
    <span class="status ${tone}">${esc(label)}</span>
    <ul class="facts"><li>${icons.flag(22)}<span><small>Срок</small>${hw.deadline ? `${longDate(hw.deadline)}, ${time(hw.deadline)}` : 'Можно сдать без ограничений по времени'}</span></li></ul>
    <p class="lead">${esc(hw.description)}</p>
    ${body}`, { inner: true });

  document.querySelector('#hw-form')?.addEventListener('submit', async event => {
    event.preventDefault();
    const button = event.target.querySelector('button');
    button.disabled = true;
    try {
      await api.submitHomework(id, { answer: new FormData(event.target).get('answer') });
      haptic('success');
      toast('Ответ отправлен');
      render();
    } catch (error) {
      toast(error.message);
      button.disabled = false;
    }
  });
}

// ---------- Перезачёт предметов ----------

const CREDIT_TONE = { draft: '', review: 'accent', changes: 'warn', approved: 'ok', rejected: 'danger' };

function creditRow(app) {
  return `<a class="row" href="#/credits/${esc(app.id)}"><span class="thumb icon">${icons.trophy(22)}</span><span class="row-body"><strong>${esc(app.competition || 'Без названия')}</strong><small>${join([app.result, app.semester])}</small><span class="status ${CREDIT_TONE[app.status]}">${esc(app.statusLabel)}</span></span>${icons.arrowRight(18)}</a>`;
}

async function renderCredits(id, token) {
  const me = await api.getMe();
  if (token !== ui.token) return;
  if (!me.fromMisis) {
    page(`${innerBar('Профиль')}${pageHead('Учёба', 'Перезачёт предметов', 'Перезачёт оформляет учебный офис МИСИС, поэтому он доступен только студентам МИСИС.')}<button class="btn ghost" type="button" data-action="education">Я учусь в МИСИС ${icons.arrowRight(20)}</button>`, { inner: true });
    return;
  }
  if (id) return renderCreditForm(id, token);
  const [apps, options] = await Promise.all([api.listCreditApplications(), api.getCreditOptions()]);
  if (token !== ui.token) return;
  page(`
    ${innerBar('Профиль')}
    ${pageHead('Учёба', 'Перезачёт предметов', 'Победы на соревнованиях и спортивное программирование засчитываются в учёбу.')}
    <a class="btn orange" href="#/credits/new">Подать достижение ${icons.plus(20)}</a>
    <h2>Мои заявки</h2>
    ${apps.length ? `<div class="rows">${apps.map(creditRow).join('')}</div>` : '<p class="muted">Заявок пока нет.</p>'}
    <details class="fold"><summary>Правила перезачёта</summary><ol class="steps">${options.rules.map(rule => `<li>${esc(rule)}</li>`).join('')}</ol></details>`, { inner: true });
}

async function renderCreditForm(id, token) {
  const isNew = id === 'new';
  const [options, app] = await Promise.all([api.getCreditOptions(), isNew ? null : api.getCreditApplication(id).catch(() => null)]);
  if (token !== ui.token) return;
  if (!isNew && !app) return page(`${innerBar()}<p class="empty">Заявка не найдена.</p>`, { inner: true });

  // Принятые и отправленные заявки только для чтения.
  if (app && ['review', 'approved', 'rejected'].includes(app.status)) {
    const type = options.types.find(item => item.id === app.type);
    page(`
      ${innerBar('Заявки')}
      <p class="mono accent">Перезачёт <i>/</i> ${esc(app.semester)}</p>
      <h1 class="title tight">${esc(app.competition)}</h1>
      <span class="status ${CREDIT_TONE[app.status]}">${esc(app.statusLabel)}</span>
      ${app.comment ? `<div class="note ${CREDIT_TONE[app.status]}"><p>${esc(app.comment)}</p></div>` : ''}
      <ul class="facts">
        <li>${icons.trophy(22)}<span><small>Достижение</small>${esc(type?.title ?? '')}</span></li>
        <li>${icons.flag(22)}<span><small>Результат</small>${esc(app.result)}</span></li>
        ${app.contribution ? `<li>${icons.user(22)}<span><small>Вклад</small>${esc(app.contribution)}</span></li>` : ''}
        <li>${icons.check(22)}<span><small>Подтверждения</small>${esc(app.proofs.join(', ') || 'нет')}</span></li>
      </ul>`, { inner: true });
    return;
  }

  const draft = app ?? { type: options.types[0].id, competition: '', result: '', contribution: '', proofs: [] };
  const known = options.competitions.includes(draft.competition);
  page(`
    ${innerBar(isNew ? 'Профиль' : 'Заявки')}
    ${pageHead('Перезачёт', isNew ? 'Новое достижение' : 'Заявка', 'Осень 2026. Черновик можно дополнить позже.')}
    ${app?.status === 'changes' ? `<div class="note warn"><strong>Комиссия просит правки</strong><p>${esc(app.comment)}</p></div>` : ''}
    <form class="form" id="credit-form" novalidate>
      <fieldset><legend><b>1</b>Что за достижение</legend>
        ${options.types.map(type => `
          <label class="choice"><input type="radio" name="type" value="${esc(type.id)}" ${draft.type === type.id ? 'checked' : ''}><span><strong>${esc(type.title)}</strong><small>${esc(type.hint)}</small></span></label>`).join('')}
      </fieldset>
      <fieldset><legend><b>2</b>Соревнование и результат</legend>
        <label class="field"><span>Соревнование</span>
          <select name="competition">
            <option value="" ${!draft.competition ? 'selected' : ''}>Выберите из списка</option>
            ${options.competitions.map(name => `<option ${draft.competition === name ? 'selected' : ''}>${esc(name)}</option>`).join('')}
            <option value="__other" ${draft.competition && !known ? 'selected' : ''}>Другое — впишу сам</option>
          </select>
        </label>
        <label class="field ${draft.competition && !known ? '' : 'hidden'}" id="competition-other"><span>Название</span><input name="competitionOther" value="${esc(known ? '' : draft.competition)}" placeholder="Например, ICPC NERC"></label>
        ${options.fromVisits.length ? `<p class="hint small">${esc(options.fromVisits.join(', '))} — из ваших посещений ITAM.</p>` : ''}
        <label class="field"><span>Результат</span><input name="result" value="${esc(draft.result)}" placeholder="Место, номинация или этап"></label>
        <label class="field"><span>Ваш вклад</span><textarea name="contribution" rows="3" placeholder="Что делали в команде">${esc(draft.contribution)}</textarea></label>
      </fieldset>
      <fieldset><legend><b>3</b>Подтверждения</legend>
        <ul class="files" id="proof-list">${draft.proofs.map(name => `<li>${icons.check(14)}<span>${esc(name)}</span><button type="button" class="link" data-remove="${esc(name)}">Убрать</button></li>`).join('')}</ul>
        <label class="btn ghost file-btn">${icons.plus(20)} Указать файл<input type="file" id="proof-input" accept=".pdf,image/*" multiple hidden></label>
        <p class="hint small">Сохранится только имя файла. Сам документ не загружается.</p>
      </fieldset>
      <button class="btn orange" type="submit" data-submit="send">Отправить комиссии ${icons.arrowRight(20)}</button>
      <button class="btn ghost" type="submit" data-submit="draft">Сохранить черновик</button>
    </form>`, { inner: true });

  const form = document.querySelector('#credit-form');
  const proofs = [...draft.proofs];
  const drawProofs = () => {
    form.querySelector('#proof-list').innerHTML = proofs.map(name => `<li>${icons.check(14)}<span>${esc(name)}</span><button type="button" class="link" data-remove="${esc(name)}">Убрать</button></li>`).join('');
  };
  form.competition.addEventListener('change', () => form.querySelector('#competition-other').classList.toggle('hidden', form.competition.value !== '__other'));
  form.querySelector('#proof-input').addEventListener('change', event => {
    // В обоих режимах сохраняются только имена файлов.
    [...event.target.files].forEach(file => { if (!proofs.includes(file.name)) proofs.push(file.name); });
    drawProofs();
  });
  form.addEventListener('click', event => {
    const name = event.target.closest('[data-remove]')?.dataset.remove;
    if (name) { proofs.splice(proofs.indexOf(name), 1); drawProofs(); }
  });
  form.addEventListener('submit', async event => {
    event.preventDefault();
    const submit = event.submitter?.dataset.submit === 'send';
    const data = new FormData(form);
    const competition = data.get('competition') === '__other' ? data.get('competitionOther') : data.get('competition');
    try {
      await api.saveCreditApplication({
        id: app?.id, type: data.get('type'), competition, result: data.get('result'), contribution: data.get('contribution'), proofs,
      }, { submit });
      haptic('success');
      toast(submit ? 'Заявка отправлена комиссии' : 'Черновик сохранён');
      go('#/credits', { replace: true });
    } catch (error) {
      haptic('error');
      toast(error.message);
    }
  });
}

// ---------- Менторство ----------

function mentorAvatar(mentor) {
  if (mentor.photo) return `<img class="thumb mentor" src="${esc(mentor.photo)}" loading="lazy" alt="">`;
  const initials = mentor.name.split(' ').map(part => part[0]).join('');
  return `<span class="thumb mentor ${esc(mentor.color)}">${esc(initials)}</span>`;
}

function mentorRow(mentor) {
  return `<a class="row" href="#/mentor/${esc(mentor.id)}">${mentorAvatar(mentor)}<span class="row-body"><strong>${esc(mentor.name)}</strong><small>${esc(mentor.role)}</small>${mentor.accepting ? '' : `<span class="status">${esc(mentor.nextWindow ?? 'Сейчас без записи')}</span>`}</span>${icons.arrowRight(18)}</a>`;
}

async function renderMentors(token) {
  const [program, mentors, requests] = await Promise.all([api.getMentorProgram(), api.listMentors({ direction: ui.mentorDirection }), guest ? [] : api.listMentorRequests().catch(() => [])]);
  if (token !== ui.token) return;
  const active = requests[0];
  page(`
    ${innerBar()}
    ${pageHead('ITAM.Alumni', 'Менторство', program.about)}
    ${active ? `<div class="note accent"><strong>Ваш запрос${active.mentorName ? `: ${esc(active.mentorName)}` : ' на подбор ментора'}</strong><p>${esc(active.statusLabel)} · ${esc(active.goal)}</p></div>` : ''}
    ${!guest ? `<a class="promo" href="#/mentor-request">
      <span class="promo-icon">${icons.sparkle(24)}</span>
      <span class="promo-body"><strong>Не знаете, кого выбрать?</strong><small>Опишите запрос — координатор подберёт ментора</small></span>
      ${icons.arrowRight(20)}
    </a>` : ''}
    <div class="chips" role="group" aria-label="Направление">
      ${['', ...program.directions].map(dir => `<button class="chip ${ui.mentorDirection === dir ? 'on' : ''}" type="button" data-action="mentor-direction" data-direction="${esc(dir)}" aria-pressed="${ui.mentorDirection === dir}">${esc(dir || 'Все')}</button>`).join('')}
    </div>
    <div class="rows">${mentors.map(mentorRow).join('') || '<p class="muted">По этому направлению менторов пока нет.</p>'}</div>
    <details class="fold"><summary>Как это работает</summary><ol class="steps">${program.steps.map(step => `<li>${esc(step)}</li>`).join('')}</ol></details>`, { inner: true });
}

async function renderMentor(id, token) {
  const mentor = await api.getMentor(id).catch(emptyIfNotFound);
  if (token !== ui.token) return;
  if (!mentor) return page(`${innerBar()}<p class="empty">Ментор не найден.</p>`, { inner: true });
  page(`
    ${innerBar('Менторы')}
    <div class="person">${mentorAvatar(mentor)}<span><small class="eyebrow">${esc(mentor.badge)} ${demoMark(mentor)}</small><strong>${esc(mentor.name)}</strong><small>${esc(mentor.role)}</small></span></div>
    ${mentor.about ? `<h2>О менторе</h2><p class="mentor-text">${esc(mentor.about)}</p>` : ''}
    ${mentor.experience ? `<h2>Опыт</h2><p class="mentor-text">${esc(mentor.experience)}</p>` : ''}
    ${mentor.topics.length ? `<h2>С чем поможет</h2>
      <ul class="steps plain">${mentor.topics.map(topic => `<li>${esc(topic)}</li>`).join('')}</ul>` : ''}
    ${mentor.audience ? `<h2>Для кого</h2><p class="mentor-text">${esc(mentor.audience)}</p>` : ''}
    <div class="chips wrap mentor-links">
      ${[...mentor.links, { label: 'Профиль ITAM', url: mentor.source }].map(link =>
        `<a class="chip" href="${esc(link.url)}" target="_blank" rel="noopener noreferrer">${esc(link.label)}</a>`).join('')}
    </div>
    <div class="actions">${!mentor.accepting
      ? '<button class="btn ghost" type="button" disabled>Сейчас без записи</button>'
      : guest ? '<p class="muted">Откройте приложение в Telegram, чтобы оставить заявку.</p>'
      : `<a class="btn orange" href="#/mentor-request/${esc(mentor.id)}">Оставить заявку ${icons.arrowRight(20)}</a>`}</div>`, { inner: true });
}

async function renderMentorRequest(mentorId, token) {
  if (guest) return go('#/mentors', { replace: true });
  const [program, mentor] = await Promise.all([api.getMentorProgram(), mentorId ? api.getMentor(mentorId).catch(emptyIfNotFound) : null]);
  if (mentorId && !mentor?.accepting && token === ui.token) {
    return page(`${innerBar('Менторы')}<p class="empty">Этот профиль сейчас недоступен для записи.</p>`, { inner: true });
  }
  if (token !== ui.token) return;
  page(`
    ${innerBar('Менторы')}
    ${pageHead('Менторство', mentor ? 'Заявка ментору' : 'Подобрать ментора', mentor?.name ?? 'Опишите, с чем вам нужна помощь.')}
    <p class="muted">${api.isMock ? 'В демо заявка сохранится только на этом устройстве.' : 'Статус появится в профиле. Заявка не пересылается в ITAM.Bot автоматически.'}</p>
    <form class="form" id="mentor-form" novalidate>
      <fieldset><legend>С чем нужна помощь</legend>
        <div class="chips wrap">${program.goals.map((goal, i) => `<label class="chip radio"><input type="radio" name="goal" value="${esc(goal)}" ${i === 0 ? 'checked' : ''}><span>${esc(goal)}</span></label>`).join('')}</div>
      </fieldset>
      <label class="field"><span>Подробнее</span><textarea name="details" maxlength="2000" rows="4" placeholder="Что уже пробовали, какая цель, удобное время"></textarea></label>
      <button class="btn orange" type="submit">Отправить заявку ${icons.arrowRight(20)}</button>
    </form>`, { inner: true });
  document.querySelector('#mentor-form').addEventListener('submit', async event => {
    event.preventDefault();
    const data = new FormData(event.target);
    try {
      await api.sendMentorRequest({ mentorId: mentor?.id ?? null, goal: data.get('goal'), details: data.get('details') });
      haptic('success');
      toast(api.isMock ? 'Заявка сохранена в демо' : 'Заявка сохранена');
      go('#/mentors', { replace: true });
    } catch (error) {
      haptic('error');
      toast(error.message);
    }
  });
}

// ---------- Планы ----------

async function togglePlan(control) {
  control.disabled = true;
  const add = control.dataset.action === 'plan';
  try {
    await (add ? api.addToPlans(control.dataset.id) : api.removeFromPlans(control.dataset.id));
    if (add && api.withImports) trackSignal('activity', control.dataset.id, 'save');
    haptic(add ? 'success' : 'light');
    toast(add ? 'Добавлено в планы' : 'Убрано из планов');
    render();
  } catch (error) {
    toast(error.message);
    control.disabled = false;
  }
}

// ---------- Обратная связь и апелляция ----------

async function removePersonalLink(control, remove, message) {
  control.disabled = true;
  try {
    await remove();
    toast(message);
    render();
  } catch (error) {
    toast(error.message);
    control.disabled = false;
  }
}

const FEEDBACK_TYPES = [
  { id: 'idea', label: 'Идея', placeholder: 'Что добавить или улучшить?' },
  { id: 'bug', label: 'Ошибка', placeholder: 'Что пошло не так и на каком экране?' },
  { id: 'appeal', label: 'Оспорить посещение', placeholder: 'Какое занятие, дата и что не так с отметкой?' },
];

function openFeedback({ type = 'idea', subject = '' } = {}) {
  const dialog = openSheet(`
    <form class="sheet-body form" method="dialog" id="feedback-form" novalidate>
      <div class="sheet-head"><strong>Обратная связь</strong><button class="icon" type="button" data-close aria-label="Закрыть">${icons.close(20)}</button></div>
      <div class="chips wrap">${FEEDBACK_TYPES.map(t => `<label class="chip radio"><input type="radio" name="type" value="${t.id}" ${t.id === type ? 'checked' : ''}><span>${t.label}</span></label>`).join('')}</div>
      ${subject ? `<p class="hint small">Про: ${esc(subject)}</p>` : ''}
      <label class="field"><span class="sr-only">Текст</span><textarea name="text" rows="4" placeholder="${esc(FEEDBACK_TYPES.find(t => t.id === type)?.placeholder ?? '')}"></textarea></label>
      <button class="btn orange" type="submit">Отправить ${icons.arrowRight(20)}</button>
      <p class="hint small">${api.isMock ? 'В демо сообщение сохранится только на этом устройстве.' : 'Сообщение сохранится в приложении.'}</p>
    </form>`);
  const form = dialog.querySelector('form');
  form.addEventListener('change', () => {
    form.text.placeholder = FEEDBACK_TYPES.find(t => t.id === form.type.value)?.placeholder ?? '';
  });
  form.addEventListener('submit', async event => {
    event.preventDefault();
    try {
      await api.sendFeedback({ type: form.type.value, text: form.text.value, subject: subject || null });
      haptic('success');
      dialog.close();
      toast(api.isMock ? 'Сообщение сохранено в демо' : 'Спасибо! Сообщение отправлено');
    } catch (error) {
      toast(error.message);
    }
  });
}

// ---------- Диплинки ----------
// Ссылка вида t.me/<bot>/app?startapp=activity_winter-hack открывает нужный экран,
// так сообщения бота («Открыть мероприятие») ведут прямо в карточку.
const DEEPLINKS = {
  activity: id => `#/activity/${id}`,
  course: id => `#/course/${id}`,
  homework: id => `#/homework/${id}`,
  club: id => `#/club/${id}`,
  mentor: id => `#/mentor/${id}`,
  mentors: () => '#/mentors',
  credits: id => (id ? `#/credits/${id}` : '#/credits'),
  catalog: id => (id ? `#/catalog/${id}` : '#/catalog'),
  schedule: () => '#/my',
  profile: () => '#/profile',
};

function applyStartParam() {
  const param = startParam();
  if (!param || (location.hash && location.hash !== '#/')) return;
  const [name, ...rest] = param.split('_');
  if (!Object.hasOwn(DEEPLINKS, name)) return;
  const route = DEEPLINKS[name](rest.join('_'));
  if (route === location.hash) return;
  location.replace(route);
  return true;
}

// ---------- Стартовый экран для новых участников ----------
// Два коротких шага: интересы для подборки, потом где учишься. Всё можно пропустить и поменять в профиле.

const GROUP_RE = /^[А-ЯЁ]{2,6}-\d{2}-\d{1,3}(-\d{1,3})?$/;
const normalizeGroup = value => value.trim().toLocaleUpperCase('ru').replace(/[\s–—_]+/g, '-').replace(/-+/g, '-');

function educationFields({ fromMisis, university, institute, group = '' }, institutes) {
  return `
    <div class="study ${fromMisis ? '' : 'hidden'}" data-institute>
      <fieldset class="institutes">
        <legend>Институт</legend>
        <div class="chips wrap">${institutes.map(item => `<label class="chip pick"><input type="radio" name="institute" value="${esc(item.id)}" ${institute?.id === item.id ? 'checked' : ''}><span>${esc(item.short)}</span></label>`).join('')}
          <label class="chip pick"><input type="radio" name="institute" value="" ${institute ? '' : 'checked'}><span>Не указан</span></label>
        </div>
        <small class="hint small" data-institute-title>${esc(institutes.find(item => item.id === institute?.id)?.title ?? '')}</small>
      </fieldset>
      <label class="field" data-group-field>
        <span>Академическая группа</span>
        <input name="group" value="${esc(group)}" placeholder="БИВТ-25-4-8" autocomplete="off" autocapitalize="characters" spellcheck="false" inputmode="text" aria-describedby="group-hint">
        <small class="hint small" id="group-hint" data-group-hint>Как в расписании МИСИС. Можно указать позже.</small>
      </label>
    </div>
    <label class="choice check">
      <input type="checkbox" name="notMisis" ${fromMisis ? '' : 'checked'}>
      <span><strong>Я учусь не в МИСИС</strong></span>
    </label>
    <label class="field ${fromMisis ? 'hidden' : ''}" data-university><span>Вуз (необязательно)</span><input name="university" value="${esc(university)}" maxlength="120" placeholder="Например, МФТИ или ВШЭ" autocomplete="organization"></label>`;
}

function bindEducation(form, institutes) {
  form.notMisis.addEventListener('change', () => {
    form.querySelector('[data-university]').classList.toggle('hidden', !form.notMisis.checked);
    form.querySelector('[data-institute]').classList.toggle('hidden', form.notMisis.checked);
  });
  form.querySelectorAll('input[name="institute"]').forEach(input => input.addEventListener('change', () => {
    form.querySelector('[data-institute-title]').textContent = institutes.find(item => item.id === input.value)?.title ?? '';
    haptic('light');
  }));
  // Группа: подсказка формата, ошибка только после ухода с поля.
  const groupInput = form.group;
  const hint = form.querySelector('[data-group-hint]');
  const checkGroup = () => {
    const value = normalizeGroup(groupInput.value);
    const bad = value !== '' && !GROUP_RE.test(value);
    groupInput.toggleAttribute('aria-invalid', bad);
    hint.classList.toggle('error', bad);
    hint.textContent = bad ? 'Формат как в расписании: буквы, год и номер группы — БИВТ-25-4-8' : 'Как в расписании МИСИС. Можно указать позже.';
    return !bad;
  };
  groupInput.addEventListener('blur', () => { groupInput.value = normalizeGroup(groupInput.value); checkGroup(); });
  groupInput.addEventListener('input', () => { if (groupInput.hasAttribute('aria-invalid')) checkGroup(); });
  form.checkGroup = () => form.notMisis.checked || checkGroup();
}
function educationValue(form) {
  const value = { fromMisis: !form.notMisis.checked, university: form.university.value };
  if (!value.fromMisis) return value;
  return { ...value, institute: form.querySelector('input[name="institute"]:checked')?.value ?? '', group: normalizeGroup(form.group.value) };
}

async function renderWelcome(token, { user: currentUser, destination } = {}) {
  const [user, options, institutes] = await Promise.all([currentUser ?? api.getMe(), api.listInterestOptions(), api.listInstitutes()]);
  if (token !== ui.token) return;
  if (!api.isMock) {
    document.body.dataset.screen = 'welcome';
    setBackButton(false);
  }
  const selected = new Set(user.interests.filter(item => options.includes(item)));
  page(`
    <form class="welcome form" id="welcome-form" novalidate data-step="1">
      <header class="welcome-top">
        <img class="welcome-logo" src="./assets/catalog/itam.svg" alt="ITAM" width="64" height="20">
        <button class="welcome-back" type="button" data-back>${icons.chevronLeft(18)}Назад</button>
        <span class="welcome-progress" aria-hidden="true"><i></i><i></i></span>
      </header>

      <section class="welcome-step" data-step-1>
        <p class="welcome-hello">Привет, ${esc(user.firstName)}</p>
        <h1 class="welcome-q">Что тебе интересно?</h1>
        <p class="welcome-note">По этим темам подберём курсы и события. Остальное тоже будет в каталоге.</p>
        <div class="chips wrap">${options.map(item => `<button class="chip ${selected.has(item) ? 'on' : ''}" type="button" data-interest="${esc(item)}" aria-pressed="${selected.has(item)}">${esc(item)}</button>`).join('')}</div>
      </section>

      <section class="welcome-step" data-step-2 hidden>
        <h1 class="welcome-q">Где ты учишься?</h1>
        <p class="welcome-note">${api.isMock ? 'От выбора института зависят подсказки о доступности.' : 'Эти данные можно изменить в профиле.'}</p>
        ${educationFields(user, institutes)}
      </section>

      <p class="hint" role="alert" hidden></p>
      <div class="welcome-actions">
        <button class="btn orange" type="submit" data-count>Дальше</button>
        <button class="link" type="button" data-skip>Пропустить</button>
      </div>
    </form>`, { bare: true });

  const form = document.querySelector('#welcome-form');
  const submit = form.querySelector('[data-count]');
  const skip = form.querySelector('[data-skip]');
  const notice = form.querySelector('[role="alert"]');
  const buttons = Array.from(form.querySelectorAll('button'));
  let saving = false;
  const steps = [form.querySelector('[data-step-1]'), form.querySelector('[data-step-2]')];
  let step = 1;
  const show = next => {
    step = next;
    form.dataset.step = String(step);
    steps.forEach((node, i) => { node.hidden = i !== step - 1; });
    submit.textContent = step === 1 ? 'Дальше' : 'Готово';
    skip.textContent = step === 1 ? 'Пропустить' : 'Заполню позже';
    sync();
    window.scrollTo(0, 0);
  };
  const sync = () => { submit.disabled = step === 1 && !selected.size; };
  form.querySelectorAll('[data-interest]').forEach(button => button.addEventListener('click', () => {
    const value = button.dataset.interest;
    if (selected.has(value)) selected.delete(value); else selected.add(value);
    button.classList.toggle('on', selected.has(value));
    button.setAttribute('aria-pressed', String(selected.has(value)));
    haptic('light');
    sync();
  }));
  bindEducation(form, institutes);
  show(!api.isMock && user.onboardingStep === 'interests' ? 2 : 1);
  const save = async skipStep => {
    if (saving) return;
    if (step === 2 && !skipStep && !form.checkGroup()) { form.group.focus(); return; }
    saving = true;
    buttons.forEach(button => { button.disabled = true; });
    notice.hidden = true;
    try {
      if (step === 1) {
        if (!api.isMock) {
          ui.httpUser = await api.advanceOnboarding([...selected]);
          if (!form.isConnected) return;
          if (ui.httpUser.onboarded) {
            go(destination || '#/', { replace: true });
            return;
          }
        }
        show(2);
        return;
      }
      let updated;
      if (skipStep && !api.isMock) {
        updated = await api.skipOnboarding();
      } else {
        const study = skipStep
          ? { fromMisis: user.fromMisis, university: user.university, institute: user.institute?.id, group: user.group }
          : educationValue(form);
        updated = await api.completeOnboarding({ interests: [...selected], ...study });
      }
      if (!api.isMock) ui.httpUser = updated;
      if (!form.isConnected) return;
      ui.onboarded = true;
      haptic('success');
      if (updated.interests.length) toast('Подборка на главной');
      ui.depth = 0;
      go(destination || (!api.isMock && skipStep && !updated.interests.length ? '#/catalog' : '#/'), { replace: true });
    } catch (error) {
      notice.textContent = error.message;
      notice.hidden = false;
    } finally {
      saving = false;
      buttons.forEach(button => { button.disabled = false; });
      sync();
    }
  };
  form.querySelector('[data-back]').addEventListener('click', () => show(1));
  form.addEventListener('submit', event => {
    event.preventDefault();
    if (!submit.disabled) save(false);
  });
  skip.addEventListener('click', () => save(true));
}

// Профиль: где учусь
async function openEducation() {
  const [user, institutes] = await Promise.all([api.getMe(), api.listInstitutes()]);
  const dialog = openSheet(`
    <form class="sheet-body form" method="dialog" novalidate>
      <div class="sheet-head"><strong>Где учусь</strong><button class="icon" type="button" data-close aria-label="Закрыть">${icons.close(20)}</button></div>
      ${educationFields(user, institutes)}
      <p class="hint" role="alert" hidden></p>
      <button class="btn orange" type="submit">Сохранить</button>
    </form>`);
  const form = dialog.querySelector('form');
  bindEducation(form, institutes);
  form.addEventListener('submit', async event => {
    event.preventDefault();
    const submit = form.querySelector('[type="submit"]');
    if (submit.disabled) return;
    if (!form.checkGroup()) { form.group.focus(); return; }
    const notice = form.querySelector('[role="alert"]');
    submit.disabled = true;
    notice.hidden = true;
    try {
      const updated = await api.updateEducation(educationValue(form));
      if (!api.isMock) ui.httpUser = updated;
      dialog.close();
      render();
    } catch (error) {
      notice.textContent = error.message;
      notice.hidden = false;
      submit.disabled = false;
    }
  });
}

// ---------- Роутер ----------

async function render() {
  const token = ++ui.token;
  const [section = '', id, sessionId] = location.hash.replace(/^#\/?/, '').split('/');
  if ((!api.isMock && !HTTP_SCREENS.includes(section)) || (guest && section === '')) {
    location.replace(mainRoute);
    return;
  }
  try {
    if (!api.isMock && !guest) {
      if (!ui.httpUser) {
        page(loading(), { bare: true });
        const user = await api.getMe();
        if (token !== ui.token) return;
        ui.httpUser = user;
        trackSignal('app', 'launch', 'open');
      }
      if (!ui.httpUser.onboarded) {
        // Оставляем целевой hash на месте, чтобы сохранить ссылку при перезагрузке.
        const destination = section ? location.hash : '';
        await renderWelcome(token, { user: ui.httpUser, destination });
        return;
      }
    }
    if (api.isMock && ui.onboarded === null) {
      const user = await api.getMe();
      if (token !== ui.token) return;
      ui.onboarded = user.onboarded;
    }
    if (api.isMock && !ui.onboarded && section !== 'welcome' && !startParam()) {
      location.replace('#/welcome');
      return;
    }
    const tabRoutes = { '': 'home', catalog: 'catalog', my: 'my', profile: 'profile' };
    if (!api.isMock && ['activity', 'club', 'course'].includes(section)) ui.tab = 'catalog';
    const isTab = Object.hasOwn(tabRoutes, section);
    if (isTab) ui.tab = tabRoutes[section];
    if (section === 'visit') ui.tab = 'my';
    if (['stats', 'credits', 'mentors', 'mentor', 'mentor-request'].includes(section)) ui.tab = 'profile';
    document.body.dataset.screen = section || 'home';
    setBackButton(!isTab && section !== 'welcome', back);
    window.scrollTo(0, 0);

    if (section === '') await renderHome(token);
    else if (section === 'catalog') renderCatalog(id ?? '');
    else if (section === 'my') await renderMy(token);
    else if (section === 'profile') await renderProfile(token);
    else if (section === 'stats') await renderStats(token);
    else if (section === 'activity') await renderActivity(id, token);
    else if (section === 'visit') await renderVisit(id, token, sessionId);
    else if (section === 'club') await renderClub(id, token);
    else if (section === 'welcome') await renderWelcome(token);
    else if (section === 'course') await renderCourse(id, token);
    else if (section === 'homework') await renderHomework(id, token);
    else if (section === 'credits') await renderCredits(id, token);
    else if (section === 'mentors') await renderMentors(token);
    else if (section === 'mentor') await renderMentor(id, token);
    else if (section === 'mentor-request') await renderMentorRequest(id, token);
    else location.replace('#/');
    if (token === ui.token) recordSection(section);
  } catch (error) {
    if (token !== ui.token) return;
    console.error(error);
    page(`${mainBar()}<p class="empty">${esc(error.message || 'Не удалось загрузить данные.')}</p><button class="btn ghost" type="button" data-action="retry">Повторить</button>`);
  }
}

// Горизонтальные ряды (чипы, карусели) мышью: колесо над рядом чипов листает его вбок,
// любой ряд можно тащить. Пальцем всё листается само.
const H_TRACKS = '.chips:not(.wrap), .picks, .courses:not(.grid), .features';
root.addEventListener('wheel', event => {
  const track = event.target.closest('.chips:not(.wrap)');
  if (!track || track.scrollWidth <= track.clientWidth || Math.abs(event.deltaX) > Math.abs(event.deltaY)) return;
  const max = track.scrollWidth - track.clientWidth;
  const next = Math.min(max, Math.max(0, track.scrollLeft + event.deltaY));
  if (next === track.scrollLeft) return;
  event.preventDefault();
  track.scrollLeft = next;
}, { passive: false });
let drag = null;
root.addEventListener('pointerdown', event => {
  if (event.pointerType !== 'mouse' || event.button !== 0) return;
  const track = event.target.closest(H_TRACKS);
  if (track && track.scrollWidth > track.clientWidth) drag = { track, x: event.clientX, left: track.scrollLeft, moved: false };
});
window.addEventListener('pointermove', event => {
  if (!drag) return;
  const dx = event.clientX - drag.x;
  if (!drag.moved && Math.abs(dx) < 6) return;
  if (!drag.moved) { drag.moved = true; drag.track.classList.add('dragging'); }
  drag.track.scrollLeft = drag.left - dx;
});
window.addEventListener('pointerup', () => {
  if (!drag) return;
  const { track, moved } = drag;
  drag = null;
  track.classList.remove('dragging');
  // Отпустили после перетаскивания — это не клик по карточке или чипу.
  if (moved) {
    const preventDragClick = event => { event.preventDefault(); event.stopPropagation(); };
    track.addEventListener('click', preventDragClick, { capture: true, once: true });
    // Если отпускание мыши не породило click, следующий осознанный клик должен сработать.
    setTimeout(() => track.removeEventListener('click', preventDragClick, true), 0);
  }
});
// Затухание у края ряда чипов, пока справа есть что листать.
const markChipEdges = track => track.classList.toggle('more-right', track.scrollLeft + track.clientWidth < track.scrollWidth - 4);
root.addEventListener('scroll', event => { if (event.target.matches?.('.chips:not(.wrap)')) markChipEdges(event.target); }, true);
new MutationObserver(() => root.querySelectorAll('.chips:not(.wrap)').forEach(markChipEdges)).observe(root, { childList: true, subtree: true });

root.addEventListener('click', event => {
  const link = event.target.closest('a[href^="#"]');
  if (link) {
    event.preventDefault();
    if (link.dataset.action === 'show-in-calendar') ui.cal.anchor = ui.cal.selected = link.dataset.day;
    const href = link.getAttribute('href');
    // Переход по вкладке начинает новую историю раздела.
    if (link.hasAttribute('data-tab')) {
      ui.depth = 0;
      go(href, { replace: true });
    } else go(href);
    return;
  }
  const control = event.target.closest('[data-action]');
  if (!control || control.disabled) return;
  const { action } = control.dataset;
  if (action === 'back') back();
  else if (action === 'open-url') {
    if (control.dataset.externalId) trackSignal('activity', control.dataset.externalId, 'outbound');
    openExternal(control.dataset.url);
  }
  else if (action === 'register') doRegister(control.dataset.id, control);
  else if (action === 'enroll') doEnroll(control);
  else if (action === 'plan' || action === 'unplan') togglePlan(control);
  else if (action === 'catalog-scope-menu') {
    const dialog = openSheet(`
      <div class="sheet-body">
        <div class="sheet-head"><strong>Где проходит</strong><button class="icon" type="button" data-close aria-label="Закрыть">${icons.close(20)}</button></div>
        <div class="options" role="radiogroup">${SCOPES.map(item => `<button class="option" type="button" role="radio" aria-checked="${ui.catalogScope === item.id}" data-scope="${item.id}"><span><strong>${item.label}</strong><small>${item.hint}</small></span>${ui.catalogScope === item.id ? icons.check(20) : ''}</button>`).join('')}</div>
      </div>`);
    dialog.addEventListener('click', event => {
      const option = event.target.closest('[data-scope]');
      if (!option) return;
      ui.catalogScope = option.dataset.scope;
      haptic('light');
      dialog.close();
      updateCatalog();
    });
  }
  else if (action === 'feedback') openFeedback({ type: control.dataset.type, subject: control.dataset.subject });
  else if (action === 'leave-course') {
    if (confirm('Покинуть курс? Уроки пропадут из расписания.')) removePersonalLink(control, () => api.leaveCourse(control.dataset.course), 'Вы покинули курс');
  } else if (action === 'mentor-direction') { ui.mentorDirection = control.dataset.direction; render(); }
  else if (action === 'cancel') {
    if (confirm('Отменить запись на занятие?')) removePersonalLink(control, () => api.cancelRegistration(control.dataset.id), 'Запись отменена');
  }
  else if (action === 'checkin') quickCheckin();
  else if (action === 'interests') openInterests().catch(error => toast(error.message));
  else if (action === 'education') openEducation().catch(error => toast(error.message));
  else if (action === 'notifications') openNotifications().catch(error => toast(error.message));
  else if (action === 'retry') render();
  else if (action === 'rec-menu') openRecMenu(control.dataset.id);
  else if (action === 'catalog-type') setCatalogType(control.dataset.type);
  else if (action === 'cal-view') {
    ui.cal.view = control.dataset.view;
    if (ui.cal.view === 'month' && monthStart(ui.cal.selected) !== monthStart(ui.cal.anchor)) ui.cal.selected = ui.cal.anchor;
    updateCalendar();
  }
  else if (action === 'cal-shift') shiftCalendar(Number(control.dataset.dir));
  else if (action === 'cal-today') { ui.cal.anchor = ui.cal.selected = todayKey(); updateCalendar(); }
  else if (action === 'cal-day') { ui.cal.selected = control.dataset.day; if (monthStart(control.dataset.day) !== monthStart(ui.cal.anchor)) ui.cal.anchor = control.dataset.day; updateCalendar(); }
  else if (action === 'cal-public') { ui.cal.showPublic = !ui.cal.showPublic; updateCalendar(); }
  else if (action === 'retry-calendar') updateCalendar();
  else if (action === 'history-item') toast(control.dataset.title);
  else if (action === 'heat-cell') toast(control.dataset.title);
  else if (action === 'stats-period') { ui.statsPeriod = control.dataset.period; render(); }
  else if (action === 'reset') {
    if (confirm('Удалить записи и посещения из этого браузера?')) api.resetDemo().then(() => { ui.onboarded = null; toast('Данные сброшены'); render(); });
  }
});

root.addEventListener('keydown', event => {
  if ((event.key === 'Enter' || event.key === ' ') && event.target.matches('[role="button"][data-action]')) {
    event.preventDefault();
    event.target.click();
  }
});

// Линия «сейчас» в расписании сдвигается раз в минуту.


window.addEventListener('hashchange', render);
initTelegram();
// In hybrid mode the demo profile stays local. Establish a verified analytics identity separately.
const signals = api.createSignalTracker(inTelegram);
function recordSection(section) {
  if (['', 'catalog', 'my', 'profile', 'stats', 'mentors', 'credits'].includes(section)) {
    trackSignal('app', section || 'home', 'open');
  }
}
if (inTelegram && (api.withImports || !api.isMock)) {
  if (api.withImports) trackSignal('app', 'launch', 'open');
  if (globalThis.IntersectionObserver) observeReach(root, trackSignal);
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) {
      trackSignal('app', 'launch', 'open');
      recordSection(document.body.dataset.screen);
    }
  });
}
if (!applyStartParam()) render();
warmCatalogArt();

function trackSignal(entity, id, action) {
  signals.record(entity, id, action).catch(() => {});
}
