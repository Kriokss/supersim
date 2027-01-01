#!/usr/bin/env bash
# Tests joining the phone's Wi-Fi and the hotspot with the real
# NetworkManager, on two simulated Wi-Fi cards. Real cards are not used.
# First:       sudo modprobe mac80211_hwsim radios=2
# Afterwards:  sudo modprobe -r mac80211_hwsim
set -euo pipefail
cd "$(dirname "$0")/../.."
cards=()
for p in /sys/class/net/*; do
  case "$(readlink -f "$p/device/driver" 2>/dev/null)" in *mac80211_hwsim) cards+=("$(basename "$p")") ;; esac
done
[ ${#cards[@]} -ge 2 ] || { echo "No simulated cards. Run: sudo modprobe mac80211_hwsim radios=2"; exit 1; }
export WIFI_AP=${cards[0]} WIFI_CLIENT=${cards[1]}
echo "phone/hotspot: $WIFI_AP, client: $WIFI_CLIENT"
phone=supersim-test-phone
cleanup() { nmcli connection delete $phone >/dev/null 2>&1 || true; }
trap cleanup EXIT
rc=0
for mode in dhcp no-dhcp; do
  cleanup
  method=shared; unset NO_DHCP
  [ $mode = dhcp ] || { method=manual; export NO_DHCP=1; }
  nmcli -w 20 connection add save no type wifi con-name $phone ifname "$WIFI_AP" autoconnect no ssid DIRECT-SS-SuperSIM \
    802-11-wireless.mode ap 802-11-wireless.band bg wifi-sec.key-mgmt wpa-psk wifi-sec.psk 12345678 \
    ipv4.method $method ipv4.addresses 192.168.49.1/24 ipv6.method disabled >/dev/null
  nmcli -w 20 connection up $phone >/dev/null
  echo "--- join, $mode"
  go test -count=1 -tags manual -run TestJoinSimulatedPhone -v ./internal/wifilink || rc=1
done
cleanup
echo "--- hotspot"
go test -count=1 -tags manual -run TestSimulatedHotspot -v ./internal/hotspot || rc=1
exit $rc
