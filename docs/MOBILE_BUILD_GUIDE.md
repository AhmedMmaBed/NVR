# Onz View mobile — build guide

## Requirements
- Flutter 3.50.3 (Dart 3.14.3). Same version as CI.
- Android: Android SDK + JDK 17.
- iOS: macOS with Xcode, CocoaPods, an Apple developer account.

## Every change
```
cd mobile
flutter pub get
flutter analyze
flutter test
```

## Android
Debug APK (what CI builds):
```
flutter build apk --debug --dart-define=ONZ_VERSION=0.1.0
```
CI (`.github/workflows/mobile.yml`) runs analyze + tests, builds the
debug APK and attaches it to a `mobile-v0.1.N` pre-release (never marked
latest, so desktop links are unaffected).

Permissions: `INTERNET`, `ACCESS_NETWORK_STATE`. Cleartext is on for LAN
recorders. ABIs: whatever media_kit ships (arm64-v8a, armeabi-v7a, x86_64).

Release APK / AAB: needs a signing key. Do not commit it. Store it as
repository secrets (keystore base64, store password, key alias, key
password), write `android/key.properties` in CI from them, and switch
`buildTypes.release.signingConfig` in `android/app/build.gradle.kts` from
the debug key to that config. Then `flutter build appbundle`.
R8 is Flutter's default for release; media_kit needs no extra rules at the
time of writing — verify with the first release build.

## iOS (owner, on a Mac)
```
cd mobile/ios && pod install && cd ..
open ios/Runner.xcworkspace   # set Team + bundle id under Signing
flutter build ipa
```
Info.plist already has `NSLocalNetworkUsageDescription`, an ATS exception
for recorders (HTTP), Arabic/English localizations and landscape for the
full-screen view. TestFlight: upload the `.ipa` with Xcode Organizer or
Transporter. **The iOS build has never been compiled**: this environment
has no macOS.

## Verification status
- Unit, simulated-NVR and widget tests: pass locally and in CI.
- Android APK: built by CI only.
- Not yet run on a physical phone or against a real NVR.
