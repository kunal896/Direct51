# Third-party notices

Direct 5.1's original application source, documentation and synthesized test
signals are released under the included MIT license. Third-party components
remain subject to their respective licenses.

| Component | Version | License and source |
| --- | --- | --- |
| Go standard library and runtime | 1.24.4 | BSD-style, [Go source](https://go.googlesource.com/go/), `licenses/Go.txt` |
| go-ole | 1.3.0 | MIT, [source](https://github.com/go-ole/go-ole), `licenses/go-ole.txt` |
| go-wca | 0.3.0 | MIT, [source](https://github.com/moutend/go-wca), `licenses/go-wca.txt` |
| golang.org/x/sys | 0.33.0 | BSD-style, [source](https://go.googlesource.com/sys/), `licenses/x-sys.txt` |

## External tools (not bundled)

* **FFmpeg** is executed as a separate process. Option 4 optionally downloads
  a pinned Windows executable supplied by [imageio-ffmpeg 0.6.0](https://pypi.org/project/imageio-ffmpeg/0.6.0/)
  from PyPI. Both the downloaded archive and extracted executable are verified
  against pinned SHA-256 hashes before installation. FFmpeg source and license
  information are available at [ffmpeg.org](https://ffmpeg.org/legal.html).
  Users may instead install a trusted compatible FFmpeg build.
* **Android SDK Platform-Tools (ADB)** is used only by the optional shutdown
  helper. Obtain it from [Android Developers](https://developer.android.com/tools/releases/platform-tools).
* **Steam Streaming Speakers** is an optional existing Windows audio endpoint
  from Valve. It is not installed or redistributed by Direct 5.1.
* The Android SDK platform and build tools are development dependencies and
  are not bundled.

The speaker-check and silent AC3 data in `pc/` were synthesized locally
from the included generator, using no film, music, or downloaded sound clip.

Names such as Windows, Android, Steam, Dolby Digital, Xiaomi, Sony and
Moonlight are used for identification or compatibility. Direct 5.1 is an
unofficial independent project with no implication of affiliation.
