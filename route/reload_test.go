package route_test

import (
	"fmt"
	"sync"
	"testing"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/json"
)

func TestUpdateRulesKeepsActiveRuleSetsOnFailure(t *testing.T) {
	ctx := include.Context(t.Context())
	parse := func(data string) option.Options {
		t.Helper()
		opts, err := json.UnmarshalExtendedContext[option.Options](ctx, []byte(data))
		if err != nil {
			t.Fatal(err)
		}
		return opts
	}
	instance, err := box.New(box.Options{
		Context: ctx,
		Options: parse(`{"log":{"disabled":true},"outbounds":[{"type":"direct","tag":"direct"}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := instance.Start(); err != nil {
		t.Fatal(err)
	}
	defer instance.Close()
	router := instance.Router()
	replace := func(domain string) error {
		options := parse(fmt.Sprintf(`{"route":{
			"rules":[{"rule_set":"group","outbound":"direct"}],
			"rule_set":[{"tag":"group","type":"inline","rules":[{"domain":%q}]}]
		}}`, domain))
		return router.UpdateRules(options.Route.Rules, options.Route.RuleSet)
	}
	if err := replace("first.test"); err != nil {
		t.Fatal(err)
	}
	originalSet, ok := router.RuleSet("group")
	if !ok {
		t.Fatal("missing initial rule set")
	}
	originalRule := router.Rules()[0]
	matches := func(domain string) bool {
		return router.Rules()[0].Match(&adapter.InboundContext{Domain: domain})
	}
	if !matches("first.test") || matches("second.test") {
		t.Fatal("initial rule set does not match the configured domain")
	}
	bad := parse(`{"route":{"rules":[{"rule_set":"group","outbound":"direct"}]}}`)
	if err := router.UpdateRules(bad.Route.Rules, nil); err == nil {
		t.Fatal("missing rule set accepted")
	}
	if set, ok := router.RuleSet("group"); !ok || set != originalSet || router.Rules()[0] != originalRule || !matches("first.test") {
		t.Fatal("failed update changed active rules")
	}
	var readers sync.WaitGroup
	stop := make(chan struct{})
	defer func() {
		close(stop)
		readers.Wait()
	}()
	readers.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			router.PreMatch(adapter.InboundContext{Domain: "first.test"}, nil)
			if _, found := router.RuleSet("group"); !found || len(router.Rules()) != 1 {
				t.Error("incomplete rules observed during replacement")
				return
			}
		}
	})
	for range 3 {
		if err := replace("second.test"); err != nil {
			t.Fatal(err)
		}
	}
	if matches("first.test") || !matches("second.test") {
		t.Fatal("updated rule references the old set")
	}
}
