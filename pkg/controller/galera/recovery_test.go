package galera

import (
	"testing"

	galeraclient "github.com/mariadb-operator/mariadb-operator/v26/pkg/galera/client"
)

func TestIsStateTransferInProgress(t *testing.T) {
	tests := []struct {
		name   string
		states []string
		wantOk bool
	}{
		{
			name:   "no states",
			states: nil,
			wantOk: false,
		},
		{
			name:   "all members synced",
			states: []string{galeraclient.GaleraStateSynced, galeraclient.GaleraStateSynced, galeraclient.GaleraStateSynced},
			wantOk: false,
		},
		{
			name:   "unreachable members",
			states: []string{galeraclient.GaleraStateSynced},
			wantOk: false,
		},
		{
			name:   "member not synced",
			states: []string{galeraclient.GaleraStateSynced, "Initialized"},
			wantOk: false,
		},
		{
			name:   "member donating",
			states: []string{galeraclient.GaleraStateDonor, galeraclient.GaleraStateSynced},
			wantOk: true,
		},
		{
			name:   "only donor reachable",
			states: []string{galeraclient.GaleraStateDonor},
			wantOk: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotOk := isStateTransferInProgress(tt.states)
			if tt.wantOk != gotOk {
				t.Errorf("unexpected isStateTransferInProgress value: expected: %v, got: %v", tt.wantOk, gotOk)
			}
		})
	}
}
