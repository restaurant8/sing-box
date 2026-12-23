package inbound

import (
	"testing"

	"github.com/sagernet/sing/common/auth"
)

func TestEmptyUpdateRejectsAllUsers(t *testing.T) {
	old := UpdatedAuthenticator([]auth.User{{Username: "user", Password: "pass"}})
	next := UpdatedAuthenticator(nil)
	if next == nil || next.Verify("user", "pass") || next.Verify("", "") {
		t.Fatal("empty update must not disable authentication")
	}
	if !old.Verify("user", "pass") {
		t.Fatal("previous authentication snapshot changed")
	}
}
