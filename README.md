# Direct 5.1

**Live Windows 5.1 surround sound, sent over your local network to an Android TV box and a Dolby Digital home theatre. No video streaming involved.**

Your PC keeps using its monitor normally, while the receiver handles audio on its own path.

Built and tested with a Windows 11 PC, a Xiaomi Mi Box 4, and a Sony HT-RT40 connected by optical S/PDIF. You don't need Sunshine, Moonlight, a GPU video encoder, an internet streaming service, or an audio extractor.

---

## Contents

- [How it works](#how-it-works)
- [What you need](#what-you-need)
- [Quick start](#quick-start)
- [Setup guide](#setup-guide)
- [Reference](#reference) (menu, status line)
- [Optional: Mi Box shutdown helper](#optional-mi-box-shutdown-helper)
- [Network and privacy](#network-and-privacy)
- [Troubleshooting](#troubleshooting)
- [Source and builds](#source-and-builds)

---

## How it works

```text
Windows game / media player
            |
    5.1 Windows audio endpoint
            |
     WASAPI loopback capture
            |
  FFmpeg AC3 encoding (48 kHz, 448 kbps)
            |
     Authenticated UDP over LAN
            |
       Android TV receiver
            |
    Dolby Digital optical passthrough
            |
        5.1 home theatre
```

In plain terms:

1. The Windows sender captures six channels of PCM audio using WASAPI.
2. FFmpeg encodes them to Dolby Digital (AC3).
3. The sender transmits the compressed frames to the Android receiver.
4. The receiver buffers them and hands AC3 to Android's audio output, either as raw AC3 or as IEC 61937 bursts.
5. S/PDIF carries the compressed 5.1 signal to your decoder.

### Quality and latency

- AC3 is **lossy**, but 448 kbps is a widely used Dolby Digital surround bitrate. The audio payload is 0.448 Mbps plus transport overhead.
- One AC3 frame is **32 ms** of audio. The receiver buffer is configurable (1 to 3 frames).
- Total latency also depends on capture, encoding, network, Android audio routing, and your home theatre. **No measured end-to-end latency figure is claimed.**

---

## What you need

| You need | Details |
| --- | --- |
| **PC** | Windows 10/11 x64 (tested on Windows 11) |
| **A 6-channel playback endpoint** | An active Windows endpoint that exposes six channels in shared mode. Steam Streaming Speakers works if you already have it. |
| **Android TV device** | Android 9 (API 28) or newer, with AC3 or IEC 61937 audio output |
| **Home theatre** | Dolby Digital capable, connected by optical (or another compatible passthrough route) |
| **Network** | PC and Android box on the same trusted local network |
| **FFmpeg** | Needed for live capture only. Install it separately, or use menu option 4. |
| **Android SDK Platform-Tools** *(optional)* | Only for the Mi Box shutdown helper |

> **Hardware validation:** Only the Mi Box 4 (MIBOX4) setup described here has been tested on physical hardware. Newer Android versions and other boxes are unverified.

---

## Quick start

1. **Download** the Windows x64 ZIP and the Android APK from the **Releases** tab.
2. **Install the APK** on your box and extract the ZIP into a writable folder.
3. **Open Direct 5.1 on the box** and tap **Start RAW**. Note the IP address and pairing key it shows.
4. **Run `Direct51.exe`** on your PC and choose **1, Speaker check**. Enter the IP and key.
5. **Hear all six speakers?** Then configure Windows for 5.1 and choose **2, Live audio**.

Details for each step are below.

---

## Setup guide

### Step 1: Install

Open the repository's **Releases** tab and download:

- the Windows x64 ZIP (extract it into a writable folder)
- the Android APK (sideload it using your usual Android TV method)

Allow APK installation only for the trusted app you use for sideloading, and turn that permission off afterwards if you don't need it.

> The APK is the **v1.1** receiver. The **v1.1.1** Windows sender is compatible with it.

### Step 2: Connect your devices

For the tested setup:

| From | To | Connection |
| --- | --- | --- |
| PC | Monitor | HDMI (or another suitable display connection) |
| Mi Box | Monitor (another input) | HDMI |
| Mi Box | Sony home theatre | Optical S/PDIF |

Then:

- Set the home theatre to its **optical** input.
- Enable Dolby Digital (AC3) surround/passthrough on the box, if the device exposes those settings.

> **Heads up: keep the receiver's HDMI connection active.** Android may remove its passthrough output when the HDMI display disconnects or powers off.
>
> On the tested MSI G255F monitor, switching inputs to the PC let the Mi Box optical audio keep playing. The original television did not behave this way. Switching inputs, turning a screen off, or unplugging HDMI is **not** universally supported.

### Step 3: Start the receiver and test your speakers

On the Android TV:

1. Open **Direct 5.1**.
2. Leave the buffer at **2 frames** to start.
3. Select **Start RAW**. Use **Start IEC** instead only if your hardware supports IEC 61937 but RAW doesn't work.
4. Select **Show / hide key** and note the IPv4 address and pairing key. Keep the key private. It is 32 hexadecimal digits, and spaces are accepted.

On the PC:

5. Run `Direct51.exe` and choose **1, Speaker check**.
6. Enter the receiver's IP and key when prompted. After a successful pairing, the sender saves them automatically, protected by Windows DPAPI.
7. Switch the monitor back to your PC input if needed.
8. Listen for tones in this order, roughly two seconds each:

   **Front left → Front right → Center → Subwoofer → Surround left → Surround right**

   (Low-frequency crossover behavior depends on your speaker system.)
9. If your home theatre has a signal-format display, check that it reports **Dolby Digital**.
10. Press **Enter** on the PC to stop the test.

The speaker check uses original synthesized tones embedded in the executable, so it needs neither FFmpeg nor Windows 5.1 capture.

### Step 4: Configure Windows for 5.1 capture

1. Press **Win+R**, type `mmsys.cpl`, and open the **Playback** tab.
2. Select a six-channel-capable endpoint, for example **Speakers (Steam Streaming Speakers)**.
3. Click **Configure**, choose **5.1 Surround**, and continue.
4. Keep **Center**, **Subwoofer**, and **Side pair** selected. Leave **Rear pair** off, since it belongs to 7.1. (Windows may offer a different 5.1 layout depending on the endpoint.)
5. Finish the wizard. Use a **48 kHz** shared-mode format where available.
6. Set this endpoint as your **default output**, or route your game or media player to it explicitly. Make sure the app itself is set to surround sound, and restart it after changing devices if needed.

> **Good to know:** Direct 5.1 does **not** install a virtual audio driver. It captures an existing Windows endpoint, so if none of yours supports six channels, you'll need to supply one first. Stereo apps are not turned into true discrete 5.1 by this program.

### Step 5: Stream live audio

1. **Get FFmpeg.** Choose menu **4** and confirm the optional verified download, or put your own trusted `ffmpeg.exe` next to `Direct51.exe` (or on PATH).
2. **Check your setup.** Menu **3, Local check** verifies the audio fixtures and the available encoder.
3. **Start streaming.** Choose **2, Live audio** and select the six-channel output your application uses. The console should report a six-channel format such as `WASAPI 5.1(side) f32le at 48000 Hz`.
4. **Pair if needed**, then play a game or movie.
5. **Stop** by pressing **Enter**.

Things worth knowing:

- You can minimize the console, but it must keep running. Closing it ends playback.
- You can start another session without pressing **Start RAW** again, as long as the receiver service is still running.
- Use menu **5** to change a saved IP or key.

### Receiver behavior

- The receiver stays ready after a disconnection. It releases the audio track and audio focus after about **2.5 seconds** of network inactivity.
- During a live PC session, silence is sent when appropriate, and brief audio-device or connection interruptions have recovery logic.
- The service holds a partial wake lock while listening.
- Press **Stop** on Android when you're finished, or before using Moonlight.
- Restart the service manually after a shutdown, or if Android has killed it.

---

## Reference

### Windows menu

| Option | What it does |
| --- | --- |
| **1** | Loop the embedded six-channel speaker check |
| **2** | Capture a Windows 5.1 endpoint and stream live audio |
| **3** | Check embedded audio and encoder |
| **4** | Optional verified FFmpeg download |
| **5** | Change the saved receiver |
| **Q** | Quit |

### Live status line

| Field | Meaning |
| --- | --- |
| **Sent** | AC3 frame sequence sent in the current network session |
| **Box wrote through** | Last acknowledged frame sequence written to Android's audio track (not a speaker-playback timestamp) |
| **Missing** | Missing or skipped frame count reported by the receiver |
| **PC drops** | Encoded frames the sender discarded because its queue filled |
| **PCM peak** | Peak absolute PCM sample level in the recent reporting interval |

A small gap between **Sent** and **Box wrote through** is normal because of buffering and acknowledgements. The display updates about once a second. These counters are lightweight and are **not** a latency measurement.

---

## Optional: Mi Box shutdown helper

`MiBox-Shutdown.exe` is separate from the audio sender and is intended for the **MIBOX4** model only. Unlike a remote-control sleep command, it requests an Android **system shutdown** through ADB.

<details>
<summary><b>Show setup steps</b></summary>

1. Stop audio playback and make sure the box isn't updating.
2. Get the official [Android SDK Platform-Tools](https://developer.android.com/tools/releases/platform-tools). Place the helper next to `adb.exe`, add ADB to PATH, or keep it in `Desktop\platform-tools`.
3. On your own Mi Box, enable developer options and authorized ADB debugging for your trusted private LAN. Accept the authorization prompt on the box if it appears. **Never expose ADB to the internet.**
4. Run the helper and enter the box's private IPv4 address.
5. The helper checks that:
   - ADB reports an authorized device
   - the model is MIBOX4
   - the device advertises the shutdown command

   Type **OFF** only when you're ready, or press **Enter** to cancel after the checks.

**Afterwards**

- Whether the firmware actually powers off and disables HDMI is hardware dependent. Check the LED and HDMI signal.
- ADB cannot verify physical power-off.
- You may need to unplug and reconnect the power adapter to boot again.
- The helper does not modify firmware or force a shutdown.
- Disable network debugging when you no longer need it.

</details>

---

## Network and privacy

Direct 5.1 is meant for a **trusted private LAN**.

| Topic | Detail |
| --- | --- |
| Transport | UDP port **45151** |
| Pairing | Per-install 128-bit key with authenticated handshakes |
| Encryption | AES-GCM |
| Key storage | Windows: DPAPI. Android: private app preferences. |
| Cloud / telemetry | None, and there is no cloud relay |
| FFmpeg download | Optional. Contacts PyPI only after you approve it. |

**Please don't:**

- publish your pairing key, ADB credentials, or APK signing key
- port-forward the receiver or ADB
- treat this as an Internet-facing service (the custom protocol has not had an independent security audit)

---

## Troubleshooting

<details>
<summary><b>Speaker check works, but live audio is stereo or silent</b></summary>

Select the correct endpoint, configure 5.1 *before* starting the game, and check the game's own output settings. A stereo source doesn't contain discrete surround.
</details>

<details>
<summary><b>No Dolby Digital output</b></summary>

Confirm the optical connection and AC3 support. Check the HDMI route with the display on. Try RAW and IEC in turn.
</details>

<details>
<summary><b>Pairing fails</b></summary>

Make sure the receiver service is started and both devices are on the same LAN. Check that client isolation or firewall settings allow the connection. Use menu **5** if the IP or key changed.
</details>

<details>
<summary><b>Dropouts</b></summary>

Start with the two-frame buffer, then try three frames, or use wired Ethernet. A lower buffer isn't always better.
</details>

<details>
<summary><b>No sound when the screen turns off</b></summary>

This is probably a firmware-level HDMI/audio routing limitation. Connect to a display that keeps HDMI advertised while inactive. Don't assume CEC settings will solve it.
</details>

<details>
<summary><b>Receiver disappeared after a restart</b></summary>

Open the receiver and press **Start RAW** or **Start IEC** again. The key normally persists across restarts.
</details>

<details>
<summary><b>Windows warns about an unknown publisher</b></summary>

The Windows executables are not Authenticode-signed. Review the source, verify the release checksums, and build locally if you prefer. Don't disable system-wide protections.
</details>

---

## Source and builds

| Directory | Purpose |
| --- | --- |
| `pc/` | Go Windows sender, WASAPI capture, encoder, and LAN transport |
| `pc/shutdown/` | Standalone Mi Box ADB shutdown helper |
| `android/` | Java Android TV receiver and foreground playback service |
| `tests/` | Protocol and audio transport integration tests |
| `scripts/` | Windows builds and original test-tone generator |

More docs: [BUILD.md](BUILD.md) (compiling and local testing) · [TESTS.md](TESTS.md) (verification scope) · [THIRD-PARTY.md](THIRD-PARTY.md) (dependencies)

---

## About this project

Direct 5.1 grew out of a real hardware troubleshooting experiment: replacing a video-plus-audio streaming setup with a purpose-built, audio-only path. Development was AI-assisted, and the original setup was evaluated by the project owner on real hardware.

## License

[MIT](LICENSE) for the original source, documentation, and synthesized assets. Third-party licenses and notices are included separately. This is an unofficial, independent project.
