export function parseCheckinQR(value) {
  const match = /^itam-checkin:([a-z0-9]+(?:-[a-z0-9]+)*):(\d{6})$/.exec(value);
  return match && match[1].length <= 100 ? { sessionId: match[1], code: match[2] } : null;
}

export function checkinOptions(items) {
  return items.filter(item => item.mine && !item.external && item.status === 'registered');
}
