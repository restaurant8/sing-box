package naive

import (
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing/common/auth"
)

func (h *Inbound) UpdateUsers(users []auth.User) error {
	h.authenticator.Store(inbound.UpdatedAuthenticator(users))
	return nil
}
