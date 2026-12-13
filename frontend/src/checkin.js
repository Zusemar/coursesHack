export function parseCheckinQR(value) {
  const match = /^itam-checkin:([a-z0-9]+(?:-[a-z0-9]+)*):(\d{6})$/.exec(value);
  return match && match[1].length <= 100 ? { sessionId: match[1], code: match[2] } : null;
}

export function checkinOptions(items, now = Date.now()) {
  const cutoff = now - 14 * 24 * 60 * 60 * 1000;
  return items
    .map(item => ({ item, start: Date.parse(item.startsAt), end: Date.parse(item.endsAt) }))
    .filter(({ start, end }) => Number.isFinite(start) && end >= cutoff)
    .map(option => ({ ...option, distance: Math.max(option.start - now, now - option.end, 0) }))
    .sort((a, b) => a.distance - b.distance || a.start - b.start || a.item.id.localeCompare(b.item.id))
    .map(({ item }) => item);
}
