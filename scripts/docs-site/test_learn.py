"""python3 -m unittest discover scripts/docs-site"""
import re
import unittest

import learn as m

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
