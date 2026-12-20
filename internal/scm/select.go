package scm

import (
	"fmt"
	"sort"
)

// Decision explains why a profile was ranked or rejected.
type Decision struct {
	Profile  Profile `json:"profile"`
	Rank     int     `json:"rank"` // 0 = rejected
	Rejected string  `json:"rejected,omitempty"`
}

// Plan is the ordered list of profiles to try for one request, plus the
// rejected ones with their reason (shown in the connection center).
type Plan struct {
	Try       []Profile  `json:"try"`
	Decisions []Decision `json:"decisions"`
}

// Best is the first profile to try, ok=false when none is usable.
func (p Plan) Best() (Profile, bool) {
	if len(p.Try) == 0 {
		return Profile{}, false
	}
	return p.Try[0], true
}

// Why summarises the rejections for an error message.
func (p Plan) Why() string {
	if len(p.Decisions) == 0 {
		return "no connection profile configured"
	}
	s := ""
	for _, d := range p.Decisions {
		if d.Rejected != "" {
			if s != "" {
				s += "; "
			}
			s += fmt.Sprintf("%s: %s", d.Profile.Type, d.Rejected)
		}
	}
	return s
}

func typeRank(order []Type, t Type) int {
	if len(order) == 0 {
		order = AllTypes
	}
	for i, x := range order {
		if x == t {
			return i
		}
	}
	return len(order) + 1
}

// rejectReason applies mode, security, licence, availability, operation
// and health rules. Order matters only for the message shown.
func rejectReason(p Profile, pol Policy, op Op, h *Health) string {
	tr, known := Transports[p.Type]
	switch {
	case !known:
		return "unknown connection type"
	case !p.Enabled:
		return "disabled"
	case tr.Availability == Pending:
		return "not available in this version"
	}
	switch pol.Mode {
	case ModeManual:
		if p.ID != pol.Pinned {
			return "manual mode uses another profile"
		}
	case ModeLocalOnly:
		if tr.Remote {
			return "local only"
		}
	case ModeRemoteOnly:
		if !tr.Remote {
			return "remote only"
		}
	case ModeP2POnly:
		if p.Type != ManufacturerP2P {
			return "manufacturer P2P only"
		}
	case ModeVPNOnly:
		if p.Type != VPN {
			return "VPN only"
		}
	}
	if tr.Relayed && (!pol.AllowRelay || pol.Mode == ModeNoRelay) {
		return "relay not allowed"
	}
	if pol.RequireEncryption && tr.Remote && !tr.Encrypted && !p.HTTPS {
		return "unencrypted over the internet"
	}
	if p.Entitlement != "" && !pol.Entitlements[p.Entitlement] {
		return "requires license: " + p.Entitlement
	}
	for _, u := range p.Unsupported {
		if u == op {
			return "cannot do " + string(op)
		}
	}
	if h != nil {
		if ok, why := h.usable(p.ID); !ok {
			return why
		}
	}
	return ""
}

// Select ranks a device's profiles for an operation. Ranking: pinned
// profile first in preferred mode, then explicit priority, then type order
// (policy or default), then measured latency, then last success.
// Latency only breaks ties: a faster method never beats a preferred one.
func Select(profiles []Profile, pol Policy, op Op, h *Health) Plan {
	var plan Plan
	var ok []Profile
	for _, p := range profiles {
		if why := rejectReason(p, pol, op, h); why != "" {
			plan.Decisions = append(plan.Decisions, Decision{Profile: p, Rejected: why})
			continue
		}
		ok = append(ok, p)
	}
	lat := func(p Profile) int64 {
		if h != nil {
			if l := h.Snapshot(p.ID).Latency; l > 0 {
				return int64(l)
			}
		}
		if p.AvgLatency > 0 {
			return int64(p.AvgLatency)
		}
		return 1 << 62
	}
	sort.SliceStable(ok, func(i, j int) bool {
		a, b := ok[i], ok[j]
		if pol.Mode == ModePreferred && (a.ID == pol.Pinned) != (b.ID == pol.Pinned) {
			return a.ID == pol.Pinned
		}
		pa, pb := a.Priority, b.Priority
		if pa == 0 {
			pa = 1000
		}
		if pb == 0 {
			pb = 1000
		}
		if pa != pb {
			return pa < pb
		}
		if ra, rb := typeRank(pol.Order, a.Type), typeRank(pol.Order, b.Type); ra != rb {
			return ra < rb
		}
		if la, lb := lat(a), lat(b); la != lb {
			return la < lb
		}
		return a.LastOK.After(b.LastOK)
	})
	for i, p := range ok {
		plan.Decisions = append(plan.Decisions, Decision{Profile: p, Rank: i + 1})
	}
	sort.SliceStable(plan.Decisions, func(i, j int) bool {
		ri, rj := plan.Decisions[i].Rank, plan.Decisions[j].Rank
		if (ri == 0) != (rj == 0) {
			return ri != 0
		}
		return ri < rj
	})
	plan.Try = ok
	return plan
}

// ShouldSwitch decides whether an active, healthy session on `active`
// should move to `best`. It only moves when best is preferred by policy
// AND has been stable for the switch-back period: a working video session
// is never interrupted for a marginal gain or a flapping link.
func ShouldSwitch(active Profile, activeHealthy bool, plan Plan, h *Health) (Profile, bool) {
	best, ok := plan.Best()
	if !ok || best.ID == active.ID {
		return Profile{}, false
	}
	if !activeHealthy {
		return best, true
	}
	rank := map[string]int{}
	for i, p := range plan.Try {
		rank[p.ID] = i
	}
	ra, inPlan := rank[active.ID]
	if inPlan && ra == 0 {
		return Profile{}, false
	}
	if inPlan && h != nil && !h.stable(best.ID) {
		return Profile{}, false
	}
	return best, true
}
