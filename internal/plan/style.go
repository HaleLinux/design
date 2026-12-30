package plan

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/HaleLinux/design/internal/colour"
	"github.com/HaleLinux/design/internal/schema"
	"github.com/HaleLinux/theme/tools/tokens"
)

// Side is the width of a strip that stands upright: 244 pixels, or 76 on a narrow screen. Which of them it is, only the
// running desktop knows.
const Side = "side"

// Decoration is the window frame of Hale, which every style but `line` has.
const Decoration = "org.halelinux.frame"

// StyleOf names the style that a design stands on. One that this Hale does not know, or does not deliver, is `line`.
func (w World) StyleOf(d schema.Flat) string {
	name := d.Text("style", schema.Line)
	if _, ok := w.style(name); ok {
		return name
	}
	return schema.Line
}

// StyleTitle is what people call a style.
func (w World) StyleTitle(name string) colour.Note {
	var f styleFile
	if raw, err := os.ReadFile(w.shared("hale/styles/" + name + ".json")); err == nil {
		_ = json.Unmarshal(raw, &f)
	}
	return f.Title
}

type styleFile struct {
	Title  colour.Note    `json:"title"`
	Design map[string]any `json:"design"`
}

// style reads the values of a style. The style `line` has none: they are the defaults.
func (w World) style(name string) (schema.Flat, bool) {
	if name == schema.Line || !slices.Contains(schema.Styles, name) {
		return nil, false
	}
	raw, err := os.ReadFile(w.shared("hale/styles/" + name + ".json"))
	if err != nil {
		return nil, false
	}
	var f styleFile
	if err := json.Unmarshal(raw, &f); err != nil || f.Design == nil {
		return nil, false
	}
	inner, err := json.Marshal(f.Design)
	if err != nil {
		return nil, false
	}
	d, err := schema.Read(strings.NewReader(string(inner)))
	if err != nil {
		return nil, false
	}
	d, _ = schema.Check(d)
	d["style"] = name
	return d, true
}

// Effective lays the choices of a person over the style that they stand on. Choices that do not count in this style are
// left out. A design without a style comes back as it is.
func (w World) Effective(d schema.Flat) schema.Flat {
	name := w.StyleOf(d)
	own := d.Clone()
	delete(own, "style")
	for p, v := range d {
		if schema.Idle(name, p, v) {
			delete(own, p)
		}
	}
	base, ok := w.style(name)
	if !ok {
		return own
	}
	// An older part of Hale beside this one: what is not there cannot be shown.
	if n := base.Text("icons", ""); n != "" && !w.HasIcons(n) {
		delete(base, "icons")
	}
	if n := base.Text("wallpaper.name", ""); n != "" && w.Installed(n) == "" {
		delete(base, "wallpaper.name")
		delete(base, "wallpaper.kind")
	}
	return over(base, own)
}

// over is base.Lay for wallpapers as well: what belongs to another kind than the one that comes out goes.
func over(base, own schema.Flat) schema.Flat {
	for _, one := range [][2]string{{"wallpaper.name", "wallpaper.file"}, {"wallpaper.file", "wallpaper.name"}} {
		if _, ok := own[one[0]]; ok {
			delete(base, one[1])
		}
	}
	out := base.Lay(own)
	kind := out.Text("wallpaper.kind", "sky")
	if kind != "picture" {
		delete(out, "wallpaper.name")
		delete(out, "wallpaper.file")
	}
	if kind != "color" {
		delete(out, "wallpaper.color")
	}
	return out
}

// Untouched is the finished look of a style that nobody has changed. It reads nothing of the person and of this computer
// but the style itself.
func Untouched(w World, name string) (*Look, error) {
	d, ok := w.style(name)
	if !ok {
		return nil, fmt.Errorf("there is no style %q in %s; possible are %s", name, strings.Join(w.Shared, ", "), strings.Join(schema.Styles[1:], ", "))
	}
	k, err := tokens.Load()
	if err != nil {
		return nil, err
	}
	m := maker{World: w, d: d, style: name, tokens: k, t: &Target{}}
	var bad []schema.Problem
	if m.moods, bad = colour.Make(d, k); len(bad) > 0 {
		return nil, bad[0]
	}
	if err := m.tokensOf(); err != nil {
		return nil, err
	}
	err = m.look()
	return m.t.Look, err
}

// styled is has, and the style itself where there is one: then the value is always said.
func (m *maker) styled(paths ...string) []string {
	from := m.has(paths...)
	if m.style != schema.Line {
		from = append(from, "style")
	}
	return from
}

// frame writes which style it is where scripts of Plasma and the window frame look for it.
func (m *maker) frame() error {
	if m.style == schema.Line {
		return nil
	}
	m.set(m.styled(), "halerc", "Look", "Style", m.style)
	m.set(m.styled(), "kwinrc", "HaleFrame", "Shape", m.style)
	m.set(m.styled("windows.radius"), "kwinrc", "HaleFrame", "Radius", tokens.Number(m.d.Number("windows.radius", m.tokens.Radius)))
	return nil
}

// dress names the window frame and the drawing of Plasma's own parts in a look of KDE.
func (m *maker) dress(put func(group, key, value string)) {
	if m.style == schema.Line {
		return
	}
	put("kwinrc][org.kde.kdecoration2", "library", Decoration)
	put("kwinrc][org.kde.kdecoration2", "theme", "")
	if name := "hale-" + m.style; m.HasDrawing(name) {
		put("plasmarc][Theme", "name", name)
	}
}

// HasDrawing tells whether a style of Plasma is there.
func (w World) HasDrawing(name string) bool {
	return w.shared("plasma/desktoptheme/"+name) != ""
}

// links are the two things that a person from Windows looks for on the desktop. They lie among the files of the person,
// so they are Loose: see Target.
func (m *maker) links() error {
	dir := m.Desktop()
	if m.style != "pano" || dir == "" {
		return nil
	}
	for name, text := range map[string]string{
		"hale-computer.desktop": "URL=computer:/\nIcon=computer\nName=This Computer\nName[tr]=Bilgisayar\n",
		"hale-trash.desktop":    "URL=trash:/\nIcon=user-trash-full\nEmptyIcon=user-trash\nName=Trash\nName[tr]=Çöp Kutusu\n",
	} {
		path := filepath.Join(dir, name)
		m.file(path, []byte("[Desktop Entry]\nType=Link\n"+text), []string{"style"})
		m.t.Loose[path] = true
	}
	return nil
}

// Desktop is the folder whose files the desktop shows, empty when the person has none.
func (w World) Desktop() string {
	raw, _ := os.ReadFile(filepath.Join(w.Config, "user-dirs.dirs"))
	for line := range strings.Lines(string(raw)) {
		v, ok := strings.CutPrefix(strings.TrimSpace(line), "XDG_DESKTOP_DIR=")
		if !ok {
			continue
		}
		dir := strings.Trim(v, `"`)
		if rest, ok := strings.CutPrefix(dir, "$HOME"); ok {
			dir = w.Home + "/" + rest
		}
		if dir = filepath.Clean(dir); !filepath.IsAbs(dir) || dir == filepath.Clean(w.Home) { // the home folder itself means: none
			return ""
		}
		return dir
	}
	return filepath.Join(w.Home, "Desktop")
}
