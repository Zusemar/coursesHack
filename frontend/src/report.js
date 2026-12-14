import { analyticsCSV, sendAnalytics } from './api/index.js';
import { addDays, todayKey, calendarDate } from './format.js';

const periods = [[1, 'Сегодня'], [7, '7 дней'], [30, '30 дней'], [0, 'Даты']];

export function reportForm() {
  const end = todayKey();
  return `<form id="export-analytics" class="report">
    <strong>Отчёт для дирекции</strong>
    <div class="report-periods" role="group" aria-label="Период отчёта">
      ${periods.map(([days, label]) => `<button type="button" class="chip" data-days="${days}">${label}</button>`).join('')}
    </div>
    <div class="report-dates" hidden>
      <label class="field"><span>С</span><input required name="from" type="date" value="${addDays(end, -29)}"></label>
      <label class="field"><span>По</span><input required name="to" type="date" value="${end}"></label>
    </div>
    <small data-range></small>
    <small>В сообщении будут итоги и разбивка по категориям. В файле — данные по каждой карточке без имён участников.</small>
    <button class="btn orange" type="submit" value="send">Сводка и CSV в Telegram</button>
    <button class="link center" type="submit" value="download">Скачать CSV</button>
    <div role="status" aria-live="polite"></div>
    <button class="link center" type="button" data-share hidden>Поделиться файлом</button>
  </form>`;
}

export function bindReport(form) {
  const dates = form.querySelector('.report-dates');
  const range = form.querySelector('[data-range]');
  const status = form.querySelector('[role=status]');
  const share = form.querySelector('[data-share]');
  const controls = [...form.querySelectorAll('button, input')];
  const { from, to } = form.elements;
  let file;
  let busy = false;

  function reset() {
    status.textContent = '';
    share.hidden = true;
    file = undefined;
    range.textContent = dates.hidden
      ? `${calendarDate(from.value)}${from.value === to.value ? "" : " – " + calendarDate(to.value)} · МСК`
      : 'До 366 дней включительно · МСК';
  }

  function select(period) {
    for (const button of form.querySelectorAll('[data-days]')) {
      const selected = Number(button.dataset.days) === period;
      button.classList.toggle('on', selected);
      button.setAttribute('aria-pressed', String(selected));
    }
    dates.hidden = period !== 0;
    if (period) {
      to.value = todayKey();
      from.value = addDays(to.value, 1 - period);
    }
    reset();
  }

  select(7);
  form.addEventListener('input', reset);
  form.querySelectorAll('[data-days]').forEach(button =>
    button.addEventListener('click', () => select(Number(button.dataset.days))));
  share.onclick = async () => {
    try { await navigator.share({ files: [file] }); }
    catch (error) { if (error.name !== 'AbortError') status.textContent = 'Не удалось поделиться файлом.'; }
  };

  form.onsubmit = async event => {
    event.preventDefault();
    if (busy) return;
    reset();
    const start = from.value;
    const end = to.value;
    if (!start || !end || start > end || addDays(start, 365) < end) {
      status.textContent = 'Укажи период от 1 до 366 дней.';
      return;
    }
    const send = event.submitter?.value === 'send';
    busy = true;
    controls.forEach(control => { control.disabled = true; });
    status.textContent = send ? 'Отправляем файл в Telegram…' : 'Готовим CSV…';
    try {
      if (send) {
        await sendAnalytics(start, end);
        status.textContent = 'Сводка и CSV отправлены в личный чат с ботом.';
        return;
      }
      const blob = await analyticsCSV(start, end);
      if (!form.isConnected) return;
      const link = document.createElement('a');
      link.href = URL.createObjectURL(blob);
      link.download = `itam-${start}-${end}.csv`;
      form.append(link);
      link.click();
      link.remove();
      setTimeout(() => URL.revokeObjectURL(link.href), 60000);
      status.textContent = 'Если загрузка не началась, выбери получение в чате.';
      if (navigator.canShare && navigator.share && window.File) {
        file = new File([blob], link.download, { type: 'text/csv' });
        share.hidden = !navigator.canShare({ files: [file] });
      }
    } catch (error) {
      status.textContent = error.message || 'Не удалось получить отчёт.';
    } finally {
      busy = false;
      controls.forEach(control => { control.disabled = false; });
    }
  };
}
