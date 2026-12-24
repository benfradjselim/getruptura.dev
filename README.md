# getruptura.dev

Landing page of [Ruptura](https://github.com/benfradjselim/ruptura), open-source predictive observability for Kubernetes and OpenShift.

Static site served by GitHub Pages at <https://getruptura.dev>. Documentation lives at <https://docs.getruptura.dev>.

## Build and test

`python3 tools/build.py` writes `dist/`, the folder for Cloudflare Pages: the same pages, with inline styles and scripts moved to files so that the Content-Security-Policy of `_headers` can refuse inline code. The sources also work as they are on GitHub Pages.

- `python3 -m unittest discover tests`: links, anchors, inline code, file limits.
- `tests/e2e/site.mjs`: Chrome, Firefox and WebKit, phone, keyboard only, reduced motion, headers, weight and title display time. Run it against `wrangler pages dev dist`.
- `functions/_middleware.js` answers byte ranges for the videos (Safari needs them; Pages does not do it).
- `functions/live/results.json.js` serves `/live/results.json` from the R2 bucket bound as `LIVE_BUCKET`.
