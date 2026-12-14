# Pipal Root identity

**Core sample** is a rounded square with a root cut through its top edge. The taproot bends as it descends. Its laterals leave at different depths. The opening and the forks are transparent in the one-color mark. In the app icon the same root takes the foreground color and reaches the top of the tile.

Use **Pipal Root** in title case. Both words have the same ink color. The wordmark uses Fraunces 550, optical size 26.4, with −0.022 em tracking. The tagline, **Your machine. Always on.**, uses Inter 450. The terminal example uses JetBrains Mono 450.

## Choose an asset

The horizontal lockup is the default for the README and documentation. Use the stacked lockup when the available space is square. Use the icon when the name and tagline would be too small to read. Place transparent artwork on a quiet, contrasting surface and keep the opening at the top clear.

| Use | On light surfaces | On dark surfaces | PNG size |
| --- | --- | --- | --- |
| Standalone mark | [Mark](svg/mark-light.svg) | [Reverse mark](svg/mark.svg) | 512 × 512 |
| Small standalone mark | [Small mark](svg/mark-light-small.svg) | [Small reverse mark](svg/mark-small.svg) | 24 × 24 |
| App or avatar | [Light tile](svg/icon-light.svg) | [Dark tile](svg/icon-dark.svg) | 512 × 512 |
| Small app icon | [Small light tile](svg/icon-light-small.svg) | [Small dark tile](svg/icon-dark-small.svg) | 24 × 24 |
| Horizontal name and tagline | [Light lockup](svg/lockup-light.svg) | [Dark lockup](svg/lockup-dark.svg) | 810 × 214 |
| Stacked name and tagline | [Light stacked lockup](svg/lockup-light-stacked.svg) | [Dark stacked lockup](svg/lockup-dark-stacked.svg) | 480 × 480 |

At 16–24 px, use the three-tip cut. Its taproot and two laterals stay distinct. The display cut carries six tips and is intended for 32 px and above. The [favicon](svg/favicon.svg) uses the small cut on a self-contained pale tile for browser tabs. Its PNG is 32 × 32.

The [social card](svg/social-card.svg) is 1200 × 630. The [terminal banner](svg/terminal-banner.svg) is 960 × 240. Every SVG has a [PNG counterpart](png/) with the same filename stem. The SVGs contain filled paths for all visible lettering. They are self-contained when embedded as images.

The README uses a `<picture>` with `lockup-dark.svg` for `(prefers-color-scheme: dark)` and `lockup-light.svg` as the default image. The two lockups share a 405 × 107 viewBox and the same placement.

## Family palette

| Role | Light | Dark |
| --- | --- | --- |
| Presentation surface | Paper `#faf7f0` | Earth `#1b2a20` |
| Wordmark | Ink `#1e2320` | Earth ink `#ece7db` |
| Tagline | Soft ink `#4b544d` | Soft earth ink `#b9c2b4` |
| Standalone mark or icon root | Leaf 700 `#375641` | Earth accent `#a6ccab` |
| Mark beside the wordmark | Leaf 700 `#375641` | Pipal wood `#a6c5a5` |
| App tile | Leaf 100 `#e3ede3` | Raised earth `#233529` |

The generated [palette](palette.css) exposes the family values as `--pipal-root-*` custom properties.

## Rebuild locally

Run from the repository root. Go 1.27 or newer and the checked-in [outlined lettering](lettering.json) are sufficient to generate the SVGs and CSS offline. For PNGs, the generator also calls `rsvg-convert`. All build tools stay on the design machine. The server binary and the exported images have no dependency on them.

```sh
go run ./branding --svg-only --check
go run ./branding
go run ./branding --check
```

`go test ./branding` compares all 15 SVGs, the palette and the lettering data byte for byte with the checked-in files. It also checks the SVG input and requested width for every PNG using a test renderer. Run the full `--check` with librsvg to compare the rendered PNGs.

A normal build writes to `branding/` under the working directory. If you build a standalone generator, it embeds the lettering available at compile time. Use `--out` to choose a destination. The following commands reproduce it twice outside the checkout with an existing renderer.

```sh
brand_build=$(mktemp -d)
go run ./branding --out "$brand_build/first"
go run ./branding --out "$brand_build/second"
diff -rq "$brand_build/first" "$brand_build/second"
```

Use `--renderer /path/to/rsvg-convert` to select a tool from a local environment. For example, with Conda available, the following installs the renderer into a temporary prefix without a system-wide install. The package recipe tests the CLI. [conda-forge librsvg recipe](https://github.com/conda-forge/librsvg-feedstock/blob/main/recipe/recipe.yaml)

```sh
brand_tools=$(mktemp -d)
conda create --yes --prefix "$brand_tools/render" --override-channels -c conda-forge librsvg
go run ./branding --renderer "$brand_tools/render/bin/rsvg-convert" --out "$brand_tools/build"
```

The checked-in PNGs were built with librsvg 2.63.4 and Cairo 1.18.6. For byte comparisons, keep the rasterizer and its native libraries fixed. Different renderer builds can change antialiasing or PNG encoding. The SVG-only build is independent of the renderer.

## Change the artwork

[generate.go](generate.go) defines the geometry, colors and layout. [lettering.go](lettering.go) defines the wording, tracking and font settings. To swap the sign, edit the `display` and `small` root contours and, if the carrier changes, `core()`. Each contour runs from the right side of the opening down around the root and back to the left. The generator clips the two lips at the rim and builds the one-color mark, icon, lockups and cards from those same cuts. Regenerate the exports after an edit.

Fixed lettering is stored as shaped paths for five specific lines. If wording, tracking or font settings change, regenerate those paths with `--fonts`. The generator checks the SHA-256 of each WOFF2 input. Use HarfBuzz `hb-view` with its FreeType face loader and WOFF2 support. The approved outlines were produced with HarfBuzz 15.2.0.

The font inputs are the Latin, normal Fontsource Variable packages at version 5.3.0. This optional rebuild uses a temporary npm prefix. It can also use an existing local `@fontsource-variable` directory.

```sh
brand_fonts=$(mktemp -d)
npm install --prefix "$brand_fonts" --no-save --package-lock=false --ignore-scripts --no-audit --no-fund \
  @fontsource-variable/fraunces@5.3.0 @fontsource-variable/inter@5.3.0 @fontsource-variable/jetbrains-mono@5.3.0
go run ./branding --fonts "$brand_fonts/node_modules/@fontsource-variable" --check
```

After an intentional lettering change, run the last command without `--check` to write the updated lettering and exports.

## Font licenses

Fraunces, Inter and JetBrains Mono are each licensed under the SIL Open Font License 1.1. Their respective Fontsource packages include the copyright notices and full license in `LICENSE`. This kit distributes fixed outlined artwork and includes no font files. The OFL FAQ addresses logos and graphics made from outlines in section 1.1. [SIL Open Font License FAQ](https://openfontlicense.org/ofl-faq/)
