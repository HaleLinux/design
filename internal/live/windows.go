package live

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// The window manager keeps windows where they are when the strip comes to their side, and it would cover their title
// lines. Those that hang over the edge of the screen were put there by the person and stay.
const makeRoom = `for (const w of workspace.windowList()) {
    if (!w.normalWindow || w.fullScreen || w.tile || !w.moveable || !w.output) continue;
    const s = w.output.geometry, a = workspace.clientArea(KWin.MaximizeArea, w), g = w.frameGeometry;
    // One direction: where the window begins and how long it is, of the screen, of what is free, and of itself.
    const fit = (s0, s1, a0, a1, g0, g1) => {
        const before = g0 >= s0 && g0 < a0, behind = g0 + g1 <= s0 + s1 && g0 + g1 > a0 + a1;
        if (!before && !behind) return [g0, g1];
        const long = w.resizeable ? Math.min(g1, a1) : g1;
        return [Math.max(a0, before ? a0 : a0 + a1 - long), long];
    };
    const [x, width] = fit(s.x, s.width, a.x, a.width, g.x, g.width), [y, height] = fit(s.y, s.height, a.y, a.height, g.y, g.height);
    if (x !== g.x || y !== g.y || width !== g.width || height !== g.height) w.frameGeometry = {x: x, y: y, width: width, height: height};
}`

// room moves windows out from under the strip. The strip needs a moment for its new place, on slow computers a longer one.
func (p *Plasma) room() error {
	for _, wait := range []time.Duration{250 * time.Millisecond, 500 * time.Millisecond} {
		time.Sleep(wait)
		if err := p.windows(makeRoom); err != nil {
			return err
		}
	}
	return nil
}

// windows runs a script in the window manager once.
func (p *Plasma) windows(script string) error {
	f, err := os.CreateTemp(os.Getenv("XDG_RUNTIME_DIR"), "hale-design-*.js")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(script)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	name := filepath.Base(f.Name())
	var number int32
	if err := p.call("org.kde.KWin", "/Scripting", "org.kde.kwin.Scripting.loadScript", f.Name(), name).Store(&number); err != nil {
		return err
	}
	err = p.call("org.kde.KWin", fmt.Sprintf("/Scripting/Script%d", number), "org.kde.kwin.Script.run").Err
	return errors.Join(err, p.call("org.kde.KWin", "/Scripting", "org.kde.kwin.Scripting.unloadScript", name).Err)
}
