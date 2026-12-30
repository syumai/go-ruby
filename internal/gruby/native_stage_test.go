package gruby

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStageGemDataAndFeatureLoader(t *testing.T) {
	pkg := t.TempDir()
	for _, name := range []string{
		"gems/sample-1.0/lib/sample/native.rb", "gems/sample-1.0/stdlib/date/0/date.rbs",
		"gems/sample-1.0/core/array.rbs", "gems/sample-1.0/data/index",
		"licenses/sample-1.0/LICENSE", "modules/sample_entry/module.o", "modules/sample_entry/module.so",
	} {
		path := filepath.Join(pkg, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	info := sdkPackage{Target: targetPlatform(), Gems: map[string]sdkGem{
		"sample": {Version: "1.0", Features: []gemModule{{Feature: "sample/native", Entry: "sample_entry"}}},
	}}
	manifest, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"link", "load"} {
		dir := t.TempDir()
		if _, err := stageGems(dir, pkg, mode, manifest, map[string]bool{}); err != nil {
			t.Fatal(err)
		}
		root := filepath.Join(dir, "internal/compat/gruby_gems")
		for _, name := range []string{"lib/sample/native.rb", "stdlib/date/0/date.rbs", "core/array.rbs", "data/index"} {
			data, err := os.ReadFile(filepath.Join(root, "sample-1.0", name))
			if err != nil || string(data) != "gems/sample-1.0/"+name {
				t.Fatal(mode, name, err)
			}
		}
		body, err := os.ReadFile(filepath.Join(root, "features/sample/native.rb"))
		if err != nil || !strings.Contains(string(body), `require_relative "../../sample-1.0/lib/sample/native.rb"`) {
			t.Fatal(mode, string(body), err)
		}
	}
}
