package scm

import (
	"math/rand"
	"sync"
	"time"

	"github.com/ammarnabileg/nvr/internal/provider"
)

// Failure classes decide how a profile is retried.
type Failure string

const (
	FailNone        Failure = ""
	FailTimeout     Failure = "timeout"     // network: retried with backoff
	FailUnreachable Failure = "unreachable" // network: retried with backoff
	FailAuth        Failure = "auth"        // wrong credentials: NOT retried until they change
	FailPermission  Failure = "permission"  // account may not: not retried for this op
	FailUnsupported Failure = "unsupported" // method cannot do the op
	FailSessionCap  Failure = "session_limit"
	FailSecurity    Failure = "security" // TLS pin mismatch: never retried automatically
	FailOther       Failure = "other"
)

// Classify maps a connector error to a failure class.
func Classify(err error) Failure {
	if err == nil {
		return FailNone
	}
	switch provider.KindOf(err) {
	case provider.KindAuth:
		return FailAuth
	case provider.KindPermission:
		return FailPermission
	case provider.KindNotSupported:
		return FailUnsupported
	case provider.KindSessionLimit:
		return FailSessionCap
	case provider.KindSecurity:
		return FailSecurity
	case provider.KindOffline:
		return FailUnreachable
	}
	if ne, ok := err.(interface{ Timeout() bool }); ok && ne.Timeout() {
		return FailTimeout
	}
	return FailOther
}

// Tuning of the failover behaviour.
type Tuning struct {
	BaseBackoff   time.Duration // first retry delay
	MaxBackoff    time.Duration
	TripAfter     int           // consecutive failures that open the circuit
	OpenFor       time.Duration // how long an open circuit refuses the profile
	SwitchBackFor time.Duration // a recovered preferred profile must stay healthy this long
	LatencyAlpha  float64       // EWMA weight of a new latency sample
}

func DefaultTuning() Tuning {
	return Tuning{
		BaseBackoff:   2 * time.Second,
		MaxBackoff:    2 * time.Minute,
		TripAfter:     3,
		OpenFor:       60 * time.Second,
		SwitchBackFor: 2 * time.Minute,
		LatencyAlpha:  0.3,
	}
}

// State of one profile as the health tracker sees it.
type State struct {
	Consecutive  int           `json:"consecutive"`
	Last         Failure       `json:"last"`
	LastErr      string        `json:"lastErr"`
	RetryAt      time.Time     `json:"retryAt"`   // backoff: not before
	OpenUntil    time.Time     `json:"openUntil"` // circuit open until
	AuthBlocked  bool          `json:"authBlocked"`
	HealthySince time.Time     `json:"healthySince"`
	Latency      time.Duration `json:"latency"`
	LastOK       time.Time     `json:"lastOk"`
}

// Health tracks every profile's state. Safe for concurrent use.
type Health struct {
	mu    sync.Mutex
	t     Tuning
	now   func() time.Time
	rnd   func() float64
	state map[string]*State
}

func NewHealth(t Tuning) *Health {
	return &Health{t: t, now: time.Now, rnd: rand.Float64, state: map[string]*State{}}
}

func (h *Health) get(id string) *State {
	s := h.state[id]
	if s == nil {
		s = &State{}
		h.state[id] = s
	}
	return s
}

// Snapshot returns a copy of a profile's state.
func (h *Health) Snapshot(id string) State {
	h.mu.Lock()
	defer h.mu.Unlock()
	return *h.get(id)
}

// Success records a working connection and its setup latency.
func (h *Health) Success(id string, latency time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.get(id)
	now := h.now()
	if s.Consecutive > 0 || s.HealthySince.IsZero() {
		s.HealthySince = now
	}
	s.Consecutive, s.Last, s.LastErr = 0, FailNone, ""
	s.RetryAt, s.OpenUntil, s.AuthBlocked = time.Time{}, time.Time{}, false
	s.LastOK = now
	if latency > 0 {
		if s.Latency == 0 {
			s.Latency = latency
		} else {
			a := h.t.LatencyAlpha
			s.Latency = time.Duration(a*float64(latency) + (1-a)*float64(s.Latency))
		}
	}
}

// Failure records a failed attempt. Network failures back off
// exponentially (with jitter) and trip the circuit after TripAfter in a
// row; credential and security failures block the profile until
// ResetAuth (new password / re-pinned certificate).
func (h *Health) Failure(id string, err error) Failure {
	f := Classify(err)
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.get(id)
	now := h.now()
	s.Last, s.HealthySince = f, time.Time{}
	if err != nil {
		s.LastErr = err.Error()
	}
	switch f {
	case FailAuth, FailSecurity:
		s.AuthBlocked = true
		return f
	case FailUnsupported, FailPermission:
		return f // a property of the op, not of the link: no backoff
	}
	s.Consecutive++
	d := h.t.BaseBackoff << (s.Consecutive - 1)
	if d > h.t.MaxBackoff || d <= 0 {
		d = h.t.MaxBackoff
	}
	d = time.Duration(float64(d) * (0.8 + 0.4*h.rnd())) // ±20% jitter
	s.RetryAt = now.Add(d)
	if s.Consecutive >= h.t.TripAfter {
		s.OpenUntil = now.Add(h.t.OpenFor)
	}
	return f
}

// ResetAuth unblocks a profile after its credentials or pin changed.
func (h *Health) ResetAuth(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.get(id)
	s.AuthBlocked = false
	s.Consecutive, s.RetryAt, s.OpenUntil = 0, time.Time{}, time.Time{}
}

// usable reports whether a profile may be tried now and why not.
func (h *Health) usable(id string) (bool, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.get(id)
	now := h.now()
	switch {
	case s.AuthBlocked && s.Last == FailSecurity:
		return false, "certificate changed: re-trust the device"
	case s.AuthBlocked:
		return false, "credentials rejected: update the password"
	case now.Before(s.OpenUntil):
		return false, "circuit open after repeated failures"
	case now.Before(s.RetryAt):
		return false, "waiting before retry"
	}
	return true, ""
}

// stable: healthy for at least SwitchBackFor (used before moving a live
// session back to a preferred profile).
func (h *Health) stable(id string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.get(id)
	return !s.HealthySince.IsZero() && h.now().Sub(s.HealthySince) >= h.t.SwitchBackFor
}
