package shadowsocks

import (
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common"
)

func (h *MultiInbound) UpdateUsersByOptions(users []option.ShadowsocksUser) error {
	return h.UpdateUsers(common.Map(users, func(user option.ShadowsocksUser) string {
		return user.Name
	}), common.Map(users, func(user option.ShadowsocksUser) string {
		return user.Password
	}))
}
