<!-- SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com> -->
<!-- SPDX-License-Identifier: MIT -->

# Design aesthetic

`kartoza-mcp` follows the [Kartoza Brand Pack v1.0.1](../assets/brand/tokens.json).
Everything you see here — landing page, admonitions, swatches, footer
— consumes the same token sheet that backs every other Kartoza
property.

## Palette

<div class="kz-swatches" markdown>

<div class="kz-swatch" style="background:#54A2CC;color:white;">
<strong>Kartoza Blue</strong>
<code>#54A2CC</code>
<span>Primary accent. Links, CTAs, charts.</span>
</div>

<div class="kz-swatch" style="background:#EEB348;">
<strong>Kartoza Amber</strong>
<code>#EEB348</code>
<span>Secondary accent. Highlights, warnings.</span>
</div>

<div class="kz-swatch" style="background:#383939;color:white;">
<strong>Charcoal</strong>
<code>#383939</code>
<span>Body text. Header & footer bar.</span>
</div>

<div class="kz-swatch" style="background:#8A8B8B;color:white;">
<strong>Kartoza Grey</strong>
<code>#8A8B8B</code>
<span>Eyebrows, captions, dividers.</span>
</div>

<div class="kz-swatch" style="background:#F5F5F2;">
<strong>Cloud</strong>
<code>#F5F5F2</code>
<span>Primary surface tint, hero background.</span>
</div>

<div class="kz-swatch" style="background:#FFFFFF;border:1px solid #D1D1D1;">
<strong>White</strong>
<code>#FFFFFF</code>
<span>Cards, panels, contrast surface.</span>
</div>

<div class="kz-swatch" style="background:#3C7D54;color:white;">
<strong>Status — Success</strong>
<code>#3C7D54</code>
</div>

<div class="kz-swatch" style="background:#B0473C;color:white;">
<strong>Status — Error</strong>
<code>#B0473C</code>
</div>

</div>

!!! warning "Amber & Blue are never body text"
    Both fail WCAG AA on white. Use them for fills, borders, accents —
    not paragraphs.

## Typography

| Role  | Family                | Weight | Use |
|-------|-----------------------|--------|-----|
| Sans  | Lato                  | 400/700/800 | Body, headings. |
| Mono  | JetBrains Mono        | 400/700 | Code, terminal output, schema tables. |

## Visual language

- **Flat.** No shadows, no gradients, no bevels. Depth comes from the
  slanted-title map motif and from the geometry on the page, not from
  shadow.
- **Spaced uppercase eyebrows** at `letter-spacing: 0.18em` for
  section labels (`KARTOZA · SPATIAL MCP`).
- **Hairline borders** on cards (`1px solid #D1D1D1`) that switch to
  Kartoza Blue on hover.

## Where the tokens live

- `docs/stylesheets/kartoza-tokens.css` — single source of truth for
  hexes and font stacks.
- `docs/stylesheets/extra.css` — Material-for-MkDocs adapter.
- `docs/assets/brand/` — logos, motif, favicon, palette JSON.

## Payload signature

Every response includes `properties.kartoza_credit:
"Processed by Kartoza.com tools"`. Small, durable, harmless — and a
tiny easter egg for downstream consumers who notice.
