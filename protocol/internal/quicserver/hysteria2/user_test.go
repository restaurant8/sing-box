package hysteria2

import (
	"sync"
	"testing"
)

func TestUpdateUsersPreservesRemainingIdentity(t *testing.T) {
	var service Service[string]
	service.UpdateUsers([]string{"b"}, []string{"pb"})
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 300 {
			service.UpdateUsers([]string{"a", "b"}, []string{"pa", "pb"})
			service.UpdateUsers([]string{"b"}, []string{"pb"})
		}
	})
	for range 600 {
		if user, ok := service.lookupUser("pb"); !ok || user != "b" {
			t.Errorf("wrong identity during replacement: %q", user)
			break
		}
	}
	wg.Wait()
	if _, ok := service.lookupUser("pa"); ok {
		t.Fatal("removed user is still active")
	}
}
