"""Checks of the built site: no page of the published site lost, nothing inline, no third-party font."""
import pathlib
import re
import subprocess
import sys
import tempfile
import unittest
from html.parser import HTMLParser
from urllib.parse import urljoin, urlsplit

ROOT = pathlib.Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "tools"))
import build  # noqa: E402

NOT_SITE = (".github/", "backend/", "tools/", "tests/", "functions/")
EXTERNAL_SOURCES = {"https://gc.zgo.at/count.js", "https://www.youtube-nocookie.com/embed/sD1mMTWQgvY?rel=0"}
DATA_BLOCK = "application/ld+json"


class Page(HTMLParser):
    def __init__(self, text):
        super().__init__()
        self.tags, self.ids = [], []
        self.feed(text)

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        self.tags.append((tag, attrs))
        if "id" in attrs:
            self.ids.append(attrs["id"])


class BuildTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = tempfile.TemporaryDirectory()
        cls.dist = pathlib.Path(cls.tmp.name) / "dist"
        build.build(ROOT, cls.dist)
        cls.pages = {p.relative_to(cls.dist): Page(p.read_text()) for p in cls.dist.rglob("*.html")}

    @classmethod
    def tearDownClass(cls):
        cls.tmp.cleanup()

    def test_every_tracked_site_file_is_built(self):
        tracked = subprocess.run(["git", "ls-files"], cwd=ROOT, capture_output=True, text=True, check=True).stdout.split("\n")
        wanted = [f for f in tracked if f and not f.startswith(NOT_SITE) and f not in ("README.md", "CNAME", ".gitignore", ".nojekyll")]
        self.assertGreater(len(wanted), 100)
        self.assertEqual([f for f in wanted if not (self.dist / f).exists()], [])

    def test_private_folders_are_not_built(self):
        for name in ("backend", "tools", "tests", "functions", "README.md", "CNAME", ".git"):
            self.assertFalse((self.dist / name).exists(), name)

    def test_nothing_inline(self):
        for path, page in self.pages.items():
            for tag, attrs in page.tags:
                self.assertNotEqual(tag, "style", path)
                self.assertNotIn("style", attrs, path)
                self.assertEqual([a for a in attrs if a.startswith("on")], [], path)
                if tag == "script" and attrs.get("type") != DATA_BLOCK:
                    self.assertIn("src", attrs, path)

    def test_no_style_attribute_in_scripts(self):
        for path in self.dist.rglob("*.js"):
            self.assertNotRegex(path.read_text(), r'style="', path)

    def test_only_known_external_sources(self):
        for path, page in self.pages.items():
            for tag, attrs in page.tags:
                source = attrs.get("src") or (attrs.get("href") if tag == "link" and attrs.get("rel") not in ("canonical", "alternate") else None)
                if source and urlsplit(source).netloc:
                    self.assertIn(source, EXTERNAL_SOURCES, path)

    def test_goatcounter_on_every_page(self):
        for path, page in self.pages.items():
            if path.name != "404.html":
                self.assertTrue(any("data-goatcounter" in a for _, a in page.tags), path)

    def test_ids_are_unique(self):
        for path, page in self.pages.items():
            self.assertEqual(len(page.ids), len(set(page.ids)), path)

    def test_internal_links_and_anchors_exist(self):
        for path, page in self.pages.items():
            here = "https://getruptura.dev/" + str(path).replace("index.html", "")
            for tag, attrs in page.tags:
                for name in ("href", "src", "poster"):
                    if not attrs.get(name):
                        continue
                    url = urlsplit(urljoin(here, attrs[name]))
                    if url.netloc != "getruptura.dev":
                        continue
                    target = self.dist / url.path.lstrip("/")
                    target = target / "index.html" if url.path.endswith("/") else target
                    self.assertTrue(target.is_file(), f"{path}: {attrs[name]}")
                    if url.fragment and target.suffix == ".html":
                        self.assertIn(url.fragment, self.pages[target.relative_to(self.dist)].ids, f"{path}: {attrs[name]}")

    def test_cloudflare_limits(self):
        files = [p for p in self.dist.rglob("*") if p.is_file()]
        self.assertLess(len(files), 20000)
        self.assertLess(max(p.stat().st_size for p in files), 25 * 1024 * 1024)
        self.assertLess(max(map(len, (self.dist / "_headers").read_text().splitlines())), 2000)

    def test_style_attribute_becomes_a_class(self):
        html, css = build.externalize_attributes('<p class="a" style="color: red">x</p><i style="color: red">y</i>')
        name = re.search(r"\.(s-\w+)\{", css)[1]
        self.assertEqual(html, f'<p class="a {name}">x</p><i class="{name}">y</i>')
        self.assertIn("color:red!important", css)


if __name__ == "__main__":
    unittest.main()
