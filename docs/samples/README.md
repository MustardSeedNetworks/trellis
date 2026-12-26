# Coverage ramp report sample

[English PDF](coverage-ramp-en.pdf) exercises the production report generator
for UI-TRL-9 (trellis#484). Its synthetic points reuse the positions and RSSI
readings from `core/survey/report_heatmap_test.go`: -45, -57 and -69 dBm. These
are not site measurements. No floor plan is supplied; the product derives the
map extent from the points.

The operator threshold is deliberately **-60 dBm**, not the default. The map
and its key must show orange below that threshold and teal at/above it. The
key is generated from the exact scale used to paint the map. The sample
includes the cover, floor statistics and coverage map; optional summary and
recommendations are off to keep this acceptance artifact focused.

Regenerated on December 26, 2026 with the report's own fonts. All three pages
were rendered and inspected: text is readable and unclipped, the map is present,
and its orange/teal boundary agrees with the key. The two stops either side of
the threshold read `< -60 dBm` (orange) and `-60 dBm` (teal).

Regenerate from the repository root:

```sh
go run ./tools/report-sample > docs/samples/coverage-ramp-en.pdf
pdftoppm -png -r 120 docs/samples/coverage-ramp-en.pdf /tmp/coverage-ramp
pdftotext -layout docs/samples/coverage-ramp-en.pdf -
```

Inspect every rendered page for clipped text, missing maps, incorrect swatches
or labels. The generation date is supplied by the production generator, so
regeneration on a later date changes the PDF bytes.

## Language scope

A report is written in the language that the request names, English or Spanish.
This sample is the English one.
