package hotspot

// Linux: NetworkManager's hotspot mode (nmcli). It shares the default route,
// which is the SuperSIM card while the tunnel is up.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"supersim/internal/nl80211"
)

var conName = "SuperSIM-Hotspot" // tests use another one

var onlyCard string // tests: use just this card

func nmcli(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "nmcli", args...).CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil {
		if s == "" {
			s = err.Error()
		}
		return s, errors.New(s)
	}
	return s, nil
}

// ufwOn: ufw keeps joined devices from getting an address and from going
// online until the user allows it. firewalld needs nothing, NetworkManager
// sets it up by itself.
func ufwOn() bool {
	b, _ := os.ReadFile("/etc/ufw/ufw.conf")
	for _, ln := range strings.Split(string(b), "\n") {
		if strings.EqualFold(strings.ReplaceAll(strings.TrimSpace(ln), " ", ""), "ENABLED=yes") {
			return true
		}
	}
	return false
}

func available() error {
	if _, err := exec.LookPath("nmcli"); err != nil {
		return errors.New("NetworkManager (nmcli) not found")
	}
	// NetworkManager gives the joined devices their addresses with it, and
	// without it only says "IP configuration could not be reserved".
	if _, err := exec.LookPath("dnsmasq"); err != nil {
		return errors.New("dnsmasq not found")
	}
	return nil
}

// wifiDevice returns the first Wi-Fi adapter NetworkManager manages.
func wifiDevice() (string, error) {
	out, err := nmcli("-t", "-f", "DEVICE,TYPE", "device")
	if err != nil {
		return "", err
	}
	for _, ln := range strings.Split(out, "\n") {
		if dev, typ, ok := strings.Cut(ln, ":"); ok && typ == "wifi" && dev != nl80211.HotspotCard && (onlyCard == "" || dev == onlyCard) {
			return dev, nil
		}
	}
	return "", errors.New("no Wi-Fi adapter found")
}

// profile is a saved hotspot. NetworkManager allows several with one name,
// and "nmcli device wifi hotspot" makes another when the network name changes,
// so they are told apart by UUID.
type profile struct {
	uuid, ssid string
	used       int64
	on         bool
}

// parseProfiles reads the saved hotspots, the one in use or used last first.
func parseProfiles(out string) (ps []profile) {
	for _, ln := range strings.Split(out, "\n") {
		f := strings.SplitN(ln, ":", 5)
		if len(f) != 5 || f[3] != "802-11-wireless" || f[4] != conName {
			continue
		}
		used, _ := strconv.ParseInt(f[1], 10, 64)
		ps = append(ps, profile{uuid: f[0], used: used, on: f[2] == "yes"})
	}
	sort.SliceStable(ps, func(i, j int) bool {
		if ps[i].on != ps[j].on {
			return ps[i].on
		}
		return ps[i].used > ps[j].used
	})
	return ps
}

// current returns the hotspot to show and use (nil: none yet) and the
// leftovers. 1.5.0-1 piled up profiles and joined their names with line
// breaks into the next one; such a name is never the user's.
func current() (cur *profile, old []profile, err error) {
	out, err := nmcli("-t", "-f", "UUID,TIMESTAMP,ACTIVE,TYPE,NAME", "connection", "show")
	if err != nil {
		return nil, nil, err
	}
	for _, p := range parseProfiles(out) {
		if p.ssid, err = nmcli("-e", "no", "-g", "802-11-wireless.ssid", "connection", "show", "uuid", p.uuid); err != nil {
			return nil, nil, err
		}
		if cur == nil && (p.on || !strings.Contains(p.ssid, "\n")) {
			c := p
			cur = &c
		} else {
			old = append(old, p)
		}
	}
	return cur, old, nil
}

