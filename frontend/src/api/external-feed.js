// Public catalog only. Keep the demo participant and all writes on this device.
export function createFeed(update, now = Date.now) {
  let nextCheck = 0;
  let pending;
  let unavailable = false;

  async function fetchFeed() {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 5000);
    try {
      const response = await fetch('/api/catalog?scope=external', {
        signal: controller.signal, credentials: 'omit', headers: { Accept: 'application/json' },
      });
      if (!response.ok) throw new Error('Catalog unavailable');
      const { sections } = await response.json();
      const items = new Map();
      for (const section of sections) {
        for (const item of section.items) {
          if (!item.external || item.isDemo !== false || !/^ext-[a-z0-9-]+$/.test(item.id)
              || !['meetup', 'hackathon', 'internship'].includes(item.kind)
              || !item.title || !item.eyebrow || !Array.isArray(item.tags)
              || !item.externalUrl?.startsWith('https://')) continue;
          items.set(item.id, item);
        }
      }
      update([...items.values()]);
      unavailable = false;
      nextCheck = now() + 5 * 60_000;
    } catch {
      // Preserve the last successful snapshot on transient errors.
      unavailable = true;
      nextCheck = now() + 15_000;
    } finally {
      clearTimeout(timeout);
    }
  }

  return async function refresh() {
    if (now() >= nextCheck) {
      pending ??= fetchFeed().finally(() => { pending = undefined; });
      await pending;
    }
    return unavailable;
  };
}
