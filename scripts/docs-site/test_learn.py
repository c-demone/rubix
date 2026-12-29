"""python3 -m unittest discover scripts/docs-site"""
import ast
import re
import sys
import unittest

import learn as m

TRAINING = m.ROOT / "scripts" / "training"
sys.path.append(str(TRAINING))
import films  # noqa: E402

DOCS = m.ROOT / "docs"
LESSONS = m.load(DOCS)


def page(x, names=()):
    return m.lesson_md(x, LESSONS, names, m.get_data((m.ROOT / "docs" / x.src).read_text(encoding="utf-8"))[0].lstrip())


class Lessons(unittest.TestCase):
    def test_each_is_on_the_map_and_the_menu(self):
        drawn, menu = m.map_html(LESSONS), (m.ROOT / "mkdocs.yml").read_text(encoding="utf-8")
        for x in LESSONS:
            self.assertEqual(drawn.count(f'href="{x.slug}/"'), 1, x.slug)
            self.assertIn(f'"{x.n}. {x.title}": {x.src}', menu)

    def test_each_has_a_film_script_and_is_walked_through(self):
        self.assertEqual([int(n) for n in films.LESSONS], [x.n for x in LESSONS], "one scripts/training/lessons/lNN.py a page")
        for x in LESSONS:
            tree = ast.parse((TRAINING / "lessons" / f"l{x.n:02}.py").read_text(encoding="utf-8"))
            said = {t.id: n.value.value for n in tree.body if isinstance(n, ast.Assign) and isinstance(n.value, ast.Constant)
                    for t in n.targets if isinstance(t, ast.Name)}
            self.assertEqual((said["NUMBER"], said["SLUG"], said["TITLE"]), (f"{x.n:02}", x.slug, x.title))
        walked = re.search(r"^LESSONS = \[(.+)\]", (TRAINING / "walk.py").read_text(encoding="utf-8"), re.M)[1].split(", ")
        self.assertEqual(len(walked), len(LESSONS), "one function a lesson in walk.py")

    def test_picking_films(self):
        self.assertEqual(films.pick("all"), [*films.LESSONS, "demo"])
        self.assertEqual(films.pick("5, 02 demo"), ["02", "05", "demo"])
        for bad in ("", "99", "all 02", "$(id)"):
            self.assertRaises(ValueError, films.pick, bad)

    def test_pictures_and_practice_files_are_there(self):
        for x in LESSONS:
            for f in [f"docs/assets/learn/{x.n:02}.webp", *x.files]:
                self.assertTrue((m.ROOT / f).is_file(), f)

    def test_a_film_shows_only_when_there_is_one(self):
        x = LESSONS[3]
        self.assertNotRegex(page(x), r"<video|data-rx-full")
        with_film = page(x, ["04-catch-problems.mp4", "04-catch-problems.vtt", "05-plan.mp4"])
        self.assertIn('src="../films/04-catch-problems.mp4"', with_film)
        self.assertIn('src="../films/04-catch-problems.vtt"', with_film)
        self.assertNotIn("05-plan", with_film)

    def test_the_steps_are_kept(self):
        for x in LESSONS:
            self.assertEqual(len(re.findall(r"^# ", page(x), re.M)), 1, x.slug)
            self.assertIn("## The steps", page(x))
            self.assertIn("## Your turn", page(x))


if __name__ == "__main__":
    unittest.main()
