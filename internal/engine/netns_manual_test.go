//go:build manual && linux

// The whole Wi-Fi mode in a network of its own: a "phone" with a small
// internet behind it, this PC, and a guest on the PC's hotspot. It creates
// the real SuperSIM card through the real helper, needs no root and does not
// touch this PC's network. Run it with packaging/linux/test-tunnel.sh.
package engine

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "--tun-helper" {
		os.Exit(RunHelper(os.Args[2:]))
	}
	if os.Getenv("ROLE") == "internet" {
		fakeInternet()
	}
	os.Exit(m.Run())
}

// fakeInternet answers every name with 1.1.1.1 and every page with 204.
func fakeInternet() {
	h := dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		r := new(dns.Msg)
		r.SetReply(q)
		if len(q.Question) == 1 && q.Question[0].Qtype == dns.TypeA {
			rr, _ := dns.NewRR(q.Question[0].Name + " 60 IN A 1.1.1.1")
			r.Answer = append(r.Answer, rr)
		}
		w.WriteMsg(r)
	})
	for _, ip := range []string{"1.1.1.1", "8.8.8.8"} {
		go dns.ListenAndServe(ip+":53", "udp", h)
		go dns.ListenAndServe(ip+":53", "tcp", h)
	}
	for _, a := range []string{"1.1.1.1:443", "1.1.1.1:444"} {
		pc, err := net.ListenPacket("udp", a)
		if err != nil {
			panic(err)
		}
		go func() {
			b := make([]byte, 1500)
			for {
				if n, from, err := pc.ReadFrom(b); err == nil {
					pc.WriteTo(b[:n], from)
				}
			}
		}()
	}
	go func() {
		ln, err := net.Listen("tcp", ":443")
		if err != nil {
			panic(err)
		}
		for {
			if c, err := ln.Accept(); err == nil {
				c.Close()
			}
		}
	}()
	panic(http.ListenAndServe(":80", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/big" {
			io.CopyN(w, zeros{}, 200<<20)
			return
		}
		w.WriteHeader(204)
	})))
}

// echo sends a datagram and waits for it to come back.
func echo(addr string) error {
	c, err := net.Dial("udp", addr)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	c.Write([]byte("x"))
	_, err = c.Read(make([]byte, 1))
	return err
}

type zeros struct{}

func (zeros) Read(b []byte) (int, error) { clear(b); return len(b), nil }

func web(url string) error {
	c := &http.Client{Timeout: 8 * time.Second, Transport: &http.Transport{}}
	r, err := c.Get(url)
	if err != nil {
		return err
	}
	r.Body.Close()
	if r.StatusCode != 204 {
		return fmt.Errorf("http %d", r.StatusCode)
	}
	return nil
}

func TestTunnelInItsOwnNetwork(t *testing.T) {
	if os.Getenv("NETNS_TEST") == "" {
		t.Skip("run packaging/linux/test-tunnel.sh")
	}
	before := dnsNow()
	e := New()
	e.OnLog = func(l string) { t.Log(l) }
	if err := web("http://example.com/"); err == nil {
		t.Fatal("there is internet before the tunnel: this test would prove nothing")
	}
	if err := e.ConnectWifi("", "00000000", true); err == nil || !strings.Contains(err.Error(), "errWrongCode") {
		t.Fatalf("wrong code: %v", err)
	}

	// 1) the card made in this process, as root does
	if err := e.ConnectWifi("", "48291377", true); err != nil {
		t.Fatal(err)
	}
	check := func(how string) {
		t.Helper()
		if !strings.Contains(dnsNow(), cardDNS) {
			t.Errorf("%s: resolv.conf is %q", how, dnsNow())
		}
		if err := web("http://example.com/"); err != nil {
			t.Errorf("%s: by name: %v", how, err)
		}
		if err := web("http://8.8.8.8/"); err != nil {
			t.Errorf("%s: by address: %v", how, err)
		}
		// UDP gets through, except port 443 (QUIC).
		if err := echo("1.1.1.1:444"); err != nil {
			t.Errorf("%s: UDP: %v", how, err)
		}
		if echo("1.1.1.1:443") == nil {
			t.Errorf("%s: QUIC is not blocked", how)
		}
		// A device on the hotspot: its packets are forwarded into the card.
		for _, a := range []string{"http://8.8.8.8/", "http://example.com/"} {
			out, err := exec.Command("ip", "netns", "exec", "guest", "curl", "-sS", "-m", "8", "-o", "/dev/null", "-w", "%{http_code}", a).CombinedOutput()
			if err != nil || string(out) != "204" {
				t.Errorf("%s: hotspot guest %s: %v %s", how, a, err, out)
			}
		}
	}
	check("in process")
	t0 := time.Now()
	if r, err := http.Get("http://1.1.1.1/big"); err != nil {
		t.Error(err)
	} else {
		n, err := io.Copy(io.Discard, r.Body)
		r.Body.Close()
		t.Logf("%d MB at %.0f Mbps, %v", n>>20, float64(n)*8/1e6/time.Since(t0).Seconds(), err)
		if n != 200<<20 || e.link.down.Load() < 200<<20 {
			t.Errorf("got %d bytes, link counted %d", n, e.link.down.Load())
		}
	}
	port := e.link.ln.Addr().(*net.TCPAddr).Port
	e.within(10*time.Second, "close card", func() { e.tun.Close() })

	// 2) the card made by the helper, as in the normal app
	h, err := startHelper(port, true, offLink([]string{"192.168.49.1"}))
	if err != nil {
		t.Fatal("helper:", err)
	}
	e.mu.Lock()
	e.tun = h
	e.mu.Unlock()
	check("helper")
	e.Disconnect()

	if dnsNow() != before {
		t.Errorf("resolv.conf after: %q, before: %q", dnsNow(), before)
	}
	if _, err := net.InterfaceByName("SuperSIM"); err == nil {
		t.Error("the card is still there")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, "ip", "rule").Output()
	if n := strings.Count(strings.TrimSpace(string(out)), "\n"); n != 2 {
		t.Errorf("rules left:\n%s", out)
	}
}
