package listener

import (
	"net"
	"net/netip"
	"strings"
	"syscall"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/redir"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing/common/control"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"

	"github.com/database64128/tfo-go/v2"
	"github.com/pires/go-proxyproto"
)

const proxyHeaderTimeout = 5 * time.Second

func (l *Listener) ListenTCP() (net.Listener, error) {
	var err error
	bindAddr := M.SocksaddrFrom(l.listenOptions.Listen.Build(netip.AddrFrom4([4]byte{127, 0, 0, 1})), l.listenOptions.ListenPort)
	var (
		listenConfig    net.ListenConfig
		followInterface func(conn syscall.Conn)
	)
	if l.listenOptions.BindInterface != "" {
		var bindFunc control.Func
		bindFunc, followInterface = l.followBindInterface()
		listenConfig.Control = control.Append(listenConfig.Control, bindFunc)
	}
	if l.listenOptions.RoutingMark != 0 {
		listenConfig.Control = control.Append(listenConfig.Control, control.RoutingMark(uint32(l.listenOptions.RoutingMark)))
	}
	if l.listenOptions.ReuseAddr {
		listenConfig.Control = control.Append(listenConfig.Control, control.ReuseAddr())
	}
	if l.listenOptions.DisableTCPKeepAlive {
		listenConfig.KeepAlive = -1
		listenConfig.KeepAliveConfig.Enable = false
	} else {
		keepIdle := time.Duration(l.listenOptions.TCPKeepAlive)
		if keepIdle == 0 {
			keepIdle = C.TCPKeepAliveInitial
		}
		keepInterval := time.Duration(l.listenOptions.TCPKeepAliveInterval)
		if keepInterval == 0 {
			keepInterval = C.TCPKeepAliveInterval
		}
		listenConfig.KeepAliveConfig = net.KeepAliveConfig{
			Enable:   true,
			Idle:     keepIdle,
			Interval: keepInterval,
		}
	}
	if l.listenOptions.TCPMultiPath {
		listenConfig.SetMultipathTCP(true)
	}
	if l.tproxy {
		listenConfig.Control = control.Append(listenConfig.Control, func(network, address string, conn syscall.RawConn) error {
			return control.Raw(conn, func(fd uintptr) error {
				return redir.TProxy(fd, !strings.HasSuffix(network, "4"), false)
			})
		})
	}
	tcpListener, err := ListenNetworkNamespace[net.Listener](l.ctx, l.listenOptions.NetNs, func() (net.Listener, error) {
		if l.listenOptions.TCPFastOpen {
			var tfoConfig tfo.ListenConfig
			tfoConfig.ListenConfig = listenConfig
			return tfoConfig.Listen(l.ctx, M.NetworkFromNetAddr(N.NetworkTCP, bindAddr.Addr), bindAddr.String())
		} else {
			return listenConfig.Listen(l.ctx, M.NetworkFromNetAddr(N.NetworkTCP, bindAddr.Addr), bindAddr.String())
		}
	})
	if err != nil {
		return nil, err
	}
	if followInterface != nil {
		followInterface(tcpListener.(syscall.Conn))
	}
	// Proxy Protocol (re-added; upstream removed it in 1.6.0). When enabled, wrap
	// the listener so the real client address from the PROXY v1/v2 header replaces
	// conn.RemoteAddr() — which is exactly what metadata.Source (and therefore
	// traffic / online-IP / device-limit tracking) is derived from in loopTCPIn.
	// AcceptNoHeader gives soga-style compatibility: connections WITHOUT a PROXY
	// header still pass through using the real TCP address, so one port serves
	// both proxied (via a relay) and direct clients.
	if l.listenOptions.ProxyProtocol || l.listenOptions.ProxyProtocolAcceptNoHeader {
		acceptNoHeader := l.listenOptions.ProxyProtocolAcceptNoHeader
		tcpListener = &proxyproto.Listener{
			Listener:          tcpListener,
			ReadHeaderTimeout: proxyHeaderTimeout,
			ConnPolicy: func(proxyproto.ConnPolicyOptions) (proxyproto.Policy, error) {
				if acceptNoHeader {
					return proxyproto.USE, nil
				}
				return proxyproto.REQUIRE, nil
			},
		}
	}
	l.logger.Info("tcp server started at ", tcpListener.Addr())
	l.tcpListener = tcpListener
	return tcpListener, err
}

func (l *Listener) loopTCPIn() {
	tcpListener := l.tcpListener
	var acceptDelay time.Duration
	for {
		conn, err := tcpListener.Accept()
		if err != nil {
			if l.shutdown.Load() && E.IsClosed(err) {
				return
			}
			//nolint:staticcheck
			if netError, isNetError := err.(net.Error); isNetError && netError.Temporary() {
				if acceptDelay == 0 {
					acceptDelay = 5 * time.Millisecond
				} else {
					acceptDelay = min(2*acceptDelay, time.Second)
				}
				l.logger.Error(err, ", retrying in ", acceptDelay)
				time.Sleep(acceptDelay)
				continue
			}
			l.tcpListener.Close()
			l.logger.Error("tcp listener closed: ", err)
			return
		}
		acceptDelay = 0
		go l.handleTCP(conn)
	}
}

func (l *Listener) handleTCP(conn net.Conn) {
	if proxy, ok := conn.(*proxyproto.Conn); ok {
		// Read(nil) processes the header without consuming application bytes.
		// RemoteAddr alone hides parse errors. USE treats timeouts as direct
		// connections, so enforce the deadline here even in compatibility mode.
		deadline := time.Now().Add(proxyHeaderTimeout)
		if _, err := proxy.Read(nil); err != nil || !time.Now().Before(deadline) {
			conn.Close()
			return
		}
	}
	ctx := log.ContextWithNewID(l.ctx)
	var metadata adapter.InboundContext
	metadata.InboundDetour = l.listenOptions.Detour
	metadata.Source = M.SocksaddrFromNet(conn.RemoteAddr()).Unwrap()
	metadata.OriginDestination = M.SocksaddrFromNet(conn.LocalAddr()).Unwrap()
	l.logger.InfoContext(ctx, "inbound connection from ", metadata.Source)
	l.connHandler.NewConnection(ctx, conn, metadata, nil)
}
