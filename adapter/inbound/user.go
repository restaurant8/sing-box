package inbound

import (
	"strconv"

	"github.com/sagernet/sing/common/auth"
)

// User travels with an authenticated connection, even when a later update
// removes or reorders the users in the inbound.
type User struct {
	Index int
	Name  string
}

// Protocol services include the existing user in duplicate-credential errors.
func (u User) String() string {
	if u.Name != "" {
		return u.Name
	}
	return strconv.Itoa(u.Index)
}

// An explicitly emptied list must deny access. A nil authenticator would
// switch a SOCKS or HTTP listener to unauthenticated access.
func UpdatedAuthenticator(users []auth.User) *auth.Authenticator {
	if len(users) == 0 {
		return &auth.Authenticator{}
	}
	return auth.NewAuthenticator(users)
}
