<p align="center"><img src="build/appicon-256.png" width="96" alt="SuperSIM icon"></p>

<h1 align="center">SuperSIM</h1>

<h3 align="center">“Unlock your unlimited data plan to its full potential”</h3>

Use your Android phone's mobile data on your Windows PC, over a USB cable or straight over Wi-Fi.

Both apps have a light and a dark theme, in English and Turkish.

## How Wi-Fi mode stays reliable

- The phone app moves on to another channel when the first one does not open.
- The PC app gives the Wi-Fi connection time to finish instead of restarting it every few seconds.
- If the phone's address offer never arrives, the PC sets a temporary address by itself and removes it on disconnect.
- When the phone is reachable over both Wi-Fi and USB tethering, Wi-Fi is used.

## Install

Both files are on the [releases page](https://github.com/Kriokss/SuperSIM/releases).

| Device | File |
|---|---|
| Windows 10 / 11 | the `.exe`, runs without installing and asks for admin rights |
| Android 8 or newer | the `.apk`, only needed for Wi-Fi mode |

Use the same version of both apps. SuperSIM does not connect to TelTun, the app it was made from.

## Connect over Wi-Fi

1. Turn on Wi-Fi on the phone, open SuperSIM and tap the big button.
2. Wait for the 8-digit code.
3. On the PC, choose **Wi-Fi**, enter the code and press **Connect**.

Leave USB tethering and the phone's hotspot off. The first connection can take up to a minute.

## Connect over USB

1. Turn on USB debugging in the phone's developer options.
2. Plug in the cable and allow the PC when the phone asks.
3. On the PC, choose **USB** and press **Connect**.

## If something goes wrong

The PC app writes a log to `%LOCALAPPDATA%\SuperSIM\supersim.log`. The phone app has a **Logs** section on its main screen.

## Build it yourself

| Output | Command | Needs |
|---|---|---|
| Windows app | `./build.ps1` | Go 1.26, Node.js, Wails CLI |
| Android app | `./build-android.ps1` | Go 1.26, gomobile, JDK 17, Android SDK and NDK |

Results are written to `build/bin`. The Windows build clears that folder first, so build the Android app second.

## License

GPL-3.0, see [LICENSE](LICENSE). SuperSIM is a modified version of the open-source app TelTun, changed on 29 December 2026. Built with sing-box, yamux, Wails, fyne systray, Android platform-tools and Material Icons (Apache-2.0).
