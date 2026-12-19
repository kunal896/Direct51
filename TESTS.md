# v1.2 verification

Run `bash tests/check.sh` from the source root with the dependencies in BUILD.md.

- FFprobe reported six channels, 48 kHz and 640,000 bit/s for the speaker test.
- The Linux loopback test recovered all 384 reference frames. RAW AC3 and IEC 61937 output matched byte for byte.
- Synthetic 44.1, 48 and 96 kHz capture tests reported zero PC drops.
- Queue, packet handling, restart, pairing and recovery tests passed.
- Windows x64 binaries cross-compiled. The Android APK signature verified and matched the v1.1 certificate.

Automated tests do not verify optical output, physical speaker mapping or end-to-end latency. The Windows live display reports PCM capture and transport counters.
