//go:build !(linux && amd64)

package core

import (
	"context"
	"testing"
)

func TestStartSessionsUnsupported(t *testing.T) {
	s := StartSessions(context.Background(), "/h", nil, func(Recovered) {})
	if !s.Blocked() || s.Err == nil {
		t.Fatalf("sessions = %+v", s)
	}
}
