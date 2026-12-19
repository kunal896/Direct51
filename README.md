# Direct 5.1

Send live Windows 5.1 surround sound to an Android TV box and a Dolby Digital
home theatre over your local network — without streaming any video.

Direct 5.1 was built for a Windows PC, Xiaomi Mi Box 4 and a Sony HT-RT40
connected by optical S/PDIF. The PC uses its monitor normally; the receiver
handles audio independently. No Sunshine, Moonlight, GPU video encoder,
internet streaming service or additional audio extractor is required.

## Upgrading to v1.2

**Update both devices together.** The Windows sender and Android TV receiver
now use 640 kbps Dolby Digital. Older 448 kbps builds cannot exchange audio
with v1.2. Install the APK over the previous receiver and replace the Windows
sender. Start the receiver, then run **1 — Speaker check** on the PC.

The Windows status line shows the PCM capture format. For example,
`5.1(side) f32le at 48000 Hz` means six input channels at 48 kHz.
The sender checks the AC3 frame size and header before transmission.
The receiver's 640 kbps label shows the configured bitrate.

## How it works

```text
Windows game / media player
            |
    5.1 Windows audio endpoint
            |
     WASAPI loopback capture
            |
  FFmpeg AC3 encoding (48 kHz, 640 kbps)
            |
     Authenticated UDP over LAN
            |
       Android TV receiver
            |
    Dolby Digital optical passthrough
            |
        5.1 home theatre
```

The Windows sender captures six channels of PCM using WASAPI. FFmpeg encodes
them into Dolby Digital (AC3), and the sender transports the compressed
frames to the Android receiver. The receiver buffers and passes AC3 to
Android's audio output, either as raw AC3 or IEC 61937 bursts. S/PDIF carries
the compressed 5.1 signal to a compatible decoder.

Each 32 ms AC3 frame contains 2,560 bytes at 640 kbps. The sender splits
each frame across two UDP packets. Network overhead adds to the audio bitrate.
The receiver buffer is configurable (1–3 frames). Total latency also depends
on capture, encoding, network conditions, Android audio routing and the decoder.

## Requirements

- Windows 10/11 x64 PC (tested setup: Windows 11).
- An active Windows playback endpoint that exposes six channels in shared mode.
  Steam Streaming Speakers is one option if you already have it installed.
- Android TV device with Android 9 (API 28) or newer, and compatible AC3 or
  IEC 61937 audio output. The original setup used a Mi Box 4 (MIBOX4).
  Physical playback of all six channels at 640 kbps remains unverified.
- A Dolby Digital-capable home theatre and optical connection (or another
  compatible passthrough route).
- PC and Android box on the same trusted local network.
- FFmpeg for live capture only (installed separately, or through menu option 4).
- Optional: Android SDK Platform-Tools for the Mi Box shutdown helper.

## Download and install

Open the repository's **Releases** tab and download the Windows x64 ZIP and
Android APK. Extract the Windows ZIP into a writable folder. Install the APK
on your box using your usual Android TV APK sideloading method; allow APK
installation only for the trusted app you use for sideloading. Disable this
permission after installation if you do not need it.

Use the v1.2 sender and receiver together. Earlier 448 kbps releases are incompatible.

### 1. Connect your devices

For the tested setup:

- PC → monitor over HDMI (or another suitable display connection).
- Mi Box → another HDMI input on the monitor.
- Mi Box → Sony home theatre over optical S/PDIF.

Set the home theatre to its optical input. Enable Dolby Digital (AC3)
surround/passthrough on the box if the device exposes those settings.

**Important:** Android may remove its passthrough output when the HDMI
display disconnects or powers off. On the tested MSI G255F monitor,
switching inputs to the PC allowed the Mi Box optical audio to continue.
The original television did not behave this way. Keep the receiver's HDMI
connection active; switching inputs, turning a screen off or unplugging HDMI
is not universally supported.

### 2. Start the receiver and test your speakers

