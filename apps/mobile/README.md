# Flutter foundation

The Dart app source implements splash, onboarding, navigation, light/dark theme,
login and registration preview, dashboard, markets, trading, wallet, profile and
a read-only HTTP health client. No authentication or financial operations exist.

In an environment with the official Flutter SDK and Android tooling:

```sh
cd apps/mobile
flutter create --platforms=android,ios --org com.qbitexchange --project-name qbit_mobile .
flutter pub get
flutter analyze
flutter test
flutter build apk --debug
```

The platform runners and lockfile are not generated in this workspace because
the Flutter SDK download was unavailable. Verify the generated files before
committing them. For Android emulator API access set the debug-only local HTTP
network policy; for a physical device use a reachable development API URL with
`--dart-define=QBIT_API_URL=...`. Never allow insecure HTTP in production.

iOS build validation requires a macOS machine and Xcode.
