# Build from source

## Windows sender and shutdown helper

Install Go 1.24.4 or a compatible newer Go version from [go.dev](https://go.dev/dl/).
From the source root in Bash (Windows Git Bash, Linux or macOS):

```sh
bash scripts/build-windows.sh
```

This verifies Go modules and cross-compiles both x64 Windows executables
into `dist/`. Alternatively, in PowerShell on Windows x64:

```powershell
cd pc
go mod verify
go build -trimpath -buildvcs=false -o ../Direct51.exe .
go build -trimpath -buildvcs=false -o ../MiBox-Shutdown.exe ./shutdown
```

The AC3 fixtures are embedded by Go and already included in source. To
regenerate them using Python 3 and FFmpeg (AC3 encoder required), use
`python3 scripts/generate_test_audio.py` from the source root.
Regeneration with a different FFmpeg version may change the encoded bytes.

## Android APK

The receiver is a plain Java Android app without Gradle dependencies.
Use JDK 21, Android SDK Platform 28, Android Build Tools 35.0.0,
Bash and ZIP. Install the Android tools from the official
[Android SDK](https://developer.android.com/studio) and set `ANDROID_HOME`.
You can override build tools and android.jar paths using `BT` and `JAR`.

Use your own Android signing keystore or, for the original project owner,
the existing private signing key. For a new local signing key:

```sh
keytool -genkeypair -keystore "$HOME/direct51-release.p12" \
  -storetype PKCS12 -alias direct51 -keyalg RSA -keysize 2048 -validity 10000
```

Then build (adapt paths to your SDK and keystore):

```sh
export ANDROID_HOME="$HOME/Android/Sdk"
export KEYSTORE="$HOME/direct51-release.p12"
read -rsp 'Keystore password: ' KEYPASS; echo
export KEYPASS
bash android/build.sh
unset KEYPASS
```

The signed output is `android/build/Direct51.apk`, verified by apksigner.
Keep the keystore and password outside the repository and backed up privately.
An APK signed with a new key cannot update the original signed installation;
you would need to uninstall it first, losing the receiver's pairing key.
Do not redistribute the original project's private signing backup.

## Tests

On Linux with Go, JDK 21 and FFmpeg available:

```sh
bash tests/check.sh
(cd pc && go vet ./...)
(cd pc && GOOS=windows GOARCH=amd64 go vet ./...)
(cd pc && GOOS=windows GOARCH=amd64 go test -c -o /tmp/direct51-windows-tests.exe .)
```

The cross-compiled Windows test executable must be run on Windows to test
Windows-specific APIs. The integration suite uses a local Java transport
peer; it does not emulate the complete Android audio driver, physical
optical route or Windows WASAPI capture. See TESTS.md for verification scope.

The optional FFmpeg installer downloads a pinned package at user request;
it is not bundled in release archives. ADB and any virtual audio driver
must also be supplied independently.
