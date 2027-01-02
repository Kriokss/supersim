#!/usr/bin/env bash
# Tests the real tunnel in a network of its own (see
# internal/engine/netns_manual_test.go). Needs no root, and this PC's own
# network and files stay as they are.
set -euo pipefail
cd "$(dirname "$0")/../.."
if [ "${1:-}" != inside ]; then
  tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
  CGO_ENABLED=0 go build -o "$tmp/phone" ./cmd/supersim-phone
  go test -c -o "$tmp/engine.test" -ldflags=-checklinkname=0 \
    -tags "manual systemadb with_gvisor badlinkname tfogo_checklinkname0" ./internal/engine
  unshare --user --map-root-user --net --mount --pid --fork --mount-proc "$0" inside "$tmp"
  exit
fi

tmp=$2
# Private copies of the folders that are written to.
mkdir "$tmp/etc" "$tmp/bin" "$tmp/home"
cp -rL /etc/{passwd,group,hosts,nsswitch.conf,protocols,services} "$tmp/etc/"
echo "nameserver 192.168.49.1" > "$tmp/etc/resolv.conf"
mount --bind "$tmp/etc" /etc
mount -t tmpfs tmpfs /run
printf '#!/bin/sh\nexec "$@"\n' > "$tmp/bin/pkexec"; chmod +x "$tmp/bin/pkexec"
export PATH="$tmp/bin:$PATH" HOME="$tmp/home" XDG_CACHE_HOME="$tmp/home"
# dbus is out of reach, so nothing here can talk to the real NetworkManager.
export DBUS_SYSTEM_BUS_ADDRESS=unix:path=/nowhere DBUS_SESSION_BUS_ADDRESS=unix:path=/nowhere

ip link set lo up
for n in phone guest; do ip netns add $n; ip -n $n link set lo up; done
ip link add wl type veth peer name ap netns phone
ip addr add 192.168.49.5/24 brd + dev wl; ip link set wl up
ip route add default via 192.168.49.1 metric 600
ip -n phone addr add 192.168.49.1/24 brd + dev ap; ip -n phone link set ap up
for a in 1.1.1.1 8.8.8.8; do ip -n phone addr add $a/32 dev lo; done
# The phone does not route for the PC: only the tunnel leads out.
ip netns exec phone nft -f - <<'NFT'
table ip f { chain in { type filter hook input priority 0;
  iifname "ap" ip daddr 192.168.49.1 accept; iifname "ap" ip daddr 255.255.255.255 accept
  iifname "ap" ip daddr 192.168.49.255 accept; iifname "ap" drop
}
}
NFT
# The hotspot, as NetworkManager sets it up for "shared".
ip link add hs type veth peer name wl netns guest
ip addr add 10.42.0.1/24 dev hs; ip link set hs up
ip -n guest addr add 10.42.0.2/24 dev wl; ip -n guest link set wl up
ip -n guest route add default via 10.42.0.1
# Newer NetworkManager turns forwarding on per card, and not for SuperSIM's.
echo 0 > /proc/sys/net/ipv4/ip_forward
for c in hs wl; do echo 1 > /proc/sys/net/ipv4/conf/$c/forwarding; done
nft -f - <<'NFT'
table ip nm { chain post { type nat hook postrouting priority 100;
  ip saddr 10.42.0.0/24 ip daddr != 10.42.0.0/24 masquerade
}
}
NFT
# A strict firewall on the PC, as ufw has it, open only for the hotspot.
nft -f - <<'NFT'
table ip fw {
chain incoming { type filter hook input priority 0; policy drop
  iifname "lo" accept
  ct state established,related accept
  icmp type echo-request accept
}
chain forwarded { type filter hook forward priority 0; policy drop
  ct state established,related accept
  iifname "hs" accept
}
}
NFT
mkdir -p /etc/netns/guest; echo "nameserver 1.1.1.1" > /etc/netns/guest/resolv.conf

ROLE=internet ip netns exec phone "$tmp/engine.test" &
ip netns exec phone "$tmp/phone" -listen 0.0.0.0:47101 -code 48291377 -discover -dns 1.1.1.1:53 > "$tmp/phone.log" &
sleep 1
NETNS_TEST=1 "$tmp/engine.test" -test.v -test.timeout 90s -test.run 'TestTunnelInItsOwnNetwork|TestHotspotFirewall'
