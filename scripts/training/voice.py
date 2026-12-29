#!/usr/bin/env python3
"""Reads a script aloud with a free voice that runs on your own computer (Kokoro, Apache 2.0).

    python3 scripts/training/voice.py demo af_heart OUT_DIR   # the live demo's narration
    python3 scripts/training/voice.py 04 af_heart OUT_DIR     # a lesson

Writes 01.wav, 02.wav… one a line, which clips.py --narrated and training.py record are paced by. A person's
recording works just as well: same names, any sound format.

Needs `pip install kokoro-onnx soundfile`, and the two files kokoro-v1.0.onnx and voices-v1.0.bin from
github.com/thewh1teagle/kokoro-onnx (releases), in the folder KOKORO points to.
"""
import importlib
import os
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
# Said the way people say them, where the spelling misleads the voice.
SAY = {"Rubix": "Roobix", "vNet": "V-net", "NSG": "N S G"}


def lines(what: str) -> list[str]:
    if what == "demo":
        return [x.strip() for x in (HERE.parent / "live-demo" / "narration.txt").read_text().split("\n\n") if x.strip()]
    sys.path[:0] = [str(HERE), str(HERE.parent / "demo-videos"), str(HERE.parent / "smoke")]
    return [b[1] for b in importlib.import_module(f"lessons.l{int(what):02d}").BEATS]


def main() -> None:
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    import soundfile
    from kokoro_onnx import Kokoro
    what, voice, out = sys.argv[1], sys.argv[2], Path(sys.argv[3])
    home = Path(os.environ.get("KOKORO", "."))
    k = Kokoro(str(home / "kokoro-v1.0.onnx"), str(home / "voices-v1.0.bin"))
    out.mkdir(parents=True, exist_ok=True)
    for i, text in enumerate(lines(what), 1):
        for a, b in SAY.items():
            text = text.replace(a, b)
        sound, rate = k.create(text, voice=voice, speed=0.97, lang="en-gb" if voice[0] == "b" else "en-us")
        raw, wav = out / "raw.wav", out / f"{i:02d}.wav"
        soundfile.write(raw, sound, rate)
        subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-i", str(raw), "-af", "loudnorm=I=-16:TP=-1.5:LRA=9", "-ar", "48000", "-ac", "1", str(wav)], check=True)
        raw.unlink()
        print(f"  {wav.name}  {len(sound) / rate:5.1f} s  {text[:60]}")


if __name__ == "__main__":
    main()
