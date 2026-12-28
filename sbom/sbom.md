# Software Bill of Materials (SBOM)

The packages trace delivers, its own and third-party, each with its version, its
licence and its PURL. It is written by the tool sbom (TOOL_21) and not edited by hand.

## Original data

**Table original data** - every file sbom.md is written from

| File | Made by | Stored At |
|---|---|---|
| golist-root.txt | `go list -deps -f '{{with .Module}}{{if not .Main}}{{with .Replace}}{{.Path}}{{"\t"}}{{.Version}}{{"\t"}}{{.Dir}}{{else}}{{.Path}}{{"\t"}}{{.Version}}{{"\t"}}{{.Dir}}{{end}}{{end}}{{end}}' $(go list -f '{{if eq .Name "main"}}{{.ImportPath}}{{end}}' ./...)` | - |
| viewer-package-lock.json | `cd viewer && npm install` | - |

## Made with

**Table made with** - the baselines sbom.md is made with

| Baseline of | Tag |
|---|---|
| tools | T052.2 |
| the repo above | T052 |

## Packages

**Table packages** - every package trace delivers

| PURL | Name | Version | Licence |
|---|---|---|---|
| pkg:github/treporting/trace@P053.0 | trace | P053.0 | Apache-2.0 |
| pkg:golang/github.com/Azure/go-ntlmssp@v0.0.0-20221128193559-754e69321358 | github.com/Azure/go-ntlmssp | v0.0.0-20221128193559-754e69321358 | MIT |
| pkg:golang/github.com/andybalholm/brotli@v1.1.0 | github.com/andybalholm/brotli | v1.1.0 | MIT |
| pkg:golang/github.com/geldata/gel-go@v1.4.3 | github.com/geldata/gel-go | v1.4.3 | Apache-2.0 |
| pkg:golang/github.com/gofiber/fiber/v2@v2.52.15 | github.com/gofiber/fiber/v2 | v2.52.15 | MIT |
| pkg:golang/github.com/google/jsonschema-go@v0.4.3 | github.com/google/jsonschema-go | v0.4.3 | MIT |
| pkg:golang/github.com/google/uuid@v1.6.0 | github.com/google/uuid | v1.6.0 | BSD-3-Clause |
| pkg:golang/github.com/jinzhu/inflection@v1.0.0 | github.com/jinzhu/inflection | v1.0.0 | MIT |
| pkg:golang/github.com/jinzhu/now@v1.1.5 | github.com/jinzhu/now | v1.1.5 | MIT |
| pkg:golang/github.com/klauspost/compress@v1.17.9 | github.com/klauspost/compress | v1.17.9 | Apache-2.0 AND MIT AND BSD-3-Clause |
| pkg:golang/github.com/mattn/go-colorable@v0.1.13 | github.com/mattn/go-colorable | v0.1.13 | MIT |
| pkg:golang/github.com/mattn/go-isatty@v0.0.20 | github.com/mattn/go-isatty | v0.0.20 | MIT |
| pkg:golang/github.com/mattn/go-runewidth@v0.0.16 | github.com/mattn/go-runewidth | v0.0.16 | MIT |
| pkg:golang/github.com/mattn/go-sqlite3@v1.14.22 | github.com/mattn/go-sqlite3 | v1.14.22 | MIT |
| pkg:golang/github.com/modelcontextprotocol/go-sdk@v1.8.0 | github.com/modelcontextprotocol/go-sdk | v1.8.0 | Apache-2.0 AND MIT |
| pkg:golang/github.com/rivo/uniseg@v0.2.0 | github.com/rivo/uniseg | v0.2.0 | MIT |
| pkg:golang/github.com/samber/slog-fiber@v1.15.0 | github.com/samber/slog-fiber | v1.15.0 | MIT |
| pkg:golang/github.com/segmentio/asm@v1.1.3 | github.com/segmentio/asm | v1.1.3 | MIT |
| pkg:golang/github.com/segmentio/encoding@v0.5.4 | github.com/segmentio/encoding | v0.5.4 | MIT |
| pkg:golang/github.com/sigurn/crc16@v0.0.0-20240131213347-83fcde1e29d1 | github.com/sigurn/crc16 | v0.0.0-20240131213347-83fcde1e29d1 | MIT |
| pkg:golang/github.com/treporting/connector@v0.0.0-20261218222855-c84229e88e41 | github.com/treporting/connector | v0.0.0-20261218222855-c84229e88e41 | Apache-2.0 |
| pkg:golang/github.com/valyala/bytebufferpool@v1.0.0 | github.com/valyala/bytebufferpool | v1.0.0 | MIT |
| pkg:golang/github.com/valyala/fasthttp@v1.51.0 | github.com/valyala/fasthttp | v1.51.0 | MIT |
| pkg:golang/github.com/valyala/tcplisten@v1.0.0 | github.com/valyala/tcplisten | v1.0.0 | MIT |
| pkg:golang/github.com/xdg/scram@v1.0.5 | github.com/xdg/scram | v1.0.5 | Apache-2.0 |
| pkg:golang/github.com/xdg/stringprep@v1.0.3 | github.com/xdg/stringprep | v1.0.3 | Apache-2.0 |
| pkg:golang/github.com/yosida95/uritemplate/v3@v3.0.2 | github.com/yosida95/uritemplate/v3 | v3.0.2 | BSD-3-Clause |
| pkg:golang/go.opentelemetry.io/otel/trace@v1.19.0 | go.opentelemetry.io/otel/trace | v1.19.0 | Apache-2.0 |
| pkg:golang/go.opentelemetry.io/otel@v1.19.0 | go.opentelemetry.io/otel | v1.19.0 | Apache-2.0 |
| pkg:golang/golang.org/x/crypto@v0.55.0 | golang.org/x/crypto | v0.55.0 | BSD-3-Clause |
| pkg:golang/golang.org/x/oauth2@v0.35.0 | golang.org/x/oauth2 | v0.35.0 | BSD-3-Clause |
| pkg:golang/golang.org/x/sync@v0.22.0 | golang.org/x/sync | v0.22.0 | BSD-3-Clause |
| pkg:golang/golang.org/x/sys@v0.47.0 | golang.org/x/sys | v0.47.0 | BSD-3-Clause |
| pkg:golang/golang.org/x/text@v0.41.0 | golang.org/x/text | v0.41.0 | BSD-3-Clause |
| pkg:golang/golang.org/x/time@v0.15.0 | golang.org/x/time | v0.15.0 | BSD-3-Clause |
| pkg:golang/gopkg.in/yaml.v3@v3.0.1 | gopkg.in/yaml.v3 | v3.0.1 | Apache-2.0 AND MIT |
| pkg:golang/gorm.io/driver/sqlite@v1.5.6 | gorm.io/driver/sqlite | v1.5.6 | MIT |
| pkg:golang/gorm.io/gorm@v1.25.11 | gorm.io/gorm | v1.25.11 | MIT |
| pkg:golang/stdlib@go1.25.0 | stdlib | go1.25.0 | BSD-3-Clause |
| pkg:npm/%40babel/runtime@7.29.10 | @babel/runtime | 7.29.10 | MIT |
| pkg:npm/%40bkrem/react-transition-group@1.3.5 | @bkrem/react-transition-group | 1.3.5 | BSD-3-Clause |
| pkg:npm/%40internationalized/date@3.12.4 | @internationalized/date | 3.12.4 | Apache-2.0 |
| pkg:npm/%40internationalized/number@3.6.9 | @internationalized/number | 3.6.9 | Apache-2.0 |
| pkg:npm/%40internationalized/string@3.2.10 | @internationalized/string | 3.2.10 | Apache-2.0 |
| pkg:npm/%40popperjs/core@2.11.8 | @popperjs/core | 2.11.8 | MIT |
| pkg:npm/%40react-aria/ssr@3.10.1 | @react-aria/ssr | 3.10.1 | Apache-2.0 |
| pkg:npm/%40react-types/shared@3.37.0 | @react-types/shared | 3.37.0 | Apache-2.0 |
| pkg:npm/%40restart/hooks@0.4.16 | @restart/hooks | 0.4.16 | MIT |
| pkg:npm/%40restart/hooks@0.5.1 | @restart/hooks | 0.5.1 | MIT |
| pkg:npm/%40restart/ui@1.9.4 | @restart/ui | 1.9.4 | MIT |
| pkg:npm/%40swc/helpers@0.5.23 | @swc/helpers | 0.5.23 | Apache-2.0 |
| pkg:npm/%40types/d3-array@3.2.2 | @types/d3-array | 3.2.2 | MIT |
| pkg:npm/%40types/d3-color@3.1.3 | @types/d3-color | 3.1.3 | MIT |
| pkg:npm/%40types/d3-ease@3.0.2 | @types/d3-ease | 3.0.2 | MIT |
| pkg:npm/%40types/d3-hierarchy@1.1.11 | @types/d3-hierarchy | 1.1.11 | MIT |
| pkg:npm/%40types/d3-interpolate@3.0.4 | @types/d3-interpolate | 3.0.4 | MIT |
| pkg:npm/%40types/d3-path@3.1.1 | @types/d3-path | 3.1.1 | MIT |
| pkg:npm/%40types/d3-scale@4.0.9 | @types/d3-scale | 4.0.9 | MIT |
| pkg:npm/%40types/d3-shape@3.2.0 | @types/d3-shape | 3.2.0 | MIT |
| pkg:npm/%40types/d3-time@3.0.4 | @types/d3-time | 3.0.4 | MIT |
| pkg:npm/%40types/d3-timer@3.0.2 | @types/d3-timer | 3.0.2 | MIT |
| pkg:npm/%40types/prop-types@15.7.15 | @types/prop-types | 15.7.15 | MIT |
| pkg:npm/%40types/react-transition-group@4.4.12 | @types/react-transition-group | 4.4.12 | MIT |
| pkg:npm/%40types/react@19.3.0 | @types/react | 19.3.0 | MIT |
| pkg:npm/%40types/warning@3.0.4 | @types/warning | 3.0.4 | MIT |
| pkg:npm/aria-hidden@1.2.6 | aria-hidden | 1.2.6 | MIT |
| pkg:npm/base64-arraybuffer@1.0.2 | base64-arraybuffer | 1.0.2 | MIT |
| pkg:npm/bootstrap@5.3.8 | bootstrap | 5.3.8 | MIT |
| pkg:npm/chain-function@1.0.1 | chain-function | 1.0.1 | MIT |
| pkg:npm/classnames@2.5.1 | classnames | 2.5.1 | MIT |
| pkg:npm/clone@2.1.2 | clone | 2.1.2 | MIT |
| pkg:npm/clsx@2.1.1 | clsx | 2.1.1 | MIT |
| pkg:npm/css-line-break@2.1.0 | css-line-break | 2.1.0 | MIT |
| pkg:npm/csstype@3.2.3 | csstype | 3.2.3 | MIT |
| pkg:npm/d3-array@1.0.1 | d3-array | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-array@3.2.4 | d3-array | 3.2.4 | ISC |
| pkg:npm/d3-axis@1.0.3 | d3-axis | 1.0.3 | BSD-3-Clause |
| pkg:npm/d3-brush@1.0.2 | d3-brush | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-chord@1.0.2 | d3-chord | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-collection@1.0.1 | d3-collection | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-color@1.0.1 | d3-color | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-dispatch@1.0.1 | d3-dispatch | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-drag@1.0.1 | d3-drag | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-drag@3.0.0 | d3-drag | 3.0.0 | ISC |
| pkg:npm/d3-dsv@1.0.1 | d3-dsv | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-ease@1.0.1 | d3-ease | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-ease@3.0.1 | d3-ease | 3.0.1 | BSD-3-Clause |
| pkg:npm/d3-force@1.0.2 | d3-force | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-format@1.0.2 | d3-format | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-geo@1.2.3 | d3-geo | 1.2.3 | BSD-3-Clause |
| pkg:npm/d3-hierarchy@1.0.2 | d3-hierarchy | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-hierarchy@1.1.9 | d3-hierarchy | 1.1.9 | BSD-3-Clause |
| pkg:npm/d3-interpolate@1.1.1 | d3-interpolate | 1.1.1 | BSD-3-Clause |
| pkg:npm/d3-interpolate@3.0.1 | d3-interpolate | 3.0.1 | ISC |
| pkg:npm/d3-path@1.0.1 | d3-path | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-path@3.1.0 | d3-path | 3.1.0 | ISC |
| pkg:npm/d3-polygon@1.0.1 | d3-polygon | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-quadtree@1.0.1 | d3-quadtree | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-queue@3.0.2 | d3-queue | 3.0.2 | BSD-3-Clause |
| pkg:npm/d3-random@1.0.1 | d3-random | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-request@1.0.2 | d3-request | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-scale@1.0.3 | d3-scale | 1.0.3 | BSD-3-Clause |
| pkg:npm/d3-scale@4.0.2 | d3-scale | 4.0.2 | ISC |
| pkg:npm/d3-selection@1.0.2 | d3-selection | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-selection@3.0.0 | d3-selection | 3.0.0 | ISC |
| pkg:npm/d3-shape@1.0.2 | d3-shape | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-shape@1.3.7 | d3-shape | 1.3.7 | BSD-3-Clause |
| pkg:npm/d3-shape@3.2.0 | d3-shape | 3.2.0 | ISC |
| pkg:npm/d3-time-format@2.0.2 | d3-time-format | 2.0.2 | BSD-3-Clause |
| pkg:npm/d3-time@1.0.2 | d3-time | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-time@3.1.0 | d3-time | 3.1.0 | ISC |
| pkg:npm/d3-timer@1.0.2 | d3-timer | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-timer@3.0.1 | d3-timer | 3.0.1 | ISC |
| pkg:npm/d3-transition@1.0.1 | d3-transition | 1.0.1 | BSD-3-Clause |
| pkg:npm/d3-transition@3.0.1 | d3-transition | 3.0.1 | ISC |
| pkg:npm/d3-voronoi@1.0.2 | d3-voronoi | 1.0.2 | BSD-3-Clause |
| pkg:npm/d3-zoom@1.0.3 | d3-zoom | 1.0.3 | BSD-3-Clause |
| pkg:npm/d3-zoom@3.0.0 | d3-zoom | 3.0.0 | ISC |
| pkg:npm/d3v4@4.2.2 | d3v4 | 4.2.2 | BSD-3-Clause |
| pkg:npm/decimal.js-light@2.5.1 | decimal.js-light | 2.5.1 | MIT |
| pkg:npm/dequal@2.0.3 | dequal | 2.0.3 | MIT |
| pkg:npm/dom-helpers@3.4.0 | dom-helpers | 3.4.0 | MIT |
| pkg:npm/dom-helpers@5.2.1 | dom-helpers | 5.2.1 | MIT |
| pkg:npm/eventemitter3@4.0.7 | eventemitter3 | 4.0.7 | MIT |
| pkg:npm/fast-equals@5.4.4 | fast-equals | 5.4.4 | MIT |
| pkg:npm/file-saver@2.0.5 | file-saver | 2.0.5 | MIT |
| pkg:npm/html2canvas@1.4.1 | html2canvas | 1.4.1 | MIT |
| pkg:npm/internmap@2.0.3 | internmap | 2.0.3 | ISC |
| pkg:npm/invariant@2.2.4 | invariant | 2.2.4 | MIT |
| pkg:npm/js-tokens@4.0.0 | js-tokens | 4.0.0 | MIT |
| pkg:npm/lodash@4.18.1 | lodash | 4.18.1 | MIT |
| pkg:npm/loose-envify@1.4.0 | loose-envify | 1.4.0 | MIT |
| pkg:npm/object-assign@4.1.1 | object-assign | 4.1.1 | MIT |
| pkg:npm/prop-types-extra@1.1.1 | prop-types-extra | 1.1.1 | MIT |
| pkg:npm/prop-types@15.8.1 | prop-types | 15.8.1 | MIT |
| pkg:npm/react-aria@3.53.1 | react-aria | 3.53.1 | Apache-2.0 |
| pkg:npm/react-bootstrap@2.10.10 | react-bootstrap | 2.10.10 | MIT |
| pkg:npm/react-d3-tree@3.6.7 | react-d3-tree | 3.6.7 | MIT |
| pkg:npm/react-data-grid@7.0.0-beta.47 | react-data-grid | 7.0.0-beta.47 | MIT |
| pkg:npm/react-dom@18.3.1 | react-dom | 18.3.1 | MIT |
| pkg:npm/react-icons@4.12.0 | react-icons | 4.12.0 | MIT |
| pkg:npm/react-is@16.13.1 | react-is | 16.13.1 | MIT |
| pkg:npm/react-is@18.3.1 | react-is | 18.3.1 | MIT |
| pkg:npm/react-lifecycles-compat@3.0.4 | react-lifecycles-compat | 3.0.4 | MIT |
| pkg:npm/react-smooth@4.0.4 | react-smooth | 4.0.4 | MIT |
| pkg:npm/react-stately@3.51.0 | react-stately | 3.51.0 | Apache-2.0 |
| pkg:npm/react-transition-group@4.4.5 | react-transition-group | 4.4.5 | BSD-3-Clause |
| pkg:npm/react@18.3.1 | react | 18.3.1 | MIT |
| pkg:npm/recharts-scale@0.4.5 | recharts-scale | 0.4.5 | MIT |
| pkg:npm/recharts-to-png@2.4.1 | recharts-to-png | 2.4.1 | MIT |
| pkg:npm/recharts@2.15.4 | recharts | 2.15.4 | MIT |
| pkg:npm/rw@1.3.3 | rw | 1.3.3 | BSD-3-Clause |
| pkg:npm/save-svg-as-png@1.4.17 | save-svg-as-png | 1.4.17 | MIT |
| pkg:npm/scheduler@0.23.2 | scheduler | 0.23.2 | MIT |
| pkg:npm/text-segmentation@1.0.3 | text-segmentation | 1.0.3 | MIT |
| pkg:npm/tiny-invariant@1.3.3 | tiny-invariant | 1.3.3 | MIT |
| pkg:npm/tslib@2.8.1 | tslib | 2.8.1 | 0BSD |
| pkg:npm/uncontrollable@7.2.1 | uncontrollable | 7.2.1 | MIT |
| pkg:npm/uncontrollable@8.0.4 | uncontrollable | 8.0.4 | MIT |
| pkg:npm/use-sync-external-store@1.7.0 | use-sync-external-store | 1.7.0 | MIT |
| pkg:npm/utrie@1.0.2 | utrie | 1.0.2 | MIT |
| pkg:npm/victory-vendor@36.9.2 | victory-vendor | 36.9.2 | MIT AND ISC |
| pkg:npm/warning@3.0.0 | warning | 3.0.0 | BSD-3-Clause |
| pkg:npm/warning@4.0.3 | warning | 4.0.3 | MIT |
| pkg:npm/xmlhttprequest@1.8.0 | xmlhttprequest | 1.8.0 | MIT |

## Open

`<empty>`

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-11-24 | P048.0 | #48 | sbom 3b2ecdc |
| 2.1.1 | 2026-12-10 | P050.0 | #173 | sbom d2d4851 |
| 3.1.1 | 2026-12-15 | P051.0 | #252 | sbom 43c5439 |
| 4.1.1 | 2026-12-16 | P051.1 | #286 | sbom 5495d6f |
| 5.1.1 | 2026-12-19 | P0511.0 | #336 | sbom 0a6ca7c |
| 6.1.1 | 2026-12-21 | P052.0 | #380 | sbom f7d0f1c |
| 7.1.1 | 2026-12-24 | P0521.0 | #445 | sbom c0f21d6 |
| 8.1.1 | 2026-12-28 | P053.0 | #546 | sbom c0f21d6 |
