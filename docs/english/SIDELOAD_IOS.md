# Sideloading BibleMate AI on iOS / iPadOS

Step-by-step instructions to build, sideload, and troubleshoot **BibleMate AI** on an iPhone or iPad from macOS using Xcode.

---

## 1. Prerequisites (One-Time Setup)

1. **Xcode** (installed from the Mac App Store) — open it once after installing to accept the license and install iOS platform components.
2. **CocoaPods**:
   ```bash
   brew install cocoapods
   ```
3. **Go Mobile (`gomobile` + `gobind`)**:
   ```bash
   go install golang.org/x/mobile/cmd/gomobile@latest
   go install golang.org/x/mobile/cmd/gobind@latest
   export PATH="$(go env GOPATH)/bin:$PATH"
   gomobile init
   ```
4. **Apple ID** signed into **Xcode → Settings (`⌘,`) → Accounts**.

---

## 2. Build the Go Core & Sync Capacitor iOS

From `/Users/admin/dev/biblematemobile`:

1. **Build `Mobilecore.xcframework`**:
   ```bash
   ./scripts/build_go_mobile.sh ios
   ```
   *(Outputs `ios_template/Mobilecore.xcframework` — ensure it is linked in Xcode under the `App` target's **Frameworks, Libraries, and Embedded Content**.)*
2. **Build the Vue 3 + Quasar UI and sync to iOS**:
   ```bash
   cd frontend
   npm run cap:sync
   ```
3. **Open the Xcode workspace** *(always open `.xcworkspace`, not `.xcodeproj`)*:
   ```bash
   npx cap open ios
   ```

---

## 3. Configure Xcode & Sideload to Your iPhone / iPad

1. Connect your iPhone or iPad via USB and tap **Trust This Computer** on the device.
2. On the iOS/iPadOS device, enable **Developer Mode** (if prompted): **Settings → Privacy & Security → Developer Mode → On** (requires reboot).
3. In Xcode:
   - Select **`App`** in the left navigator → **TARGETS → App**.
   - **Signing & Capabilities → Team**: select your Apple ID / Team.
   - **Bundle Identifier**: keep `ai.biblemate.mobile` (or use a unique identifier if needed for a Personal Team).
   - **Background Modes** (under Signing & Capabilities): keep **only `Audio, AirPlay, and Picture in Picture`** checked (for Bible Audio & Bible Podcast background playback). Leave all other checkboxes unchecked.
4. Select your iPhone/iPad from the top device dropdown and press **Run (`▶`)**.

*(Note: The Xcode project/target is named `App` by Capacitor convention, while the Home Screen name shown on your device is **`BibleMate AI`** via `CFBundleDisplayName` in `ios/App/App/Info.plist`.)*

---

## 4. Trust the Developer Certificate on Your Device

On first install with a development/Personal Team certificate, tapping the app shows **"Untrusted Developer"**:

1. On your iPhone/iPad, open **Settings → General → VPN & Device Management**.
2. Under **Developer App**, tap your Apple ID (`Apple Development: ...`).
3. Tap **Trust "..."** and confirm **Trust** *(requires internet connection for one-time Apple verification)*.
4. Return to the Home Screen and open **BibleMate AI**.

---

## 5. Adding BibleMate Data & Custom Files on iOS / iPadOS

iOS apps are sandboxed and read from their own `Documents/biblemate` container, which is exposed to the **Files** app (`UIFileSharingEnabled` + `LSSupportsOpeningDocumentsInPlace`):
1. Open the **Files** app on your iPhone/iPad (or **Finder → iPad/iPhone → Files** when plugged into your Mac).
2. Browse to **On My iPad / On My iPhone → BibleMate AI → `biblemate/`**.
3. Drop your files into the corresponding subfolders:
   - `biblemate/data/` *(main Bibles, commentaries, lexicons, audio, etc.)*
   - `biblemate/data_custom/` *(custom `.bible`, `.clause`, `.book`, `tagged_translations.sqlite`, etc.)*
   - `biblemate/notes/` *(Markdown notes)*
4. Restart the app (or tap **Rescan** in Settings) to load the newly added files, or let the built-in **Library Setup** download the default libraries on first launch.

---

## 6. Troubleshooting

| Issue | Cause | Fix |
|---|---|---|
| **Blank / all-dark screen on launch** (`⚡️ Error: The file "public" couldn't be opened.`) | Capacitor's default `Router` calls `URL(fileURLWithPath: "")`, which can resolve to the `.app` bundle on iPadOS/iOS and return `.../public` instead of `.../public/index.html`. | Ensure `frontend/ios/App/App/BibleMateViewController.swift` overrides `router()` with `BibleMateRouter` (already included in this repo and `ios_template/`). |
| **`Your development team has reached the maximum number of registered iPad/iPhone devices`** | Free Apple IDs (Personal Teams) have a small device cap and Apple doesn't let free accounts delete old devices. | Add a different Apple ID in **Xcode → Settings → Accounts**, use an **iPad / iPhone Simulator** in Xcode (no device limit), or use a paid Apple Developer account. |
| **`Untrusted Developer` popup when tapping app** | Sideloaded development certificate not trusted on device yet. | Trust the certificate in **Settings → General → VPN & Device Management → Developer App**. |
| **CocoaPods / `npx cap sync ios` fails** | `pod` not installed or `.xcodeproj` opened instead of `.xcworkspace`. | Run `brew install cocoapods`, then `cd frontend && npm run cap:sync`, and always open `frontend/ios/App/App.xcworkspace`. |
| **Inspecting live iOS device logs from Mac** | Debugging startup or WebView errors. | Run `xcrun devicectl list devices`, then `xcrun devicectl device process launch --terminate-existing --console --device <DEVICE_UUID> ai.biblemate.mobile`. |
