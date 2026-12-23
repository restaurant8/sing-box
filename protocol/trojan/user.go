package trojan

import (
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/transport/trojan"
	"github.com/sagernet/sing/common"
)

func (h *Inbound) UpdateUsers(users []option.TrojanUser) error {
	service := trojan.NewService[inbound.User](adapter.NewUpstreamContextHandler(h.newConnection, h.newPacketConnection), h.fallbackHandler, h.logger)
	err := service.UpdateUsers(common.MapIndexed(users, func(index int, user option.TrojanUser) inbound.User {
		return inbound.User{Index: index, Name: user.Name}
	}), common.Map(users, func(it option.TrojanUser) string {
		return it.Password
	}))
	if err != nil {
		return err
	}
	h.service.Store(service)
	return nil
}
