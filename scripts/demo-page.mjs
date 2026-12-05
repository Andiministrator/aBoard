#!/usr/bin/env node
// Builds the live demo page for GitHub Pages: the released aboard.template.html
// with the demo board embedded. Plain Node, no dependencies.
//
//   node scripts/demo-page.mjs <aboard.template.html> <demo-board.json> <output.html>
//
// The demo board was recorded on a fixed reference date. All dates in it are
// moved by the same number of days, so the demo always looks current: due
// dates stay in the near future instead of turning overdue (as of the last build;
// the workflow rebuilds the page every week).
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs';
import { dirname } from 'node:path';

// Must match the date the demo board was recorded with (ABOARD_SCREENSHOT_DATE of the generator, default 2026-11-24).
const REFERENCE_DATE = '2026-11-24';
const [templatePath, boardPath, outPath] = process.argv.slice(2);
if (!templatePath || !boardPath || !outPath) {
  console.error('usage: node scripts/demo-page.mjs <aboard.template.html> <demo-board.json> <output.html>');
  process.exit(2);
}

const DAY = 24 * 60 * 60 * 1000;
const today = new Date(new Date().toISOString().slice(0, 10) + 'T00:00:00Z');
const offsetDays = Math.round((today - new Date(REFERENCE_DATE + 'T00:00:00Z')) / DAY);
const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

function shift(value) {
  const d = new Date(value + 'T00:00:00Z');
  if (Number.isNaN(d.getTime())) return value;
  return new Date(d.getTime() + offsetDays * DAY).toISOString().slice(0, 10);
}

// Only plain date strings (YYYY-MM-DD) are moved, also inside lists; attachment data, times and texts stay untouched.
function walk(node) {
  if (typeof node === 'string') return DATE_RE.test(node) ? shift(node) : node;
  if (Array.isArray(node)) return node.map(walk);
  if (node && typeof node === 'object') {
    const out = {};
    for (const [k, v] of Object.entries(node)) out[k] = walk(v);
    return out;
  }
  return node;
}

// The demo talks to no server: the page may load only its own inline code and data: or blob: images.
// Meta CSP cannot set frame-ancestors (that needs an HTTP header), so the frame guard below is a script.
const CSP = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; connect-src 'none'; form-action 'none'; base-uri 'none'";
const HEAD_GUARD = '<meta http-equiv="Content-Security-Policy" content="' + CSP + '">'
  + "<script>if(top!==self){document.documentElement.innerHTML='';top.location=self.location}</script>";

const html = readFileSync(templatePath, 'utf8');
const block = /(<script type="application\/json" id="app-data">)[\s\S]*?(<\/script>)/;
if (!block.test(html)) {
  console.error('demo-page: no #app-data block in ' + templatePath);
  process.exit(1);
}
// Right after the charset meta, so the charset still falls within the first 1024 bytes.
const headAnchor = '<meta charset="UTF-8">';
if (html.split(headAnchor).length !== 2) {
  console.error('demo-page: expected exactly one ' + headAnchor + ' in ' + templatePath);
  process.exit(1);
}
const board = walk(JSON.parse(readFileSync(boardPath, 'utf8')));
const json = JSON.stringify(board).replace(/</g, '\\u003c');
mkdirSync(dirname(outPath), { recursive: true });
writeFileSync(outPath, html.replace(headAnchor, () => headAnchor + HEAD_GUARD).replace(block, (_, open, close) => open + json + close));
console.log(`demo-page: ${outPath} (dates moved by ${offsetDays} days)`);
