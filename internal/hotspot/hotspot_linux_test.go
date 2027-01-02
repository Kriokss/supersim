package hotspot

import "testing"

func TestParseProfiles(t *testing.T) {
	got := parseProfiles(`a:100:no:802-11-wireless:SuperSIM-Hotspot
b:300:no:802-11-wireless:SuperSIM-Hotspot
c:200:yes:802-11-wireless:SuperSIM-Hotspot
d:400:yes:802-11-wireless:Home\\: net
e:500:yes:tun:SuperSIM-Hotspot
`)
	order := ""
	for _, p := range got {
		order += p.uuid
	}
	if order != "cba" || !got[0].on || got[1].on {
		t.Fatalf("want the one in use, then the one used last: %+v", got)
	}
}
