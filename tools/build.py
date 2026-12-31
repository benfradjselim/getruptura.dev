#!/usr/bin/env python3
"""Build the site for Cloudflare Pages.

    python3 tools/build.py        # writes dist/

The sources stay plain pages that also work as they are on GitHub Pages. The
build copies them and moves inline styles and scripts to files under /assets/,
because the Content-Security-Policy in _headers refuses inline code. Standard
library only.
"""
import hashlib
import pathlib
import re
import shutil
import sys

ROOT = pathlib.Path(__file__).resolve().parents[1]
NOT_SITE = {"backend", "tools", "tests", "functions", "dist", "node_modules", "README.md", "CNAME", "__pycache__"}
DATA_BLOCK = 'type="application/ld+json"'
TAG = re.compile(r"<[a-zA-Z][\w-]*(?:\s+[^\s=<>]+(?:=(?:\"[^\"]*\"|'[^']*'|[^\s\"'>]+))?)*\s*/?>")


def digest(text):
    return hashlib.sha256(text.encode()).hexdigest()[:10]


def important(style):
    """The declarations of a style attribute, kept stronger than the page's rules."""
    parts = [d.split(":", 1) for d in style.split(";") if d.strip()]
    return ";".join(f"{name.strip()}:{value.strip()}!important" for name, value in parts)


def externalize_attributes(text):
    """Replace every style attribute by a class; return the page and the rules."""
    rules = {}

    def swap(match):
        tag = match[0]
        found = re.search(r'\s+style="([^"]*)"', tag)
        if not found:
            return tag
        declarations = important(found[1])
        name = "s-" + digest(declarations)
        rules[name] = declarations
        tag = tag.replace(found[0], "", 1)
        if re.search(r'\sclass="', tag):
            return re.sub(r'(\sclass="[^"]*)"', rf'\1 {name}"', tag, count=1)
        return re.sub(r"^<([\w-]+)", rf'<\1 class="{name}"', tag)

    text = TAG.sub(swap, text)
    return text, "".join(f".{name}{{{body}}}\n" for name, body in rules.items())


def externalize(text, assets):
    """Move the inline code of one page into assets, a dict of path to content."""
    def store(content, suffix):
        path = f"/assets/{digest(content)}.{suffix}"
        assets[path] = content
        return path

    def script(match):
        if "src=" in match[1] or DATA_BLOCK in match[1]:
            return match[0]
        return f'<script{match[1]} src="{store(match[2], "js")}"></script>'

    text = re.sub(r"<style>(.*?)</style>", lambda m: f'<link rel="stylesheet" href="{store(m[1], "css")}">', text, flags=re.S)
    text = re.sub(r"<script([^>]*)>(.*?)</script>", script, text, flags=re.S)
    text, rules = externalize_attributes(text)
    if rules:
        text = text.replace("</head>", f'<link rel="stylesheet" href="{store(rules, "css")}"></head>', 1)
    return text


def build(root, dist):
    if dist.exists():
        shutil.rmtree(dist)
    skip_top = lambda folder, names: [n for n in names if n.startswith(".") or (pathlib.Path(folder) == root and n in NOT_SITE)]
    shutil.copytree(root, dist, ignore=skip_top)
    assets = {}
    for page in sorted(dist.rglob("*.html")):
        page.write_text(externalize(page.read_text(), assets))
    (dist / "assets").mkdir()
    for path, content in assets.items():
        (dist / path.lstrip("/")).write_text(content)
    return len(assets)


if __name__ == "__main__":
    count = build(ROOT, ROOT / "dist")
    print(f"dist/ is ready, {count} files in /assets/", file=sys.stderr)
