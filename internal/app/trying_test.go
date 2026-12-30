package app

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func (r *rig) refused(a Answer, err error) {
	r.t.Helper()
	if err != nil || a.OK || len(a.Errors) != 1 || a.Errors[0].Text == "" {
		r.t.Errorf("%+v %v", a, err)
	}
}

func (r *rig) shown() map[string]any {
	r.t.Helper()
	out, err := r.Show()
	if err != nil {
		r.t.Fatal(err)
	}
	return out.(map[string]any)
}

func (r *rig) names(kind string) (names []string) {
	r.t.Helper()
	out, err := r.List()
	if err != nil {
		r.t.Fatal(err)
	}
	for _, l := range out.(map[string]any)["designs"].([]Listed) {
		if l.Kind == kind {
			names = append(names, l.Name)
		}
	}
	return names
}

func sameBut(m map[string]string, gone ...string) map[string]string {
	for k := range m {
		if k == ".config/hale/look.json" || slices.ContainsFunc(gone, func(g string) bool { return strings.HasPrefix(k, g) }) {
			delete(m, k)
		}
	}
	return m
}

// Somebody with a design of their own tries one theme after the other and goes back: everything is as it was.
func TestTryAndBack(t *testing.T) {
	r, _ := showRig(t)
	r.Lang = "tr_TR.UTF-8"
	r.set("kdeglobals", "Icons", "Theme", "Papirus")
	r.set("kdeglobals", "General", "font", "Mine,11")
	r.desk.values[panel("height")] = "64"
	r.apply(`{"colors": {"night": {"accent": "#7AA2F7"}}, "keys": {"terminal": "Meta+T"}}`)
	before := r.state()
	r.refused(r.Keep())
	r.refused(r.Back())
	r.refused(r.Try("nobody"))
	if r.shown()["trying"] != nil {
		t.Error("something is tried")
	}
	for _, name := range []string{"ada", "pano", "kutup", "tan"} {
		if a := r.good(r.Try(name)); a.ID == "" || !strings.Contains(a.Text.TR, "deneniyor") {
			t.Errorf("%+v", a)
		}
		r.good(r.Refresh()) // a login in between decides nothing
		raw, _ := json.Marshal(r.shown()["trying"])
		if !strings.Contains(string(raw), `"name":"`+name+`"`) || !strings.Contains(string(raw), `"from":{"name":"Kendi tasarımım","title":{"tr":"Kendi tasarımım","en":"Kendi tasarımım"}}`) {
			t.Errorf("%s", raw)
		}
	}
	if r.shown()["style"] != "tan" || r.desk.values[key("terminal").String()] != "Meta+T" {
		t.Error("the keys of the person went")
	}
	a := r.good(r.Back())
	if a.ID == "" || !strings.Contains(a.Text.EN, "Kendi tasarımım") {
		t.Errorf("%+v", a)
	}
	r.equal("back", sameBut(r.state(), ".config/hale/designs"), sameBut(before))
	if own := r.names("own"); !slices.Equal(own, []string{"Kendi tasarımım"}) || r.shown()["trying"] != nil {
		t.Errorf("%v", own)
	}
	// The same design is not saved twice, another one gets a number.
	r.good(r.Try("ada"))
	r.good(r.Undo(""))
	r.equal("undone", sameBut(r.state(), ".config/hale/designs"), sameBut(before))
	r.refused(r.Back()) // the undo was a decision
	r.apply(`{"windows": {"gaps": 9}}`)
	r.good(r.Try("ada"))
	if own := r.names("own"); !slices.Equal(own, []string{"Kendi tasarımım", "Kendi tasarımım 2"}) {
		t.Errorf("%v", own)
	}
	if a := r.good(r.Keep()); a.Text.TR != "“Ada” kaldı." {
		t.Errorf("%+v", a)
	}
	r.refused(r.Back())
	// The way back is a change like any other.
	r.good(r.Try("pano"))
	r.good(r.Back())
	r.good(r.Undo(""))
	if r.shown()["style"] != "pano" {
		t.Error("the way back cannot be taken back")
	}
}

