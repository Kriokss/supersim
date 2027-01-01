//go:build linux

package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func dnsSetup(t *testing.T) string {
	dir := t.TempDir()
	a, b, c := resolvConf, nmCopy, dnsCheck
	resolvConf, nmCopy, dnsCheck = filepath.Join(dir, "resolv.conf"), filepath.Join(dir, "nm"), 20*time.Millisecond
	t.Cleanup(func() { resolvConf, nmCopy, dnsCheck = a, b, c })
	return dir
}

func dnsNow() string { b, _ := os.ReadFile(resolvConf); return string(b) }

func TestDNSIsTakenAndGivenBack(t *testing.T) {
	dnsSetup(t)
	os.WriteFile(resolvConf, []byte("nameserver 10.0.0.1\n"), 0o644)
	restore := takeDNS()
	if !strings.Contains(dnsNow(), "nameserver "+cardDNS) {
		t.Fatalf("not taken: %q", dnsNow())
	}
	// NetworkManager writes a new one while we are connected.
	os.WriteFile(resolvConf, []byte("nameserver 10.0.0.2\n"), 0o644)
	time.Sleep(150 * time.Millisecond)
	if !strings.Contains(dnsNow(), cardDNS) {
		t.Errorf("lost to another program: %q", dnsNow())
	}
	restore()
	restore()
	if dnsNow() != "nameserver 10.0.0.2\n" {
		t.Errorf("gave back %q", dnsNow())
	}
}

func TestDNSLinkAndMissingFile(t *testing.T) {
	dir := dnsSetup(t)
	takeDNS()() // no file at all
	if _, err := os.Lstat(resolvConf); err == nil {
		t.Error("left a file where there was none")
	}
	os.WriteFile(filepath.Join(dir, "real"), []byte("nameserver 10.0.0.1\n"), 0o644)
	os.Symlink("real", resolvConf)
	takeDNS()()
	if l, _ := os.Readlink(resolvConf); l != "real" {
		t.Errorf("the link became %q", l)
	}
}

func TestDNSAfterAKilledHelper(t *testing.T) {
	dnsSetup(t)
	os.WriteFile(resolvConf, []byte(dnsMark+"nameserver "+cardDNS+"\n"), 0o644)
	os.WriteFile(nmCopy, []byte("nameserver 10.0.0.3\n"), 0o644)
	takeDNS()()
	if dnsNow() != "nameserver 10.0.0.3\n" {
		t.Errorf("gave back %q", dnsNow())
	}
}

func TestDNSLeavesResolvedAlone(t *testing.T) {
	dnsSetup(t)
	os.Symlink("/run/systemd/resolve/stub-resolv.conf", resolvConf)
	restore := takeDNS()
	if l, _ := os.Readlink(resolvConf); !strings.Contains(l, "resolve") {
		t.Error("replaced the link to systemd-resolved")
	}
	restore()
}

func TestHelperRefusesOddArguments(t *testing.T) {
	if err := checkHelper("127.0.0.1:4000", 4001, []string{"192.168.49.1"}); err != nil {
		t.Error(err)
	}
	for _, c := range []struct {
		ctl   string
		socks int
		excl  []string
	}{
		{"10.0.0.5:80", 4001, nil}, {"example.com:80", 4001, nil}, {"", 4001, nil},
		{"127.0.0.1:4000", 0, nil}, {"127.0.0.1:4000", 70000, nil},
		{"127.0.0.1:4000", 4001, []string{"0.0.0.0/0"}}, {"127.0.0.1:4000", 4001, []string{`1.1.1.1","x`}},
	} {
		if checkHelper(c.ctl, c.socks, c.excl) == nil {
			t.Errorf("accepted %+v", c)
		}
	}
}

func TestOffLink(t *testing.T) {
	got := offLink([]string{"127.0.0.9", "203.0.113.7"}) // own, far away
	if len(got) != 1 || got[0] != "203.0.113.7" {
		t.Errorf("got %v", got)
	}
}
