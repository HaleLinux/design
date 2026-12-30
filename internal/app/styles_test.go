package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/HaleLinux/design/internal/plan"
)

func panel(name string) string { return plan.Slot{File: plan.Panel, Key: name}.String() }

// strip is where the strip stands and whether there is a dock.
func (r *rig) strip() string {
	v := r.desk.values
	return strings.Join([]string{v[panel("location")], v[panel("height")], v[panel("length")], v[panel("floating")], v[panel("dock")]}, " ")
}

// deco is a value that KDE takes from the look that is in place.
func (r *rig) deco(file, group, key string) string {
	r.t.Helper()
	v, err := r.setting(plan.Slot{File: "kdedefaults/" + file, Group: group, Key: key})
	if err != nil {
		r.t.Fatal(err)
	}
	if v == nil {
		return "-"
	}
	return *v
}

func TestAStyleArrangesTheDesktop(t *testing.T) {
	r := newRig(t)
	before := r.state()
	const deco = "org.kde.kdecoration2"
	for _, s := range []struct{ name, strip, left, right, radius, icons, drawing string }{
		{"tan", "left side fill false false", "M", "IAX", "22", "Hale-tan-dark", "hale-tan"},
		{"ada", "top 40 fill false true", "XIA", "M", "24", "Hale-ada-dark", "hale-ada"},
		{"pano", "bottom 52 fill false false", "M", "IAX", "11", "Hale-pano-dark", "hale-pano"},
		{"tan", "left side fill false false", "M", "IAX", "22", "Hale-tan-dark", "hale-tan"},
	} {
		if a := r.apply(`{"style": "` + s.name + `"}`); !slices.Equal(a.Changed, []string{"style"}) || len(a.Notes) > 0 {
			t.Errorf("%s: %v %v", s.name, a.Changed, a.Notes)
		}
		if got := r.strip(); got != s.strip {
			t.Errorf("%s: %s", s.name, got)
		}
		for what, v := range map[string][2]string{
			"library": {r.deco("kwinrc", deco, "library"), "org.halelinux.frame"}, "theme": {r.deco("kwinrc", deco, "theme"), ""},
			"left": {r.value("kwinrc", deco, "ButtonsOnLeft"), s.left}, "right": {r.value("kwinrc", deco, "ButtonsOnRight"), s.right},
			"shape": {r.value("kwinrc", "HaleFrame", "Shape"), s.name}, "radius": {r.value("kwinrc", "HaleFrame", "Radius"), s.radius},
			"style": {r.value("halerc", "Look", "Style"), s.name}, "icons": {r.deco("kdeglobals", "Icons", "Theme"), s.icons},
			"drawing": {r.deco("plasmarc", "Theme", "name"), s.drawing},
		} {
			if v[0] != v[1] {
				t.Errorf("%s: %s is %q and not %q", s.name, what, v[0], v[1])
			}
		}
		look := r.looks()
		if w := look["windows"].(map[string]any); look["style"] != s.name || w["frame"] != s.name {
			t.Errorf("%s: %v %v", s.name, look["style"], w)
		}
		if raw, _ := os.ReadFile(r.designFile()); string(raw) != "{\n  \"style\": \""+s.name+"\",\n  \"version\": 1\n}\n" {
			t.Errorf("more than the choice is kept: %s", raw)
		}
	}
	r.apply(`{"style": "line"}`)
	r.equal("back on the first desktop", r.state(), before)
	r.apply(`{"style": "ada"}`)
	r.apply(`{"style": null}`)
	r.equal("without a style", r.state(), before)
	r.apply(`{"style": "ada"}`)
	r.good(r.Undo(""))
	r.equal("undone", r.state(), before)
	if a, err := r.Apply(strings.NewReader(`{"style": "aqua"}`), false); err != nil || a.OK || a.Errors[0].Field != "style" {
		t.Errorf("%+v %v", a, err)
	}
}

