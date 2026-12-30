#!/usr/bin/env node
/**
 * Render every NN-*.md diagram in a directory to a PNG screenshot.
 *
 * Usage:  node render.cjs [diagramsDir]
 * Deps:   playwright (+ a chromium build). If playwright is not installed
 *         next to this script, point NODE_PATH at a node_modules that has it:
 *           NODE_PATH=/tmp/opencode/mermaid-render/node_modules node render.cjs
 * Mermaid: CDN by default; set MERMAID_JS=/path/to/mermaid.min.js to render
 *         offline with a vendored copy.
 *
 * Each diagram .md must contain exactly one ```mermaid block (the first is
 * used). Output: NN-*.png (same basename), deviceScaleFactor 2, white bg.
 * Every diagram is validated with mermaid.parse before rendering, so a syntax
 * error fails loudly instead of producing a broken PNG.
 */
const { readFileSync, readdirSync } = require('node:fs');
const { join } = require('node:path');
const { chromium } = require('playwright');

const dir = process.argv[2] || __dirname;
const CDN = 'https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.min.js';
const MERMAID_JS = process.env.MERMAID_JS || null;

const escapeHtml = (s) =>
  s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

(async () => {
  const files = readdirSync(dir).filter((f) => /^\d+-.*\.md$/.test(f)).sort();
  if (files.length === 0) {
    console.error('no NN-*.md diagram files found in ' + dir);
    process.exit(1);
  }
  const browser = await chromium.launch({ args: ['--no-sandbox'] });
  const page = await browser.newPage({
    deviceScaleFactor: 2,
    viewport: { width: 3200, height: 2000 },
  });
  page.on('pageerror', (e) =>
    console.error('  [pageerror]', String(e).split('\n')[0].slice(0, 200))
  );
  let failed = 0;
  for (const f of files) {
    const md = readFileSync(join(dir, f), 'utf8');
    const m = md.match(/```mermaid\r?\n([\s\S]*?)```/);
    if (!m) {
      console.error(`${f}: no mermaid block — skipped`);
      failed++;
      continue;
    }
    const src = m[1];
    const html =
      '<!doctype html><html><head><meta charset="utf-8">' +
      '<style>body{margin:0;background:#fff;padding:24px}pre.mermaid{margin:0}</style>' +
      '</head><body><pre class="mermaid">' + escapeHtml(src) + '</pre></body></html>';
    const out = join(dir, f.replace(/\.md$/, '.png'));
    try {
      await page.setContent(html, { waitUntil: 'domcontentloaded' });
      if (MERMAID_JS) await page.addScriptTag({ path: MERMAID_JS });
      else await page.addScriptTag({ url: CDN });
      await page.evaluate(async (text) => {
        window.mermaid.initialize({
          startOnLoad: false,
          theme: 'default',
          securityLevel: 'loose',
          useMaxWidth: false, // natural px size — the default shrinks the svg to a 300px box
          flowchart: { htmlLabels: true },
        });
        await window.mermaid.parse(text); // throws on invalid syntax
        await window.mermaid.run({ querySelector: '.mermaid' });
        // mermaid emits width="100%" + max-width:<natural>px; on a BLOCK pre the
        // svg resolves to its natural size. Paint a white bg for the PNG.
        const s = document.querySelector('.mermaid svg');
        if (s) s.style.background = '#fff';
      }, src);
      await page.waitForSelector('.mermaid svg', { timeout: 20000 });
      const errIcons = await page.evaluate(
        () => document.querySelectorAll('.mermaid svg .error-icon').length
      );
      if (errIcons > 0) throw new Error('mermaid rendered an error graphic (syntax problem)');
      const el = await page.$('.mermaid svg');
      await el.screenshot({ path: out });
      console.log(`${f} -> ${out}`);
    } catch (e) {
      console.error(`${f}: FAILED — ${String(e).split('\n')[0].slice(0, 300)}`);
      failed++;
    }
  }
  await browser.close();
  process.exit(failed ? 1 : 0);
})();
