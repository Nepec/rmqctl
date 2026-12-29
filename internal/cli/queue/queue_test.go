package queue

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/nepec/rmqctl/internal/api"
	"github.com/nepec/rmqctl/internal/api/apitest"
	"github.com/spf13/cobra"
)

func TestToQueueFilterOpts(t *testing.T) {
	yes, no := true, false
	for _, tc := range []struct {
		flags []string
		want  api.QueueFilterOpts
	}{
		{nil, api.QueueFilterOpts{}},
		{[]string{"--empty", "--active=false"}, api.QueueFilterOpts{Empty: &yes, Active: &no}},
		{[]string{"--active", "--with-policy=false"}, api.QueueFilterOpts{Active: &yes, WithPolicy: &no}},
		{[]string{"--with-policy", "--empty=false"}, api.QueueFilterOpts{WithPolicy: &yes, Empty: &no}},
		{[]string{"--type=quorum", "--contains=work"}, api.QueueFilterOpts{Type: "quorum", Contains: "work"}},
	} {
		cmd := &cobra.Command{}
		var opts FilterOptions
		AddFilterFlags(cmd.Flags(), &opts)
		if err := cmd.ParseFlags(tc.flags); err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(&tc.want, opts.ToQueueFilterOpts(cmd)); diff != "" {
			t.Errorf("%v (-want +got):\n%s", tc.flags, diff)
		}
	}
}

func TestExecuteListKeepsEarlierQueuesOnError(t *testing.T) {
	failure := errors.New("list failed")
	var calls []string
	c := apitest.Client{Queues: func(host string) ([]api.Queue, error) {
		calls = append(calls, host)
		if host == "east" {
			return []api.Queue{{Vhost: host, Name: "inbox", Type: "classic", Messages: 3}}, nil
		}
		return nil, failure
	}}
	var out bytes.Buffer
	err := executeList(&out, c, []string{"east", "west", "other"}, &api.QueueFilterOpts{})
	if !errors.Is(err, failure) {
		t.Fatalf("got %v, want wrapped list error", err)
	}
	if diff := cmp.Diff([]string{"east", "west"}, calls); diff != "" {
		t.Errorf("vhosts (-want +got):\n%s", diff)
	}
	assertQueueTable(t, out.String(), "east inbox classic 3 false")
}

func TestQueueTableFormatter(t *testing.T) {
	var out bytes.Buffer
	QueueTableFormatter{}.Print(&out, []api.Queue{{
		Name: "jobs", Type: "quorum", Vhost: "/", Active: true, PolicyName: "ttl", Messages: 12,
	}})
	assertQueueTable(t, out.String(), "/ jobs quorum 12 true ttl")
}

func assertQueueTable(t *testing.T, output, wantRow string) {
	t.Helper()
	// The summary is written directly, whereas the table goes through a
	// tabwriter. Check the rows in order without depending on flush timing.
	var rows []string
	var summaries int
	for _, line := range strings.Split(output, "\n") {
		switch row := strings.Join(strings.Fields(line), " "); row {
		case "":
		case "Found 1 queue(s)":
			summaries++
		default:
			rows = append(rows, row)
		}
	}
	if summaries != 1 {
		t.Errorf("expected one summary, got %d: %q", summaries, output)
	}
	want := []string{"VHOST NAME TYPE MESSAGES ACTIVE POLICY NAME", wantRow}
	if diff := cmp.Diff(want, rows); diff != "" {
		t.Errorf("queue table (-want +got):\n%s", diff)
	}
}

func TestValidateQueueType(t *testing.T) {
	for _, value := range []string{"", "classic", "quorum"} {
		if err := ValidateQueueType(value); err != nil {
			t.Errorf("%q: %v", value, err)
		}
	}
	if err := ValidateQueueType("unknown"); err == nil {
		t.Error("expected an error for unknown")
	}
}
