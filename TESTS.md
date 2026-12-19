# Verification — v1.1.1 public source

## Automated checks

Tested in Linux with Go 1.24.4, OpenJDK 21 and FFmpeg 7.1.6.
The Windows executables were cross-compiled for amd64 from the included source.

| Check | Result |
| --- | --- |
| Go module verification and Windows x64 builds (sender and shutdown helper) | Passed |
| Go vet (Linux and Windows) and Windows test compilation | Passed |
| Go race-detector tests for idle reconnect, recovery and saved-pair selection | Passed |
| AC3 test fixture (384 complete frames, 6 channels, 48 kHz, 448 kbps) | Passed |
| Decoded speaker tones isolated to their intended channels | Passed |
| Encoder channel order for 5.1 and 5.1(side) | Passed |
| Java queue, malformed packets, sender restart, stale frames, idle reconnect, session limit | Passed |
| Cross-language authenticated UDP transfer and RAW/IEC 61937 byte comparison | Passed |
| FFmpeg installer rejects invalid download; shutdown helper checks and cancellation (mock ADB) | Passed |
| Timed live PCM encoding (float32 48 kHz, int16 44.1 kHz, int32 96 kHz) | Passed on rerun |
| Android APK signature and manifest inspection (v1.1, package io.direct51.box, API 28 minimum) | Passed |

The first full integration run encountered one transient "queue full"
failure in the timing-sensitive live encoder test under the host's test
conditions. A full rerun passed, producing 62 frames with zero PC drops
for each of the three input formats. No production streaming logic was
changed to obtain that result.

The integration test compares the received AC3 data to the original
fixtures and the IEC 61937 output to FFmpeg's reference output
byte-for-byte. One packet loss and invalid/duplicate inputs are deliberately
introduced as part of the test. The idle reconnect test is skipped while
the Java peer owns the port and was run separately under the race detector.

## Physical hardware and limitations

The project owner reported successful v1.1 live playback, discrete surround
functionality and satisfactory perceived audio/video sync on Windows 11,
Mi Box 4 (Android 9) and Sony HT-RT40 via optical, with an MSI G255F monitor
keeping the HDMI route usable after switching inputs. The original
television did not preserve the audio route in the same conditions.

The public Windows release replaces the embedded speaker-check material
and generalizes a console instruction. The same streaming implementation
is retained. The Android source is unchanged and the receiver APK is the
same signed v1.1 binary. The public v1.1.1 Windows build has been tested in
the automated suite, but not rerun against the physical setup. Real
WASAPI capture, Android AudioTrack routing, full firmware shutdown, and
end-to-end latency cannot be established by the Linux tests. The shutdown
helper's physical result must be checked on the user's device.

Other hardware, Windows versions and Android firmware variants are
unverified. No independent security audit or formal latency measurement
has been performed.
