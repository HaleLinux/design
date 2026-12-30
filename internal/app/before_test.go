package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/HaleLinux/design/internal/plan"
)

// outcome is what is in testdata/without-style.json: what the program made of a design before there were styles.
type outcome struct {
	Slots map[string]string `json:"slots"`
	Files string            `json:"files"` // one hash over the names and the contents of all of them
	Look  string            `json:"look"`  // of look.json without its new keys
}

const oldResults = "testdata/without-style.json"

// Whoever had a design before there were styles keeps exactly what they had. The file was written by the program as it
// was then (commit 96ed87b). It has to be written anew only when the colours of the brand change: then run this test once
// with WRITE_OLD=1, and only with a program whose designs without a style are known to be right.
func TestWithoutAStyleNothingIsDifferent(t *testing.T) {
	designs := map[string]string{"everything": everything}
	for _, name := range []string{"cam", "fosfor", "gunbatimi", "kagit", "kutup", "lavanta", "nane", "plak"} {
		raw, err := os.ReadFile("../../designs/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var r Ready
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Fatal(err)
		}
		inner, _ := json.Marshal(r.Design)
		designs[name] = string(inner)
	}
	got := map[string]outcome{}
	for name, d := range designs {
		r := newRig(t)
		for _, i := range []string{"Hale-line", "Hale-line-dark"} {
			write(t, r.World.Shared[0]+"/icons/"+i+"/index.theme", "")
		}
		for _, w := range []string{"HaleEclipse", "HaleFrost", "HaleRidges", "HaleSky", "HaleTrails"} {
			write(t, r.World.Shared[0]+"/wallpapers/"+w+"/metadata.json", "{}")
		}
		r.apply(d)
		got[name] = r.made()
	}
	raw, _ := json.MarshalIndent(got, "", "  ")
	if os.Getenv("WRITE_OLD") != "" {
		write(t, oldResults, string(raw)+"\n")
	}
	want, err := os.ReadFile(oldResults)
	if err != nil {
		t.Fatal(err)
	}
	var old map[string]outcome
	if err := json.Unmarshal(want, &old); err != nil {
		t.Fatal(err)
	}
	for name, o := range old {
		n := got[name]
		if n.Files != o.Files || n.Look != o.Look {
			t.Errorf("%s is not what it was: the same files %t, the same look %t", name, n.Files == o.Files, n.Look == o.Look)
		}
		if !maps.Equal(n.Slots, o.Slots) {
			t.Errorf("%s: the settings are\n%v\nand not\n%v", name, n.Slots, o.Slots)
		}
	}
	if len(old) != len(designs) {
		t.Errorf("only %d of %d designs are in the file", len(old), len(designs))
	}
}

func (r *rig) made() outcome {
	l, err := r.ledger()
	if err != nil {
		r.t.Fatal(err)
	}
	h := sha256.New()
	for _, path := range slices.Sorted(maps.Keys(l.Files)) {
		rel, _ := filepath.Rel(r.World.Home, path)
		fmt.Fprintln(h, rel, l.Files[path])
	}
	look := r.looks()
	delete(look, "style")
	delete(look, "windows")
	raw, _ := json.Marshal(look)
	paper := plan.Slot{File: plan.Wallpaper}.String()
	if _, ok := l.Slots[paper]; ok {
		l.Slots[paper] = "" // the place of the pictures is another one in every test
	}
	return outcome{Slots: l.Slots, Files: hex.EncodeToString(h.Sum(nil)), Look: hash(raw)}
}
