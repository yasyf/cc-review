package releasecontract

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
)

func TestStartSkillSize(t *testing.T) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	entry, err := os.ReadFile(filepath.Join(filepath.Dir(source), "..", "..", "plugin", "skills", "start", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entry) > 6527 {
		t.Errorf("SKILL.md = %d bytes, want <= 6527", len(entry))
	}
	description := regexp.MustCompile(`(?m)^description: (.+)$`).FindSubmatch(entry)
	if description == nil || len(description[1]) > 300 {
		t.Errorf("SKILL.md description = %q, want 1-300 bytes", description)
	}
}
