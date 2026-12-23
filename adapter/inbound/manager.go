package inbound

import (
	"context"
	"os"
	"slices"
	"sync"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
	E "github.com/sagernet/sing/common/exceptions"
)

var _ adapter.InboundManager = (*Manager)(nil)

type Manager struct {
	lifecycle    sync.Mutex
	scopes       map[string]*adapter.Scope
	started      bool
	closed       bool
	registry     adapter.InboundRegistry
	endpoint     adapter.EndpointManager
	access       sync.Mutex
	inbounds     []adapter.Inbound
	inboundByTag map[string]adapter.Inbound
}

func NewManager(registry adapter.InboundRegistry, endpoint adapter.EndpointManager) *Manager {
	return &Manager{
		scopes:       make(map[string]*adapter.Scope),
		registry:     registry,
		endpoint:     endpoint,
		inboundByTag: make(map[string]adapter.Inbound),
	}
}

func (m *Manager) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	m.lifecycle.Lock()
	defer m.lifecycle.Unlock()
	if m.closed {
		return os.ErrClosed
	}
	if stage == adapter.StartStateInitialize {
		scope.Add(m.Close)
	}
	for _, inbound := range m.inbounds {
		if err := startInbound(m.scopes[inbound.Tag()], inbound, stage); err != nil {
			return err
		}
	}
	if stage == adapter.StartStateStarted {
		m.started = true
	}
	return nil
}

func startInbound(scope *adapter.Scope, inbound adapter.Inbound, stage adapter.StartStage) error {
	name := "inbound/" + inbound.Type() + "[" + inbound.Tag() + "]"
	return scope.Start(name, inbound, stage)
}

func (m *Manager) Inbounds() []adapter.Inbound {
	m.access.Lock()
	defer m.access.Unlock()
	return slices.Clone(m.inbounds)
}

func (m *Manager) Get(tag string) (adapter.Inbound, bool) {
	m.access.Lock()
	inbound, found := m.inboundByTag[tag]
	m.access.Unlock()
	if found {
		return inbound, true
	}
	return m.endpoint.Get(tag)
}

func (m *Manager) Create(ctx context.Context, router adapter.Router, logger log.ContextLogger, tag string, outboundType string, options any) error {
	m.lifecycle.Lock()
	defer m.lifecycle.Unlock()
	if m.closed {
		return os.ErrClosed
	}
	if _, loaded := m.inboundByTag[tag]; loaded {
		return E.New("duplicate inbound tag: ", tag)
	}
	inbound, err := m.registry.Create(ctx, router, logger, tag, outboundType, options)
	if err != nil {
		return err
	}
	// Each inbound owns its resources so a single listener can be replaced
	// without cancelling established streams or retaining old scope callbacks.
	child := adapter.NewScope(ctx, logger)
	if m.started {
		for _, stage := range adapter.ListStartStages {
			if err := startInbound(child, inbound, stage); err != nil {
				child.Close()
				return err
			}
		}
	}
	m.access.Lock()
	defer m.access.Unlock()
	m.inbounds = append(m.inbounds, inbound)
	m.inboundByTag[tag] = inbound
	m.scopes[tag] = child
	return nil
}

func (m *Manager) Remove(tag string) error {
	m.lifecycle.Lock()
	defer m.lifecycle.Unlock()
	child, ok := m.scopes[tag]
	if !ok {
		return os.ErrNotExist
	}
	delete(m.scopes, tag)
	m.access.Lock()
	delete(m.inboundByTag, tag)
	m.inbounds = slices.DeleteFunc(m.inbounds, func(in adapter.Inbound) bool { return in.Tag() == tag })
	m.access.Unlock()
	return child.Close()
}

func (m *Manager) Close() error {
	m.lifecycle.Lock()
	defer m.lifecycle.Unlock()
	if m.closed {
		return nil
	}
	m.closed = true
	var errors []error
	for _, in := range slices.Backward(m.inbounds) {
		errors = append(errors, m.scopes[in.Tag()].Close())
	}
	return E.Errors(errors...)
}
