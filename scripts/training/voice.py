#!/usr/bin/env python3
"""Reads a script aloud with a free voice that runs on your own computer (Kokoro, Apache 2.0).

    python3 scripts/training/voice.py demo                 # the live demo's narration
    python3 scripts/training/voice.py 04                   # a lesson
    python3 scripts/training/voice.py 04 am_michael DIR    # another voice, another folder

Writes 01.wav, 02.wav… one a line, which clips.py --narrated and training.py record are paced by. A person's
recording works just as well: same names, any sound format. The voice is af_heart unless you name one, and the
files go to build/training/<lesson>/voice or build/live-demo/voice.

Needs Python 3.12 or older, `pip install -r scripts/training/requirements.txt`, ffmpeg, and the files
kokoro-v1.0.onnx and voices-v1.0.bin from github.com/thewh1teagle/kokoro-onnx (release model-files-v1.0), in the
folder KOKORO points to. misaki, in the requirements, writes words the way this voice was taught them. With another
pronouncer it says "yoos" for "use" and drops its Rs.
"""
import ast
import os
import re
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
# Words whose spelling misleads: the sounds are misaki's own.
SAY = {"NAT": "nˈæt", "rubixd": "ɹˈubɪks dˈi", "cidr": "sˈIdəɹ"}


def script(what: str) -> tuple[list[str], Path]:
    if what == "demo":
        text = (HERE.parent / "live-demo" / "narration.txt").read_text()
        return [x.strip() for x in text.split("\n\n") if x.strip()], ROOT / "build" / "live-demo" / "voice"
    # Read, not imported, so a lesson's own needs (Playwright) aren't needed here.
    tree = ast.parse((HERE / "lessons" / f"l{int(what):02d}.py").read_text())
    names = {n.targets[0].id: n.value for n in tree.body if isinstance(n, ast.Assign)}
    folder = f"{ast.literal_eval(names['NUMBER'])}-{ast.literal_eval(names['SLUG'])}"
    lines = [ast.literal_eval(b.elts[1]) for b in names["BEATS"].elts] + [(HERE / "ending.txt").read_text().strip()]
    return lines, ROOT / "build" / "training" / folder / "voice"


def main() -> None:
    if len(sys.argv) not in (2, 3, 4):
        sys.exit(__doc__)
    import soundfile
    from kokoro_onnx import Kokoro
    from misaki import en, espeak
    lines, out = script(sys.argv[1])
    voice = sys.argv[2] if len(sys.argv) > 2 else "af_heart"
    out = Path(sys.argv[3]) if len(sys.argv) > 3 else out
    british = voice[0] == "b"
    sounds = en.G2P(trf=False, british=british, fallback=espeak.EspeakFallback(british=british))
    home = Path(os.environ.get("KOKORO", "."))
    k = Kokoro(str(home / "kokoro-v1.0.onnx"), str(home / "voices-v1.0.bin"))
    out.mkdir(parents=True, exist_ok=True)
    for old in out.glob("[0-9][0-9]*.*"):
        old.unlink()
    for i, text in enumerate(lines, 1):
        for word, said in SAY.items():
            text = re.sub(rf"\b{word}\b", f"[{word}](/{said}/)", text)
        sound, rate = k.create(sounds(text)[0], voice=voice, speed=1.0, is_phonemes=True)
        raw, wav = out / "raw.wav", out / f"{i:02d}.wav"
        soundfile.write(raw, sound, rate)
        subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-i", str(raw), "-af", "loudnorm=I=-16:TP=-1.5:LRA=9",
                        "-ar", "48000", "-ac", "1", str(wav)], check=True)
        raw.unlink()
        print(f"  {wav.name}  {len(sound) / rate:5.1f} s  {lines[i - 1][:60]}", flush=True)


if __name__ == "__main__":
    main()
