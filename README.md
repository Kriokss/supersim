<p align="center"><img src="build/appicon-256.png" width="96" alt="SuperSIM icon"></p>

<h1 align="center">SuperSIM</h1>

<h3 align="center">“Unlock your unlimited data plan to its full potential”</h3>

<p align="center">Use your Android phone's mobile data on your Windows or Linux (beta) PC, over a USB cable or straight over Wi-Fi.</p>

<p align="center">
  <img src="docs/home.png" width="32%" alt="Home page while connected, with download and upload speed">
  <img src="docs/hotspot.png" width="32%" alt="Hotspot page">
  <img src="docs/settings.png" width="32%" alt="Settings page">
</p>

## How Wi-Fi mode stays reliable

- The phone app moves on to another channel when the first one does not open.
- The PC app gives the Wi-Fi connection time to finish instead of restarting it every few seconds.
- If the phone's address offer never arrives, the PC sets a temporary address by itself and removes it on disconnect.
- When the phone is reachable over both Wi-Fi and USB tethering, Wi-Fi is used.

## Install

All files are on the [releases page](https://github.com/Kriokss/SuperSIM/releases).

| Device | File |
|---|---|
| Windows 10 / 11 | the `.exe`, runs without installing and asks for admin rights |
| Arch Linux (beta) | the `.pkg.tar.zst`, see [below](#install-on-arch-linux-beta) |
| Android 8 or newer | the `.apk`, only needed for Wi-Fi mode |

The PC app updates itself: About, then **Check for updates**. The phone app is still at 1.4.0 and works with every PC version from 1.4.0 on. SuperSIM does not connect to TelTun, the app it was made from.

## Install on Arch Linux (beta)

Download the package and install it:

```bash
curl -LO https://github.com/Kriokss/supersim/releases/download/v1.5.0/supersim-1.5.0-1-x86_64.pkg.tar.zst
```
```bash
sudo pacman -U supersim-1.5.0-1-x86_64.pkg.tar.zst
```

Start SuperSIM from the app menu. Remove it with `sudo pacman -R supersim`.

Or build the package yourself, which takes a few minutes the first time:

```bash
sudo pacman -S --needed base-devel git
```
```bash
git clone https://github.com/Kriokss/supersim.git
```
```bash
cd supersim/packaging/arch && makepkg -sic
```

`makepkg` fetches everything else it needs, builds the last commit of the checkout, runs the tests and installs the `supersim` package.

| | On Linux |
|---|---|
| Admin rights | The app runs as you. Only a small helper that makes the virtual network card runs as root. The package lets the user who sits at the PC start it without a password, as NetworkManager does for VPNs. To be asked each time, change `allow_active` to `auth_admin` in `/usr/share/polkit-1/actions/app.supersim.policy`. |
| Wi-Fi mode and hotspot | Both use NetworkManager. In Wi-Fi mode the hotspot runs on a second, virtual card named `supersim-ap`, on the channel the phone uses. Not every Wi-Fi card can do that; the Hotspot page says so if yours cannot. |
| Start at sign-in | An autostart entry, or on Sway, Hyprland, i3 and the like a systemd user service. |
| Minimize button | Sway has no minimized windows, so there it hides the window to the tray. |
| Settings | `~/.config/SuperSIM/settings.json`, the same format as `%APPDATA%\SuperSIM\settings.json` on Windows. You can copy the file over. |

What was checked, and how, is in [docs/linux.md](docs/linux.md).

### Hotspot and ufw

Nothing to do: while the hotspot is on, SuperSIM lets its devices get an address, look up names and go online, and closes that again when the hotspot ends. Your saved ufw rules stay as they are.

If the Hotspot page still says that ufw is on, allow it by hand. Replace `wlan0` with the name of your Wi-Fi card (`nmcli device` shows it), or with `supersim-ap` in Wi-Fi mode:

```bash
sudo ufw allow in on wlan0
```
```bash
sudo ufw route allow in on wlan0
```

The first rule opens this PC to everyone on that Wi-Fi card, also when you use it to join other networks. Undo them with `sudo ufw delete allow in on wlan0` and `sudo ufw route delete allow in on wlan0`.

## Connect over Wi-Fi

1. Turn on Wi-Fi on the phone, open SuperSIM and tap the big button.
2. Wait for the 8-digit code.
3. On the PC, choose **Wi-Fi**, enter the code and press **Connect**.

Leave USB tethering and the phone's hotspot off. The first connection can take up to a minute.

## Connect over USB

1. Turn on USB debugging in the phone's developer options.
2. Plug in the cable and allow the PC when the phone asks.
3. On the PC, choose **USB** and press **Connect**.

## How it works

SuperSIM is a layer 3 tunnel on the PC that ends in a userspace SOCKS5 server on the phone. Everything in between travels through a single multiplexed TCP connection.

### 1. Capture

The PC app starts an embedded sing-box instance, which creates a virtual TUN adapter (`172.19.0.1/30`, MTU 9000). With `auto_route` and `strict_route` it becomes the default route, so IP traffic from every program enters the tunnel without per-app proxy settings.

- DNS queries are detected by protocol sniffing, hijacked, and resolved over TCP through the tunnel, IPv4 only.
- QUIC (UDP 443) can be rejected on purpose. Browsers then fall back to TCP, which avoids running one congestion-controlled protocol inside another.
- In Wi-Fi mode the phone's own address gets a `/32` route exclusion. Without it, the tunnel would try to carry itself.

### 2. Encapsulation

Each captured flow becomes a SOCKS5 session, and each session becomes one yamux stream inside the shared link. Datagrams are framed with UDP-over-TCP v2, so games and calls use the same path.

| Parameter | Value |
|---|---|
| Stream window | 16 MiB |
| Accept backlog | 1024 streams |
| Keepalive interval | 10 s |
| Stream open timeout | 15 s |

The large window keeps the link full despite its round-trip time. A single connection is used because many parallel adb streams stall over USB.

### 3. Transport

| | USB | Wi-Fi |
|---|---|---|
| Carrier | `adb forward` to a loopback socket | Wi-Fi Direct group owned by the phone, 5 GHz preferred |
| Phone endpoint | `127.0.0.1:1081` | TCP `47101` |
| Discovery | adb device list | UDP broadcast on `47102` |
| Authentication | adb key pairing | 8-digit code, compared in constant time |

In Wi-Fi mode the code is also the network's passphrase. Ten wrong attempts lock the server until sharing is restarted.

### 4. Egress

The phone unpacks every stream and opens a new TCP or UDP socket to the real destination from its own network stack. Packets are not routed or NATed from the PC: the PC's connection ends in the tunnel, and the phone starts its own. Half-closed connections are dropped after 60 seconds of silence, so they do not hold sockets or carrier NAT entries.

Replies take the same path back: socket, yamux stream, SOCKS5 session, TUN adapter, program.

## If something goes wrong

The PC app writes a log to `%LOCALAPPDATA%\SuperSIM\supersim.log`, on Linux to `~/.cache/SuperSIM/supersim.log`. The phone app has a **Logs** section on its main screen.

## Build it yourself

| Output | Command | Needs |
|---|---|---|
| Windows app | `./build.ps1` | Go 1.26, Node.js, Wails CLI |
| Linux app | `./build.sh` | Go 1.26, Node.js, GTK 3, WebKitGTK 4.1 |
| Arch package | `makepkg` in `packaging/arch` | `base-devel` and `git`; `makepkg -s` installs the rest |
| Android app | `./build-android.ps1` | Go 1.26, gomobile, JDK 17, Android SDK and NDK |

Results are written to `build/bin`. The Windows build clears that folder first, so build the Android app second.

## License

GPL-3.0, see [LICENSE](LICENSE). SuperSIM is a modified version of the open-source app TelTun, changed on 29 December 2026. Built with sing-box, yamux, Wails, fyne systray, Android platform-tools and Material Icons (Apache-2.0).
