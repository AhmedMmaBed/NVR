package scm

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"sync"
	"time"
)

// DefaultTimeout for establishing a connection when the profile sets none.
const DefaultTimeout = 6 * time.Second

// ErrNoRoute: no profile may be used for the request.
var ErrNoRoute = errors.New("no usable connection")

// Prober checks that a profile's endpoint answers, returning the setup
// latency. The default dials TCP to the HTTP port; tests replace it.
type Prober func(ctx context.Context, p Profile) (time.Duration, error)

// TCPProbe dials host:httpPort.
func TCPProbe(ctx context.Context, p Profile) (time.Duration, error) {
	if p.Host == "" {
		return 0, fmt.Errorf("profile %s has no address", p.ID)
	}
	port := p.HTTPPort
	if port == 0 {
		port = 80
		if p.HTTPS {
			port = 443
		}
	}
	start := time.Now()
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(p.Host, strconv.Itoa(port)))
	if err != nil {
		return 0, err
	}
	c.Close()
	return time.Since(start), nil
}

// Manager selects and tracks connections for every device.
type Manager struct {
	Health *Health
	Probe  Prober

	mu     sync.Mutex
	active map[string]string // deviceID+op -> profile ID last used successfully
}

func NewManager() *Manager {
	return &Manager{Health: NewHealth(DefaultTuning()), Probe: TCPProbe, active: map[string]string{}}
}

// Attempt is one try made by Do, for logs and the connection center.
type Attempt struct {
	Profile string        `json:"profile"`
	Type    Type          `json:"type"`
	Err     string        `json:"err,omitempty"`
	Class   Failure       `json:"class,omitempty"`
	Took    time.Duration `json:"took"`
}

// Do runs fn over the best usable profile, falling back to the next one
// on failure. Failures that are properties of the request (credentials,
// permission) stop the fallback: another route would fail the same way and
// hammering the device with a wrong password can lock the account.
func (m *Manager) Do(ctx context.Context, profiles []Profile, pol Policy, op Op,
	fn func(ctx context.Context, p Profile) error) (Profile, []Attempt, error) {

	plan := Select(profiles, pol, op, m.Health)
	if len(plan.Try) == 0 {
		return Profile{}, nil, fmt.Errorf("%w: %s", ErrNoRoute, plan.Why())
	}
	var tries []Attempt
	var last error
	for _, p := range plan.Try {
		if ctx.Err() != nil {
			return Profile{}, tries, ctx.Err()
		}
		to := p.Timeout
		if to <= 0 {
			to = DefaultTimeout
		}
		cctx, cancel := context.WithTimeout(ctx, to)
		start := time.Now()
		err := fn(cctx, p)
		cancel()
		a := Attempt{Profile: p.ID, Type: p.Type, Took: time.Since(start)}
		if err == nil {
			m.Health.Success(p.ID, a.Took)
			m.setActive(p.DeviceID, op, p.ID)
			return p, append(tries, a), nil
		}
		a.Err, a.Class = err.Error(), m.Health.Failure(p.ID, err)
		tries = append(tries, a)
		last = err
		if a.Class == FailAuth || a.Class == FailSecurity || a.Class == FailPermission {
			break
		}
	}
	return Profile{}, tries, last
}

// Test probes one profile now (the connection center's "Test" button),
// recording the result.
func (m *Manager) Test(ctx context.Context, p Profile) (time.Duration, error) {
	to := p.Timeout
	if to <= 0 {
		to = DefaultTimeout
	}
	cctx, cancel := context.WithTimeout(ctx, to)
	defer cancel()
	lat, err := m.Probe(cctx, p)
	if err != nil {
		m.Health.Failure(p.ID, err)
		return 0, err
	}
	m.Health.Success(p.ID, lat)
	return lat, nil
}

func (m *Manager) setActive(dev string, op Op, id string) {
	m.mu.Lock()
	m.active[dev+"|"+string(op)] = id
	m.mu.Unlock()
}

// Active is the profile last used successfully for a device and op
// (last-known-working cache).
func (m *Manager) Active(dev string, op Op) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active[dev+"|"+string(op)]
}
