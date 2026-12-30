package app

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/HaleLinux/design/internal/plan"
	"github.com/HaleLinux/design/internal/schema"
)

// Ready is a design in /usr/share/hale/designs: a design with words about it.
type Ready struct {
	Title  Note           `json:"title"`
	About  Note           `json:"about"`
	Theme  bool           `json:"theme"` // one of the desktops that Hale offers first
	Design map[string]any `json:"design"`
}

// Listed is an entry of `list`.
type Listed struct {
	Name    string `json:"name"`
	Title   Note   `json:"title"`
	About   *Note  `json:"about,omitempty"`
	Source  string `json:"source"` // hale or own
	Kind    string `json:"kind"`   // own, theme or colors
	Style   string `json:"style"`
	Present bool   `json:"present,omitempty"`
	// Preview is enough for a small picture: the finished values.
	Preview *plan.Look `json:"preview"`
	Mood    string     `json:"mood"` // the mood that shows it best
}

var savedName = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} _.()-]{0,59}$`)

func (a *App) savedDir() string { return filepath.Join(a.World.Config, "hale/designs") }

// personal are choices that belong to the person and not to a look.
func personal(p string) bool {
	return strings.HasPrefix(p, "keys.") || p == "fonts.scale" || p == "cursor.size" || p == "strip.apps"
}

func misnamed(name string) *schema.Problem {
	if !savedName.MatchString(name) || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return &schema.Problem{Field: "name", Text: "a name has 1 to 60 letters, digits, spaces, - or _, and begins with a letter or a digit"}
	}
	return nil
}

// Save keeps the present design under a name.
func (a *App) Save(name string) (Answer, error) {
	if bad := misnamed(name); bad != nil {
		return refuse(*bad), nil
	}
	if _, ok := a.ready(name); ok {
		return refuse(schema.Problem{Field: "name", Text: "a design that comes with Hale has this name; choose another one"}), nil
	}
	d, _, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	raw, err := pretty(withVersion(d))
	if err != nil {
		return Answer{}, err
	}
	if err := os.MkdirAll(a.savedDir(), 0o700); err != nil {
		return Answer{}, err
	}
	if err := put(a.savedFile(name), raw); err != nil {
		return Answer{}, err
	}
	return Answer{OK: true, Text: &Note{TR: "Görünüm “" + name + "” adıyla saklandı.", EN: "The look was kept as “" + name + "”."}}, nil
}

func (a *App) ready(name string) (Ready, bool) {
	var r Ready
	if !savedName.MatchString(name) {
		return r, false
	}
	for _, d := range a.World.Shared {
		if raw, err := os.ReadFile(filepath.Join(d, "hale/designs", name+".json")); err == nil && json.Unmarshal(raw, &r) == nil {
			return r, true
		}
	}
	return r, false
}

// Load puts a design in the place of the present one. What belongs to the person and not to a look stays when the design
// says nothing about it: shortcuts, the size of text and pointer, the applications on the strip.
func (a *App) Load(name string, dry bool) (Answer, error) { return a.take(name, "load", dry) }

func (a *App) take(name, kind string, dry bool) (Answer, error) {
	raw, title, err := a.open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return refuse(nobody), nil
	}
	if err != nil {
		return refuse(schema.Problem{Field: "name", Text: err.Error()}), nil
	}
	part, bad := schema.Check(raw)
	if len(bad) > 0 {
		return refuse(bad...), nil
	}
	// Icons are no reason to refuse a whole design: an older system may not have those that it names.
	if n := part.Text("icons", ""); n != "" && !a.World.HasIcons(n) {
		delete(part, "icons")
	}
	before, _, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	stays := schema.Flat{}
	for p, v := range before {
		if personal(p) {
			stays[p] = v
		}
	}
	w := want{design: stays.Lay(part), kind: kind, name: title, dry: dry}
	if kind == "try" {
		now, err := a.trying()
		if err != nil {
			return Answer{}, err
		}
		if now == nil {
			w.try = &trial{Name: name, Title: title}
			if err := a.before(before, &w); err != nil {
				return Answer{}, err
			}
		} else {
			if was, err := flat(now.Before); err == nil && len(schema.Changed(was, plain(w.design.Clone()))) == 0 {
				return a.goBack(before, now) // they went back by choosing what they had
			}
			now.Name, now.Title = name, title
			w.try = now
		}
	}
	return a.lay(before, part, w)
}

var nobody = schema.Problem{Field: "name", Text: "there is no design with this name; `list` shows all of them"}

// own looks whether a name is that of a design which the person saved.
func (a *App) own(name string) *schema.Problem {
	if _, ok := a.ready(name); ok {
		return &schema.Problem{Field: "name", Text: "this design comes with Hale; only saved ones can be renamed or deleted"}
	}
	if !savedName.MatchString(name) || !a.exists(name) {
		return &nobody
	}
	return nil
}

// Forget deletes a saved design. What is on the screen stays as it is.
func (a *App) Forget(name string) (Answer, error) {
	done, err := a.lock()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	if bad := a.own(name); bad != nil {
		return refuse(*bad), nil
	}
	if err := put(a.savedFile(name), nil); err != nil {
		return Answer{}, err
	}
	a.clean()
	return Answer{OK: true, Text: &Note{TR: "“" + name + "” silindi.", EN: "“" + name + "” was deleted."}}, nil
}

// Rename gives a saved design another name.
func (a *App) Rename(name, to string) (Answer, error) {
	if bad := misnamed(to); bad != nil {
		return refuse(*bad), nil
	}
	_, _, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	if bad := a.own(name); bad != nil {
		return refuse(*bad), nil
	}
	if a.exists(to) {
		return refuse(schema.Problem{Field: "new", Text: "there is a design with this name already; choose another one"}), nil
	}
	if err := a.move(name, to); err != nil {
		return Answer{}, err
	}
	return Answer{OK: true, Text: &Note{TR: "“" + name + "” artık “" + to + "”.", EN: "“" + name + "” is “" + to + "” now."}}, nil
}

// move renames a saved design everywhere where its name stands, in one step.
func (a *App) move(name, to string) error {
	raw, err := os.ReadFile(a.savedFile(name))
	if err != nil {
		return err
	}
	c := change{files: map[string][]byte{a.savedFile(name): nil, a.savedFile(to): raw}}
	now, err := a.trying()
	if err != nil {
		return err
	}
	if now != nil {
		title := Note{TR: to, EN: to}
		if now.Name == name {
			now.Name, now.Title = to, title
		}
		if now.From.Name == name {
			now.From = called{to, title}
		}
		if c.files[a.dir(tryingFile)], err = pretty(now); err != nil {
			return err
		}
	}
	l, err := a.ledger()
	if err != nil {
		return err
	}
	return a.commit(c, &l)
}

// apart gives a saved design another name when a newer Hale brings a ready one with the same: only one of them could be
// reached.
func (a *App) apart() error {
	for _, name := range a.saved() {
		if _, ok := a.ready(name); ok {
			if err := a.move(name, a.free(name)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *App) open(name string) (schema.Flat, Note, error) {
	if !savedName.MatchString(name) {
		return nil, Note{}, fs.ErrNotExist
	}
	if r, ok := a.ready(name); ok {
		d, err := flat(r.Design)
		return d, r.Title, err
	}
	f, err := os.Open(a.savedFile(name))
	if err != nil {
		return nil, Note{}, err
	}
	defer f.Close()
	d, err := schema.Read(f)
	return d, Note{TR: name, EN: name}, err
}

func (a *App) saved() (names []string) {
	files, _ := filepath.Glob(a.savedDir() + "/*.json")
	for _, p := range files {
		names = append(names, strings.TrimSuffix(filepath.Base(p), ".json"))
	}
	slices.Sort(names)
	return names
}

// named is a design that can be loaded.
type named struct {
	name, kind string // own, theme or colors
	title      Note
	about      *Note
	design     schema.Flat
}

// all are the designs that can be loaded: those of the person, the desktops of Hale in the order in which they are
// offered, and the others.
func (a *App) all() (out []named) {
	add := func(n named, raw schema.Flat, err error) {
		d, bad := schema.Check(raw)
		if n.design = plain(d); err == nil && len(bad) == 0 && len(schema.Whole(a.World.Effective(d))) == 0 {
			out = append(out, n)
		}
	}
	for _, name := range a.saved() {
		if _, ready := a.ready(name); !ready {
			d, title, err := a.open(name)
			add(named{name: name, kind: "own", title: title}, d, err)
		}
	}
	seen, from := map[string]bool{}, len(out)
	for _, dir := range a.World.Shared {
		files, _ := filepath.Glob(filepath.Join(dir, "hale/designs/*.json"))
		slices.Sort(files)
		for _, p := range files {
			name := strings.TrimSuffix(filepath.Base(p), ".json")
			r, ok := a.ready(name)
			if !ok || seen[name] {
				continue
			}
			seen[name] = true
			n := named{name: name, kind: "colors", title: r.Title, about: &r.About}
			if r.Theme {
				n.kind = "theme"
			}
			d, err := flat(r.Design)
			add(n, d, err)
		}
	}
	order := func(n named) int {
		if n.kind != "theme" {
			return len(schema.Styles) + 1
		}
		if n.design["style"] == nil { // the first desktop comes last
			return len(schema.Styles)
		}
		return slices.Index(schema.Styles, n.design.Text("style", ""))
	}
	slices.SortStableFunc(out[from:], func(x, y named) int { return order(x) - order(y) })
	return out
}

// List shows the designs that can be loaded, those of the person first.
func (a *App) List() (any, error) {
	now, _, done, err := a.begin()
	if err != nil {
		return nil, err
	}
	defer done()
	out := []Listed{}
	for _, n := range a.all() {
		t, bad, err := plan.Make(a.World, full(n.design))
		if err != nil || len(bad) > 0 {
			continue
		}
		mood := n.design.Text("look", "")
		if mood != "day" && mood != "night" {
			mood, _ = a.mood()
		}
		source := "hale"
		if n.kind == "own" {
			source = "own"
		}
		out = append(out, Listed{Name: n.name, Title: n.title, About: n.about, Source: source, Kind: n.kind, Style: a.World.StyleOf(n.design),
			Present: alike(n.design, now), Preview: t.Look, Mood: mood})
	}
	return map[string]any{"ok": true, "designs": out}, nil
}