// The choices of the person lie over the style, and taking them back leads to the style.
func TestChoicesOverAStyle(t *testing.T) {
	r := newRig(t)
	r.apply(`{"style": "pano"}`)
	alone := r.state()
	a := r.apply(`{"strip": {"position": "top", "height": 60}, "windows": {"radius": 28, "buttons": "left"}, "wallpaper": {"kind": "sky"}, "fonts": {"text": "Fira Sans"}, "icons": "Papirus"}`)
	if len(a.Notes) > 0 || r.strip() != "top 60 fill false false" || r.value("kwinrc", "HaleFrame", "Radius") != "28" || r.value("kwinrc", "org.kde.kdecoration2", "ButtonsOnLeft") != "XIA" ||
		!strings.HasPrefix(r.value("kdeglobals", "General", "font"), "Fira Sans,") || r.deco("kdeglobals", "Icons", "Theme") != "Papirus-Dark" {
		t.Errorf("%v %s", a.Notes, r.strip())
	}
	if p := r.desk.values[plan.Slot{File: plan.Wallpaper}.String()]; !strings.Contains(p, plan.SkyPlugin) {
		t.Error(p)
	}
	r.apply(`{"strip": {"position": null, "height": null}}`)
	if r.strip() != "bottom 52 fill false false" {
		t.Error(r.strip())
	}
	r.good(r.Reset([]string{"icons"}, false))
	if got := r.deco("kdeglobals", "Icons", "Theme"); got != "Hale-pano-dark" {
		t.Error(got)
	}
	r.good(r.Reset(nil, false))
	drop := func(m map[string]string) map[string]string { delete(m, ".config/hale/look.json"); return m } // its id is new
	r.equal("reset", drop(r.state()), drop(alone))
	if a, err := r.Reset([]string{"style"}, false); err != nil || a.OK {
		t.Errorf("a reset took the desktop away: %+v %v", a, err)
	}
	// A file that cannot be read is no reason to lose the desktop either.
	write(t, r.designFile(), "{")
	r.good(r.Reset(nil, false))
	if d, _, err := r.design(); err != nil || d["style"] != "pano" {
		t.Errorf("%v %v", d, err)
	}
}

// What has no effect on a desktop is kept for the one where it has, and is said.
func TestChoicesThatDoNotCount(t *testing.T) {
	r := newRig(t)
	a := r.apply(`{"style": "tan", "strip": {"position": "top", "width": "compact", "floating": true, "height": 90}, "windows": {"titlebar": false}}`)
	if r.strip() != "left side fill false false" || r.value("breezerc", "Windeco", "HideTitleBar") != "-" {
		t.Error(r.strip())
	}
	if len(a.Notes) != 1 || !strings.Contains(a.Notes[0].EN, "strip.floating, strip.height, strip.position, strip.width, windows.titlebar") || !strings.Contains(a.Notes[0].TR, "“Tan”") {
		t.Errorf("%v", a.Notes)
	}
	r.apply(`{"strip": {"position": "right"}}`)
	if r.strip() != "right side fill false false" {
		t.Error(r.strip())
	}
	r.apply(`{"style": "line"}`)
	if r.strip() != "bottom 90 fit true false" {
		t.Error(r.strip())
	}
	if a := r.apply(`{"strip": {"position": "left"}}`); len(a.Notes) != 1 || !strings.Contains(a.Notes[0].TR, "“Ufuk”") || r.strip() != "bottom 90 fit true false" {
		t.Errorf("%v %s", a.Notes, r.strip())
	}
}

// Of another part of Hale that is older, only what is missing stays away.
func TestAStyleWithoutItsParts(t *testing.T) {
	r := newRig(t)
	share := r.World.Shared[0]
	for _, gone := range []string{"/icons/Hale-tan", "/icons/Hale-tan-dark", "/wallpapers/HaleTan", "/plasma/desktoptheme/hale-tan"} {
		if err := os.RemoveAll(share + gone); err != nil {
			t.Fatal(err)
		}
	}
	r.apply(`{"style": "tan"}`)
	if r.deco("kdeglobals", "Icons", "Theme") != "Hale-dark" || r.deco("plasmarc", "Theme", "name") != "hale" || r.looks()["wallpaper"].(map[string]any)["kind"] != "sky" {
		t.Errorf("%s %v", r.deco("kdeglobals", "Icons", "Theme"), r.looks()["wallpaper"])
	}
	// The styles themselves are gone: that is the first desktop, and nothing breaks.
	if err := os.RemoveAll(share + "/hale/styles"); err != nil {
		t.Fatal(err)
	}
	r.good(r.Refresh())
	if r.strip() != "bottom 56 fill false false" || r.value("halerc", "Look", "Style") != "-" {
		t.Error(r.strip())
	}
}

