/* Theme-Datei (Karte #1217, ADR-0153 Nachtrag 2026-12-03): Farben, Schrift und
   Ecken aus einer kleinen JSON-Datei — ohne Editor.

   Sicherheit: Die Datei kommt von außen (Dateiauswahl, Projektordner). Jeder
   Wert landet in einer CSS-Senke (style.setProperty) — F-3139 hat gezeigt, wie
   ein ungeprüfter Farbwert dort einen Netzzugriff auslöst (url(…)). Deshalb:
   nur bekannte Schlüssel, Farben NUR #rgb/#rrggbb, Schrift und Ecken aus einer
   festen Liste. Ein einziger Fehler lehnt die ganze Datei ab — nichts wird
   teilweise angewendet. Auch der gespeicherte Stand (localStorage) wird vor
   jedem Anwenden neu geprüft, denn auch der lässt sich von Hand verändern.

   Kein Import von config.js (config.js ruft wendeThemeAn aus apply() auf). */
import { I18n } from './i18n.js';

/* Positivliste: nur CSS-Variablen, die src/style.css schon trägt. */
export const THEME_FARBEN = ['bg', 'surface', 'surface-2', 'border', 'text', 'text-muted', 'accent', 'accent-btn', 'accent-dim'];
const SCHLUESSEL = ['aboardTheme', 'light', 'dark', 'font', 'corners'];
const WAHL = { font: ['system', 'serif', 'mono'], corners: ['square', 'round'] };
const FARBE = /^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i;
export const THEME_MAX_BYTES = 4096;
export const PROJEKT_THEME_DATEI = 'aboard-theme.json';

const istObjekt = v => !!v && typeof v === 'object' && !Array.isArray(v);
const nein = (schluessel, grund) => ({ ok: false, schluessel, grund });

