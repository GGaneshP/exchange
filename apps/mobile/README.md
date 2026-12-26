# Flutter foundation

The Dart app source implements splash, onboarding, navigation, light/dark theme,
login and registration preview, dashboard, markets, trading, wallet, profile and
a read-only HTTP health client. No authentication or financial operations exist.

In an environment with the official Flutter SDK and Android tooling:

```sh
cd apps/mobile
flutter pub get
flutter analyze
flutter test
flutter build apk --debug
```

Android and iOS runners and pubspec.lock were generated with Flutter 3.50.4.
The Android debug network policy permits HTTP for the emulator host 10.0.2.2
only. Use --dart-define=QBIT_API_URL=... with HTTPS for physical devices.
iOS build validation requires a macOS machine and Xcode.
