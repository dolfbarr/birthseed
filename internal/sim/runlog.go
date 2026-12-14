package sim

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

// RunLogger records passive structured telemetry (seed, commands, yearly snapshots,
// currency redenominations, death/bankruptcy events) to a local log file for run debugging.
// It never mutates simulation state or PRNG streams.
type RunLogger struct {
	mu          sync.Mutex
	path        string
	w           io.Writer
	closer      io.Closer
	lastEpoch   map[kernel.ResourceID]int
	loggedDeath bool
}

// DefaultDataDir returns the standard XDG user data directory (~/.local/share/worldline).
func DefaultDataDir() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			base = filepath.Join(home, ".local", "share")
		} else {
			base = "."
		}
	}
	return filepath.Join(base, "worldline")
}

// DefaultRunLogPath returns the standard XDG user log path (~/.local/share/worldline/logs/latest.log).
func DefaultRunLogPath() string {
	return filepath.Join(DefaultDataDir(), "logs", "latest.log")
}

// OpenRunLogger opens or truncates path (creating parent directories with 0750 perms)
// and writes a startup header for the simulation session.
func OpenRunLogger(path string) (*RunLogger, error) {
	clean := filepath.Clean(path)
	dir := filepath.Dir(clean)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("create log dir %s: %w", dir, err)
		}
	}
	f, err := os.OpenFile(clean, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600) // #nosec G304 -- explicit CLI or XDG log path
	if err != nil {
		return nil, fmt.Errorf("open run log %s: %w", clean, err)
	}
	return &RunLogger{
		path:      clean,
		w:         f,
		closer:    f,
		lastEpoch: make(map[kernel.ResourceID]int),
	}, nil
}

// NewWriterRunLogger attaches a RunLogger to an arbitrary io.Writer (useful in tests).
func NewWriterRunLogger(w io.Writer) *RunLogger {
	return &RunLogger{
		path:      "<writer>",
		w:         w,
		lastEpoch: make(map[kernel.ResourceID]int),
	}
}

// Path returns the destination file path of this run logger.
func (l *RunLogger) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

// Close flushes and closes the underlying file handle if owned by the logger.
func (l *RunLogger) Close() error {
	if l == nil || l.closer == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	err := l.closer.Close()
	l.closer = nil
	return err
}

// Logf appends one timestamped structured line to the run log.
func (l *RunLogger) Logf(kind, format string, args ...any) {
	if l == nil || l.w == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	msg := strings.ReplaceAll(fmt.Sprintf(format, args...), "\n", " ")
	_, _ = fmt.Fprintf(l.w, "%s [%s] %s\n", time.Now().UTC().Format("2006-01-02T15:04:05Z"), kind, msg)
}

// LogCommand records an applied player command and its outcome.
func (l *RunLogger) LogCommand(tick kernel.Tick, cmdType string, err error) {
	if l == nil {
		return
	}
	if err != nil {
		l.Logf("CMD", "tick=%d type=%s status=err err=%q", tick, cmdType, err.Error())
		return
	}
	l.Logf("CMD", "tick=%d type=%s status=ok", tick, cmdType)
}

