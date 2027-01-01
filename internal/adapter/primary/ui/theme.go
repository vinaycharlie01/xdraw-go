package ui

import (
	"context"
	"errors"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/color"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/editor"
	"github.com/vinaycharlie01/xdraw-go/internal/port"
)

// The themes one can choose. They are named as in the settings of the React app.
const (
	lightTheme, darkTheme, systemTheme = "light", "dark", "system"
	// themeSetting is what the desk keeps the chosen theme as.
	themeSetting = "theme"
)

// The colors of the window, in the light and in the dark. mygo picks one of the
// two when it draws, so that nothing has to be made anew when the theme changes.
// They are those of theme.scss.
var (
	page        = pair("#ffffff", "#121212") // behind everything
	island      = pair("#ffffff", "#232329")
	ink         = pair("#1b1b1f", "#e3e3e8")
	muted       = pair("#b8b8b8", "#7a7a7a")
	menuKeys    = s.LightDark(s.Hex("#999999"), s.Hex("#e3e3e8").Alpha(0.5))
	active      = pair("#030064", "#e0dfff")
	activeFill  = pair("#e0dfff", "#403e6a")
	hoverFill   = pair("#f1f0ff", "#2e2d39")
	buttonFill  = pair("#f6f6f9", "#2e2d39")
	buttonHover = pair("#f1f0ff", "#363541") // of a button with a fill
	surface     = pair("#ececf4", "#232329")
	primary     = pair("#6965db", "#a8a5ff")
	brandHover  = pair("#5753d0", "#bbb8ff")
	onPrimary   = pair("#ffffff", "#121212")

	swatchEdge = s.LightDark(s.RGBA(0, 0, 0, 0.08), s.Hex("#3d3d3d"))
	swatchRing = pair("#4a47b1", "#beb9ff")
	checker    = s.RGBA(0, 0, 0, 20.0/255) // over the island
	sliderFill = pair("#ccccff", "#504d7a")
	sliderKnob = s.Hex("#3d3d3d")
	lockInk    = s.Hex("#7a7a7a")
	tipFill    = s.Hex("#232329")
	tipInk     = s.Hex("#e3e3e8")

	islandShade = shade(0.05)
	popupShade  = shade(0.18)
	islandLook  = s.Of(s.Position(s.Absolute), s.Background(island), s.Radius(8), islandShade)
)

// The colors of what is drawn over the drawing. They are those of
// interactiveScene.ts and renderSnaps.ts.
var (
	selectionColor = pair("#6965db", "#b4b0ff")
	groupColor     = converted("#000000")
	lockedColor    = converted("#ced4da")
	boxColor       = converted("rgba(0, 0, 200, 0.04)")
	pointEdge      = converted("#5e5ad8")
	pointFill      = converted("rgba(255, 255, 255, 0.9)")
	middleFill     = converted("rgba(177, 151, 252, 0.7)")
	knobFill       = converted("#ffffff")
	knobGlow       = converted("rgba(105, 101, 219, 0.4)")
	focusEdge      = converted("rgba(134, 131, 226, 0.6)")
	focusHover     = converted("rgba(134, 131, 226, 0.9)")
	attachColor    = pair("#6abdfc", "#68b6f0")
	sideColor      = s.LightDark(s.RGBA(65, 65, 65, 0.5), s.RGBA(237, 237, 237, 0.8))
	guideColor     = pair("#ff6b6b", "#ff9090")
	targetColor    = converted("rgb(0, 118, 255)") // of the frame that something goes into
	gridThin       = converted("#e5e5e5")
	gridBold       = converted("#dddddd")
	frameColor     = converted("#bbbbbb")
	frameNameColor = pair("#999999", "#7a7a7a")
	missingPicture = pair("#e7e7e7", "#2e2e2e")
)

func pair(light, dark string) s.Color { return s.LightDark(s.Hex(light), s.Hex(dark)) }

// converted is a color that the dark theme converts like those of the drawing.
func converted(css string) s.Color {
	return s.LightDark(paint(css, 1), paint(color.Dark(css), 1))
}

// shade is the shadow of what lies over the drawing.
func shade(far float32) s.Attr {
	return s.Shadow(
		s.BoxShadow{Blur: 1, Color: s.RGBA(0, 0, 0, 0.17)},
		s.BoxShadow{Blur: 3, Color: s.RGBA(0, 0, 0, 0.08)},
		s.BoxShadow{Y: 7, Blur: 14, Color: s.RGBA(0, 0, 0, far)},
	)
}

