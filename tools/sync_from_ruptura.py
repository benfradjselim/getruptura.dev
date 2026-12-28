#!/usr/bin/env python3
"""Sync the site with a Ruptura release: version numbers and the failure catalog.

    python3 tools/sync_from_ruptura.py --failures ../ruptura/failures \
        --version 8.9.0 --operator 1.5.1 [--date 2026-12-14]

Everything it writes comes from the release: the version and operator
version, and the catalog pages (failures/index.html, one page per card, the
sitemap entries and every catalog count on the site) from failures/*.yaml.
Run it from the repository root. Needs PyYAML.
"""
import argparse
import datetime
import html
import pathlib
import re
import sys

import yaml

ROOT = pathlib.Path(__file__).resolve().parents[1]
SITE = "https://getruptura.dev"
REPO = "https://github.com/benfradjselim/ruptura"
LEVELS = ["container", "pod", "workload", "namespace", "node", "cluster", "application"]
# The catalog has one status, "implemented", for the rules the engine runs. These were also seen in published
# lab runs; the site shows the others as "coded", not yet checked.
SEEN_ON_LAB = {"cpu-throttling", "release-memory-regression", "node-filesystem-filling", "resource-quota-exhausted", "pdb-blocks-drain"}
STATUS_LABEL = {
    "tested": "Tested on the lab, results published",
    "implemented": "Implemented in the engine, seen on the lab",
    "coded": "Implemented in the engine, not yet checked on the lab",
    "planned": "Planned",
    "not-covered": "Not covered yet",
}
STATUS_TEXT = {
    "tested": "Ruptura reports this failure as the <code>{mode}</code> failure mode, and it is measured by a pre-registered test on the lab, with the results published.",
    "implemented": "Ruptura reports this failure as the <code>{mode}</code> failure mode, and it was seen in a lab run with published results. It has no pre-registered test of its own yet.",
    "coded": "Ruptura's engine runs a rule for this failure (<code>{mode}</code>), but it is not yet checked on the lab.",
    "planned": "Ruptura does not run this failure yet. It is on the roadmap.",
    "not-covered": "Ruptura does not handle this failure yet.",
}
GOAT = '<script data-goatcounter="https://getruptura.goatcounter.com/count" async src="//gc.zgo.at/count.js"></script>'
NAV = ('<nav><div class="w"><a class="brand" href="/"><svg class="mark" viewBox="0 0 38 16" aria-hidden="true"><path d="M1 5 H17"/>'
       '<path class="crack" d="M17 5 L21 11"/><path d="M21 11 H37"/></svg>Ruptura</a><div class="r"><a href="/failures/">Failures</a>'
       '<a href="/blog/">Blog</a><a href="https://docs.getruptura.dev/">Docs</a>'
       f'<a data-goatcounter-click="blog-github" href="{REPO}">GitHub</a></div></div></nav>')
FONTS = ('<link rel="icon" type="image/png" href="/favicon.png"><link rel="preconnect" href="https://fonts.googleapis.com">'
         '<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin><link href="https://fonts.googleapis.com/css2?'
         'family=Schibsted+Grotesk:wght@400;500;600;700;800&family=Martian+Mono:wght@400;500&display=swap" rel="stylesheet">')
e = html.escape


def load_cards(folder):
    cards = []
    for path in sorted(pathlib.Path(folder).glob("*.yaml")):
        cards.extend(yaml.safe_load(path.read_text()) or [])
    if not cards:
        sys.exit(f"no cards in {folder}")
    unknown = SEEN_ON_LAB - {c["id"] for c in cards if c["ruptura"]["status"] == "implemented"}
    if unknown:
        sys.exit(f"seen on the lab but not implemented in the catalog: {sorted(unknown)}")
    cards = [{**c, "ruptura": {**c["ruptura"], "status": "coded"}}
             if c["ruptura"]["status"] == "implemented" and c["id"] not in SEEN_ON_LAB else c for c in cards]
    for c in cards:
        if c["ruptura"]["status"] not in STATUS_LABEL or c["level"] not in LEVELS:
            sys.exit(f"card {c['id']}: unknown status or level")
    return cards


def counts(cards):
    status = {s: sum(c["ruptura"]["status"] == s for c in cards) for s in STATUS_LABEL}
    predictable = sum(c["predictability"] == "predictable" for c in cards)
    return {"total": len(cards), "predictable": predictable, "detect_only": len(cards) - predictable, **status}


