package route

import (
	"os"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/service"
)

// Resolve references against the candidate sets while rules are being built.
// Publishing the candidate in the shared service registry would allow a failed
// reload to change how active connections are routed.
type ruleLookup struct {
	adapter.Router
	sets map[string]adapter.RuleSet
}

func (r *ruleLookup) RuleSet(tag string) (adapter.RuleSet, bool) {
	set, ok := r.sets[tag]
	return set, ok
}

func (r *Router) UpdateRules(rules []option.Rule, ruleSets []option.RuleSet) error {
	r.reloadMu.Lock()
	defer r.reloadMu.Unlock()
	if r.ruleScope == nil {
		return os.ErrClosed
	}

	scope := adapter.NewScope(r.ctx, r.logger)
	committed := false
	defer func() {
		if !committed {
			scope.Close()
		}
	}()
	lookup := &ruleLookup{Router: r, sets: make(map[string]adapter.RuleSet)}
	next := &Router{
		ctx:          service.ContextWith[adapter.Router](service.ExtendContext(scope.Context()), lookup),
		logger:       r.logger,
		outbound:     r.outbound,
		dnsTransport: r.dnsTransport,
		ruleSetMap:   lookup.sets,
	}
	err := next.Initialize(rules, ruleSets)
	for _, set := range next.ruleSets {
		scope.Add(set.Close)
	}
	if err != nil {
		return err
	}
	if err := next.ValidateRuleActions(); err != nil {
		return err
	}
	if err := next.startRuleSets(scope); err != nil {
		return err
	}
	if err := next.startRules(scope); err != nil {
		return err
	}
	for _, set := range next.ruleSets {
		set.RegisterCallback(func(adapter.RuleSet) { r.updateRuleSetNeedFindProcess() })
		set.Cleanup()
	}

	// Wait for in-flight matches only at the commit point. Building and
	// downloading replacement sets never holds the reader lock.
	r.rulesMu.Lock()
	previous := r.ruleScope
	r.rules, r.ruleSets, r.ruleSetMap = next.rules, next.ruleSets, next.ruleSetMap
	r.ruleScope, r.ruleSetUpdater = scope, next.ruleSetUpdater
	r.rulesMu.Unlock()
	committed = true
	r.updateRuleSetNeedFindProcess()
	if next.ruleSetUpdater != nil {
		next.ruleSetUpdater.Start()
	}
	if err := previous.Close(); err != nil {
		r.logger.Warn("close previous rules: ", err)
	}
	return nil
}

func (r *Router) closeRules() error {
	r.reloadMu.Lock()
	defer r.reloadMu.Unlock()
	r.rulesMu.Lock()
	previous := r.ruleScope
	r.ruleScope = nil
	r.rules, r.ruleSets, r.ruleSetMap = nil, nil, nil
	r.rulesMu.Unlock()
	if previous != nil {
		return previous.Close()
	}
	return nil
}
