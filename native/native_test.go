package native

import (
	"bytes"
	"context"
	"testing"

	"github.com/tycheg/reasonr-engine/server"
)

// TestModel: a project with the modules runs its tests on reasonrd with
// the package linked.
func TestModel(t *testing.T) {
	var out, errs bytes.Buffer
	if code := server.Run(context.Background(), []string{"test", "../testdata/nearby"}, &out, &errs); code != 0 {
		t.Fatalf("reasonrd test: %d\n%s%s", code, out.String(), errs.String())
	}
}
