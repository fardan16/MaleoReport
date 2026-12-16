package model

import "testing"

func TestReportCanTransitionTo(t *testing.T) {
	tests := []struct {
		from string
		to   string
		want bool
	}{
		{StatusPending, StatusVerified, true},
		{StatusPending, StatusRejected, true},
		{StatusPending, StatusResolved, false},
		{StatusVerified, StatusInProgress, true},
		{StatusInProgress, StatusResolved, true},
		{StatusResolved, StatusPending, false},
		{StatusRejected, StatusVerified, false},
		{StatusPending, "unknown", false},
	}

	for _, tc := range tests {
		r := &Report{Status: tc.from}
		if got := r.CanTransitionTo(tc.to); got != tc.want {
			t.Errorf("transition %s -> %s: got %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}
