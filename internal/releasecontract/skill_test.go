package releasecontract

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func frontmatterDescription(doc []byte) (string, error) {
	text := strings.ReplaceAll(string(doc), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return "", errors.New("missing frontmatter")
	}
	fm, _, ok := strings.Cut(rest, "\n---")
	if !ok {
		return "", errors.New("unterminated frontmatter")
	}
	lines := strings.Split(fm, "\n")
	for i, line := range lines {
		raw, ok := strings.CutPrefix(line, "description:")
		if !ok {
			continue
		}
		val := strings.TrimSpace(raw)
		if val == "" || strings.HasPrefix(val, ">") || strings.HasPrefix(val, "|") {
			sep := " "
			if strings.HasPrefix(val, "|") {
				sep = "\n"
			}
			var parts []string
			for _, next := range lines[i+1:] {
				if next == "" || (next[0] != ' ' && next[0] != '\t') {
					break
				}
				parts = append(parts, strings.TrimSpace(next))
			}
			return strings.Join(parts, sep), nil
		}
		if strings.HasPrefix(val, `"`) {
			return strconv.Unquote(val)
		}
		if strings.HasPrefix(val, "'") && strings.HasSuffix(val, "'") && len(val) >= 2 {
			return strings.ReplaceAll(val[1:len(val)-1], "''", "'"), nil
		}
		if strings.Contains(val, ": ") {
			return "", errors.New("unquoted ': ' in plain YAML scalar")
		}
		return val, nil
	}
	return "", errors.New("missing description")
}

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
	desc, err := frontmatterDescription(entry)
	if err != nil || len(desc) == 0 || len(desc) > 300 {
		t.Errorf("SKILL.md description = %q (err=%v), want 1-300 UTF-8 bytes", desc, err)
	}
}

func TestAgentDescriptionsSize(t *testing.T) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	agentsFS := os.DirFS(filepath.Join(filepath.Dir(source), "..", "..", "plugin", "agents"))
	matches, err := fs.Glob(agentsFS, "*.md")
	if err != nil || len(matches) == 0 {
		t.Fatalf("glob plugin/agents/*.md: %v (%d files)", err, len(matches))
	}
	for _, name := range matches {
		doc, err := fs.ReadFile(agentsFS, name)
		if err != nil {
			t.Fatal(err)
		}
		desc, err := frontmatterDescription(doc)
		if err != nil || len(desc) == 0 || len(desc) > 300 {
			t.Errorf("plugin/agents/%s description = %d bytes (err=%v), want 1-300 UTF-8 bytes", name, len(desc), err)
		}
	}
}
