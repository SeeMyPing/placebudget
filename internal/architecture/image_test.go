package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheProductionImageHasNoShellAndDoesNotRunAsRoot(t *testing.T) {
	content, err := os.ReadFile(filepath.Join(repositoryRoot, "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}

	// Only the last stage and its last user end up in the image.
	var base, user string
	for line := range strings.Lines(string(content)) {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch strings.ToUpper(fields[0]) {
		case "FROM":
			base, user = fields[1], ""
		case "USER":
			user = fields[1]
		}
	}

	// The other variants of this base, such as "debug", contain a shell.
	if want := "gcr.io/distroless/static-debian13:nonroot@sha256:"; !strings.HasPrefix(base, want) {
		t.Errorf("the image is based on %q, want %q", base, want)
	}
	if want := "65532:65532"; user != want {
		t.Errorf("the image runs as %q, want %q", user, want)
	}
}