func TestAnyOtherChangeDecides(t *testing.T) {
	r, _ := showRig(t)
	fresh := r.outcome()
	r.good(r.Try("tan"))
	if own := r.names("own"); len(own) > 0 {
		t.Errorf("the desktop of Hale was saved as a design of the person: %v", own)
	}
	r.good(r.Refresh())
	if a, err := r.Apply(strings.NewReader(`{"windows": {"gaps": 5}}`), true); err != nil || !a.OK || r.shown()["trying"] == nil {
		t.Error("a look at what would happen decided")
	}
	r.apply(`{"windows": {"gaps": 5}}`)
	if r.shown()["trying"] != nil {
		t.Error("still trying")
	}
	r.good(r.Load("ufuk", false))
	r.equal("on the first desktop again", r.outcome(), fresh)
	// Whoever takes from the list what they had before is back.
	r.good(r.Try("ada"))
	if a := r.good(r.Try("ufuk")); !strings.Contains(a.Text.EN, "Horizon") || r.shown()["trying"] != nil {
		t.Errorf("%+v", a)
	}
	r.equal("back by choice", r.outcome(), fresh)
	// What is there already needs no decision.
	if r.good(r.Try("ufuk")); r.shown()["trying"] != nil {
		t.Error("trying what is there")
	}
}

// A try that is stopped at any step has happened as a whole or not at all.
func TestATryThatIsKilled(t *testing.T) {
	const own = `{"colors": {"night": {"accent": "#7AA2F7"}}}`
	steps := 0
	r, _ := showRig(t)
	r.apply(own)
	r.Step = func(string) { steps++ }
	r.good(r.Try("ada"))
	for at := 1; at <= steps; at++ {
		r, _ := showRig(t)
		r.apply(own)
		before, n, live := r.state(), 0, false
		r.Step = func(what string) {
			live = what == "live"
			if n++; n == at {
				panic(stopped{})
			}
		}
		until(func() { _, _ = r.Try("ada") })
		r.Step = nil
		r.good(r.Refresh())
		if live {
			if r.shown()["trying"] == nil || r.strip() != "top 40 fill false true" {
				t.Errorf("stopped at %d: %s", at, r.strip())
			}
			r.good(r.Back())
			r.equal("back", sameBut(r.state(), ".config/hale/designs"), sameBut(before))
			continue
		}
		r.equal("stopped in the middle", r.state(), before)
		r.refused(r.Back())
		if t.Failed() {
			t.Fatalf("step %d of %d", at, steps)
		}
	}
}

func TestForgetAndRename(t *testing.T) {
	r, _ := showRig(t)
	r.apply(`{"windows": {"gaps": 9}}`)
	r.good(r.Save("Benim"))
	r.good(r.Save("Öteki"))
	r.refused(r.Rename("Benim", "Öteki"))
	r.refused(r.Rename("Benim", "tan"))
	r.refused(r.Rename("Benim", "../x"))
	r.refused(r.Rename("tan", "Benimki"))
	r.refused(r.Rename("Yok", "Var"))
	r.refused(r.Forget("ada"))
	r.refused(r.Forget("Yok"))
	r.refused(r.Forget("../design"))
	r.good(r.Forget("Öteki"))
	r.good(r.Try("ada"))
	r.good(r.Rename("Benim", "Yeni ad"))
	if raw, _ := json.Marshal(r.shown()["trying"]); !strings.Contains(string(raw), `"from":{"name":"Yeni ad"`) {
		t.Errorf("%s", raw)
	}
	if own := r.names("own"); !slices.Equal(own, []string{"Yeni ad"}) {
		t.Errorf("%v", own)
	}
	r.good(r.Forget("Yeni ad")) // what was there before is kept apart from it
	r.good(r.Back())
	if d, _, _ := r.design(); d.Number("windows.gaps", 0) != 9 {
		t.Errorf("%v", d)
	}
	// A newer Hale brings a design with the name of a saved one.
	write(t, r.savedFile("tan"), `{"version": 1, "windows": {"gaps": 7}}`)
	r.good(r.Refresh())
	if own := r.names("own"); !slices.Equal(own, []string{"tan 2"}) {
		t.Errorf("%v", own)
	}
}

