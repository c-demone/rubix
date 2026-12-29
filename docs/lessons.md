# Making lessons

The [Learn pages](learn/index.md) and their films are made by scripts that drive the real app in demo mode. Nobody
records a screen, so when Rubix changes you run the scripts again.

A lesson has three parts, all with the same number:

| Part | File | What it's for |
|---|---|---|
| **The page** | `docs/learn/<name>.md` | the written steps, and an exercise |
| **The walk** | a function in `scripts/training/walk.py` | does the written steps in the app, and takes the page's picture |
| **The film** | `scripts/training/lessons/lNN.py` | what is said, and what happens on screen while it's said |

## What happens by itself

- **On every pull request,** CI's *lessons* job does all the written steps in the app. If your change breaks one, it fails
  and says which line. Fix the lesson in the same pull request.
- **On a pull request that touches the lesson scripts,** the films are made as a check. Download them from the run's page,
  under *Artifacts*. Nothing is published.
- **After every release,** all the films are made again with the new version and put on the docs site.

## Make the films again

On GitHub:

1. Open **Actions**, choose **Film the lessons** on the left, then **Run workflow**.
2. Say which ones: `all`, some numbers such as `02 05`, or `demo` for the [narrated demo](demo.md#the-live-demo).
3. Leave **Publish** ticked to put them on the Learn pages. To look first, untick it.
4. Click **Run workflow**. When it finishes, the films are on the run's page under *Artifacts*, for two weeks.

If one film fails, none is published, so the site never has half a set. The failed film's artifact has `failed.png`, the
screen where it stopped. The narrated demo is never published, only kept with the run.

The films are files on a GitHub release tagged `training`. It isn't a version of Rubix: it's a pre-release, only there
because films are too big for git. The workflow makes it the first time.

## Change a lesson

| What changed | What to do |
|---|---|
| Only how Rubix looks | Nothing before a release. To update the films sooner, run the workflow |
| A button moved or has a new name | Fix the step in `walk.py`, in `lNN.py` and on the page |
| What's said | Edit the text in `lNN.py`. The voice reads it again on the next run |

Then try it [on your own computer](#on-your-own-computer), or open a pull request and watch the films CI makes.

## Add a lesson

This adds lesson 10, *Name your resources*. Its name, `name-your-resources`, is used in every file.

**1. Write the page**, `docs/learn/name-your-resources.md`. It needs *The steps* and *Your turn*:

```markdown
---
hide:
  - navigation
  - toc
lesson:
  number: 10
  track: design
  about: Give everything a name your team will recognise.
  card: Names people recognise.
  picture: A server being renamed in Rubix's side panel
  read:
    Editing a diagram: editing.md
---

# Name your resources

## The steps

1. Open the **Web tier** template.
2. Double-click **vm-web-1**, and change its **Name** to `vm-shop`.

## Your turn

Rename the other server too.
```

`track` is the column on the map: `design`, `check` or `run`. For a diagram to practise on, add its path under `files:`;
they're in `examples/training`.

**2. Add it to the menu** in `mkdocs.yml`, under *Learn*:

```yaml
      - "10. Name your resources": learn/name-your-resources.md
```

**3. Add the walk** to `scripts/training/walk.py`: a function that does the steps, and its name at the end of `LESSONS`.

```python
async def name_your_resources(a):
    await open_template(a.page, "Web tier")
    await a.box("vm-web-1").dblclick()
    await a.panel.get_by_label(re.compile("^Name")).first.fill("vm-shop")
    await a.page.keyboard.press("Tab")
    await a.box("vm-shop").wait_for()
```

`python3 scripts/training/walk.py 10` runs it and saves the page's picture, `docs/assets/learn/10.webp`. Commit the picture.

**4. Write the film**, `scripts/training/lessons/l10.py`. Each entry in `BEATS` is one spoken line: a name, the words, the
function that acts on screen meanwhile, and `"prices"` if the line needs Azure's price list (otherwise `None`).

```python
"""Lesson 10: name your resources."""

NUMBER = "10"
SLUG = "name-your-resources"
TITLE = "Name your resources"
START = "Web tier"
RECAP = ["Pick names people know", "Rename in the side panel"]


async def intro(d):
    await d.opening(TITLE)


async def rename(d):
    await d.until(0.3)                       # wait until 30% of the line has been said
    await d.glide_to(d.node("vm-web-1"))
    await d.node("vm-web-1").dblclick()
    await d.type(d.panel.get_by_label("Name").first, "vm-shop")
    await d.page.keyboard.press("Tab")
    await d.node("vm-shop").wait_for()


async def recap(d):
    await d.recap(TITLE, RECAP)


BEATS = [
    ("intro", "A good name saves everyone a question. In this lesson, you rename a server.", intro, None),
    ("rename", "Double-click the server, and type a new name.", rename, None),
    ("recap", "So, pick names people know, and change them in the side panel.", recap, None),
]
```

`START` is a template's name, the path of a `.rbx` file, `"blank"`, or left out to begin on the start screen. The helpers
(`click`, `ring`, `until`, `add`, `deployed` and others) are in `Teacher` in `training.py` and `Director` in
`scripts/demo-videos/record.py`. A text editor, a terminal and the computer's file dialog aren't part of the page, so
`windows.py` draws them over the app: `editor`, `write`, `terminal`, `run` and `pick`. The other lessons are good examples to copy from.

**5. Open a pull request.** There's nothing to register: the workflow finds the new file. A test checks that the page, the
menu, the walk and the film all exist and agree, and CI films the lesson so you can watch it. After the merge, run
**Film the lessons** with `10`.

The Learn page says how many lessons there are. Change that in `docs/learn/index.md`.

Every film closes on the Rubix mark, with the line in `scripts/training/ending.txt`. It's added for you.

### Writing the words

- Keep a film to one or two minutes, and one idea.
- Say one thing for each thing that happens. If the app needs longer than the words, the log says by how much.
- Write numbers and symbols the way they're spoken. A word the voice gets wrong goes in `SAY` in `voice.py`.
- Nothing real on screen: made-up names, no subscription IDs.

## On your own computer

Once, on top of what [the demo videos](demo.md#demo-videos) need:

```sh
python3.12 -m venv ~/kokoro && ~/kokoro/bin/pip install -r scripts/training/requirements.txt   # Python 3.12 or older
cd ~/kokoro
curl -LO https://github.com/thewh1teagle/kokoro-onnx/releases/download/model-files-v1.0/kokoro-v1.0.onnx
curl -LO https://github.com/thewh1teagle/kokoro-onnx/releases/download/model-files-v1.0/voices-v1.0.bin
```

Then, for each film:

```sh
make backend
KOKORO=~/kokoro ~/kokoro/bin/python scripts/training/voice.py 10   # reads the lines aloud
python3 scripts/training/training.py record 10                     # films it
RUBIX_TRAINING_DIR=build/training make docs                         # the docs site, with your films
```

Everything goes to `build/training/<lesson>/`, which isn't committed: the voice, the MP4 and its captions (`.vtt`). The
voice is needed again only when the words change. Without one, the film is silent and timed as if someone were speaking.
Waits in a deploy play eight times as fast, and lines about prices are left out when Azure's price list can't be reached.

The voice is [Kokoro](https://huggingface.co/hexgrad/Kokoro-82M), whose Apache 2.0 licence allows public and commercial use.

### With a person's voice

```sh
python3 scripts/training/training.py script 10          # the lines to read out
python3 scripts/training/training.py split 10 take.m4a  # one recording, cut into a file a line
```

Read the script in one go with about three seconds between lines; any phone or laptop recording works. `split` finds the
pauses, evens out the volume and takes off background hum. CI always uses the computer voice, so film these yourself and
upload them to the `training` release.
