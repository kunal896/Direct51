#!/usr/bin/env python3
"""Build the original, generated speaker-check and silent AC3 fixtures with FFmpeg."""
from array import array
from pathlib import Path
import math
import subprocess
import sys

DEST = Path(__file__).resolve().parents[1] / "pc"
RATE = 48_000
FRAME = 1_536
SLOT = 64 * FRAME   # 2.048 seconds per channel, integral AC3 frame count.
FADE = int(RATE * .012)
# Interleaved WAVEFORMATEXTENSIBLE 5.1(side) order.
FREQUENCIES = (520, 660, 440, 60, 780, 880)

def encode(samples, dest):
    if sys.byteorder != "little":
        samples.byteswap()
    subprocess.run([
        "ffmpeg", "-hide_banner", "-loglevel", "error", "-y",
        "-f", "s16le", "-ar", str(RATE), "-ac", "6", "-channel_layout", "5.1(side)",
        "-i", "pipe:0", "-c:a", "ac3", "-b:a", "448k", "-f", "ac3", str(dest)
    ], input=samples.tobytes(), check=True)
    expected = len(samples) // (6 * FRAME) * 1792
    if dest.stat().st_size != expected:
        raise RuntimeError(f"Unexpected AC3 length in {dest}")

def main():
    data = array("h", [0]) * (6 * SLOT * 6)
    for ch, hz in enumerate(FREQUENCIES):
        # Two short, soft, faded tones followed by silence on this speaker only.
        for delay in (0, int(RATE * .6)):
            length = int(RATE * .38)
            for i in range(length):
                envelope = min(1.0, i / FADE, (length - 1 - i) / FADE)
                val = round(4200 * envelope * math.sin(2 * math.pi * hz * i / RATE))
                data[6 * (ch * SLOT + delay + i) + ch] = val
    encode(data, DEST / "channels.ac3")
    encode(array("h", [0]) * (FRAME * 6), DEST / "silent.ac3")
    print("Generated 384 sequential AC3 frames and one silent frame.")
if __name__ == "__main__":
    main()
