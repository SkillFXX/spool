// Icônes de Spool. Deux familles :
//  - ICONS   : pleines (lecture, pause, cœur… comme sur Spotify), un seul tracé 24×24 ;
//  - STROKES : au trait (2 px, bouts arrondis), pour tout le reste : plus net et plus léger.
export const ICONS = {
  play: 'M8 5.14v13.72a1 1 0 0 0 1.5.86l11.04-6.86a1 1 0 0 0 0-1.72L9.5 4.28A1 1 0 0 0 8 5.14z',
  pause: 'M7 4h3.5a.5.5 0 0 1 .5.5v15a.5.5 0 0 1-.5.5H7a.5.5 0 0 1-.5-.5v-15A.5.5 0 0 1 7 4zm6.5 0H17a.5.5 0 0 1 .5.5v15a.5.5 0 0 1-.5.5h-3.5a.5.5 0 0 1-.5-.5v-15a.5.5 0 0 1 .5-.5z',
  prev: 'M6 5h2v14H6zm3.5 7L19 5.5v13z',
  next: 'M16 5h2v14h-2zM5 18.5V5.5L14.5 12z',
  heartFill: 'M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z',
  error: 'M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm1 15h-2v-2h2zm0-4h-2V7h2z',
  note: 'M12 3v10.55A4 4 0 1 0 14 17V7h4V3z',
  homeFill: 'M12.5 3.25a1 1 0 0 0-1 0L3 8.17V21h6.5v-6h5v6H21V8.17z',
};

export const STROKES = {
  home: '<path d="M3 10.5 12 3l9 7.5"/><path d="M5 9.5V20a1 1 0 0 0 1 1h4v-6h4v6h4a1 1 0 0 0 1-1V9.5"/>',
  search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-3.6-3.6"/>',
  library: '<path d="M4 4v16"/><path d="M9 4v16"/><path d="m14.2 5.4 4.1 14.6"/><path d="m18.9 4-4.7 1.5"/>',
  shuffle: '<path d="M3 17h2.2a4 4 0 0 0 3.2-1.6l6.2-8.8A4 4 0 0 1 17.8 5H21"/><path d="m18 2 3 3-3 3"/><path d="M3 7h2.2a4 4 0 0 1 3 1.4"/><path d="M21 19h-3.2a4 4 0 0 1-3.2-1.6l-.4-.6"/><path d="m18 16 3 3-3 3"/>',
  repeat: '<path d="m17 2 4 4-4 4"/><path d="M3 11v-1a4 4 0 0 1 4-4h14"/><path d="m7 22-4-4 4-4"/><path d="M21 13v1a4 4 0 0 1-4 4H3"/>',
  repeatOne: '<path d="m17 2 4 4-4 4"/><path d="M3 11v-1a4 4 0 0 1 4-4h14"/><path d="m7 22-4-4 4-4"/><path d="M21 13v1a4 4 0 0 1-4 4H3"/><path d="M11 10h1.2v4.4"/>',
  heart: '<path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7z"/>',
  plus: '<path d="M12 5v14"/><path d="M5 12h14"/>',
  more: '<circle cx="5" cy="12" r="1.2"/><circle cx="12" cy="12" r="1.2"/><circle cx="19" cy="12" r="1.2"/>',
  volume: '<path d="M11 5 6 9H3v6h3l5 4z"/><path d="M15.5 8.5a5 5 0 0 1 0 7"/><path d="M18.5 5.5a9 9 0 0 1 0 13"/>',
  mute: '<path d="M11 5 6 9H3v6h3l5 4z"/><path d="m16 9 5 6"/><path d="m21 9-5 6"/>',
  now: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M15 4v16"/><circle cx="9" cy="12" r="2"/>',
  lyrics: '<rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5 11a7 7 0 0 0 14 0"/><path d="M12 18v3"/>',
  close: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
  clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  user: '<circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/>',
  shield: '<path d="M12 3 4 6v6c0 4.5 3.2 8 8 9 4.8-1 8-4.5 8-9V6z"/><path d="m9 12 2 2 4-4"/>',
  logout: '<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><path d="m16 17 5-5-5-5"/><path d="M21 12H9"/>',
  trash: '<path d="M4 7h16"/><path d="M10 11v6"/><path d="M14 11v6"/><path d="M6 7l1 13a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1l1-13"/><path d="M9 7V4h6v3"/>',
  chevronLeft: '<path d="m15 18-6-6 6-6"/>',
  chevronRight: '<path d="m9 18 6-6-6-6"/>',
  chevronUp: '<path d="m6 15 6-6 6 6"/>',
  chevronDown: '<path d="m6 9 6 6 6-6"/>',
  refresh: '<path d="M21 12a9 9 0 0 1-15.5 6.2L3 16"/><path d="M3 12A9 9 0 0 1 18.5 5.8L21 8"/><path d="M21 3v5h-5"/><path d="M3 21v-5h5"/>',
  disc: '<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="2.5"/>',
  key: '<circle cx="8" cy="15" r="4"/><path d="m11 12 9-9"/><path d="m16 7 3 3"/>',
  check: '<path d="m5 12 5 5 9-10"/>',
  x: '<path d="M6 6l12 12"/><path d="M18 6 6 18"/>',
};