def head(title, description, path, ld, style):
    return ('<!doctype html>\n<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">\n'
            f'<title>{e(title)}</title><meta name="description" content="{e(description)}"><link rel="canonical" href="{SITE}{path}">\n'
            f'<meta property="og:title" content="{e(title)}"><meta property="og:description" content="{e(description)}">'
            f'<meta property="og:url" content="{SITE}{path}"><meta property="og:image" content="{SITE}/og.png"><meta name="twitter:card" content="summary_large_image">\n'
            f'{FONTS}\n<script type="application/ld+json">{ld}</script>\n<style>{style}</style></head><body>\n{NAV}\n')


def badge(card):
    return '<span class="badge y">Yes</span>' if card["predictability"] == "predictable" else '<span class="badge n">Detect only</span>'


def footer():
    return (f'<footer class="w">© 2026 Ruptura · Apache 2.0 · <a href="/">getruptura.dev</a> · '
            f'<a href="{REPO}/tree/main/failures">Catalog source on GitHub</a></footer>\n{GOAT}\n</body></html>\n')


def index_page(cards, n, version, date, style):
    title = f"Kubernetes and OpenShift failure catalog: {n['total']} failures and how to detect them | Ruptura"
    desc = f"{n['total']} Kubernetes and OpenShift failures, one card each: symptom, detection, whether it can be seen coming, blast radius and fix. Open source."
    ld = '{"@context": "https://schema.org", "@type": "CollectionPage", "name": "Kubernetes and OpenShift failure catalog", "url": "https://getruptura.dev/failures/"}'
    out = [head(title, desc, "/failures/", ld, style), '<main class="w"><article><h1>The Kubernetes and OpenShift failure catalog</h1>\n',
           f'<p class="meta">{n["total"]} failures · open source · Ruptura {e(version)} · updated {date}</p>\n',
           '<p>Every failure that commonly hits an application on Kubernetes or OpenShift, one card each: what it looks like, how to detect it, '
           '<b>whether it can be seen coming</b>, what it takes down next, and what to do.</p>\n',
           f'<div class="facts"><div><b>Can be seen coming</b>{n["predictable"]} predictable · {n["detect_only"]} detect only</div>'
           f'<div><b>Ruptura today</b>{n["tested"]} tested · {n["implemented"]} seen on the lab · {n["coded"]} not yet checked</div>'
           f'<div><b>On the roadmap</b>{n["planned"]} planned</div></div>\n',
           '<p>"Predictable" means a trend toward a known limit gives lead time; the others are detected fast instead. A card counts as tested only '
           'once a pre-registered lab test has measured it and its results are published. The cards seen on the lab or not yet checked are implemented in the engine.</p>\n',
           f'<p>The catalog is plain YAML in the <a href="{REPO}/tree/main/failures">Ruptura repository</a>. Anyone can correct a card or add a failure.</p>\n']
    for level in LEVELS:
        group = [c for c in cards if c["level"] == level]
        if not group:
            continue
        rows = "".join(f'<tr><td><a href="/failures/{c["id"]}/">{e(c["title"])}</a></td><td>{badge(c)}</td>'
                       f'<td>{STATUS_LABEL[c["ruptura"]["status"]]}</td></tr>' for c in group)
        out.append(f'<h2 class="lvl">{level.capitalize()} <span class="meta">· {len(group)} failures</span></h2><table><thead><tr><th>Failure</th>'
                   f'<th>Can it be seen coming?</th><th>Ruptura</th></tr></thead><tbody>{rows}</tbody></table>\n')
    out.append('</article></main>\n' + footer())
    return "".join(out)


