# TextAI — brand spec (design-demos)

Source of truth: `/Users/masion/TextAI/brand/` + existing `web/assets/site.css`.

## Mark
A gold speech bubble on an ink rounded square; the brand "T" is cut into the bubble as a
negative shape (ink stroke). Inline SVG (drop into every draft):

```html
<svg viewBox="0 0 32 32" width="28" height="28" aria-hidden="true">
  <rect width="32" height="32" rx="8.5" fill="#0b0b0c"/>
  <path d="M8.5 7.5H23.5A3 3 0 0 1 26.5 10.5V19.5A3 3 0 0 1 23.5 22.5H13.5L8.5 27.5V22.5H8.5A3 3 0 0 1 5.5 19.5V10.5A3 3 0 0 1 8.5 7.5Z" fill="#d4af37"/>
  <path d="M12.5 13.25h7M16 13.25V20.5" fill="none" stroke="#0b0b0c" stroke-width="2.8" stroke-linecap="round"/>
</svg>
```

Full 64-unit geometry (canvas 64×64, tile `rx=17`), used by `brand/svg/*`:
- bubble face `M17 15H47A6 6 0 0 1 53 21V39A6 6 0 0 1 47 45H27L17 55V45H17A6 6 0 0 1 11 39V21A6 6 0 0 1 17 15Z`
- T strokes `M25 26.5h14` + `M32 26.5V41`, `stroke-width 5.6`, round caps.

Four states: default = ink tile + gold bubble + ink T; inverse = gold tile + ink bubble + gold T;
mono-ink = ink bubble + paper-white T (on light); mono-paper = paper-white bubble + ink T, no tile (on dark).

## Wordmark
`TextAI` + a gold pipe `|`. Pipe is the only gold in the wordmark.

## Colour
- ink `#0b0b0c` · gold `#d4af37`. These are the *only* two logo colours.
- Gold is accent-only. On a light surface `#d4af37` is 2.1:1 — **never** set body/label text in gold on light. Use it for fills, dots, hairlines, one indicator.
- **Red is banned project-wide.** Destructive/warning semantics map to magenta `#d946ef` (never lighter) or amber `#f5a524`.

## Voice
Precise, technical, plain. No hype, no exclamation, no marketing adjectives stacked. Sentence case for UI copy. Units always shown (`42s`, `4.72/5`, `63.4%`).

## White-label
No third-party logos or wordmarks anywhere in the UI. All icons original SVG (1.5px strokes, 20–24px grid, symmetric).

## Type
System-first: `-apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans', 'Microsoft YaHei', sans-serif`.
Every figure, id, timestamp, unit: monospace with `font-variant-numeric: tabular-nums`.

## Assets on disk
`brand/svg/*` (lockups, mark, social), `brand/png/*`. Drafts embed the mark inline (single-file delivery).
