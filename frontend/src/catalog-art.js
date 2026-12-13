// Общие иллюстрации для демо и серверного каталога. ID приходят из API.
const covers = new Set([
  'product-design', 'backend-golang', 'frontend', 'classic-ml', '3d-game-art',
  'advanced-golang', 'ctf', 'flutter', 'touchdesigner', 'analytics', 'graphic-design',
]);
const logos = { 'design-club': 'design', 'hack-club': 'hackClub', 'ai-club': 'AI', 'gamedev-club': 'gamedev', 'robotics-club': 'robo', 'acm-club': 'acm', 'ctf-club': 'ctf' };

export const courseCover = id => covers.has(id) ? `./assets/catalog/${id}.webp` : '';
export const clubLogoUrl = id => Object.hasOwn(logos, id) ? `./assets/catalog/${logos[id]}.svg` : '';

// Начинаем загрузку вместе с первым запросом данных. Постер события и шапка важнее.
export function warmCatalogArt() {
  for (const src of [...Array.from(covers, courseCover), ...Object.keys(logos).map(clubLogoUrl)]) {
    const image = new Image();
    image.fetchPriority = 'low';
    image.src = src;
  }
}
