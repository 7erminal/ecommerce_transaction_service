package observability

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestGatewayTraceCopyIsUnmodified(t *testing.T) {
	for file, want := range map[string]string{
		"go.mod":              "579dedcd5afdcc281220ab49f513fc07a00413a2a4cddfd8641f84196e1a9fdc",
		"README.md":           "9427a2d55c8b3971f3a92bd558a8dbedfe2acfa1a8023bf54d6b507d79200d6b",
		"trace/trace.go":      "7cef2047ba6b4e25b6ccd428b3039f131edc6ae9d491f90f6d4e62a0c06d388d",
		"trace/trace_test.go": "053dc0714ace81b57be5aa4536e81d6f743e2cd8af7c0c0483fc1649347392df",
	} {
		data, err := os.ReadFile(filepath.Join("..", "..", "shared", "go-common", file))
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != want {
			t.Fatalf("immutable gateway source changed: %s: got %s", file, got)
		}
	}
}
