package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/nepec/rmqctl/internal/api"
	"github.com/nepec/rmqctl/internal/api/apitest"
)

func TestApplyVhosts(t *testing.T) {
	file := filepath.Join(t.TempDir(), "queues.yaml")
	if err := os.WriteFile(file, []byte("kind: Queue\nspec:\n  - name: jobs\n    type: quorum\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("queue declaration failed")
	for _, tc := range []struct {
		name    string
		want    []string
		wantErr error
	}{
		{"every host", []string{"east/jobs", "west/jobs", "last/jobs"}, nil},
		{"stop on failure", []string{"east/jobs", "west/jobs"}, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			c := apitest.Client{Declare: func(host, name string, _ api.QueueDeclareOpts) error {
				calls = append(calls, host+"/"+name)
				if host == "west" {
					return tc.wantErr
				}
				return nil
			}}
			err := execute(io.Discard, c, []string{"east", "west", "last"}, file, false)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, calls); diff != "" {
				t.Errorf("declarations (-want +got):\n%s", diff)
			}
		})
	}
}
