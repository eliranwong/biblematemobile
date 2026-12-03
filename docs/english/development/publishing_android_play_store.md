# Publishing Android App to Google Play Store

This guide walks through every step to prepare, sign, build, and publish **BibleMate AI** (`ai.biblemate.mobile`) to the **Google Play Store**.

> **Prerequisites:** Complete the Android build setup in [Building, Dependencies & Testing](building_and_testing.md) first so you can build `biblemate.aar`, the Vue/Quasar frontend, and the Android Gradle project.

---

## 1. Create a Google Play Developer Account

1. Go to the [Google Play Console](https://play.google.com/console) and sign in with the Google account that will own the app.
2. Complete registration and pay the one-time **\$25 USD** developer registration fee.
3. Complete identity verification (and organization/D-U-N-S verification if publishing as an organization).

---

## 2. Create an Upload Keystore (One-Time Setup)

Google Play uses **Play App Signing**, where Google manages the final distribution key and you sign your `.aab` uploads with an **upload key**.

Generate a release upload keystore (keep this file **outside** the git repository, or ensure `*.jks` / `*.keystore` are ignored in `frontend/android/.gitignore`):

```bash
mkdir -p ~/.android-keystores
keytool -genkeypair -v \
  -keystore ~/.android-keystores/biblemate-upload.jks \
  -alias biblemate-upload \
  -keyalg RSA \
  -keysize 2048 \
  -validity 10000
```

Back up `~/.android-keystores/biblemate-upload.jks` and its passwords in a secure password manager. If you lose it, you will have to request an upload key reset through Google Play Console support.

---

## 3. Configure Release Signing in Gradle

Create `frontend/android/keystore.properties` (do **not** commit this file to git):

```properties
storeFile=/Users/<your-user>/.android-keystores/biblemate-upload.jks
storePassword=YOUR_KEYSTORE_PASSWORD
keyAlias=biblemate-upload
keyPassword=YOUR_KEY_PASSWORD
```

Add `keystore.properties` and `*.jks` / `*.keystore` to `frontend/android/.gitignore`:

```gitignore
keystore.properties
*.jks
*.keystore
```

In `frontend/android/app/build.gradle`, load `keystore.properties` and wire `signingConfigs.release` into `buildTypes.release`:

```groovy
def keystorePropertiesFile = rootProject.file("keystore.properties")
def keystoreProperties = new Properties()
if (keystorePropertiesFile.exists()) {
    keystoreProperties.load(new FileInputStream(keystorePropertiesFile))
}

android {
    ...
    signingConfigs {
        release {
            if (keystorePropertiesFile.exists()) {
                storeFile file(keystoreProperties['storeFile'])
                storePassword keystoreProperties['storePassword']
                keyAlias keystoreProperties['keyAlias']
                keyPassword keystoreProperties['keyPassword']
            }
        }
    }
    buildTypes {
        release {
            signingConfig signingConfigs.release
            minifyEnabled false
            proguardFiles getDefaultProguardFile('proguard-android.txt'), 'proguard-rules.pro'
        }
    }
}
```

---

## 4. Bump App Version & Verify Manifest/Config

Before every Play Store upload:

1. **Increment `versionCode` and update `versionName`** in `frontend/android/app/build.gradle`:
   ```groovy
   defaultConfig {
       applicationId "ai.biblemate.mobile"
       minSdkVersion rootProject.ext.minSdkVersion
       targetSdkVersion rootProject.ext.targetSdkVersion
       versionCode 1        // Must be strictly higher than the previous Play Store upload
       versionName "1.0"    // User-visible version string
   }
   ```
2. **Verify SDK targets** in `frontend/android/variables.gradle` (`minSdkVersion = 26`, `compileSdkVersion = 36`, `targetSdkVersion = 36`) meet Google Play's current target API level requirements.
3. **Review restricted permissions** in `frontend/android/app/src/main/AndroidManifest.xml`:
   - `MANAGE_EXTERNAL_STORAGE` is currently declared in `AndroidManifest.xml`. Google Play restricts this permission and will reject the app unless you either remove it (recommended if using app-scoped storage via `@capacitor/filesystem`) or submit a valid **All Files Access** declaration in Play Console.
   - Note that `frontend/capacitor.config.ts` sets `androidScheme: 'http'` and `cleartext: true`. If Play Console or security checks flag cleartext traffic, verify whether your release can switch to `https` or document the local-only usage.

---

## 5. Build the Signed Android App Bundle (`.aab`)

Google Play requires **Android App Bundles (`.aab`)** rather than APKs for new apps.

### Step 5.1: Build the 16 KB-aligned Go core AAR
Google Play requires 16 KB ELF page-size alignment for native libraries on Android 15+ devices. The build script already includes `-Wl,-z,max-page-size=16384`:

```bash
./scripts/build_go_mobile.sh android
```

This outputs `frontend/android/app/libs/biblemate.aar`.

### Step 5.2: Build the frontend and sync Capacitor
```bash
cd frontend
npm install
npm run build
npx cap sync android
```

### Step 5.3: Build the release `.aab`
```bash
cd frontend/android
./gradlew bundleRelease
```

The signed bundle is generated at:
```text
frontend/android/app/build/outputs/bundle/release/app-release.aab
```

### Step 5.4: (Optional) Verify the `.aab` locally
You can inspect or test-install the `.aab` on a connected device using `bundletool` (`brew install bundletool`):

```bash
bundletool build-apks \
  --bundle=frontend/android/app/build/outputs/bundle/release/app-release.aab \
  --output=app-release.apks \
  --ks="$HOME/.android-keystores/biblemate-upload.jks" \
  --ks-key-alias=biblemate-upload

bundletool install-apks --apks=app-release.apks
```

---

## 6. Set Up the App in Google Play Console

1. Open [Google Play Console](https://play.google.com/console) → **All apps** → **Create app**.
2. Fill in:
   - **App name:** `BibleMate AI`
   - **Default language**
   - **App or game:** App
   - **Free or paid:** Free (or Paid)
   - Accept the Developer Program Policies and US export laws.
3. Under **Set up your app** (Dashboard / Policy checklists), complete every required section:
   - **Privacy policy:** URL to your hosted privacy policy.
   - **App access:** Specify if any features require login/API keys (provide test credentials or instructions if needed).
   - **Ads:** Declare whether the app contains ads.
   - **Content rating:** Complete the IARC questionnaire.
   - **Target audience:** Select age groups.
   - **News apps / COVID-19 / Financial features / Health:** Declare as applicable (typically "No").
   - **Data safety:** Declare what user data is collected/shared (e.g., local Bible notes vs. optional AI API requests) and whether data is encrypted in transit.
   - **Government apps:** Declare "No".

---

## 7. Prepare the Store Listing

Go to **Grow users** → **Store presence** → **Main store listing** and provide:

- **App name:** `BibleMate AI` (up to 30 characters)
- **Short description** (up to 80 characters)
- **Full description** (up to 4,000 characters)
- **App icon:** `512 × 512` px PNG (32-bit, no alpha)
- **Feature graphic:** `1024 × 500` px PNG or JPEG
- **Phone screenshots:** At least 2 screenshots (16:9 or 9:16, min 320 px, max 3840 px)
- **Tablet screenshots** (7-inch and 10-inch, recommended)
- **App category** (e.g., *Books & Reference*) and **Contact details** (support email, optional website)

---

## 8. Test via Internal / Closed Testing Track (Recommended)

Before releasing to Production (and **mandatory** for new personal developer accounts, which require closed testing with opted-in testers before production access is unlocked):

1. In Play Console, go to **Testing** → **Internal testing** (or **Closed testing**).
2. Click **Create new release**.
3. If prompted to enable **Play App Signing**, accept the default (Google manages the app signing key).
4. Upload `frontend/android/app/build/outputs/bundle/release/app-release.aab`.
5. Enter **Release name** (e.g., `1.0 (1)`) and **Release notes**.
6. Add testers by email list and share the opt-in link.
7. Click **Next** → **Save** → **Start rollout to Internal/Closed testing**.

---

## 9. Roll Out to Production

1. Once testing is verified and all policy/store-listing items show green checkmarks, go to **Release** → **Production**.
2. Click **Create new release** (or **Promote release** from your testing track so the exact tested `.aab` is used).
3. Select **Countries / regions** under **Production** → **Countries/regions**.
4. Review any warnings or errors (e.g., missing declarations or restricted permissions).
5. Click **Next** → **Start rollout to Production** (consider a staged rollout such as `10%` or `20%` first, then increase to `100%`).
6. Wait for Google Play review (typically a few hours to several days for a first release).

---

## 10. Subsequent Updates Checklist

For each new release:
1. Update `versionCode` (strictly `+1` or higher) and `versionName` in `frontend/android/app/build.gradle`.
2. Rebuild Go core (`./scripts/build_go_mobile.sh android`), frontend (`npm run build && npx cap sync android`), and `.aab` (`./gradlew bundleRelease`).
3. Upload the new `app-release.aab` to **Testing** or **Production** in Google Play Console and roll out.
