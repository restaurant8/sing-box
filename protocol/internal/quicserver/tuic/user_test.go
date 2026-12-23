package tuic

import (
	"sync"
	"testing"
)

func TestUpdateUsersKeepsCredentialPairsTogether(t *testing.T) {
	var service Service[string]
	id := [16]byte{1}
	set := func(name string) { service.UpdateUsers([]string{name}, [][16]byte{id}, []string{"pw-" + name}) }
	set("a")
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 300 {
			set("b")
			set("a")
		}
	})
	for range 600 {
		user, password, ok := service.lookupUser(id)
		if !ok || password != "pw-"+user {
			t.Errorf("inconsistent credentials for %q", user)
			break
		}
	}
	wg.Wait()
	service.UpdateUsers(nil, nil, nil)
	if _, _, ok := service.lookupUser(id); ok {
		t.Fatal("removed user is still active")
	}
}
