"""python3 -m unittest discover scripts/docs-site"""
import re
import unittest

import downloads as d


def release(tag, files=None, pre=False, draft=False, day="2026-12-19"):
    v = tag[1:]
    names = files if files is not None else [f"Rubix-{v}{e}" for e in d.INSTALLERS.values()] + [
        "SHA256SUMS.txt", f"Rubix-{v}-mac-arm64.dmg.blockmap", f"Rubix-{v}-win-x64.exe.blockmap", "latest.yml"]
    base = f"https://github.com/c-demone/rubix/releases/download/{tag}/"
    return {"tag_name": tag, "prerelease": pre, "draft": draft, "published_at": f"{day}T15:52:44Z", "created_at": f"{day}T15:00:00Z",
            "html_url": f"https://github.com/c-demone/rubix/releases/tag/{tag}",
            "assets": [{"name": n, "size": 122 * 1024 * 1024, "browser_download_url": base + n} for n in names]}


class Newest(unittest.TestCase):
    def tags(self, *rs):
        return [r.tag for r in d.parse(list(rs))]

    def test_semver_order_not_publish_order(self):
        # A patch to an old line published after a newer version must not become the default.
        self.assertEqual(self.tags(release("v0.9.0"), release("v0.10.0"), release("v0.8.1", day="2027-02-01")), ["v0.10.0", "v0.9.0", "v0.8.1"])
        self.assertEqual(self.tags(release("v1.0.0-rc.2", pre=True), release("v1.0.0"), release("v1.0.0-rc.10", pre=True)),
                         ["v1.0.0", "v1.0.0-rc.10", "v1.0.0-rc.2"])

    def test_only_versions_of_rubix(self):
        self.assertEqual(self.tags(release("v0.9.0"), release("training", pre=True, files=["04-catch-problems.mp4"])), ["v0.9.0"])

    def test_pre_releases_and_drafts_are_not_the_default(self):
        rs = d.parse([release("v0.9.0-rc.1", pre=True), release("v0.8.0"), release("v0.9.0", draft=True)])
        self.assertEqual(d.latest(rs).tag, "v0.8.0")

    def test_skips_a_release_with_missing_installers(self):
        rs = d.parse([release("v0.9.0", files=["SHA256SUMS.txt", "Rubix-0.9.0-mac-arm64.dmg"]), release("v0.8.0")])
        self.assertEqual(d.latest(rs).tag, "v0.8.0")
        self.assertIsNone(d.latest(d.parse([release("v0.9.0", files=[])])))


class Pages(unittest.TestCase):
    def test_download_links_are_the_newest_release(self):
        page = d.download_html(d.latest(d.parse([release("v0.8.0"), release("v0.9.0")])))
        files = re.findall(r'href="(https://github\.com/[^"]+/download/[^"]+)"', page)
        self.assertEqual(len(files), 5)
        self.assertTrue(all("/v0.9.0/" in f for f in files))
        self.assertFalse(any(f.endswith(".blockmap") for f in files))
        self.assertIn('href="../versions/"', page)
        self.assertNotIn("PDF", page)
        self.assertNotIn("rubixd", page)

    def test_pdf_guides_show_when_the_release_has_them(self):
        r = release("v0.9.0")
        r["assets"].append({"name": "rubix-user-guide-0.9.0.pdf", "size": 1, "browser_download_url": "https://x/rubix-user-guide-0.9.0.pdf"})
        self.assertIn('href="https://x/rubix-user-guide-0.9.0.pdf"><span><b>User guide</b>PDF, 1 MB', d.download_html(d.parse([r])[0]))

    def test_rubixd_downloads_for_each_system(self):
        r = release("v0.9.0")
        for end in ("mac-arm64.tar.gz", "win-x86_64.zip", "linux-x86_64.tar.gz"):
            r["assets"].append({"name": f"rubixd-v0.9.0-{end}", "size": 1, "browser_download_url": f"https://x/{end}"})
        self.assertIn('<b>rubixd</b><a href="https://x/mac-arm64.tar.gz">macOS</a>\u00a0· <a href="https://x/win-x86_64.zip">Windows</a>\u00a0· '
                      '<a href="https://x/linux-x86_64.tar.gz">Linux</a>', d.download_html(d.parse([r])[0]))

    def test_learn_links_the_newest_booklets_there_are(self):
        old, new = release("v0.8.0"), release("v0.9.0")
        self.assertIsNone(d.guides_html(d.parse([old, new])))
        for name in ("user-guide", "developer-guide"):
            old["assets"].append({"name": f"rubix-{name}-0.8.0.pdf", "size": 1, "browser_download_url": f"https://x/{name}.pdf"})
        line = d.guides_html(d.parse([old, new]))
        self.assertIn('<a href="https://x/user-guide.pdf">user guide</a> and the <a href="https://x/developer-guide.pdf">developer guide</a>', line)
        self.assertIn("(v0.8.0)", line)
        self.assertIn("| [User](https://x/user-guide.pdf) · [Developer](https://x/developer-guide.pdf) |", d.versions_md(d.parse([old, new])))

    def test_versions_lists_everything(self):
        table = d.versions_md(d.parse([release("v0.9.0-rc.1", pre=True), release("v0.8.0"), release("v0.7.0", files=["Rubix-0.7.0-win-x64.exe"])]))
        self.assertIn("**v0.8.0** (latest)", table)
        self.assertIn("**v0.9.0-rc.1** (pre-release)", table)
        self.assertIn("| **v0.7.0** | 19\u00a0Dec\u00a02026 |  | [.exe](", table)

    def test_fill_needs_its_block(self):
        self.assertEqual(d.fill("a <!-- rubix:x -->old<!-- /rubix:x --> b", "x", r"new\1"), r"a new\1 b")
        with self.assertRaises(ValueError):
            d.fill("no block", "x", "new")


if __name__ == "__main__":
    unittest.main()