1. Open **Direct 5.1** on Android TV.
2. Leave the buffer at **2 frames** initially.
3. Select **Start RAW**. Use **Start IEC** instead only if your hardware
   supports IEC 61937 but RAW does not work.
4. Select **Show / hide key** and note the displayed IPv4 address and pairing
   key privately. The key comprises 32 hexadecimal digits; spaces are accepted.
5. Run `Direct51.exe` on Windows. Choose **1 — Speaker check**.
6. Enter the receiver's IP and key when prompted. The sender saves them
   automatically after a successful pairing, protected by Windows DPAPI.
7. Switch the monitor back to your PC input if needed. Listen for tones from
   front left, front right, center, subwoofer, surround left and surround right
   (in that order, roughly two seconds per channel). Low-frequency crossover
   behavior depends on the speaker system.
8. Verify the home theatre reports Dolby Digital if it has a signal-format
   display. Press Enter on the PC to stop the test.

The speaker check uses original synthesized tones embedded in the executable.
No FFmpeg installation or Windows 5.1 capture is necessary for this test.

### 3. Configure Windows for live 5.1 capture

1. Press Win+R, enter `mmsys.cpl`, and open the **Playback** tab.
2. Select an existing six-channel-capable endpoint, for example **Speakers
   (Steam Streaming Speakers)** if present.
3. Click **Configure**, choose **5.1 Surround**, and continue.
4. Keep **Center**, **Subwoofer**, and **Side pair** selected. The extra
   **Rear pair** belongs to 7.1 and should remain off for this 5.1 layout.
   Windows may offer a different 5.1 layout depending on the endpoint.
5. Finish the wizard. Use a 48 kHz shared-mode format where available.
6. Set this endpoint as your default output, or explicitly route your game
   or media player to it. Ensure the application itself is configured for
   surround sound, and restart it after a device change if necessary.

Direct 5.1 does not install a virtual audio driver. It captures an existing
Windows endpoint. If none supports six channels, supply a compatible
six-channel playback endpoint first. Stereo applications are not turned
into true discrete 5.1 by this program.

### 4. Stream live audio

1. Install a compatible FFmpeg build: choose menu **4** and confirm its
   optional verified download, or place your own trusted `ffmpeg.exe` next
   to `Direct51.exe` (or on PATH).
2. Menu **3 — Local check** verifies the audio fixtures and available encoder.
3. Choose **2 — Live audio**, and select the six-channel output your
   application is using. Check that the console reports a six-channel
   format such as `WASAPI 5.1(side) f32le at 48000 Hz`.
4. Pair if needed, then play a game or movie. The console can be minimized,
   but must remain running. Enter stops the session; closing the console
   also ends playback.
5. You can start another session without pressing Start RAW on the box
   again, as long as the receiver service is still running. Use **5** to
   change a saved IP/key.

The receiver stays ready after disconnection; it releases the audio track
and audio focus after about 2.5 seconds of network inactivity. Silence is
sent when appropriate during a live PC session, and transient audio-device or
connection interruptions have recovery logic. The service holds a partial
wake lock while listening. Press **Stop** on Android when finished or before
using Moonlight; manually restart the service after a shutdown or when
Android has killed it.

### Windows menu

| Option | Function |
| --- | --- |
| 1 | Loop the embedded six-channel speaker check |
| 2 | Capture a Windows 5.1 endpoint and stream live audio |
| 3 | Check embedded audio and encoder |
| 4 | Optional verified FFmpeg download |
| 5 | Change the saved receiver |
| Q | Quit |

### Understanding the live status line

| Field | Meaning |
| --- | --- |
| Sent | AC3 frame sequence sent in the current network session |
| Box wrote through | Last acknowledged frame sequence written to Android's audio track; not a speaker-playback timestamp |
| Missing | Missing or skipped frame count reported by the receiver |
| PC drops | Sender-side encoded frames discarded because its queue filled |
| PCM peak | Peak absolute PCM sample level in the recent reporting interval |

