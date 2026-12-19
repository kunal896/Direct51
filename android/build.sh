#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")"
BT=${BT:-$ANDROID_HOME/build-tools/35.0.0}
JAR=${JAR:-$ANDROID_HOME/platforms/android-28/android.jar}
mkdir -p build/classes build/dex
java -m jdk.compiler/com.sun.tools.javac.Main -source 8 -target 8 -classpath "$JAR" -d build/classes java/io/direct51/box/*.java
"$BT/d8" --min-api 28 --lib "$JAR" --output build/dex build/classes/io/direct51/box/*.class
"$BT/aapt" package -f -M AndroidManifest.xml -S res -I "$JAR" -F build/app.apk
(cd build/dex && zip -q ../app.apk classes.dex)
"$BT/zipalign" -f 4 build/app.apk build/aligned.apk
"$BT/apksigner" sign --ks "$KEYSTORE" --ks-pass env:KEYPASS --out build/Direct51.apk build/aligned.apk
"$BT/apksigner" verify --verbose build/Direct51.apk
"$BT/aapt" dump badging build/Direct51.apk | head -17