// LogTickSnapshot records yearly snapshots and notable transitions (currency redenomination,
// pending interrupts, or actor death) so anomalies like post-redenomination wage/cost drift are immediately auditable.
func (l *RunLogger) LogTickSnapshot(e *Engine) {
	if l == nil || e == nil || e.State == nil {
		return
	}
	ws := e.State
	redenomChanged := false
	for ccy, ep := range ws.CurrencyEpoch {
		if prev, ok := l.lastEpoch[ccy]; !ok || ep != prev {
			if ok && ep > prev {
				redenomChanged = true
				l.Logf("REDENOM", "tick=%d date=%s ccy=%s epoch=%d redenom_factor=%.0f fx=%.4f",
					ws.Clock.Tick, ws.Clock.Format(ws.Clock.Tick), ccy, ep, ws.RedenomFactor[ccy], ws.Ledger.FXRates[ccy])
			}
			l.lastEpoch[ccy] = ep
		}
	}

	hud := e.QueryHUD("en", "main")
	diedNow := ws.ActiveActorID != 0 && !hud.Alive && !l.loggedDeath
	if diedNow {
		l.loggedDeath = true
		sum := e.QueryLifeSummary("en")
		l.Logf("DEATH", "tick=%d date=%s age=%d cause=%s detail=%q nw_usd=%s",
			ws.Clock.Tick, hud.Date, hud.AgeYears, sum.DeathCauseKey, sum.DeathCauseText, FormatHumanMoney(hud.NetWorthUSD, "$"))
	}

	if ws.Clock.Tick%12 != 0 && !redenomChanged && !diedNow && len(ws.PendingInterrupts) == 0 {
		return
	}
	cpi, redenom, fx := 1.0, 1.0, 1.0
	sevExtra := ""
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasCC {
					cpi = cc.CPIIndex
					if rf := ws.RedenomFactor[cc.Currency]; rf > 0 {
						redenom = rf
					}
					if rate := ws.Ledger.FXRates[cc.Currency]; rate > 0 {
						fx = rate
					}
				}
			}
			if pc.PendingLayoff != nil {
				sevExtra += fmt.Sprintf(" layoff=%s@%s(%dm,%s,bankrupt=%v)",
					pc.PendingLayoff.CareerDefID,
					FormatHumanMoney(pc.PendingLayoff.SeveranceMonthly, e.currencySymbol(pc.PendingLayoff.Currency)),
					pc.PendingLayoff.SeveranceMonths,
					pc.PendingLayoff.Currency,
					pc.PendingLayoff.IsBankruptcy)
			}
			if pc.SeveranceMonthsLeft > 0 {
				sevExtra += fmt.Sprintf(" sev=%dm@%s(%s)",
					pc.SeveranceMonthsLeft,
					FormatHumanMoney(pc.SeveranceMonthlyAmt, e.currencySymbol(pc.SeveranceCurrency)),
					pc.SeveranceCurrency)
			}
		}
	}
	intrIDs := "-"
	if len(ws.PendingInterrupts) > 0 {
		ids := make([]string, 0, len(ws.PendingInterrupts))
		for _, intr := range ws.PendingInterrupts {
			ids = append(ids, intr.StoryletID)
		}
		intrIDs = strings.Join(ids, ",")
	}
	living := hud.MonthlyRentLocal + hud.MonthlyLivingLocal
	loggedHP := hud.Health
	if loggedHP > 0 && loggedHP < 0.5 {
		loggedHP = 1
	}
	l.Logf("TICK", "tick=%d date=%s age=%d city=%q ccy=%s fx=%.2f cpi=%.2f redenom=%.0f cash=%s nw=%s sal=%s living=%s hp=%.0f stress=%.0f edu=%.0f rep=%.0f intr=%d intr_ids=%s%s",
		ws.Clock.Tick, hud.Date, hud.AgeYears, hud.CityName, hud.CashCurrency, fx, cpi, redenom,
		FormatHumanMoney(hud.CashLocal, hud.CashSymbol),
		FormatHumanMoney(hud.NetWorthUSD, "$"),
		FormatHumanMoney(hud.MonthlyIncomeLocal, hud.CashSymbol),
		FormatHumanMoney(living, hud.CashSymbol),
		loggedHP, hud.Stress, hud.Education, hud.Reputation, hud.PendingInterrupts, intrIDs, sevExtra)
}

// LogInterruptResolution records the resolved interrupt storylet, chosen option, and active severance state.
func (l *RunLogger) LogInterruptResolution(e *Engine, intr kernel.PendingInterrupt, choiceID string) {
	if l == nil || e == nil || e.State == nil {
		return
	}
	extra := ""
	if intr.Amount > 0 && intr.Resource != "" {
		extra += fmt.Sprintf(" amount=%s(%s)", FormatHumanMoney(intr.Amount, e.currencySymbol(intr.Resource)), intr.Resource)
	}
	if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok && pc.SeveranceMonthsLeft > 0 {
			extra += fmt.Sprintf(" sev=%dm@%s(%s)",
				pc.SeveranceMonthsLeft,
				FormatHumanMoney(pc.SeveranceMonthlyAmt, e.currencySymbol(pc.SeveranceCurrency)),
				pc.SeveranceCurrency)
		}
	}
	l.Logf("INTR", "tick=%d storylet=%s choice=%s%s", e.State.Clock.Tick, intr.StoryletID, choiceID, extra)
}
