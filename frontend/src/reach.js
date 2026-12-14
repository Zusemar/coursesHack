import { todayKey } from './format.js';

// Only track real card links. Observe replacements after routing and filtering.
export function observeReach(root, track) {
  const selector = 'a[href^="#/activity/"], a.course[href^="#/course/"], a.row[href^="#/course/"]';
  let day = todayKey();
  const seen = new Set();
  const observer = new IntersectionObserver(entries => {
    if (document.hidden) return;
    if (day !== todayKey()) {
      seen.clear();
      day = todayKey();
    }
    for (const { target, intersectionRatio } of entries) {
      if (!target.isConnected || intersectionRatio < 0.5) continue;
      const [, entity, id] = target.hash.split('/');
      if (!id || seen.has(target.hash)) continue;
      seen.add(target.hash);
      track(entity, id, 'impression');
    }
  }, { threshold: 0.5, rootMargin: '0px 0px -64px 0px' });
  function scan(node, method) {
    if (node.nodeType !== 1) return;
    if (node.matches(selector)) observer[method](node);
    for (const link of node.querySelectorAll(selector)) observer[method](link);
  }
  new MutationObserver(records => {
    for (const record of records) {
      record.removedNodes.forEach(node => scan(node, 'unobserve'));
      record.addedNodes.forEach(node => scan(node, 'observe'));
    }
  }).observe(root, { subtree: true, childList: true });
  scan(root, 'observe');
  document.addEventListener('visibilitychange', () => {
    observer.disconnect();
    if (!document.hidden) scan(root, 'observe');
  });
}
