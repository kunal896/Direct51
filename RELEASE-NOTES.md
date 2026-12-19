# Direct 5.1 v1.1.1 — Windows + Android TV

Audio-only 5.1 surround streaming from Windows to an Android TV box over a
local network, with optical Dolby Digital output where the device supports it.

## Features

- Windows WASAPI loopback capture from an existing 5.1 playback endpoint.
- Dolby Digital (AC3), 48 kHz, 448 kbps.
- Raw AC3 and IEC 61937 receiver modes, with a configurable buffer.
- Saved receiver address and pairing key, protected using Windows DPAPI.
- Receiver remains listening after the PC stops; automatic reconnect/recovery
  for transient interruptions.
- Original synthesized six-channel speaker check; no FFmpeg needed for it.
- Optional verified FFmpeg download for live streaming.
- Separate, guarded ADB shutdown helper for authorized MIBOX4 devices.

## What's new in this public source release

The Windows sender is v1.1.1. The embedded speaker test now uses original
generated tones and console instructions are generalized. The audio encoding
and transport path are unchanged from v1.1. The Android receiver remains
v1.1 and is compatible with the v1.1.1 sender.

The original v1.1 streaming configuration was tested by the project owner
on Windows 11, a Mi Box 4 and Sony HT-RT40 via optical. Automated verification
of the public release is described in TESTS.md. Compatibility with other
Android TV devices is not confirmed.

## Download

- **Direct51-v1.1.1-windows-x64.zip** — sender, shutdown helper, setup guide
  and third-party notices.
- **Direct51-v1.1.apk** — Android TV receiver.
- **SHA256SUMS.txt** — release-file SHA-256 checksums.

Download both the Windows ZIP and APK for the complete setup. Read README.md
for installation and hardware routing guidance. FFmpeg, ADB and optional
Windows audio endpoints are not bundled. Windows binaries are not signed
with an Authenticode certificate. Use only on a trusted private LAN.
