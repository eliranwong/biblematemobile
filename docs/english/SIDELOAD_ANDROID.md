# Sideloading BibleMate AI on Android

Step-by-step instructions to build, install, and troubleshoot **BibleMate AI** on an Android phone or tablet (including Android 16 / 16 KB page-size devices like Pixel 10 Pro) from macOS.

---

## 1. Prerequisites (One-Time Setup)

1. **Go & Node.js**: Ensure `go` (1.23+) and `node` / `npm` are installed.
2. **Java 21** (required by Capacitor 7 & Android Gradle):
   ```bash
   brew install openjdk@21
   ```
3. **Android Command-Line Tools (SDK, NDK, `adb`)** *(or install Android Studio)*:
   ```bash
   brew install --cask android-commandlinetools
   ```
4. **Install Android SDK 36, Build-Tools, Platform-Tools, and NDK**:
   ```bash
   export JAVA_HOME=/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home
   export ANDROID_HOME=/opt/homebrew/share/android-commandlinetools
   export PATH="$JAVA_HOME/bin:$ANDROID_HOME/platform-tools:$PATH"

   yes | sdkmanager --sdk_root="$ANDROID_HOME" --licenses
   sdkmanager --sdk_root="$ANDROID_HOME" \
     "platform-tools" \
     "platforms;android-36" \
     "build-tools;36.0.0" \
     "ndk;27.3.13750724"
   ```
5. **Go Mobile (`gomobile` + `gobind`)**:
   ```bash
   go install golang.org/x/mobile/cmd/gomobile@latest
   go install golang.org/x/mobile/cmd/gobind@latest
   export PATH="$(go env GOPATH)/bin:$PATH"
   gomobile init
   ```

---

## 2. Prepare Your Android Device

1. On your Android device, open **Settings → About phone** and tap **Build number** 7 times to enable **Developer options**.
2. Open **Settings → System → Developer options** and enable **USB debugging**.
3. Connect the device via USB and accept the **"Allow USB debugging?"** prompt on the phone.
4. Verify it is detected:
   ```bash
   /opt/homebrew/share/android-commandlinetools/platform-tools/adb devices -l
   ```
   You should see your device listed as `device` (not `unauthorized`).

---

## 3. Build & Sideload the APK

From the repository root (`/Users/admin/dev/biblematemobile`):

```bash
./scripts/build_android_apk.sh
```

This script:
1. Builds `frontend/android/app/libs/biblemate.aar` (16 KB page-size aligned via `-Wl,-z,max-page-size=16384`).
2. Builds the Vue 3 + Quasar frontend (`npm run build`) and syncs Capacitor (`npx cap sync`).
3. Compiles `frontend/android/app/build/outputs/apk/debug/app-debug.apk` with Gradle.

Install onto your connected device:
```bash
ADB=/opt/homebrew/share/android-commandlinetools/platform-tools/adb
$ADB install -r frontend/android/app/build/outputs/apk/debug/app-debug.apk
```

### Adding BibleMate Data & Custom Files via File Manager (`Documents/biblemate`)

When `MANAGE_EXTERNAL_STORAGE` is granted, BibleMate AI reads directly from `/storage/emulated/0/Documents/biblemate`:
1. Grant all-files access once via `adb` (or on the phone under **Settings → Apps → BibleMate AI → Permissions / All files access**):
   ```bash
   $ADB shell appops set ai.biblemate.mobile MANAGE_EXTERNAL_STORAGE allow
   ```
2. Using your Android **Files** app (or USB File Transfer from your computer), copy files into:
   - `Documents/biblemate/data/` *(main Bibles, commentaries, lexicons, audio, etc.)*
   - `Documents/biblemate/data_custom/` *(custom `.bible`, `.clause`, `.book`, `tagged_translations.sqlite`, etc.)*
   - `Documents/biblemate/notes/` *(Markdown notes)*
3. Restart the app (or tap **Rescan** in Settings) to load the newly added files.

### Launch or Reload the App

- **From your phone**: Swipe the app away from Recents, then tap **BibleMate AI**.
- **From terminal**:
  ```bash
  $ADB shell am force-stop ai.biblemate.mobile
  $ADB shell am start -n ai.biblemate.mobile/.MainActivity
  ```

---

## 4. Troubleshooting

| Issue | Cause | Fix |
|---|---|---|
| **Android 16 warning on launch** (*"does not support Android 16 / 16 KB page sizes"*) | Native `.so` (`libgojni.so`) not 16 KB aligned or `targetSdk < 36`. | Ensure `scripts/build_go_mobile.sh` passes `CGO_LDFLAGS="-Wl,-z,max-page-size=16384"` and `frontend/android/variables.gradle` has `compileSdkVersion = 36` and `targetSdkVersion = 36`. |
| **Gradle error: `Cannot find a Java installation ... languageVersion=21`** | Capacitor 7 requires Java 21. | Install `openjdk@21` and export `JAVA_HOME=/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home`. |
| **Manifest merger error: `minSdkVersion 23 cannot be smaller than 26`** | `biblemate.aar` is built with `-androidapi 26`. | Keep `minSdkVersion = 26` in `frontend/android/variables.gradle`. |
| **`adb devices` shows `unauthorized` or empty** | USB debugging prompt not accepted or cable is charge-only. | Unlock phone, accept RSA fingerprint prompt, or switch USB mode to **File Transfer**. |
| **App doesn't see `Documents/biblemate` data** | Scoped Storage blocks `/storage/emulated/0/Documents/biblemate` without `MANAGE_EXTERNAL_STORAGE`. | Run `adb shell appops set ai.biblemate.mobile MANAGE_EXTERNAL_STORAGE allow` or enable **Allow access to manage all files** in Android App Info. |
| **Inspecting live app/WebView logs** | Debugging startup or JS/Go issues. | Run `adb logcat -s Capacitor:V BibleMateCore:V AndroidRuntime:E chromium:V`. |
