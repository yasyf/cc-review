package releasecontract

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func frontmatterDescription(doc []byte) (string, error) {
	text := strings.ReplaceAll(string(doc), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return "", errors.New("missing frontmatter")
	}
	fm, after, ok := strings.Cut(rest, "\n---")
	if !ok || (after != "" && after[0] != '\n') {
		return "", errors.New("unterminated frontmatter")
	}
	var meta struct {
		Description string `yaml:"description"`
	}
	if err := yaml.Unmarshal([]byte(fm), &meta); err != nil {
		return "", err
	}
	return meta.Description, nil
}

func TestPluginListingSizes(t *testing.T) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	pluginFS := os.DirFS(filepath.Join(filepath.Dir(source), "..", "..", "plugin"))
	agents, err := fs.Glob(pluginFS, "agents/*.md")
	if err != nil || len(agents) == 0 {
		t.Fatalf("glob plugin/agents/*.md: %v (%d files)", err, len(agents))
	}
	for _, rel := range append([]string{"skills/start/SKILL.md"}, agents...) {
		doc, err := fs.ReadFile(pluginFS, rel)
		if err != nil {
			t.Fatal(err)
		}
		if rel == "skills/start/SKILL.md" && len(doc) > 6527 {
			t.Errorf("SKILL.md = %d bytes, want <= 6527", len(doc))
		}
		desc, err := frontmatterDescription(doc)
		if err != nil || len(desc) == 0 || len(desc) > 300 {
			t.Errorf("plugin/%s description = %d bytes (err=%v), want 1-300 UTF-8 bytes", rel, len(desc), err)
		}
	}
}