/* WCAG-Kontrastverhältnis zweier Hex-Farben (#rgb/#rrggbb). */
function lum(hex) {
  const h = hex.length === 4 ? hex.replace(/[0-9a-f]/gi, c => c + c) : hex;
  const [r, g, b] = [1, 3, 5].map(i => {
    const v = parseInt(h.slice(i, i + 2), 16) / 255;
    return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}
export function kontrast(a, b) {
  const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p);
  return (x + 0.05) / (y + 0.05);
}

/**
 * Prüft eine Theme-Datei (Text oder schon geparstes Objekt).
 * @returns {{ok:true, theme:object, warnungen:string[]} | {ok:false, schluessel:string, grund:string}}
 *   `theme` ist eine frische Kopie nur mit erlaubten Schlüsseln; `warnungen`
 *   nennt die Modi (light/dark) mit Text/Hintergrund-Kontrast unter 4,5:1.
 */
export function pruefeThemeDatei(eingabe) {
  let d = eingabe;
  if (typeof d === 'string') {
    /* F-3148 d: Bytes messen, nicht Zeichen (Mehrbyte-Zeichen zählen mehrfach) */
    if (new TextEncoder().encode(d).length > THEME_MAX_BYTES) return nein('', 'size');
    try { d = JSON.parse(d); } catch { return nein('', 'json'); }
  }
  if (!istObjekt(d)) return nein('', 'form');
  for (const k of Object.keys(d)) if (!SCHLUESSEL.includes(k)) return nein(k, 'unknown');
  if (d.aboardTheme !== 1) return nein('aboardTheme', 'form');
  const theme = { aboardTheme: 1 };
  for (const k of ['font', 'corners']) {
    if (!Object.hasOwn(d, k)) continue;
    if (!WAHL[k].includes(d[k])) return nein(k, 'wahl');
    theme[k] = d[k];
  }
  const warnungen = [];
  for (const m of ['light', 'dark']) {
    if (!Object.hasOwn(d, m)) continue;
    if (!istObjekt(d[m])) return nein(m, 'form');
    const farben = {};
    for (const [k, v] of Object.entries(d[m])) {
      if (!THEME_FARBEN.includes(k)) return nein(m + '.' + k, 'unknown');
      if (typeof v !== 'string' || !FARBE.test(v)) return nein(m + '.' + k, 'color');
      farben[k] = v;
    }
    theme[m] = farben;
    /* Barrierefreiheit: warnen, aber trotzdem anwenden (Datei und Wahl des Betreibers). */
    if (farben.text && ['bg', 'surface'].some(h => farben[h] && kontrast(farben.text, farben[h]) < 4.5)) warnungen.push(m);
  }
  return { ok: true, theme, warnungen };
}

/* Lesbare Meldung zu einem Prüfergebnis — Fehler oder Kontrastwarnung, sonst ''. */
export function themeMeldung(r) {
  if (!r.ok) return I18n.t('theme.err', r.schluessel.slice(0, 40), I18n.t('theme.err.' + r.grund, r.grund == 'wahl' && WAHL[r.schluessel].join(', ')));
  return r.warnungen.length ? I18n.t('theme.kontrast', r.warnungen.join(', ')) : '';
}

/* Liest eine Datei (File/Blob) und prüft sie; zu große Dateien werden nicht erst gelesen. */
export async function leseThemeDatei(datei) {
  if (datei.size > THEME_MAX_BYTES) return nein('', 'size');
  return pruefeThemeDatei(await datei.text());
}

let projektTheme = null;
let letzte = [null, 'system', true];
let projektErlaubt = true; /* F-3148 b: Abschalter je Gerät (Config.projektTheme) */
let letzteMeldung = '';
let mql;

/* Aktives Theme: die persönliche Datei (je Gerät) vor der des Projektordners. */
export function aktivesTheme(persoenlich = letzte[0]) {
  const r = persoenlich ? pruefeThemeDatei(persoenlich) : null;
  if (r?.ok) return { theme: r.theme, quelle: 'person' };
  return projektTheme && projektErlaubt ? { theme: projektTheme, quelle: 'projekt' } : null;
}

/**
 * Setzt die Farbvariablen des aktiven Themes an <html> — für den gerade
 * wirksamen Modus (theme: light/dark/system). Nicht gesetzte Variablen werden
 * entfernt, damit wieder style.css gilt.
 */
export function wendeThemeAn(persoenlich, modus, projekt = letzte[2]) {
  projektErlaubt = projekt !== false;
  letzte = [persoenlich, modus, projektErlaubt];
  if (mql === undefined) {
    mql = globalThis.matchMedia?.('(prefers-color-scheme: dark)') ?? null;
    mql?.addEventListener?.('change', () => wendeThemeAn(...letzte));
  }
  const dunkel = modus === 'dark' || (modus !== 'light' && !!mql?.matches);
  const farben = aktivesTheme(persoenlich)?.theme[dunkel ? 'dark' : 'light'] ?? {};
  const st = document.documentElement.style;
  for (const k of THEME_FARBEN) {
    if (farben[k]) st.setProperty('--' + k, farben[k]);
    else st.removeProperty('--' + k);
  }
}

/* F-3148 c: Meldung zur Projekt-Datei nur einmal je Inhalt. `config:project-changed`
   feuert aus vielen Stellen; dieselbe Ablehnung/Warnung soll nicht jedes Mal
   erneut als Toast erscheinen. Gibt '' zurück, wenn nichts (Neues) zu melden ist. */
export function projektThemeMeldungEinmal(r) {
  const m = r ? themeMeldung(r) : '';
  if (m === letzteMeldung) return '';
  letzteMeldung = m;
  return m;
}

/* Projekt-Modus: aboard-theme.json neben aboard-sync.json (nur lesen). Ohne
   Ordner (null) oder ohne Datei → kein Projekt-Theme. Schrift und Ecken aus
   dieser Datei gelten nicht — die bleiben Einstellung je Person (ADR-0153 §1).
   @returns Prüfergebnis oder null (keine Datei) */
export async function ladeProjektTheme(dir) {
  let r = null;
  if (dir) {
    try {
      r = await leseThemeDatei(await (await dir.getFileHandle(PROJEKT_THEME_DATEI)).getFile());
    } catch { r = null; }
  }
  projektTheme = r?.ok ? r.theme : null;
  wendeThemeAn(...letzte);
  return r;
}