A small difference between Sent and Box wrote through is normal due to
buffering and acknowledgements. These counters are lightweight, and the
display updates around once a second. They are not a latency measurement.

## Optional: orderly Mi Box shutdown

`MiBox-Shutdown.exe` is independent of the audio sender, intended for the
MIBOX4 model only. Unlike a remote-control sleep command, it requests an
Android system shutdown through ADB.

1. Stop audio playback and make sure the box is not updating.
2. Obtain official [Android SDK Platform-Tools](https://developer.android.com/tools/releases/platform-tools).
   Place the helper alongside `adb.exe`, add ADB to PATH, or keep it in
   `Desktop\platform-tools`.
3. On your own Mi Box, enable developer options and authorized ADB debugging
   for your trusted private LAN. Accept the authorization prompt on the box
   if needed. Do not expose ADB to the internet.
4. Run the helper and enter the box's private IPv4 address.
5. It checks that ADB reports an authorized device, the model is MIBOX4,
   and the device advertises the shutdown command. Enter **OFF** only
   when ready, or press Enter to cancel after the checks.

Whether the firmware actually powers off and disables HDMI is hardware
dependent. Check the LED and HDMI signal after shutdown. ADB cannot verify
physical power-off. You may have to disconnect/reconnect the power adapter
to boot again. The helper does not modify firmware or force a shutdown.
Disable network debugging when you no longer need it.

## Network and privacy

The application is intended for a trusted private LAN. The sender uses UDP
45151, a per-install 128-bit pairing key, authenticated handshakes and
AES-GCM encryption. Windows protects the saved pairing with DPAPI; Android
stores its key in private app preferences. There is no cloud relay or
telemetry. The optional FFmpeg download contacts PyPI only after approval.

Do not publish your pairing key, ADB credentials or APK signing key. Do not
port-forward the receiver or ADB. The custom protocol has not received an
independent security audit; do not treat it as an Internet-facing service.

## Troubleshooting

- **Speaker check works but live audio is stereo or silent:** select the
  correct endpoint, configure 5.1 before starting the game, and check its
  own output settings. A stereo source does not contain discrete surround.
- **No Dolby Digital output:** confirm the optical connection and AC3
  support. Check the HDMI route with the display on. Try RAW/IEC in turn.
- **Pairing fails:** make sure the receiver service is started, devices are
  on the same LAN, and client isolation/firewall settings permit the
  connection. Use menu 5 if the IP or key changed.
- **Dropouts:** start with the two-frame buffer, then try three frames or
  use wired Ethernet. A lower buffer is not always better.
- **No sound when the screen turns off:** this may be a firmware-level
  HDMI/audio routing limitation. Connect to a display that keeps HDMI
  advertised while inactive; do not assume CEC settings will solve it.
- **Receiver disappeared after restart:** open the receiver and press Start
  RAW/IEC again; the key normally persists across restarts.
- **Windows warns about an unknown publisher:** the Windows executables are
  not Authenticode-signed. Review the source, verify the release checksums
  and build locally if preferred. Do not disable system-wide protections.

## Source and builds

| Directory | Purpose |
| --- | --- |
| `pc/` | Go Windows sender, WASAPI capture, encoder and LAN transport |
| `pc/shutdown/` | Standalone Mi Box ADB shutdown helper |
| `android/` | Java Android TV receiver and foreground playback service |
| `tests/` | Protocol and audio transport integration tests |
| `scripts/` | Windows builds and original test-tone generator |

See [BUILD.md](BUILD.md) for compilation and local testing,
[TESTS.md](TESTS.md) for the verification scope, and
[THIRD-PARTY.md](THIRD-PARTY.md) for dependency information.

This project grew out of a real hardware troubleshooting experiment:
replacing a video-plus-audio streaming setup with a purpose-built audio-only
path. Development was AI-assisted and the original setup was evaluated by
the project owner on real hardware.

## License

[MIT](LICENSE) for the original source, documentation and synthesized assets.
Third-party licenses and notices are included separately. This is an
unofficial independent project.
