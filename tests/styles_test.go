package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaleLinux/design/internal/app"
	"github.com/HaleLinux/design/internal/colour"
	"github.com/HaleLinux/design/internal/plan"
	"github.com/HaleLinux/design/internal/schema"
	"github.com/HaleLinux/theme/tools/tokens"
)

// styles is a world that has nothing but the styles.
func styles(t *testing.T) plan.World {
	share := t.TempDir()
	if err := os.CopyFS(filepath.Join(share, "hale/styles"), os.DirFS("../styles")); err != nil {
		t.Fatal(err)
	}
	return plan.World{Home: t.TempDir(), Shared: []string{share}}
}

// Other repositories copy these files, to draw a style before anybody has a design.
func TestTheLooksAreFresh(t *testing.T) {
	w := styles(t)
	for _, name := range schema.Styles[1:] {
		look, err := plan.Untouched(w, name)
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.MarshalIndent(look, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile("../looks/" + name + ".json"); string(got) != string(want)+"\n" {
			t.Errorf("looks/%s.json is old: run make looks", name)
		}
	}
	for _, name := range []string{"line", "aqua", "../tan", ""} {
		if _, err := plan.Untouched(w, name); err == nil {
			t.Errorf("%q has a look", name)
		}
	}
}

// Every value of a style is possible, readable and counts.
func TestStyles(t *testing.T) {
	k, err := tokens.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range schema.Styles[1:] {
		raw, err := os.ReadFile("../styles/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var s app.Ready
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatal(err)
		}
		inner, _ := json.Marshal(s.Design)
		d, err := schema.Read(strings.NewReader(string(inner)))
		if err != nil {
			t.Fatal(err)
		}
		d, bad := schema.Check(d)
		if bad = append(bad, schema.Whole(d)...); len(bad) > 0 || d["style"] != name {
			t.Errorf("%s: %v", name, bad)
		}
		for p, v := range d {
			if schema.Idle(name, p, v) {
				t.Errorf("%s: %s does not count", name, p)
			}
		}
		if len(d.Below("keys"))+len(d.Below("look"))+len(d.Below("fonts.scale"))+len(d.Below("cursor.size"))+len(d.Below("strip.apps")) > 0 {
			t.Errorf("%s says what belongs to the person", name)
		}
		m, bad := colour.Make(d, k)
		if len(bad)+len(m.Notes) > 0 {
			t.Errorf("%s: %v %v", name, bad, m.Notes)
		}
		for mood, x := range map[string]tokens.Mood{"night": m.Night, "day": m.Day} {
			if colour.Write(x.Action) != d.Text("colors."+mood+".action", "") || tokens.Contrast(x.OnAction, x.Action) < colour.Least {
				t.Errorf("%s, %s: the main button is %s on %s", name, mood, colour.Write(x.OnAction), colour.Write(x.Action))
			}
			if x.Sky != x.Base {
				t.Errorf("%s, %s: the strip is %s and not %s", name, mood, colour.Write(x.Sky), colour.Write(x.Base))
			}
		}
	}
}