// keptTheme returns the theme that was chosen last. The first one is light.
func keptTheme(desk port.Desk) (string, error) {
	kept, err := desk.Setting(context.Background(), themeSetting)
	if err != nil && !errors.Is(err, port.ErrNotFound) {
		return "", err
	}
	if kept == darkTheme || kept == systemTheme {
		return kept, nil
	}
	return lightTheme, nil
}

// setTheme chooses a theme, and keeps the choice.
func (a *App) setTheme(theme string) {
	a.theme.Set(theme)
	a.fail(a.Desk.SaveSetting(context.Background(), themeSetting, theme))
}

// toggleTheme goes to the other one of light and dark, also from that of the
// system. It ports actionToggleTheme.
func (a *App) toggleTheme() {
	if a.dark() {
		a.setTheme(lightTheme)
	} else {
		a.setTheme(darkTheme)
	}
}

// togglesTheme reports whether a key switches the theme.
func togglesTheme(key string, m editor.Modifiers) bool {
	return key == "d" && m.Alt && m.Shift && !m.Ctrl
}

// dark reports whether the window is dark now.
func (a *App) dark() bool { return a.context.Theme().Dark }

// followTheme shows the window in the chosen theme from now on. That of the
// system is followed while the app runs.
func (a *App) followTheme() {
	ui.Effect(func() {
		chosen := a.theme.Get()
		if a.Appearance != nil {
			a.Appearance(chosen)
		}
		switch now := a.context.Preferences(); chosen {
		case lightTheme:
			a.context.SetTheme(ui.LightTheme().WithPreferences(now))
		case darkTheme:
			a.context.SetTheme(ui.DarkTheme().WithPreferences(now))
		default:
			a.context.SetTheme(nil)
		}
	})
}

const (
	themeRow                    = 40 // with the gap below it
	radioWidth, radioHeight     = 32, 24
	radioPadding, radioGap      = 3, 2
	radiosWidth, radiosHeight   = 3*radioWidth + 2*radioGap + 2*radioPadding + 2, 32
	radiosRadius, radioRadius   = 10, 8
	radiosRight, radiosTextLeft = 16, 16
)

// themes has a button for each theme. The menu stays open, as in the React app.
func (a *App) themes(top float32, shortcut string) {
	say := a.Texts.Text
	radios(say("labels.theme"), top, a.theme.Get, a.setTheme, []choice[string]{
		{"sun", say("buttons.lightMode") + " - " + shortcut, lightTheme},
		{"moon", say("buttons.darkMode") + " - " + shortcut, darkTheme},
		{"desktop", say("buttons.systemMode"), systemTheme},
	})
}

// radios are three buttons of which one is on, in a line of a menu. Those
// without an icon show their label.
func radios[T comparable](name string, top float32, chosen func() T, choose func(T), all []choice[T]) {
	ui.Row().Style(s.Position(s.Absolute), s.Left(radiosTextLeft), s.Right(radiosRight), s.Top(top), s.Height(radiosHeight),
		s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text(name)
		ui.DynamicOn(chosen, func(now T) {
			ui.Row().Style(s.Width(radiosWidth), s.Height(radiosHeight), s.Padding(radioPadding), s.Gap(radioGap), s.Radius(radiosRadius),
				s.BorderWidth(1), s.BorderColor(hoverFill)).Children(func() {
				for _, c := range all {
					shown, fill, over := primary, island, s.TextColor(brandHover)
					if c.value == now {
						shown, fill, over = onPrimary, primary, s.Background(brandHover)
					}
					ui.ButtonBase().Label(c.label).Tooltip(c.label).OnClick(func() { choose(c.value) }).
						Style(s.Width(radioWidth), s.Height(radioHeight), s.Padding(0), s.Radius(radioRadius), s.Cursor(s.CursorPointer),
							s.TextColor(shown), s.Background(fill), s.Hover(over)).
						Children(func() {
							if c.icon == "" {
								ui.Text(c.label)
							} else {
								ui.Icon(icons[c.icon]).Style(s.Width(iconSize), s.Height(iconSize))
							}
						})
				}
			})
		})
	})
}
