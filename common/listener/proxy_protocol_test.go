package listener

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	N "github.com/sagernet/sing/common/network"
)

type proxyResult struct {
	source  string
	payload string
}
type proxyHandler chan proxyResult

func (h proxyHandler) NewConnection(_ context.Context, conn net.Conn, meta adapter.InboundContext, _ N.CloseHandlerFunc) {
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(time.Second))
	var data [4]byte
	if _, err := io.ReadFull(conn, data[:]); err == nil {
		h <- proxyResult{meta.Source.Addr.String(), string(data[:])}
	}
}

func TestProxyProtocolCompatibility(t *testing.T) {
	for _, optional := range []bool{true, false} {
		name := "required"
		if optional {
			name = "optional"
		}
		t.Run(name, func(t *testing.T) {
			results := make(proxyHandler, 8)
			listener := New(Options{
				Context: t.Context(), Logger: log.NewNOPFactory().Logger(), Network: []string{N.NetworkTCP},
				Listen:            option.ListenOptions{ProxyProtocolAcceptNoHeader: optional, ProxyProtocol: !optional},
				ConnectionHandler: results,
			})
			if err := listener.Start(); err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			dial := func(data string) net.Conn {
				t.Helper()
				c, err := net.DialTimeout("tcp", listener.TCPListener().Addr().String(), time.Second)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { c.Close() })
				if data != "" {
					if _, err := io.WriteString(c, data); err != nil {
						t.Fatal(err)
					}
				}
				return c
			}
			rejected := func(c net.Conn) {
				t.Helper()
				c.SetReadDeadline(time.Now().Add(2 * time.Second))
				if _, err := c.Read(make([]byte, 1)); err == nil || isTimeout(err) {
					t.Fatalf("expected rejection, got %v", err)
				}
			}
			expect := func(header, source string) {
				t.Helper()
				c := dial(header + "ping")
				defer c.Close()
				select {
				case got := <-results:
					if got != (proxyResult{source, "ping"}) {
						t.Fatalf("unexpected connection: %+v", got)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("connection stalled behind another client")
				}
			}
			slow := dial("PRO")
			defer slow.Close()
			rejected(dial("PROXY TCP4 invalid 127.0.0.1 1234 80\r\nping"))
			if optional {
				expect("", "127.0.0.1")
			} else {
				rejected(dial("ping"))
			}
			expect("PROXY TCP4 203.0.113.88 127.0.0.1 1234 80\r\n", "203.0.113.88")
			expect("\r\n\r\n\x00\r\nQUIT\n\x21\x11\x00\x0c\xcb\x00\x71\x59\x7f\x00\x00\x01\x04\xd2\x00\x50", "203.0.113.89")
			if optional {
				slow.SetReadDeadline(time.Now().Add(proxyHeaderTimeout + 2*time.Second))
				if _, err := slow.Read(make([]byte, 1)); err == nil || isTimeout(err) {
					t.Fatalf("incomplete header did not cause disconnect: %v", err)
				}
				expect("", "127.0.0.1")
			}
		})
	}
}

func isTimeout(err error) bool {
	netErr, ok := err.(net.Error)
	return ok && netErr.Timeout()
}
