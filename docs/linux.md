# SuperSIM on Linux: feature inventory

Every feature of the Windows app 1.5.0 and where it stands on Arch Linux
(Sway, NetworkManager, ufw on).

- **Tested**: seen working, by the test or the way named.
- **Different**: works, but not in the same way.
- **Not tested**: written, but not seen working yet.

Tests: `./build.sh test` runs the unit tests, `packaging/linux/test-tunnel.sh`
the real tunnel in a network of its own, `packaging/linux/test-wifi.sh` joining
and the hotspot with the real NetworkManager on simulated cards. "By hand" is
the built app in a separate Sway session with a stand-in for adb. "By phone" is
the installed package with a real phone (POCO X7 Pro).

## Connecting

| Feature | Windows | Linux | State |
|---|---|---|---|
| USB mode | bundled adb | adb from `android-tools` | Tested, by phone: connect, browse, disconnect. Phone list and states: by hand |
| Wi-Fi mode: find the phone, code check, link | | same code; also asks the router directly, as firewalls drop answers to a broadcast | Tested, by phone and `test-tunnel.sh`. Behind ufw a phone that is only another device on a shared Wi-Fi is not found |
| Wi-Fi mode: join the phone's Wi-Fi | wlanapi | NetworkManager over D-Bus; the connection is not saved | Tested, by phone (19 s from Connect to tunnel) and `test-wifi.sh` |
| Own address when the phone gives none | IP Helper API | NetworkManager, running connection only | Tested, `test-wifi.sh` |
| Low latency on Wi-Fi | no background scans, streaming mode | fixed access point, no power saving | By phone: ping 6 ms on average, 11 ms at most, over 15 pings; not compared with the settings off. Different: only when SuperSIM joined the Wi-Fi itself |
| Virtual network card | in the app, which runs as admin | in a small root helper started with polkit | Tested, by phone with the real polkit, and `test-tunnel.sh` |
| No password at each reconnect | admin once at start | polkit rule in the package | Tested, by phone: connects without asking, also the second time |
| DNS through the phone | from the card | `/etc/resolv.conf` while connected, or systemd-resolved | Tested without systemd-resolved, by phone and `test-tunnel.sh` |
| Block QUIC; UDP; IPv4 only | | same | Tested, `test-tunnel.sh` |
| Own networks (printers, hotspot devices) stay reachable | | same | Tested, `test-tunnel.sh` |
| Works with a firewall that drops what comes in | | gvisor instead of the system's TCP stack | Tested, `test-tunnel.sh` |
| Heal, reconnect after a drop, cancel | | same code | Wi-Fi off for 15 s: by phone, the link healed by itself. USB dropped while connected: by phone, connected again by itself after 6 s. Cancel and the rest: unit tests |
| Speed, charts, data used, uptime, public IP | | same code | **Not tested** while connected |

## App

| Feature | Linux | State |
|---|---|---|
| Home, Hotspot, Logs, Settings, About | same pages, Linux wording | By hand |
| English and Turkish, light and dark, sidebar; all kept | same | By hand |
| Tray icon, click, menu, quit | StatusNotifierItem (waybar) | By hand |
| Close to tray; X quits when no tray is there | same | To tray: by hand. Without a tray: **not tested** |
| Minimize | Different on Sway: hides to the tray, as Sway has no minimized windows | By hand |
| One instance: a second start shows the window, waits for one that quits, ends a frozen one | lock file and socket | First two: by hand and unit tests. Ending a frozen one: only the safety check is tested |
| Start at sign-in, hidden | XDG entry, or a systemd user service on Sway and the like | Switch and hidden start: by hand. **Not tested** by signing in |
| Hotspot: on, off, name, password, joined devices | NetworkManager. Different: shows the number of devices without a maximum; opens ufw by itself while it is on; goes off when SuperSIM quits if it needed that | Tested, `test-wifi.sh`. Sharing the tunnel: `test-tunnel.sh`, and with a real phone in Wi-Fi mode. With a real device in USB mode: **not tested** |
| Hotspot together with the tunnel | In Wi-Fi mode it runs on a virtual card on the phone's channel, if the Wi-Fi card can do both. It goes off while the phone is away and comes back with it | Choosing the channel and following the phone: unit tests. By hand with a second phone (MediaTek MT7921 card): it got internet and the link stayed up, watched for about a minute |
| Logs: show, copy, open folder | same; the folder opens in the default program for folders | By hand |
| Settings file | same format, `~/.config/SuperSIM/settings.json` | By hand, with a file as Windows writes it |
| Check for updates | same | By hand |
| Update from the app | package: pacman, asks for the password; single file: replaced as on Windows | File choice and replacing: unit tests. **Not tested** as a whole: no release has Linux files yet |
| Installer | `PKGBUILD` | `makepkg` builds it and it installs with pacman. |
