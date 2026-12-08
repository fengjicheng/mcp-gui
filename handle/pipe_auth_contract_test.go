package handle

import (
	"crypto/rand"
	"errors"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

type failingRandomReader struct{}

func (failingRandomReader) Read([]byte) (int, error) {
	return 0, errors.New("random source unavailable")
}

func TestNewPipeTokenFailsClosed(t *testing.T) {
	original := rand.Reader
	rand.Reader = failingRandomReader{}
	defer func() { rand.Reader = original }()

	if token, err := newPipeToken(); err == nil {
		t.Fatalf("newPipeToken returned predictable fallback %q", token)
	}
}

func TestPipeWorkerArgsDoNotContainAuthToken(t *testing.T) {
	args := pipeWorkerArgs(`\\.\pipe\command`, `\\.\pipe\event`, "worker", "con[0]/ses[0]")
	joined := strings.Join(args, " ")
	if strings.Contains(joined, "--auth-token") || strings.Contains(joined, "sentinel-token") {
		t.Fatalf("worker argv exposes auth token: %s", joined)
	}
}

func TestPipeWorkerEnvironmentContainsSingleAuthToken(t *testing.T) {
	t.Setenv(pipeWorkerAuthTokenEnv, "stale-token")
	env := pipeWorkerEnvironment("sentinel-token")
	count := 0
	for _, item := range env {
		if strings.HasPrefix(item, pipeWorkerAuthTokenEnv+"=") {
			count++
			if item != pipeWorkerAuthTokenEnv+"=sentinel-token" {
				t.Fatalf("unexpected auth token entry: %q", item)
			}
		}
	}
	if count != 1 {
		t.Fatalf("auth token env count = %d, want 1", count)
	}
}

func TestPipeSecurityDescriptorIsProtected(t *testing.T) {
	attrs, err := currentUserPipeSecurityAttributes()
	if err != nil {
		t.Fatal(err)
	}
	control, _, err := attrs.SecurityDescriptor.Control()
	if err != nil {
		t.Fatal(err)
	}
	if control&windows.SE_DACL_PROTECTED == 0 {
		t.Fatal("pipe security descriptor DACL is not protected")
	}
}
