package schema

import (
	"slices"
	"strings"
)

// Line is the first desktop of Hale, and what is meant when a design names no style.
const Line = "line"

// Styles are the desktops of Hale.
var Styles = []string{Line, "tan", "ada", "pano"}

const styleAbout = "which desktop of Hale the design stands on, an arrangement of the whole screen with its own colours, fonts, wallpaper, icons and window frame. " +
	"pano: like Windows, a taskbar with a start menu below, names of windows, icons on the desktop. " +
	"ada: like macOS, glass, a thin bar with an island at the top, a dock at the bottom, buttons of windows at the left. " +
	"tan: Hale's own, the work in a column at the left and the day as a ring on the wallpaper. " +
	"line: the first one, a quiet strip at the bottom. " +
	"What the person chose stays over the style, so when somebody wants the whole desktop as it was drawn, send null for the other fields that `show` has in `design`"

// Edges are the sides of the screen where the strip can stand, the usual one first.
var Edges = map[string][]string{Line: {"bottom", "top"}, "tan": {"left", "right"}, "ada": {"top"}, "pano": {"bottom", "top"}}

// Idle tells whether a choice does not count in a style. It stays in the design for the style in which it does.
func Idle(style, field string, v any) bool {
	switch field {
	case "strip.position":
		s, _ := v.(string)
		return !slices.Contains(Edges[style], s)
	case "strip.height":
		return style == "tan"
	case "strip.width", "strip.floating", "windows.border", "windows.titlebar":
		return style != Line
	}
	return style != Line && strings.HasPrefix(field, "colors.") && strings.HasSuffix(field, ".frame")
}
