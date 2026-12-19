Direct 5.1 now streams Dolby Digital 5.1 at **640 kbps**, up from 448 kbps. The sample rate stays at 48 kHz and each frame still carries 32 ms of audio.

**Update both devices together.** Earlier senders and receivers are incompatible with v1.2.

1. Extract `Direct51-v1.2-windows-x64.zip` and replace the Windows sender.
2. Install `Direct51-v1.2.apk` over the existing Android TV receiver.
3. Start the receiver and run **1 — Speaker check** on Windows to verify all six channels.

The live encoder, speaker test and silence frames now use 640 kbps. Automated loopback tests matched all 384 frames against the RAW AC3 and IEC 61937 references. Physical six-channel playback at 640 kbps still needs confirmation.
