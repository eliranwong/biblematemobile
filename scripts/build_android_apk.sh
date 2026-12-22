#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

export JAVA_HOME="${JAVA_HOME:-/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home}"
export ANDROID_HOME="${ANDROID_HOME:-/opt/homebrew/share/android-commandlinetools}"
export ANDROID_SDK_ROOT="$ANDROID_HOME"
export PATH="$JAVA_HOME/bin:$ANDROID_HOME/platform-tools:$PATH"

"$ROOT/scripts/build_go_mobile.sh" android
cd "$ROOT/frontend"
npm run cap:sync
cd android
./gradlew assembleDebug -Porg.gradle.java.installations.auto-detect=false -Porg.gradle.java.installations.paths="$JAVA_HOME" -Porg.gradle.java.installations.fromEnv=JAVA_HOME

APK="$ROOT/frontend/android/app/build/outputs/apk/debug/app-debug.apk"
echo ""
echo "APK built: $APK"
echo "Install to connected device with: adb install -r \"$APK\""
