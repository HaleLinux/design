package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/HaleLinux/design/internal/kconf"
	"github.com/HaleLinux/design/internal/plan"
	"github.com/HaleLinux/design/internal/schema"
)

const tryingFile = "trying.json"

// trial is a design that the person is trying: they have not decided yet, and one word brings back what was there before
// the first one, however many they tried since.
type trial struct {
	Name   string             `json:"name"`
	Title  Note               `json:"title"`
	From   called             `json:"from"`
	Before map[string]any     `json:"before"`
	Slots  map[string]*string `json:"slots,omitempty"`
}

// called is a design by its name and by what people read.
type called struct {
	Name  string `json:"name"`
	Title Note   `json:"title"`
}

func (t trial) shown() map[string]any {
	return map[string]any{"name": t.Name, "title": t.Title, "from": t.From}
}

// first is the desktop that Hale began with. It is what a design without a word stands for.
var first = called{"ufuk", Note{TR: "Ufuk", EN: "Horizon"}}

func (a *App) titleOf(style string) Note {
	if style == schema.Line {
		return first.Title
	}
	return a.World.StyleTitle(style)
}

// trying returns what is being tried, nil for nothing.
func (a *App) trying() (*trial, error) {
	raw, err := os.ReadFile(a.dir(tryingFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t trial
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("%s: %w", a.dir(tryingFile), err)
	}
	return &t, nil
}

// trial writes down what is being tried, or that nothing is any more, in the same step as the change itself. was is what
// the settings held before it.
func (a *App) trial(w want, c *change, was map[string]*string, changed bool) error {
	file := a.dir(tryingFile)
	switch {
	case w.kind == "refresh":
	case w.kind == "try" && changed:
		if w.try.Slots == nil {
			w.try.Slots = map[string]*string{}
		}
		for s, v := range was {
			if _, ok := w.try.Slots[s]; !ok { // the oldest has the last word
				w.try.Slots[s] = v
			}
		}
		raw, err := pretty(w.try)
		if err != nil {
			return err
		}
		c.files[file] = raw
	case w.kind == "back" || changed: // whoever goes on from here has decided
		if _, err := os.Stat(file); err == nil {
			c.files[file] = nil
		}
	}
	return nil
}

// Try puts a design in the place of the present one, until the person has decided.
func (a *App) Try(name string) (Answer, error) { return a.take(name, "try", false) }

// before says what a trial goes back to. A design of the person that has no name yet gets one, so nothing can be lost.
func (a *App) before(d schema.Flat, w *want) error {
	from, ok := a.known(d)
	if !ok {
		name := "My own design"
		if a.turkish() {
			name = "Kendi tasarımım"
		}
		name = a.free(name)
		raw, err := pretty(withVersion(d))
		if err != nil {
			return err
		}
		w.keep = map[string][]byte{a.savedFile(name): raw}
		from = called{name, Note{TR: name, EN: name}}
	}
	w.try.From, w.try.Before = from, d.Tree()
	return nil
}

// known finds the design that a person has now among those that have a name.
func (a *App) known(d schema.Flat) (called, bool) {
	for _, one := range a.all() {
		if alike(one.design, d) {
			return called{one.name, one.title}, true
		}
	}
	return first, alike(d, schema.Flat{})
}

// alike compares two designs without what belongs to the person and not to a look.
func alike(a, b schema.Flat) bool {
	return !slices.ContainsFunc(schema.Changed(a, b), func(p string) bool { return !personal(p) && p != "look" })
}

// free is the name, or the name with a number when there is a design with it.
func (a *App) free(name string) string {
	out := name
	for n := 2; a.exists(out); n++ {
		out = fmt.Sprintf("%s %d", name, n)
	}
	return out
}

func (a *App) exists(name string) bool {
	if _, ok := a.ready(name); ok {
		return true
	}
	_, err := os.Lstat(a.savedFile(name))
	return err == nil
}

var untried = schema.Problem{Field: "", Text: "nothing is being tried; `undo` takes back the last change"}

// Keep decides for what is being tried.
func (a *App) Keep() (Answer, error) {
	done, err := a.lock()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	if err := a.recover(); err != nil {
		return Answer{}, err
	}
	now, err := a.trying()
	if err != nil || now == nil {
		return refuse(untried), err
	}
	if err := put(a.dir(tryingFile), nil); err != nil {
		return Answer{}, err
	}
	return Answer{OK: true, Text: &Note{TR: "“" + now.Title.TR + "” kaldı.", EN: "“" + now.Title.EN + "” stays."}}, nil
}

// Back brings back what was there before the first try.
func (a *App) Back() (Answer, error) {
	d, _, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	now, err := a.trying()
	if err != nil {
		return Answer{}, err
	}
	if now == nil {
		return refuse(untried), nil
	}
	return a.goBack(d, now)
}

func (a *App) goBack(d schema.Flat, now *trial) (Answer, error) {
	after, err := flat(now.Before)
	if err != nil {
		return Answer{}, err
	}
	return a.real(d, want{design: after, asked: schema.Changed(d, after), kind: "back", name: now.From.Title, back: now.Slots})
}

// turkish tells in which language a name is given. The assistant and services start this program without the words of the
// session, so the settings of the person and of the computer are asked too.
func (a *App) turkish() bool {
	lang := a.Lang
	if lang == "C" || strings.HasPrefix(lang, "C.") || lang == "POSIX" { // that is no language
		lang = ""
	}
	if lang == "" {
		for _, g := range [][2]string{{"Translations", "LANGUAGE"}, {"Formats", "LANG"}} {
			if v, err := a.setting(plan.Slot{File: "plasma-localerc", Group: g[0], Key: g[1]}); err == nil && v != nil && lang == "" {
				lang = *v
			}
		}
	}
	if lang == "" {
		if raw, err := os.ReadFile("/etc/locale.conf"); err == nil {
			if v := kconf.Parse(append([]byte("[x]\n"), raw...)).Get("x", "LANG"); v != nil {
				lang = *v
			}
		}
	}
	return strings.HasPrefix(strings.Trim(lang, `"`), "tr")
}

func (a *App) savedFile(name string) string { return filepath.Join(a.savedDir(), name+".json") }

// upright gives the strip of the style tan its width again after it came to a wider or narrower screen.
func (a *App) upright(d schema.Flat) error {
	if a.World.StyleOf(d) != "tan" || !a.Desktop.Here() {
		return nil
	}
	s := plan.Slot{File: plan.Panel, Key: "height"}
	if now, err := a.Desktop.Read(s); err != nil || now != plan.Side+"?" {
		return nil // it fits, or the person gave it another width
	}
	return a.Desktop.Write(map[plan.Slot]string{s: plan.Side})
}
