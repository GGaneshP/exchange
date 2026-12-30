#!/usr/bin/env bash
# Only use the disposable AVD created in this job.
set -euo pipefail
cd apps/mobile
export PATH="$ANDROID_HOME/platform-tools:$ANDROID_HOME/emulator:$ANDROID_HOME/cmdline-tools/latest/bin:$PATH"
test "${GITHUB_ACTIONS:-}" = true
df -h /home
sudo apt-get update -qq
sudo apt-get install -y -qq libpulse0 libxkbcommon-x11-0 libxcb-cursor0 libnss3 libglu1-mesa libasound2t64
adb start-server
image='system-images;android-35;default;x86_64'
sdkmanager --install 'emulator' "$image" > "$RUNNER_TEMP/sdk.log"
export ANDROID_AVD_HOME="$RUNNER_TEMP/avd"
mkdir -p "$ANDROID_AVD_HOME"
avd="$ANDROID_AVD_HOME/qbit_ci.avd"
avdmanager create avd --force --name qbit_ci --package "$image" --path "$avd" --device pixel_6
test -f "$avd/config.ini"
# Different versions of the CLI and emulator can use different AVD roots.
printf 'avd.ini.encoding=UTF-8\npath=%s\ntarget=android-35\n' "$avd" > "$ANDROID_AVD_HOME/qbit_ci.ini"
sudo chown "$(id -un)" /dev/kvm
emulator -accel-check
emulator -list-avds | grep -Fx qbit_ci
emulator -avd qbit_ci -port 5554 -no-window -no-audio -no-snapshot -gpu swiftshader_indirect -no-boot-anim -no-metrics -camera-back none -partition-size 2048 > "$RUNNER_TEMP/emulator.log" 2>&1 &
pid=$!
trap 'tail -35 "$RUNNER_TEMP/emulator.log"; kill "$pid" 2>/dev/null || true' EXIT
export ANDROID_SERIAL=emulator-5554
flutter build apk --debug --target tool/device_check.dart --target-platform android-x64
kill -0 "$pid"
adb devices
timeout 150 adb wait-for-device
timeout 180 bash -c 'until adb shell getprop sys.boot_completed | grep -q 1; do sleep 3; done'
adb shell input keyevent 82
pkg=com.qbitexchange.qbit_mobile
wait_for(){
  for i in {1..40}; do
    if adb logcat -d -s flutter:I | grep -F "QBIT_CHECK $1" >/dev/null; then
      echo "PASS $1"
      return
    fi
    sleep 2
  done
  adb logcat -d -s flutter:E AndroidRuntime:E | tail -40
  return 1
}
adb install build/app/outputs/flutter-apk/app-debug.apk
adb shell am start -W -n "$pkg/.MainActivity"
wait_for saved
adb shell am force-stop "$pkg"
adb shell am start -W -a android.intent.action.VIEW -d 'https://accounts.example.invalid/auth/callback?code=fixture' -p "$pkg"
wait_for restored
adb shell 'am start -W -a android.intent.action.VIEW -d "https://accounts.example.invalid/verify-email#token_hash=fixture&type=signup" -p com.qbitexchange.qbit_mobile'
wait_for warm
adb uninstall "$pkg"
