package tenant

import (
	"context"
	"sync"
	"time"

	"github.com/masion/textai/internal/hub"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/store"
)

// Database states reported to the company console and the platform overview.
//
// A company that never configured its own database keeps the built-in SQLite
// file: that is the `sqlite` state and it is always considered available. A
// company that did configure one is `online` while reachable, `degraded` after
// a stray failure and `down` once the failures pass the threshold.
const (
	DBStateSQLite   = "sqlite"
	DBStateOnline   = "online"
	DBStateDegraded = "degraded"
	DBStateDown     = "down"
)

// dbHealthTuning controls how quickly a dedicated database is declared down and
// how often an operator is reminded while it stays down.
const (
	// dbProbeInterval is how often every dedicated database is pinged. The
	// probe is only a backstop: a failing request reports the outage at once.
	dbProbeInterval = 30 * time.Second
	// dbDownThreshold is how many consecutive failures make the state `down`.
	// A single failure only drops it to `degraded`, so a blip does not raise
	// the alarm.
	dbDownThreshold = 3
	// dbAlertCooldown is the quiet period between two reminders while the
	// database stays down. A state transition always alerts; further alerts
	// within the window are suppressed so a flapping server cannot spam the
	// consoles.
	dbAlertCooldown = 5 * time.Minute
	// dbProbeTimeout bounds one probe ping.
	dbProbeTimeout = 10 * time.Second
)

// dbDownMessage is the wording shown to operators when the dedicated database
// is unreachable. It is deliberately free of internal detail (host, driver,
// error text) so nothing about the topology leaks into the console.
const dbDownMessage = "数据库连接异常，消息可能无法收发，请检查数据库配置或联系平台"

// DBStatus is the health snapshot of one company's database, surfaced by the
// company console and the platform overview.
type DBStatus struct {
	// Driver is empty for the built-in SQLite file, otherwise "postgres" or
	// "mysql".
	Driver string `json:"driver"`
	// State is one of DBState*.
	State string `json:"state"`
	// Available is false only while the state is `down`.
	Available bool `json:"available"`
	// Message is a short, sanitised explanation shown to operators.
	Message   string    `json:"message,omitempty"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// dbHealth tracks the reachability of one company's dedicated database and
// broadcasts every state change to the company's live connections. The
// built-in SQLite path has no dedicated database to watch, so a monitor with an
// empty driver stays inert.
type dbHealth struct {
	label  string
	driver string // "" for the built-in SQLite file
	st     *store.Store
	hub    *hub.Hub

	mu        sync.Mutex
	state     string
	failures  int
	message   string
	updatedAt time.Time
	// lastAlert is when the last broadcast went out, used to rate-limit
	// repeated reminders while the state is unchanged.
	lastAlert time.Time
}

// newDBHealth builds the monitor for one company. The driver empty means the
// company uses its local SQLite file and there is nothing to probe.
func newDBHealth(label, driver string, st *store.Store, h *hub.Hub) *dbHealth {
	state := DBStateSQLite
	if driver != "" {
		state = DBStateOnline
	}
	return &dbHealth{
		label:     label,
		driver:    driver,
		st:        st,
		hub:       h,
		state:     state,
		updatedAt: time.Now().UTC(),
	}
}

// RecordError is installed as the store error hook. It is notified on every
// failed statement; only connection-class failures move the state, so a
// business error (a unique violation, a missing row) never raises the alarm.
func (d *dbHealth) RecordError(err error) {
	if d.driver == "" || !store.IsConnectionError(err) {
		return
	}
	d.mu.Lock()
	d.failures++
	failures := d.failures
	d.mu.Unlock()

	if failures >= dbDownThreshold {
		d.transition(DBStateDown, dbDownMessage)
		return
	}
	// One-off failure: degraded, no persistent banner yet.
	d.transition(DBStateDegraded, dbDownMessage)
}

// RecordSuccess clears the failure streak and, when the database had been
// marked degraded or down, restores the online state and tells the consoles the
// connection is back.
func (d *dbHealth) RecordSuccess() {
	if d.driver == "" {
		return
	}
	d.mu.Lock()
	d.failures = 0
	d.mu.Unlock()
	d.transition(DBStateOnline, "")
}

// markDown forces the state to `down` without waiting for the failure
// threshold. It is used when the database is already known unreachable, e.g.
// the very first probe at boot.
func (d *dbHealth) markDown(message string) {
	if d.driver == "" {
		return
	}
	d.mu.Lock()
	d.failures = dbDownThreshold
	d.mu.Unlock()
	if message == "" {
		message = dbDownMessage
	}
	d.transition(DBStateDown, message)
}

// transition moves to a new state and broadcasts it when appropriate: always on
// a change, and otherwise at most once per cooldown so a still-down database
// keeps reminding without flooding the consoles.
func (d *dbHealth) transition(state, message string) {
	now := time.Now().UTC()
	d.mu.Lock()
	prev := d.state
	d.state = state
	if state == DBStateOnline {
		d.message = ""
	} else if message != "" {
		d.message = message
	}
	d.updatedAt = now

	changed := state != prev
	reminder := !changed && state != DBStateOnline && now.Sub(d.lastAlert) >= dbAlertCooldown
	if changed || reminder {
		d.lastAlert = now
	}
	driver, msg := d.driver, d.message
	d.mu.Unlock()

	if changed || reminder {
		d.broadcast(driver, state, msg)
	}
}

// broadcast pushes the new state to every live connection of the company. It
// depends on nothing but the in-memory hub, so it still works while the
// dedicated database is unreachable.
func (d *dbHealth) broadcast(driver, state, message string) {
	if d.hub == nil {
		return
	}
	d.hub.BroadcastAll(model.Envelope{
		Type: model.EventDBStatus,
		Data: map[string]any{
			"driver":  driver,
			"state":   state,
			"message": message,
		},
	})
}

// Run probes the dedicated database until ctx is cancelled. It is a no-op for
// the built-in SQLite path.
func (d *dbHealth) Run(ctx context.Context) {
	if d.driver == "" {
		return
	}
	ticker := time.NewTicker(dbProbeInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.probeOnce(ctx)
		}
	}
}

// probeOnce pings the database a single time and records the outcome. It is
// also run once at boot, so a database that is already unreachable is reported
// before the first request has to discover it.
func (d *dbHealth) probeOnce(ctx context.Context) {
	if d.driver == "" {
		return
	}
	probeCtx, cancel := context.WithTimeout(ctx, dbProbeTimeout)
	err := d.st.Ping(probeCtx)
	cancel()
	if err == nil {
		d.RecordSuccess()
		return
	}
	if store.IsConnectionError(err) {
		d.markDown("")
	}
}

// status returns a consistent snapshot for the console and the platform
// overview.
func (d *dbHealth) status() DBStatus {
	d.mu.Lock()
	defer d.mu.Unlock()
	return DBStatus{
		Driver:    d.driver,
		State:     d.state,
		Available: d.state != DBStateDown,
		Message:   d.message,
		UpdatedAt: d.updatedAt,
	}
}

// IsDown reports whether the database is currently believed unreachable. Every
// company request is gated on it so an outage yields a uniform, explicit error
// instead of a slow failure inside each handler.
func (d *dbHealth) IsDown() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.state == DBStateDown
}