func Status() (Info, error) {
	if err := available(); err != nil {
		return Info{State: "Unsupported", Msg: err.Error()}, nil
	}
	info := Info{OK: true, State: "Off", Profile: conName}
	if dev, err := wifiDevice(); err == nil {
		a, _ := nl80211.Abilities(dev)
		info.Both = a.Both
	}
	cur, _, err := current()
	if err != nil || cur == nil {
		return info, err
	}
	info.SSID = cur.ssid
	info.Pass, _ = nmcli("-s", "-e", "no", "-g", "802-11-wireless-security.psk", "connection", "show", "uuid", cur.uuid)
	if cur.on {
		info.State = "On"
		if ufwOn() && !wall.open() {
			info.Hint = "hsUfw"
		}
		if dev, err := nmcli("-g", "GENERAL.DEVICES", "connection", "show", "uuid", cur.uuid); err == nil {
			info.Clients, _ = nl80211.Stations(dev)
		}
	}
	return info, nil
}

// configure puts the name and password (empty: keep) into the one profile and
// deletes leftovers. freq 0 leaves the channel to the card. It returns "" when there is no profile to reuse.
func configure(dev, ssid, pass string, freq int) (uuid string, err error) {
	cur, old, err := current()
	if err != nil {
		return "", err
	}
	if cur != nil {
		if strings.Contains(cur.ssid, "\n") && ssid == "" {
			ssid = "SuperSIM"
		}
		band, ch := channel(freq)
		args := []string{"connection", "modify", "uuid", cur.uuid, "connection.interface-name", dev,
			"802-11-wireless.channel", "", "802-11-wireless.band", band, "802-11-wireless.channel", ch}
		if ssid != "" {
			args = append(args, "802-11-wireless.ssid", ssid)
		}
		if pass != "" {
			args = append(args, "802-11-wireless-security.psk", pass)
		}
		if _, err := nmcli(args...); err != nil {
			return "", err
		}
		uuid = cur.uuid
	}
	for _, p := range old {
		nmcli("connection", "delete", "uuid", p.uuid)
	}
	return uuid, nil
}

// channel turns a frequency into NetworkManager's band and channel.
func channel(freq int) (band, ch string) {
	switch {
	case freq == 2484:
		return "bg", "14"
	case freq > 2400 && freq < 2484:
		return "bg", strconv.Itoa((freq - 2407) / 5)
	case freq > 5000 && freq < 5900:
		return "a", strconv.Itoa((freq - 5000) / 5)
	}
	return "", ""
}

// Start turns the hotspot on. Empty ssid/pass keep the last values (or use
// "SuperSIM" and a password NetworkManager makes up the first time).
func Start(ssid, pass string) (Info, error) {
	if err := available(); err != nil {
		return Info{State: "Unsupported", Msg: err.Error()}, err
	}
	if beside() {
		Stop() // it would stay on the phone's channel, or wait for the phone
	}
	dev, err := wifiDevice()
	if err != nil {
		return Info{State: "Unknown", Msg: err.Error()}, err
	}
	if cur, err := Status(); err == nil && cur.State == "On" &&
		(ssid == "" || ssid == cur.SSID) && (pass == "" || pass == cur.Pass) {
		wall.set(dev)
		return Status()
	}
	return turnOn(dev, ssid, pass, 0)
}

func turnOn(dev, ssid, pass string, freq int) (Info, error) {
	uuid, err := configure(dev, ssid, pass, freq)
	if err != nil {
		return Info{State: "Unknown", Msg: err.Error()}, err
	}
	args := []string{"connection", "up", "uuid", uuid}
	if uuid == "" {
		if ssid == "" {
			ssid = "SuperSIM"
		}
		args = []string{"device", "wifi", "hotspot", "ifname", dev, "con-name", conName, "ssid", ssid}
		if pass != "" {
			args = append(args, "password", pass)
		}
		if band, ch := channel(freq); band != "" {
			args = append(args, "band", band, "channel", ch)
		}
	}
	if _, err := nmcli(args...); err != nil {
		return Info{State: "Unknown", Msg: err.Error()}, err
	}
	wall.set(dev)
	return Status()
}

func Stop() (Info, error) {
	if err := available(); err != nil {
		return Info{State: "Unsupported", Msg: err.Error()}, err
	}
	endBeside()
	if err := turnOff(); err != nil {
		return Info{State: "Unknown", Msg: err.Error()}, err
	}
	return Status()
}

func turnOff() error {
	defer wall.set("")
	cur, _, err := current()
	if err == nil && cur != nil && cur.on {
		_, err = nmcli("connection", "down", "uuid", cur.uuid)
	}
	return err
}
