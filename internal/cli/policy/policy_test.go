package policy

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/nepec/rmqctl/internal/api"
	"github.com/nepec/rmqctl/internal/api/apitest"
)

func TestExecuteMergeContinuesAfterErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "definition.json")
	if err := os.WriteFile(file, []byte(`{"max-length":100}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var writes []string
	c := apitest.Client{
		Queues: func(string) ([]api.Queue, error) {
			return []api.Queue{
				{Name: "lost", PolicyName: "missing"},
				{Name: "first"},
				{Name: "second"},
			}, nil
		},
		Policies: func(string) (api.Policies, error) { return api.Policies{}, nil },
		Put: func(host, name string, p api.Policy) error {
			writes = append(writes, host+"/"+name)
			if name == "first" {
				return errors.New("write failed")
			}
			if p.Definition["max-length"] != float64(100) {
				t.Errorf("unexpected definition: %v", p.Definition)
			}
			return nil
		},
	}
	var out bytes.Buffer
	if err := executeMerge(&out, c, []string{"east"}, file, &api.QueueFilterOpts{}, false, false); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"east/first", "east/second"}, writes); diff != "" {
		t.Errorf("writes (-want +got):\n%s", diff)
	}
	got := strings.Join(strings.Fields(out.String()), " ")
	want := "VHOST QUEUE POLICY STATUS east lost missing skipped east first first skipped " +
		"east second second updated Total: 1 updated, 2 failed"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestValidateApplyTo(t *testing.T) {
	for _, value := range []string{"", "queues", "exchanges"} {
		if err := validateApplyTo(value); err != nil {
			t.Errorf("%q: %v", value, err)
		}
	}
	if err := validateApplyTo("other"); err == nil {
		t.Error("expected an error for other")
	}
}

func TestPolicyTableFormatterDryRun(t *testing.T) {
	var out bytes.Buffer
	PolicyTableFormatter{}.Print(&out, []policyUpdateResult{
		{Vhost: "east", Queue: "one", Policy: "ttl", UpdateStatus: statusDryRun},
		{Vhost: "east", Queue: "two", Policy: "old", UpdateStatus: statusFailed},
	}, true)
	got := strings.Join(strings.Fields(out.String()), " ")
	want := "VHOST QUEUE POLICY STATUS east one ttl would-update east two old skipped " +
		"(dry run) Total: 1 would be updated, 1 failed"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
