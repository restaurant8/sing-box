package vmess

import (
	"slices"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-vmess"
	"github.com/sagernet/sing/common"
)

func (h *Inbound) UpdateUsers(users []option.VMessUser) error {
	h.updateMu.Lock()
	defer h.updateMu.Unlock()
	return h.updateUsers(users)
}

func (h *Inbound) DelUsers(uuids []string) error {
	h.updateMu.Lock()
	defer h.updateMu.Unlock()
	remove := make(map[string]bool, len(uuids))
	for _, id := range uuids {
		remove[id] = true
	}
	return h.updateUsers(common.Filter(h.users, func(u option.VMessUser) bool { return !remove[u.UUID] }))
}

func (h *Inbound) startService() error {
	h.updateMu.Lock()
	defer h.updateMu.Unlock()
	if err := h.service.Load().Start(); err != nil {
		return err
	}
	h.started = true
	return nil
}

func (h *Inbound) closeService() error {
	h.updateMu.Lock()
	defer h.updateMu.Unlock()
	h.started = false
	return h.service.Load().Close()
}

func (h *Inbound) updateUsers(users []option.VMessUser) error {
	service := vmess.NewService[inbound.User](adapter.NewUpstreamContextHandler(h.newConnectionEx, h.newPacketConnectionEx), h.serviceOptions...)
	err := service.UpdateUsers(common.MapIndexed(users, func(index int, user option.VMessUser) inbound.User {
		return inbound.User{Index: index, Name: user.Name}
	}), common.Map(users, func(it option.VMessUser) string {
		return it.UUID
	}), common.Map(users, func(it option.VMessUser) int {
		return it.AlterId
	}))
	if err != nil {
		return err
	}
	if h.started {
		if err := service.Start(); err != nil {
			return err
		}
	}
	h.users = slices.Clone(users)
	if previous := h.service.Swap(service); previous != nil && h.started {
		// Close stops the old legacy-ID ticker, leaving existing streams alone.
		return previous.Close()
	}
	return nil
}
