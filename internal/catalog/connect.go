package catalog

import (
	"context"
	"sync"
	"time"

	"github.com/ammarnabileg/nvr/internal/provider"
	"github.com/ammarnabileg/nvr/internal/scm"
)

// Connector routes every device connection through the Smart Connection
// Manager. With one profile per device (the default after migration) the
// endpoint is exactly the device's own address and nothing is probed, so
// behaviour is unchanged. With several, the first reachable profile in
// policy order is used and the choice is cached briefly so that 64 tiles
// opening at once do not probe 64 times.
type Connector struct {
	Mgr  *scm.Manager
	Repo scm.Repo
	TTL  time.Duration // how long a choice is reused; 0 = 10s

	mu    sync.Mutex
	cache map[string]choice // deviceID|op
}

type choice struct {
	p   scm.Profile
	exp time.Time
}

// NewConnector uses the service's database.
func (s *Service) NewConnector() *Connector {
	return &Connector{Mgr: scm.NewManager(), Repo: scm.Repo{DB: s.db}}
}

// Forget drops cached choices for a device (after profile/policy edits).
func (c *Connector) Forget(deviceID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := range c.cache {
		if len(k) > len(deviceID) && k[:len(deviceID)+1] == deviceID+"|" {
			delete(c.cache, k)
		}
	}
}

// ForgetAll drops every cached choice (after a global policy change).
func (c *Connector) ForgetAll() {
	c.mu.Lock()
	c.cache = nil
	c.mu.Unlock()
}

// ReportFailure tells the manager that a stream over the route chosen for
// a device and operation dropped, so the next attempt re-plans instead of
// reusing the cached choice (the failed profile then backs off and the
// next one in policy order is tried). With a single profile this only
// clears the cache.
func (c *Connector) ReportFailure(deviceID string, op scm.Op, err error) {
	key := deviceID + "|" + string(op)
	c.mu.Lock()
	ch, ok := c.cache[key]
	delete(c.cache, key)
	c.mu.Unlock()
	if ok && err != nil {
		c.Mgr.Health.Failure(ch.p.ID, err)
		c.Repo.RecordResult(ch.p.ID, false, 0, string(scm.Classify(err))+": "+err.Error())
	}
}

// ResetDevice unblocks a device's profiles after its password or pinned
// certificate changed.
func (c *Connector) ResetDevice(deviceID string) {
	if ps, err := c.Repo.Profiles(deviceID); err == nil {
		for _, p := range ps {
			c.Mgr.Health.ResetAuth(p.ID)
		}
	}
	c.Forget(deviceID)
}

// Route returns the profile to use for a device and operation.
func (c *Connector) Route(ctx context.Context, deviceID string, op scm.Op) (scm.Profile, error) {
	key := deviceID + "|" + string(op)
	c.mu.Lock()
	if ch, ok := c.cache[key]; ok && time.Now().Before(ch.exp) {
		c.mu.Unlock()
		return ch.p, nil
	}
	c.mu.Unlock()

	profiles, err := c.Repo.Profiles(deviceID)
	if err != nil {
		return scm.Profile{}, err
	}
	pol := c.Repo.Policy(deviceID)
	plan := scm.Select(profiles, pol, op, c.Mgr.Health)
	var pick scm.Profile
	switch {
	case len(plan.Try) == 0:
		// Every profile is backing off or blocked: still hand the best
		// policy-allowed one to the connector, which reports the real
		// error (and its own retry loop keeps going) instead of the app
		// refusing on a stale health verdict.
		loose := scm.Select(profiles, pol, op, nil)
		if len(loose.Try) == 0 {
			return scm.Profile{}, provider.Errorf(provider.KindNotSupported, scm.ErrNoRoute, "%s", plan.Why())
		}
		pick = loose.Try[0]
	case len(plan.Try) == 1:
		pick = plan.Try[0]
	default:
		p, _, err := c.Mgr.Do(ctx, profiles, pol, op, func(ctx context.Context, p scm.Profile) error {
			_, err := c.Mgr.Probe(ctx, p)
			return err
		})
		if err != nil {
			pick = plan.Try[0] // none answered: let the connector report why
		} else {
			pick = p
		}
		for _, d := range plan.Try {
			st := c.Mgr.Health.Snapshot(d.ID)
			if st.Last == scm.FailNone && !st.LastOK.IsZero() {
				c.Repo.RecordResult(d.ID, true, st.Latency, "")
			} else if st.Last != scm.FailNone {
				c.Repo.RecordResult(d.ID, false, 0, string(st.Last)+": "+st.LastErr)
			}
		}
	}
	ttl := c.TTL
	if ttl == 0 {
		ttl = 10 * time.Second
	}
	c.mu.Lock()
	if c.cache == nil {
		c.cache = map[string]choice{}
	}
	c.cache[key] = choice{pick, time.Now().Add(ttl)}
	c.mu.Unlock()
	return pick, nil
}

// apply puts a profile's endpoint into a connector config. Cloud methods
// have no endpoint here; they never reach this point while pending.
func apply(cfg provider.DeviceConfig, p scm.Profile) provider.DeviceConfig {
	if p.Host != "" {
		cfg.Host = p.Host
	}
	if p.HTTPPort != 0 {
		cfg.HTTPPort = p.HTTPPort
	}
	if p.RTSPPort != 0 {
		cfg.RTSPPort = p.RTSPPort
	}
	cfg.HTTPS = p.HTTPS
	return cfg
}

// ConfigFor resolves the connector config for an operation, through the
// connection manager when one is attached.
func (s *Service) ConfigFor(d Device, op scm.Op) (provider.DeviceConfig, error) {
	cfg, err := s.baseConfig(d)
	if err != nil || s.Conn == nil {
		return cfg, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	p, err := s.Conn.Route(ctx, d.ID, op)
	if err != nil {
		return provider.DeviceConfig{}, err
	}
	return apply(cfg, p), nil
}
