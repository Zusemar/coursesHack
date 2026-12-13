// Тонкая обёртка над Telegram WebApp. Вне Telegram все методы безопасно ничего не делают,
// поэтому демо открывается и в обычном браузере.

const tg = globalThis.Telegram?.WebApp;
export const inTelegram = Boolean(tg && tg.initData);
// Старые клиенты не знают части методов: проверяем версию, а не ловим предупреждения.
const supports = version => Boolean(inTelegram && tg.isVersionAtLeast?.(version));

export function initTelegram() {
  if (!inTelegram) return;
  tg.ready();
  tg.expand();
  if (supports('6.1')) {
    // Цвет фона ITAM.Bot
    tg.setHeaderColor('#0e0d0f');
    tg.setBackgroundColor('#0e0d0f');
  }
}

let backHandler = null;
export function setBackButton(visible, onBack) {
  if (!supports('6.1') || !tg.BackButton) return;
  if (backHandler) tg.BackButton.offClick(backHandler);
  backHandler = null;
  if (visible) {
    backHandler = onBack;
    tg.BackButton.onClick(backHandler);
    tg.BackButton.show();
  } else {
    tg.BackButton.hide();
  }
}

export function haptic(type = 'success') {
  if (!supports('6.1')) return;
  try {
    if (type === 'light') tg?.HapticFeedback?.impactOccurred('light');
    else tg?.HapticFeedback?.notificationOccurred(type);
  } catch {
    // вибрация необязательна
  }
}

export function openExternal(url) {
  if (inTelegram && url.startsWith('https://t.me/')) tg.openTelegramLink(url);
  else if (inTelegram) tg.openLink(url);
  else window.open(url, '_blank', 'noopener,noreferrer');
}

// QR-сканер есть только в мобильном Telegram. Возвращает строку из QR или null.
export const canScanQr = Boolean(inTelegram && tg.showScanQrPopup && !['tdesktop', 'macos', 'web', 'weba', 'webk', 'unknown'].includes(tg.platform));

export function scanQr(text) {
  return new Promise(resolve => {
    const closed = () => { cleanup(); resolve(null); };
    const cleanup = () => tg.offEvent?.('scanQrPopupClosed', closed);
    tg.onEvent?.('scanQrPopupClosed', closed);
    try {
      tg.showScanQrPopup({ text }, value => {
        cleanup();
        resolve(value);
        tg.closeScanQrPopup();
        return true;
      });
    } catch (error) {
      cleanup();
      throw error;
    }
  });
}

// Параметр запуска мини-аппа (t.me/<bot>/app?startapp=...). Вне Telegram — ?startapp= в адресе страницы.
export function startParam() {
  return tg?.initDataUnsafe?.start_param || new URLSearchParams(location.search).get('startapp') || '';
}

// Разрешение боту писать пользователю (Bot API 6.9+). Вне Telegram или в старом клиенте
// возвращает null: тогда сервер узнает о запрете при первой отправке и выключит уведомления.
export function requestWriteAccess() {
  if (!supports('6.9') || !tg.requestWriteAccess) return Promise.resolve(null);
  return new Promise(resolve => tg.requestWriteAccess(granted => resolve(Boolean(granted))));
}
