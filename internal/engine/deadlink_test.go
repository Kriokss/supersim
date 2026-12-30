package engine

import (
	"io"
	"net"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/yamux"

	"supersim/internal/wire"
)

// A phone that walks out of range: its end stops reading and answering
// while many connections still have data on the way. Closing must not hang.
func TestCloseDeadLink(t *testing.T) {
	for round := 0; round < 12; round++ {
		srv, _ := net.Listen("tcp", "127.0.0.1:0")
		var frozen atomic.Bool
		release := make(chan struct{})
		go func() {
			c, err := srv.Accept()
			if err != nil {
				return
			}
			s, _ := yamux.Server(&freezer{Conn: c, frozen: &frozen, release: release}, wire.Config())
			for {
				st, err := s.Accept()
				if err != nil {
					return
				}
				go func() { io.Copy(st, st) }()
			}
		}()
		c, err := net.Dial("tcp", srv.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		sess, _ := yamux.Client(c, wire.Config())
		ln, _ := net.Listen("tcp", "127.0.0.1:0")
		l := &link{sess: sess, ln: ln}
		l.wg.Add(1)
		go l.serve()
		for i := 0; i < 60; i++ {
			go func() {
				p, err := net.Dial("tcp", ln.Addr().String())
				if err != nil {
					return
				}
				go io.Copy(io.Discard, p)
				buf := make([]byte, 64<<10)
				for {
					if _, err := p.Write(buf); err != nil {
						return
					}
				}
			}()
		}
		time.Sleep(300 * time.Millisecond)
		frozen.Store(true)
		time.Sleep(300 * time.Millisecond)
		done := make(chan struct{})
		go func() { l.close(); close(done) }()
		select {
		case <-done:
		case <-time.After(8 * time.Second):
			b := make([]byte, 1<<20)
			t.Fatalf("round %d: close hangs\n%s", round, b[:runtime.Stack(b, true)])
		}
		close(release)
		srv.Close()
	}
}

type freezer struct {
	net.Conn
	frozen  *atomic.Bool
	release chan struct{}
}

func (f *freezer) Read(b []byte) (int, error) {
	if f.frozen.Load() {
		<-f.release
	}
	return f.Conn.Read(b)
}
