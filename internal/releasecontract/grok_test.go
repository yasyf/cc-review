package releasecontract

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

var grokHandlerFields = map[string]bool{
	"type": true, "command": true, "args": true, "url": true, "prompt": true,
	"model": true, "timeout": true, "failClosed": true, "onFailure": true, "env": true,
}

func readPluginJSON(t *testing.T, rel string) map[string]any {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	data, err := fs.ReadFile(os.DirFS(filepath.Join(filepath.Dir(source), "..", "..", "plugin")), rel)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	return doc
}

func handlers(doc map[string]any) map[string][]map[string]any {
	out := map[string][]map[string]any{}
	for event, groups := range doc["hooks"].(map[string]any) {
		for _, group := range groups.([]any) {
			for _, handler := range group.(map[string]any)["hooks"].([]any) {
				out[event] = append(out[event], handler.(map[string]any))
			}
		}
	}
	return out
}

func TestGrokManifestMirrorsClaudeWithGrokHooks(t *testing.T) {
	want := readPluginJSON(t, ".claude-plugin/plugin.json")
	delete(want, "version")
	delete(want, "channels")
	want["hooks"] = "./hooks/grok-hooks.json"
	if got := readPluginJSON(t, ".grok-plugin/plugin.json"); !reflect.DeepEqual(got, want) {
		t.Errorf(".grok-plugin/plugin.json = %v, want %v", got, want)
	}
}

func TestGrokHooksAreClaudeHooksWithoutAsync(t *testing.T) {
	claude := readPluginJSON(t, "hooks/hooks.json")
	grok := readPluginJSON(t, "hooks/grok-hooks.json")
	for _, hs := range handlers(claude) {
		for _, h := range hs {
			delete(h, "async")
			h["command"] = strings.ReplaceAll(h["command"].(string), "${CLAUDE_PLUGIN_ROOT}", "${GROK_PLUGIN_ROOT}")
		}
	}
	if !reflect.DeepEqual(grok, claude) {
		t.Errorf("hooks/grok-hooks.json = %v, want %v", grok, claude)
	}
	for event, hs := range handlers(grok) {
		for _, h := range hs {
			for field := range h {
				if !grokHandlerFields[field] {
					t.Errorf("grok %s handler %v carries %q, which Grok does not parse", event, h["command"], field)
				}
			}
		}
	}
}

func TestClaudeTurnHooksStayAsync(t *testing.T) {
	claude := handlers(readPluginJSON(t, "hooks/hooks.json"))
	for _, event := range []string{"SessionStart", "UserPromptSubmit"} {
		t.Run(event, func(t *testing.T) {
			if hs := claude[event]; len(hs) != 1 || hs[0]["async"] != true {
				t.Errorf("claude %s handlers = %v, want one async handler", event, hs)
			}
		})
	}
}
