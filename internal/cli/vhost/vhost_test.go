package vhost

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/nepec/rmqctl/internal/api"
	"github.com/nepec/rmqctl/internal/api/apitest"
)

func TestResolve(t *testing.T) {
	failure := errors.New("list vhosts")
	hosts := []api.Vhost{{Name: "/"}, {Name: "east"}}
	for _, tc := range []struct {
		name      string
		requested []string
		want      []string
		wantErr   error
		calls     int
	}{
		{"explicit", []string{"east"}, []string{"east"}, nil, 0},
		{"mixed", []string{"east", "*"}, []string{"east", "*"}, nil, 0},
		{"all", []string{"*"}, []string{"/", "east"}, nil, 1},
		{"error", []string{"*"}, nil, failure, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int
			client := apitest.Client{Vhosts: func() ([]api.Vhost, error) {
				calls++
				return hosts, tc.wantErr
			}}
			got, err := Resolve(client, tc.requested)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("vhosts (-want +got):\n%s", diff)
			}
			if calls != tc.calls {
				t.Errorf("ListVhosts called %d times, want %d", calls, tc.calls)
			}
		})
	}
}

func TestVhostTableFormatter(t *testing.T) {
	var out bytes.Buffer
	vhostTableFormatter{}.Print(&out, []api.Vhost{{Name: "/"}, {Name: "east"}})
	if got := strings.Fields(out.String()); strings.Join(got, " ") != "NAME / east Found 2 vhosts" {
		t.Errorf("unexpected table: %q", out.String())
	}
}
