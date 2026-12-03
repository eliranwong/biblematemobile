#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if [[ -z "${JAVA_HOME:-}" && -d "/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home" ]]; then
  export JAVA_HOME="/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home"
  export PATH="$JAVA_HOME/bin:$PATH"
elif [[ -z "${JAVA_HOME:-}" && -d "/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home" ]]; then
  export JAVA_HOME="/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home"
  export PATH="$JAVA_HOME/bin:$PATH"
fi

if [[ -z "${ANDROID_HOME:-}" && -d "/opt/homebrew/share/android-commandlinetools" ]]; then
  export ANDROID_HOME="/opt/homebrew/share/android-commandlinetools"
  export ANDROID_SDK_ROOT="$ANDROID_HOME"
fi

if [[ -z "${ANDROID_NDK_HOME:-}" && -n "${ANDROID_HOME:-}" && -d "$ANDROID_HOME/ndk" ]]; then
  LATEST_NDK="$(ls -1 "$ANDROID_HOME/ndk" | sort -V | tail -n 1)"
  if [[ -n "$LATEST_NDK" ]]; then
    export ANDROID_NDK_HOME="$ANDROID_HOME/ndk/$LATEST_NDK"
  fi
fi

export PATH="$(go env GOPATH)/bin:$PATH"

cd "$ROOT/go"

if ! command -v gomobile >/dev/null 2>&1; then
  echo "Installing gomobile..."
  go install golang.org/x/mobile/cmd/gomobile@latest
  go install golang.org/x/mobile/cmd/gobind@latest
  gomobile init
fi

TARGET="${1:-all}"

if [[ "$TARGET" == "android" || "$TARGET" == "all" ]]; then
  echo "Building Android AAR (16 KB page-size aligned) -> frontend/android/app/libs/biblemate.aar"
  mkdir -p "$ROOT/frontend/android/app/libs"
  CGO_LDFLAGS="-Wl,-z,max-page-size=16384 ${CGO_LDFLAGS:-}" \
    gomobile bind -target=android -androidapi 26 -o "$ROOT/frontend/android/app/libs/biblemate.aar" ./mobilecore
fi

if [[ "$TARGET" == "ios" || "$TARGET" == "all" ]]; then
  echo "Building iOS XCFramework -> ios_template/Mobilecore.xcframework"
  mkdir -p "$ROOT/ios_template"
  rm -rf "$ROOT/ios_template/Mobilecore.xcframework"
  gomobile bind -target=ios -o "$ROOT/ios_template/Mobilecore.xcframework" ./mobilecore
  if [[ -d "$ROOT/frontend/ios/App" ]]; then
    echo "Syncing Mobilecore.xcframework -> frontend/ios/App/Mobilecore.xcframework"
    rm -rf "$ROOT/frontend/ios/App/Mobilecore.xcframework"
    cp -R "$ROOT/ios_template/Mobilecore.xcframework" "$ROOT/frontend/ios/App/Mobilecore.xcframework"
  fi
fi

echo "Done."
