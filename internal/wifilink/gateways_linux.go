package wifilink

import (
	"encoding/hex"
	"net"
	"os"
	"strings"
)

// gateways lists the routers of this PC's networks. A phone that shares its
// connection is one.
func gateways() []string {
	b, _ := os.ReadFile("/proc/net/route")
	return parseGateways(string(b))
}

func parseGateways(table string) (list []string) {
	for _, ln := range strings.Split(table, "\n") {
		f := strings.Fields(ln)
		if len(f) < 3 || f[0] == "SuperSIM" {
			continue
		}
		g, err := hex.DecodeString(f[2]) // little-endian
		if err != nil || len(g) != 4 || g[0]|g[1]|g[2]|g[3] == 0 {
			continue
		}
		list = append(list, net.IPv4(g[3], g[2], g[1], g[0]).String())
	}
	return list
}
