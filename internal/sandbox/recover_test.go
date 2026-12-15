//go:build linux && amd64

package sandbox

import (
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestOwnerDescriptionRoundTrip(t *testing.T) {
	o := Owner{PID: 4242, StartTime: 987654}
	got, ok := parseOwner(o.description())
	if !ok || got != o {
		t.Fatalf("round trip: %+v %v", got, ok)
	}
}

func TestParseOwnerRefusesMalformed(t *testing.T) {
	for _, d := range []string{
		"", "sb-sandbox", "switchboard-sandbox owner=", "switchboard-sandbox owner=12",
		"switchboard-sandbox owner=12:", "switchboard-sandbox owner=:34",
		"switchboard-sandbox owner=0:34", "switchboard-sandbox owner=12:0",
		"switchboard-sandbox owner=-1:34", "switchboard-sandbox owner=+12:34",
		"switchboard-sandbox owner=012:34", "switchboard-sandbox owner=12:034",
		"switchboard-sandbox owner=12:34 extra", "switchboard-sandbox owner=12:34:56",
		" switchboard-sandbox owner=12:34", "/usr/bin/bwrap --unshare-all",
	} {
		if o, ok := parseOwner(d); ok {
			t.Errorf("%q parsed as %+v", d, o)
		}
	}
}

func TestParseStatStartTime(t *testing.T) {
	// The command name may contain spaces and parentheses.
	fields := "S 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 777 20"
	for _, comm := range []string{"(sb)", "(a b)", "(x) (y))"} {
		got, err := parseStatStartTime("123 " + comm + " " + fields)
		if err != nil || got != 777 {
			t.Errorf("comm %s: %d %v", comm, got, err)
		}
	}
	for _, bad := range []string{"", "123 sb S 1", "123 (sb) S 1 2"} {
		if _, err := parseStatStartTime(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestSelfOwnerIsAliveAndPIDReuseIsNot(t *testing.T) {
	o, err := selfOwner()
	if err != nil {
		t.Fatal(err)
	}
	if o.PID != os.Getpid() || o.StartTime == 0 {
		t.Fatalf("self owner %+v", o)
	}
	// The test binary's name has no spaces, so plain field 22 must agree.
	b, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		t.Fatal(err)
	}
	if f := strings.Fields(string(b)); len(f) < 22 || f[21] != strconv.FormatUint(o.StartTime, 10) {
		t.Fatalf("start time %d does not match field 22 of %q", o.StartTime, b)
	}
	if !ownerAlive(o) {
		t.Fatal("this process reported not alive")
	}
	if ownerAlive(Owner{PID: o.PID, StartTime: o.StartTime + 1}) {
		t.Fatal("same PID with another start time reported alive")
	}
	if ownerAlive(Owner{PID: 1 << 30, StartTime: 1}) {
		t.Fatal("absent PID reported alive")
	}
}

func TestRecoverAction(t *testing.T) {
	live := Owner{PID: 10, StartTime: 20}
	alive := func(o Owner) bool { return o == live }
	desc := live.description()
	dead := Owner{PID: 11, StartTime: 20}.description()
	active := unitState{LoadState: "loaded", ActiveState: "active"}
	failed := unitState{LoadState: "loaded", ActiveState: "failed", Result: "timeout"}
	for _, c := range []struct {
		name string
		st   unitState
		desc string
		want string
	}{
		{"live owner active", active, desc, RecoverLeftRunning},
		{"live owner failed", failed, desc, RecoverLeftRunning},
		{"dead owner active", active, dead, RecoverKilled},
		{"dead owner deactivating", unitState{LoadState: "loaded", ActiveState: "deactivating"}, dead, RecoverKilled},
		{"dead owner failed", failed, dead, RecoverCleared},
		{"no owner active", active, "", RecoverKilled},
		{"no owner failed", failed, "bwrap", RecoverCleared},
	} {
		if got := recoverAction(c.st, c.desc, alive); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestParseUnitListKeepsOnlySandboxScopes(t *testing.T) {
	out := "sb-sandbox-0123456789abcdef.scope loaded active running switchboard-sandbox owner=1:2\n" +
		"sb-sandbox-fedcba9876543210.scope loaded failed failed switchboard-sandbox owner=3:4\n" +
		"sb-sandbox-0123.scope loaded active running short\n" +
		"sb-sandbox-0123456789ABCDEF.scope loaded active running upper\n" +
		"sb-sandbox-0123456789abcdef.service loaded active running wrong type\n" +
		"app-flatpak-x.scope loaded active running other\n" +
		"\n"
	want := []string{"sb-sandbox-0123456789abcdef.scope", "sb-sandbox-fedcba9876543210.scope"}
	if got := parseUnitList(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestShowValue(t *testing.T) {
	out := "LoadState=loaded\nDescription=switchboard-sandbox owner=1:2\nResult=success\n"
	if got := showValue(out, "Description"); got != "switchboard-sandbox owner=1:2" {
		t.Fatalf("got %q", got)
	}
	if got := showValue(out, "Missing"); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestRecoverRefusesBadTools(t *testing.T) {
	l := &Launcher{Tools: Tools{SystemdRun: "systemd-run"}}
	if _, err := l.Recover(); err == nil {
		t.Fatal("relative tools accepted")
	}
}
