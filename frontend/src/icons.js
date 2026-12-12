const svg = (body, size = 22) =>
  `<svg width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${body}</svg>`;

export const icons = {
  home: s => svg('<path d="M4 10.5 12 4l8 6.5V19a1 1 0 0 1-1 1h-4.5v-5.5h-5V20H5a1 1 0 0 1-1-1z"/>', s),
  grid: s => svg('<rect x="4" y="4" width="6.5" height="6.5" rx="1"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1"/><rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1"/>', s),
  calendar: s => svg('<rect x="4" y="5.5" width="16" height="14.5" rx="2"/><path d="M8 3.5v4M16 3.5v4M4 10h16M8 14h2M8 17h2"/>', s),
  user: s => svg('<circle cx="12" cy="8.5" r="3.6"/><path d="M5 20c.7-3.7 3.5-5.8 7-5.8s6.3 2.1 7 5.8"/>', s),
  pin: s => svg('<path d="M12 21s-6.5-5.6-6.5-11a6.5 6.5 0 0 1 13 0c0 5.4-6.5 11-6.5 11z"/><circle cx="12" cy="10" r="2.3"/>', s),
  search: s => svg('<circle cx="11" cy="11" r="6.5"/><path d="m20 20-4.2-4.2"/>', s),
  arrowRight: s => svg('<path d="M5 12h14M13 6l6 6-6 6"/>', s).replace('<svg ', '<svg class="i-arrow" '),
  arrowLeft: s => svg('<path d="M19 12H5M11 6l-6 6 6 6"/>', s),
  arrowUpRight: s => svg('<path d="M7 17 17 7M8 7h9v9"/>', s),
  qr: s => svg('<rect x="4" y="4" width="6" height="6" rx="1"/><rect x="14" y="4" width="6" height="6" rx="1"/><rect x="4" y="14" width="6" height="6" rx="1"/><path d="M14 14h2.5v2.5H14zM18 14h2M14 18.5v1.5M17.5 18h2.5v2"/>', s),
  chat: s => svg('<path d="M5 5h14a1 1 0 0 1 1 1v9a1 1 0 0 1-1 1H10l-4.5 3.5V16H5a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1z"/>', s),
  peaks: s => svg('<path d="M3 19 9.5 8l6.5 11zM12.5 13.5 15.5 9 21 19h-5"/>', s),
  book: s => svg('<path d="M12 7c-1.8-1.4-4.6-2-8-2v13c3.4 0 6.2.6 8 2 1.8-1.4 4.6-2 8-2V5c-3.4 0-6.2.6-8 2zM12 7v13"/>', s),
  plus: s => svg('<path d="M12 5v14M5 12h14"/>', s),
  close: s => svg('<path d="M6 6l12 12M18 6 6 18"/>', s),
  chevronLeft: s => svg('<path d="m15 5-7 7 7 7"/>', s),
  chevronDown: s => svg('<path d="m6 9 6 6 6-6"/>', s),
  chevronRight: s => svg('<path d="m9 5 7 7-7 7"/>', s),
  more: s => svg('<circle cx="5.5" cy="12" r="1.2" fill="currentColor"/><circle cx="12" cy="12" r="1.2" fill="currentColor"/><circle cx="18.5" cy="12" r="1.2" fill="currentColor"/>', s),
  // Был ✦; заменён на сердце: интересы, а не «магия».
  sparkle: s => svg('<path d="M12 20s-7-4.4-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.6-7 10-7 10z"/>', s),
  users: s => svg('<circle cx="9" cy="9" r="3.2"/><path d="M3.5 19c.6-3 2.8-4.7 5.5-4.7s4.9 1.7 5.5 4.7"/><path d="M15.5 5.9a3.2 3.2 0 0 1 0 6.2M17 14.6c1.9.5 3.1 2 3.5 4.4"/>', s),
  bookmark: s => svg('<path d="M7 4h10v17l-5-4-5 4z"/>', s),
  flag: s => svg('<path d="M6 21V4M6 4h11l-2 4 2 4H6"/>', s),
  clock: s => svg('<circle cx="12" cy="12" r="8"/><path d="M12 7.5V12l3 2"/>', s),
  check: s => svg('<path d="m5 12.5 4.5 4.5L19 7.5"/>', s),
  chart: s => svg('<path d="M4 20h16M7 16v-5M12 16V6M17 16v-8"/>', s),
  briefcase: s => svg('<rect x="3.5" y="7" width="17" height="12.5" rx="2"/><path d="M9 7V5.5a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1V7M3.5 12.5h17"/>', s),
  trophy: s => svg('<path d="M8 4h8v5a4 4 0 0 1-8 0zM8 6H5a3 3 0 0 0 3 4M16 6h3a3 3 0 0 1-3 4M12 13v4M8.5 20h7M9.5 17h5"/>', s),
};
