package anytls

import (
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common"

	anytls "github.com/anytls/sing-anytls"
)

func (h *Inbound) UpdateUsers(users []option.AnyTLSUser) error {
	service, err := anytls.NewService(anytls.ServiceConfig{
		Users:         common.Map(users, func(u option.AnyTLSUser) anytls.User { return anytls.User(u) }),
		PaddingScheme: h.paddingScheme,
		Handler:       (*inboundHandler)(h),
		Logger:        h.logger,
	})
	if err != nil {
		return err
	}
	h.service.Store(service)
	return nil
}
