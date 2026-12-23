package adapter_test

import (
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/protocol/anytls"
	"github.com/sagernet/sing-box/protocol/http"
	"github.com/sagernet/sing-box/protocol/hysteria2"
	"github.com/sagernet/sing-box/protocol/mieru"
	"github.com/sagernet/sing-box/protocol/mixed"
	"github.com/sagernet/sing-box/protocol/naive"
	"github.com/sagernet/sing-box/protocol/shadowsocks"
	"github.com/sagernet/sing-box/protocol/socks"
	"github.com/sagernet/sing-box/protocol/trojan"
	"github.com/sagernet/sing-box/protocol/tuic"
	"github.com/sagernet/sing-box/protocol/vless"
	"github.com/sagernet/sing-box/protocol/vmess"
	"github.com/sagernet/sing/common/auth"
)

var (
	_ adapter.UpdatableInbound[option.VMessUser]     = (*vmess.Inbound)(nil)
	_ adapter.UpdatableInbound[option.VLESSUser]     = (*vless.Inbound)(nil)
	_ adapter.UpdatableInbound[option.TrojanUser]    = (*trojan.Inbound)(nil)
	_ adapter.UpdatableInbound[option.Hysteria2User] = (*hysteria2.Inbound)(nil)
	_ adapter.UpdatableInbound[option.TUICUser]      = (*tuic.Inbound)(nil)
	_ adapter.UpdatableInbound[option.AnyTLSUser]    = (*anytls.Inbound)(nil)
	_ adapter.UpdatableInbound[option.MieruUser]     = (*mieru.Inbound)(nil)
	_ adapter.UpdatableInbound[auth.User]            = (*naive.Inbound)(nil)
	_ adapter.UpdatableInbound[auth.User]            = (*socks.Inbound)(nil)
	_ adapter.UpdatableInbound[auth.User]            = (*http.Inbound)(nil)
	_ adapter.UpdatableInbound[auth.User]            = (*mixed.Inbound)(nil)
	_ adapter.UpdatableShadowsocksInbound            = (*shadowsocks.MultiInbound)(nil)
)