def card_page(c, cards, n, style):
    desc = f'{c["symptom"].rstrip(".")}. How to detect it, whether it can be seen coming, what it hits next and what to do.'
    title = f'{c["title"]}: how to detect it in Kubernetes and OpenShift'
    path = f'/failures/{c["id"]}/'
    ld = ('{"@context": "https://schema.org", "@type": "TechArticle", "headline": %s, "description": %s, "url": "%s%s", '
          '"author": {"@type": "Person", "name": "Selim Benfradj"}, "publisher": {"@type": "Organization", "name": "Ruptura", "url": "https://getruptura.dev/"}}'
          % (_json(c["title"]), _json(desc), SITE, path))
    status = c["ruptura"]["status"]
    coming = f'{badge(c)} Precursor: {e(c["predict"]["precursor"].rstrip("."))}. {e(c["predictability_reason"])}'
    related = [r for r in cards if r["level"] == c["level"] and r["id"] != c["id"]][:5]
    return "".join([
        head(title, desc, path, ld, style),
        f'<main class="w"><article><p class="meta"><a href="/failures/">Failure catalog</a> · {e(c["level"])} level · {e(c["area"])}</p>\n',
        f'<h1>{e(c["title"])}</h1>\n<p>{e(c["symptom"])}</p>\n',
        f'<div class="facts"><div><b>Impact</b>{e(c["impact"])}</div><div><b>Can it be seen coming?</b>{badge(c)}</div>'
        f'<div><b>Ruptura</b>{STATUS_LABEL[status]}</div></div>\n',
        f'<h2>How to detect it</h2>\n<p>{e(c["detect"]["rule"])}</p><p>Metrics and signals to watch:</p><ul>'
        + "".join(f"<li><code>{e(i)}</code></li>" for i in c["detect"]["inputs"]) + "</ul>\n",
        f'<h2>Can you see it coming?</h2>\n<p>{coming}</p>\n',
        f'<h2>What it hits next</h2><p>{e(", ".join(c["propagates_to"]))}.</p>\n',
        f'<h2>What to do</h2><p>{e(c["action"])}</p>\n',
        '<h2>Sources</h2><ul>' + "".join(f"<li>{e(s)}</li>" for s in c["sources"]) + "</ul>\n",
        f'<h2>Where Ruptura stands</h2><p>{STATUS_TEXT[status].format(mode=e(c["ruptura"].get("mode") or ""))}</p>\n',
        '<h2>Related failures</h2><ul>' + "".join(f'<li><a href="/failures/{r["id"]}/">{e(r["title"])}</a></li>' for r in related) + "</ul>\n",
        f'<p class="meta">This card is part of an open catalog of {n["total"]} Kubernetes and OpenShift failures. '
        f'<a href="{REPO}/tree/main/failures">Correct it or add one on GitHub</a>.</p>\n',
        '<div class="cta"><b>See it coming instead of reading about it</b><br><a href="/">Ruptura</a> is an open-source operator for Kubernetes '
        'and OpenShift that forecasts the failures of this catalog that can be seen coming, detects the others, and sends them to Alertmanager. '
        f'<a href="{REPO}">★ GitHub</a></div></article></main>\n',
        footer(),
    ])


def _json(value):
    import json
    return json.dumps(value, ensure_ascii=False)


def sync_marked(text, name, value):
    """Replace the content of every element marked data-sync="name"."""
    new, count = re.subn(rf'(<(\w+)[^>]*data-sync="{name}"[^>]*>)[^<]*(</\2>)', lambda m: m.group(1) + e(str(value)) + m.group(3), text)
    return new, count


def update_sitemap(cards, date):
    path = ROOT / "sitemap.xml"
    text = path.read_text()
    text = re.sub(r'  <url><loc>https://getruptura.dev/failures/[a-z0-9-]+/</loc>[^\n]*\n', "", text)
    entries = "".join(f'  <url><loc>{SITE}/failures/{c["id"]}/</loc><lastmod>{date}</lastmod></url>\n' for c in cards)
    path.write_text(text.replace("</urlset>", entries + "</urlset>"))


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--failures", required=True)
    parser.add_argument("--version", required=True)
    parser.add_argument("--operator", required=True)
    parser.add_argument("--date", default=datetime.date.today().isoformat())
    args = parser.parse_args()
    if not re.fullmatch(r"\d+\.\d+\.\d+", args.version) or not re.fullmatch(r"\d+\.\d+\.\d+", args.operator):
        sys.exit("versions must look like 8.9.0")
    day = datetime.date.fromisoformat(args.date)
    shown = f"{day.day} {day:%B %Y}"
    cards = load_cards(args.failures)
    n = counts(cards)
    index = ROOT / "failures/index.html"
    style = "\n".join(re.findall(r"<style>(.*?)</style>", index.read_text(), re.S))
    if ".badge" not in style or ".facts" not in style:
        sys.exit("failures/index.html lost its styles; restore it from git before syncing")

    index.write_text(index_page(cards, n, args.version, shown, style))
    keep = {c["id"] for c in cards}
    for c in cards:
        page = ROOT / "failures" / c["id"] / "index.html"
        page.parent.mkdir(exist_ok=True)
        page.write_text(card_page(c, cards, n, style))
    for old in (ROOT / "failures").iterdir():
        if old.is_dir() and old.name not in keep:
            (old / "index.html").unlink(missing_ok=True)
            old.rmdir()
    update_sitemap(cards, args.date)

    values = {"version": args.version, "operator": args.operator, "catalog-total": n["total"],
              "catalog-tested": n["tested"], "catalog-implemented": n["implemented"], "catalog-coded": n["coded"],
              "catalog-planned": n["planned"], "catalog-predictable": n["predictable"]}
    for page in [ROOT / "index.html", *ROOT.glob("blog/*/index.html"), ROOT / "rules/index.html", ROOT / "results/index.html"]:
        text = page.read_text()
        for name, value in values.items():
            text, _ = sync_marked(text, name, value)
        page.write_text(text)
    print(f"Ruptura {args.version}, operator {args.operator}: {n}")


if __name__ == "__main__":
    main()
