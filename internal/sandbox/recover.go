//go:build linux && amd64

package sandbox

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Owner identifies the launcher process that started a sandbox scope. The
// process start time (clock ticks since boot, /proc/PID/stat field 22)
// guards against a reused PID.
type Owner struct {
	PID       int
	StartTime uint64
}

const ownerPrefix = "switchboard-sandbox owner="

// description is the scope Description that records the owner.
func (o Owner) description() string {
	return fmt.Sprintf("%s%d:%d", ownerPrefix, o.PID, o.StartTime)
}

// parseOwner reads an Owner from a scope Description. ok is false when the
// Description does not hold a well-formed owner.
func parseOwner(desc string) (Owner, bool) {
	rest, found := strings.CutPrefix(desc, ownerPrefix)
	if !found {
		return Owner{}, false
	}
	p, st, found := strings.Cut(rest, ":")
	if !found {
		return Owner{}, false
	}
	pid, err := strconv.Atoi(p)
	if err != nil || pid <= 0 || strconv.Itoa(pid) != p {
		return Owner{}, false
	}
	start, err := strconv.ParseUint(st, 10, 64)
	if err != nil || start == 0 || strconv.FormatUint(start, 10) != st {
		return Owner{}, false
	}
	return Owner{PID: pid, StartTime: start}, true
}

func selfOwner() (Owner, error) {
	start, err := procStartTime("self")
	if err != nil {
		return Owner{}, fmt.Errorf("reading launcher start time: %w", err)
	}
	return Owner{PID: os.Getpid(), StartTime: start}, nil
}

// procStartTime returns field 22 of /proc/PID/stat.
func procStartTime(pid string) (uint64, error) {
	b, err := os.ReadFile("/proc/" + pid + "/stat")
	if err != nil {
		return 0, err
	}
	return parseStatStartTime(string(b))
}

func parseStatStartTime(stat string) (uint64, error) {
	// The command name (field 2) is in parentheses and may contain spaces
	// or parentheses; fields after the last ")" start at field 3.
	i := strings.LastIndexByte(stat, ')')
	if i < 0 {
		return 0, errors.New("malformed stat")
	}
	f := strings.Fields(stat[i+1:])
	if len(f) < 20 {
		return 0, errors.New("short stat")
	}
	return strconv.ParseUint(f[19], 10, 64)
}

// ownerAlive reports whether the recorded launcher process still runs.
func ownerAlive(o Owner) bool {
	st, err := procStartTime(strconv.Itoa(o.PID))
	return err == nil && st == o.StartTime
}

// Recovery actions.
const (
	RecoverLeftRunning = "left-running" // its launcher still runs
	RecoverKilled      = "killed"       // orphaned and active: processes killed, scope cleared
	RecoverCleared     = "cleared"      // orphaned and already ended: scope cleared
)

// Recovered reports what Recover did with one scope.
type Recovered struct {
	Unit        string
	Action      string
	ActiveState string // before recovery
	Result      string // systemd Result after recovery, or before when left running
}

// recoverAction decides what to do with one sandbox scope.
func recoverAction(st unitState, desc string, alive func(Owner) bool) string {
	if o, ok := parseOwner(desc); ok && alive(o) {
		return RecoverLeftRunning
	}
	if st.settled() {
		return RecoverCleared
	}
	return RecoverKilled
}

// Recover finds sandbox scopes left behind by a launcher that no longer
// runs (for example after a crash) and ends them: every process in an
// active scope gets SIGKILL, then the scope is cleared with reset-failed.
// Scopes whose launcher still runs, in this or another process, are left
// alone. A sandbox scope without a readable owner is treated as orphaned,
// because no running launcher can be shown to hold it.
//
// Only units named sb-sandbox-<16 hex>.scope are considered.
func (l *Launcher) Recover() ([]Recovered, error) {
	if err := l.Tools.validate(); err != nil {
		return nil, err
	}
	out, err := l.systemctl("list-units", "--all", "--plain", "--no-legend", "--type=scope", "--", "sb-sandbox-*.scope")
	if err != nil {
		return nil, fmt.Errorf("listing sandbox scopes: %w", err)
	}
	var done []Recovered
	var errs []error
	for _, scope := range parseUnitList(out) {
		r, err := l.recoverScope(scope, ownerAlive)
		if r.Unit != "" {
			done = append(done, r)
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	return done, errors.Join(errs...)
}

// recoverScope recovers one scope. alive is ownerAlive outside tests.
func (l *Launcher) recoverScope(scope string, alive func(Owner) bool) (Recovered, error) {
	unit := strings.TrimSuffix(scope, ".scope")
	out, err := l.systemctl("show", "--property=LoadState,ActiveState,Result,Description", "--", scope)
	if err != nil {
		return Recovered{}, fmt.Errorf("reading %s: %w", scope, err)
	}
	st := parseShow(out)
	if st.LoadState != "loaded" {
		return Recovered{}, nil // ended and unloaded since listing
	}
	r := Recovered{Unit: unit, ActiveState: st.ActiveState}
	r.Action = recoverAction(st, showValue(out, "Description"), alive)
	switch r.Action {
	case RecoverLeftRunning:
		r.Result = st.Result
		return r, nil
	case RecoverKilled:
		if _, err := l.systemctl("kill", "--signal=SIGKILL", "--", scope); err != nil {
			return r, fmt.Errorf("killing %s: %w", scope, err)
		}
	}
	r.Result, err = l.finishUnit(unit)
	return r, err
}

// parseUnitList returns the sandbox scope names from list-units output,
// ignoring anything that is not exactly sb-sandbox-<16 hex>.scope.
func parseUnitList(out string) []string {
	var units []string
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			continue
		}
		name, ok := strings.CutSuffix(f[0], ".scope")
		if ok && unitNamePattern.MatchString(name) {
			units = append(units, f[0])
		}
	}
	return units
}

func showValue(out, key string) string {
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		if k, v, ok := strings.Cut(sc.Text(), "="); ok && k == key {
			return v
		}
	}
	return ""
}
