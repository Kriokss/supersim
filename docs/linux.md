# SuperSIM on Linux: feature inventory

Every feature of the Windows app 1.5.0 and where it stands on Arch Linux.

- **Tested**: checked on Arch (Sway, NetworkManager), by the test or the way named.
- **Different**: works, but not in the same way.
- **Not tested**: written, but not seen working yet.

## Connecting

| Feature | Windows | Linux | State |
|---|---|---|---|
| USB mode | bundled adb | adb from `android-tools` | Not tested with a phone |
| Wi-Fi mode: find the phone, code check, link | same code | same code | Tested, `test-tunnel.sh` |
| Wi-Fi mode: join the phone's Wi-Fi | wlanapi | NetworkManager over D-Bus; the connection is not saved | Not tested yet, `test-wifi.sh` |
| Own address when the phone gives none | IP Helper API | NetworkManager, running connection only | Not tested yet, `test-wifi.sh` |
| Low latency on Wi-Fi | no background scans, streaming mode | fixed access point, no power saving | Not tested. Different: only when SuperSIM joined the Wi-Fi itself |
| Virtual network card | in the app, which runs as admin | in a small root helper started with polkit | Tested, `test-tunnel.sh` |
| DNS through the phone | from the card | `/etc/resolv.conf` while connected, or systemd-resolved | Tested without systemd-resolved, `test-tunnel.sh` |
| Block QUIC, UDP, IPv4 only | sing-box | sing-box | Tested, `test-tunnel.sh` |
| Own networks (printers, guests) stay reachable | yes | yes | Tested, `test-tunnel.sh` |
| Heal, reconnect, cancel | same code | same code | Tested by the unit tests; not with a phone |

## App

| Feature | Linux | State |
|---|---|---|
| Home, Hotspot, Logs, Settings, About; English and Turkish; themes; sidebar | same pages, Linux wording | Not tested yet |
| Tray icon and menu | StatusNotifierItem (waybar) | Not tested yet |
| Close to tray; X quits when no tray is there | same | Not tested yet |
| Minimize | Different on Sway: hides to the tray, as Sway has no minimized windows | Not tested yet |
| One instance; second start shows the window; ends a frozen one; waits for a quitting one | lock file and socket | Tested by the unit tests |
| Start at sign-in, hidden | XDG entry, or a systemd user service on Sway and the like | Files tested by the unit tests; not yet by signing in |
| Hotspot: on, off, name, password, joined devices, with the tunnel | NetworkManager. Different: shows the number of devices without a maximum | Not tested yet, `test-wifi.sh` |
| Logs page, copy, open folder | same; folder opens in the default file manager | Not tested yet |
| Settings file | same format, `~/.config/SuperSIM` | Not tested yet |
| Check for updates | same | Not tested yet |
| Update from the app | package: pacman, asks for the password; single file: replaced as on Windows | File choice tested by the unit tests. Cannot work before a release has Linux files |
| Installer | `PKGBUILD` | Not tested yet |
