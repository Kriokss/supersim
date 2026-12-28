# TelTun (fixed build)

Use your Android phone's mobile data on your Windows PC, over a USB cable or straight over Wi-Fi.

This is a modified build of the open-source TelTun app, with changes to make Wi-Fi mode reliable.

## What is different here

- The phone app moves on to another channel when the first one does not open. Before, it kept retrying the same one.
- The PC app gives the Wi-Fi connection time to finish instead of restarting it every few seconds.
- If the phone's address offer never arrives, the PC sets a temporary address by itself and removes it on disconnect.
- When the phone is reachable over both Wi-Fi and USB tethering, Wi-Fi is used.

## Install

Both files are on the [releases page](https://github.com/Kriokss/teltun-fixed/releases).

| Device | File |
|---|---|
| Windows 10 / 11 | the `.exe`, runs without installing and asks for admin rights |
| Android 8 or newer | the `.apk`, only needed for Wi-Fi mode |

If another build of TelTun is on the phone, uninstall it first.

## Connect over Wi-Fi

1. Turn on Wi-Fi on the phone, open TelTun and tap the big button.
2. Wait for the 8-digit code.
3. On the PC, choose **Wi-Fi**, enter the code and press **Connect**.

Leave USB tethering and the phone's hotspot off. The first connection can take up to a minute.

## Connect over USB

1. Turn on USB debugging in the phone's developer options.
2. Plug in the cable and allow the PC when the phone asks.
3. On the PC, choose **USB** and press **Connect**.

## If something goes wrong

The PC app writes a log to `%LOCALAPPDATA%\TelTun\teltun.log`. The phone app has a **Logs** section on its main screen.

## Build it yourself

| Output | Command | Needs |
|---|---|---|
| Windows app | `./build.ps1` | Go 1.26, Node.js, Wails CLI |
| Android app | `./build-android.ps1` | Go 1.26, gomobile, JDK 17, Android SDK and NDK |

Results are written to `build/bin`. The Windows build clears that folder first, so build the Android app second.

## License

GPL-3.0, see [LICENSE](LICENSE). Changed on 29 December 2026. Built with sing-box, yamux, Wails, fyne systray and Android platform-tools.
