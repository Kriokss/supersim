package engine

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// On Windows the SuperSIM card brings its own DNS server. Linux has one list
// for the whole PC, /etc/resolv.conf. Without a change there, names would be
// asked from the server of another network, or from nobody when the phone is
// the only connection. So while the card is up the list names an address
// behind the card; sing-box answers it through the phone.
//
// With systemd-resolved, sing-box does this itself.

const cardDNS = "172.19.0.2" // the other end of the card's 172.19.0.1/30

const dnsMark = "# SuperSIM is connected. The normal file comes back when it disconnects.\n"

// resolvConf is a var for tests. NetworkManager keeps a copy of what it wants
// to have in there, which helps when SuperSIM was killed.
var (
	resolvConf = "/etc/resolv.conf"
	nmCopy     = "/run/NetworkManager/resolv.conf"
	dnsCheck   = 2 * time.Second
)

// dnsFile is a state of resolv.conf: a link, a file, or nothing.
type dnsFile struct {
	link string
	data []byte
	none bool
}

func readDNS() (dnsFile, error) {
	if l, err := os.Readlink(resolvConf); err == nil {
		return dnsFile{link: l}, nil
	}
	b, err := os.ReadFile(resolvConf)
	if errors.Is(err, fs.ErrNotExist) {
		return dnsFile{none: true}, nil
	}
	return dnsFile{data: b}, err
}

func (d dnsFile) ours() bool { return bytes.HasPrefix(d.data, []byte(dnsMark)) }

// put writes the state with a rename, so that no program sees half a file.
func (d dnsFile) put() error {
	if d.none {
		return os.Remove(resolvConf)
	}
	tmp := resolvConf + ".supersim"
	os.Remove(tmp)
	var err error
	if d.link != "" {
		err = os.Symlink(d.link, tmp)
	} else if err = os.WriteFile(tmp, d.data, 0o644); err == nil {
		err = os.Chmod(tmp, 0o644) // whatever the umask is
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, resolvConf)
}

// viaResolved: the list leads to systemd-resolved.
func viaResolved(d dnsFile) bool {
	if d.link != "" {
		p := d.link
		if !filepath.IsAbs(p) {
			p = filepath.Join(filepath.Dir(resolvConf), p)
		}
		return strings.Contains(p, "/systemd/resolve/")
	}
	return bytes.Contains(d.data, []byte("nameserver 127.0.0.53"))
}

// takeDNS points the PC's DNS at the card until restore is called. Another
// program may write the file meanwhile (NetworkManager does when a network
// comes or goes): then that becomes the file to go back to.
func takeDNS() (restore func()) {
	old, err := readDNS()
	if err != nil || viaResolved(old) {
		return func() {}
	}
	if old.ours() { // left by a helper that was killed
		old = dnsFile{none: true}
		if b, err := os.ReadFile(nmCopy); err == nil {
			old = dnsFile{data: b}
		}
	}
	our := dnsFile{data: []byte(dnsMark + "nameserver " + cardDNS + "\n")}
	if our.put() != nil {
		return func() {}
	}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(dnsCheck)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				if now, err := readDNS(); err == nil && !now.ours() {
					old = now
					our.put()
				}
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(stop)
			<-done
			if now, err := readDNS(); err == nil && now.ours() {
				old.put()
			}
		})
	}
}
