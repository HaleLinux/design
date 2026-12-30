package app

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"

	"github.com/HaleLinux/design/internal/schema"
)

const toldFile = "told.json"

// News are the themes that this person has not been told of. The first desktop of Hale is none: everybody had it.
func (a *App) News() (any, error) {
	d, _, done, err := a.begin()
	if err != nil {
		return nil, err
	}
	defer done()
	if err := a.newcomer(d); err != nil {
		return nil, err
	}
	told, _, err := a.told()
	if err != nil {
		return nil, err
	}
	out := []called{}
	for _, t := range a.themes() {
		if !slices.Contains(told, t.Name) {
			out = append(out, t)
		}
	}
	return map[string]any{"ok": true, "themes": out}, nil
}

// NewsSeen marks all themes as told.
func (a *App) NewsSeen() (Answer, error) {
	done, err := a.lock()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	return Answer{OK: true}, a.tellAll()
}

func (a *App) themes() (out []called) {
	for _, one := range a.all() {
		if one.kind == "theme" && a.World.StyleOf(one.design) != schema.Line {
			out = append(out, called{one.name, one.title})
		}
	}
	return out
}

func (a *App) told() (names []string, ever bool, err error) {
	raw, err := os.ReadFile(a.dir(toldFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &names)
	}
	return names, true, err
}

func (a *App) tellAll() error {
	names, _, err := a.told()
	if err != nil {
		names = nil // it cannot be read, so it is written anew
	}
	for _, t := range a.themes() {
		if !slices.Contains(names, t.Name) {
			names = append(names, t.Name)
		}
	}
	raw, err := pretty(names)
	if err != nil {
		return err
	}
	return put(a.dir(toldFile), raw)
}

// newcomer finds out who is new here: somebody who has one of the desktops from the start, from the installer or from
// /etc/skel, and was never told of any. They know what there is; only what comes later is news for them.
func (a *App) newcomer(d schema.Flat) error {
	if _, ever, _ := a.told(); ever || a.World.StyleOf(d) == schema.Line {
		return nil
	}
	return a.tellAll()
}