func TestTheListSaysWhatIsWhat(t *testing.T) {
	r, _ := showRig(t)
	if got := r.names("theme"); !slices.Equal(got, []string{"tan", "ada", "pano", "ufuk"}) {
		t.Errorf("%v", got)
	}
	if got := r.names("colors"); len(got) != 8 {
		t.Errorf("%v", got)
	}
	present := func() (out []string) {
		all, _ := r.List()
		for _, l := range all.(map[string]any)["designs"].([]Listed) {
			if l.Present {
				out = append(out, l.Name+" "+l.Style)
			}
			if l.Preview.Style != l.Style || l.Kind == "colors" && l.Style != "line" {
				t.Errorf("%s: %s %s", l.Name, l.Style, l.Preview.Style)
			}
		}
		return out
	}
	if got := present(); !slices.Equal(got, []string{"ufuk line"}) {
		t.Errorf("%v", got)
	}
	r.good(r.Load("pano", false))
	r.apply(`{"fonts": {"scale": 1.3}}`)
	if got := present(); !slices.Equal(got, []string{"pano pano"}) {
		t.Errorf("%v", got)
	}
	r.good(r.Load("kutup", false))
	if got := present(); !slices.Equal(got, []string{"kutup line"}) || r.strip() != "top 48 fill false false" {
		t.Errorf("a design without a style has to lead back to the first desktop: %v %s", got, r.strip())
	}
}

func (r *rig) news() string {
	r.t.Helper()
	out, err := r.News()
	if err != nil {
		r.t.Fatal(err)
	}
	var names []string
	for _, c := range out.(map[string]any)["themes"].([]called) {
		names = append(names, c.Name)
	}
	return strings.Join(names, " ")
}

func TestNews(t *testing.T) {
	const fourth = `{"title": {"tr": "Koy", "en": "Bay"}, "about": {"tr": "a", "en": "b"}, "theme": true, "design": {"style": "pano", "icons": "Papirus"}}`
	old, _ := showRig(t)
	old.apply(`{"windows": {"gaps": 9}}`)
	old.good(old.Refresh())
	if got := old.news(); got != "tan ada pano" {
		t.Error(got)
	}
	old.good(old.NewsSeen())
	if got := old.news(); got != "" {
		t.Error(got)
	}
	// Somebody who began with a style, from the installer or from /etc/skel, knows what there is.
	fresh, _ := showRig(t)
	write(t, fresh.designFile(), "{\"version\": 1, \"style\": \"tan\"}\n")
	fresh.desk.away = true
	fresh.good(fresh.Refresh())
	skel, _ := showRig(t)
	write(t, skel.designFile(), "{\"version\": 1, \"style\": \"tan\"}\n")
	for _, r := range []*rig{old, fresh, skel} {
		if got := r.news(); got != "" {
			t.Error(got)
		}
		write(t, r.World.Shared[0]+"/hale/designs/koy.json", fourth)
		if got := r.news(); got != "koy" {
			t.Errorf("a later theme is news for everybody: %q", got)
		}
	}
	// A file that broke is no reason to tell it again and again.
	write(t, old.dir(toldFile), "{")
	if _, err := old.News(); err == nil {
		t.Error("read a broken file")
	}
	old.good(old.NewsSeen())
	if got := old.news(); got != "" {
		t.Error(got)
	}
}

// The first start after the installation: there is a design and no desktop yet.
func TestTheFirstLoginHasTheStyle(t *testing.T) {
	r := newRig(t)
	write(t, r.designFile(), "{\"version\": 1, \"style\": \"ada\"}\n")
	r.desk.away = true
	r.good(r.Refresh())
	if r.value("halerc", "Look", "Style") != "ada" || r.value("kwinrc", "HaleFrame", "Shape") != "ada" || r.looks()["style"] != "ada" {
		t.Error("the files are not there before the desktop is")
	}
	raw, _ := os.ReadFile(r.World.Data + "/plasma/look-and-feel/org.halelinux.gece.desktop/contents/defaults")
	if !strings.Contains(string(raw), "library=org.halelinux.frame") {
		t.Errorf("%s", raw)
	}
	r.desk.away = false
	if a := r.good(r.Refresh()); len(a.Notes) > 0 || r.strip() != "top 40 fill false true" {
		t.Errorf("%v %s", a.Notes, r.strip())
	}
	if looks := len(r.desk.looks); looks != 1 {
		t.Error("the look was not read at the login")
	}
	r.good(r.Refresh())
	if len(r.desk.looks) != 1 {
		t.Error("it is done at every login")
	}
}