// A better value in a newer Hale reaches everybody who did not touch that field.
func TestANewStyleReachesEverybody(t *testing.T) {
	r := newRig(t)
	r.apply(`{"style": "ada", "windows": {"buttons": "right"}}`)
	file := r.World.Shared[0] + "/hale/styles/ada.json"
	raw, _ := os.ReadFile(file)
	write(t, file, strings.NewReplacer(`"radius": 24`, `"radius": 26`, `"height": 40`, `"height": 44`, `"left"`, `"left"`).Replace(string(raw)))
	r.good(r.Refresh())
	if r.strip() != "top 44 fill false true" || r.value("kwinrc", "HaleFrame", "Radius") != "26" || r.value("kwinrc", "org.kde.kdecoration2", "ButtonsOnLeft") != "M" {
		t.Errorf("%s %s", r.strip(), r.value("kwinrc", "HaleFrame", "Radius"))
	}
}

// What a person chose in KDE's settings goes for a style, and comes back with the way back.
func TestOwnSettingsComeBack(t *testing.T) {
	r := newRig(t)
	r.set("kdeglobals", "Icons", "Theme", "Papirus")
	r.set("kwinrc", "org.kde.kdecoration2", "library", "org.kde.kwin.aurorae")
	r.set("kwinrc", "org.kde.kdecoration2", "theme", "Mine")
	r.set("plasmarc", "Theme", "name", "mine")
	before := r.state()
	r.apply(`{"style": "ada"}`)
	if r.value("kwinrc", "org.kde.kdecoration2", "library") != "-" || r.value("kdeglobals", "Icons", "Theme") != "-" || r.value("plasmarc", "Theme", "name") != "-" {
		t.Error("the style did not win")
	}
	r.good(r.Undo(""))
	r.equal("undo", r.state(), before)
}

// pano shows the computer and the trash on the desktop, as files among those of the person.
func TestLinksOnTheDesktop(t *testing.T) {
	r := newRig(t)
	write(t, r.World.Config+"/user-dirs.dirs", "# x\nXDG_DESKTOP_DIR=\"$HOME/Masaüstü\"\n")
	dir := r.World.Home + "/Masaüstü"
	there := func(name string) bool { _, err := os.Stat(filepath.Join(dir, name)); return err == nil }
	r.apply(`{"style": "ada"}`)
	if there(".") {
		t.Error("the folder was made for nothing")
	}
	write(t, dir+"/hale-trash.desktop", "mine")
	r.apply(`{"style": "pano"}`)
	raw, _ := os.ReadFile(dir + "/hale-computer.desktop")
	if !strings.Contains(string(raw), "URL=computer:/\n") || !strings.Contains(string(raw), "Name[tr]=Bilgisayar\n") {
		t.Errorf("%s", raw)
	}
	if raw, _ := os.ReadFile(dir + "/hale-trash.desktop"); string(raw) != "mine" {
		t.Error("a file of the person was written over")
	}
	// Taken away it stays away, also after an update and another change, until the desktop is chosen anew.
	if err := os.Remove(dir + "/hale-computer.desktop"); err != nil {
		t.Fatal(err)
	}
	write(t, r.World.Shared[0]+"/hale/xdg/kdeglobals", strings.ReplaceAll(shippedGlobals, "10.5", "11"))
	r.good(r.Refresh())
	r.apply(`{"fonts": {"scale": 1.2}}`)
	if there("hale-computer.desktop") {
		t.Error("it came back by itself")
	}
	r.apply(`{"style": "tan"}`)
	r.apply(`{"style": "pano"}`)
	if !there("hale-computer.desktop") {
		t.Error("it is not there on a desktop that was chosen anew")
	}
	r.apply(`{"style": "tan"}`)
	if raw, _ := os.ReadFile(dir + "/hale-trash.desktop"); there("hale-computer.desktop") || string(raw) != "mine" {
		t.Error("not only our own link went")
	}
	for text, want := range map[string]string{"": "/Desktop", "XDG_DESKTOP_DIR=\"$HOME/\"\n": "", "XDG_DESKTOP_DIR=\"/data/x\"\n": "/data/x"} {
		write(t, r.World.Config+"/user-dirs.dirs", text)
		if got := strings.TrimPrefix(r.World.Desktop(), r.World.Home); got != want {
			t.Errorf("%q: %q", text, got)
		}
	}
}

// The strip of tan has its width from the screen. On another one it gets the other width, but not a width of the person.
func TestAnotherScreen(t *testing.T) {
	r := newRig(t)
	r.apply(`{"style": "tan"}`)
	r.desk.values[panel("height")] = plan.Side + "?"
	r.good(r.Refresh())
	if got := r.desk.values[panel("height")]; got != plan.Side {
		t.Error(got)
	}
	r.desk.values[panel("height")] = "300"
	r.good(r.Refresh())
	if got := r.desk.values[panel("height")]; got != "300" {
		t.Error(got)
	}
}
