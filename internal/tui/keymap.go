package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// cyrillicToQWERTY maps Russian ЙЦУКЕН keyboard layout characters onto their physical QWERTY key positions
// so single-key shortcuts remain identical when the user types with a Russian OS keyboard layout active.
var cyrillicToQWERTY = map[rune]rune{
	'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'е': 't', 'н': 'y', 'г': 'u', 'ш': 'i', 'щ': 'o', 'з': 'p',
	'ф': 'a', 'ы': 's', 'в': 'd', 'а': 'f', 'п': 'g', 'р': 'h', 'о': 'j', 'л': 'k', 'д': 'l',
	'х': '[', 'ъ': ']',
	'Х': '[', 'Ъ': ']',
	'ж': ';', 'Ж': ':',
	'э': '\'', 'Э': '\'',
	'ё': '`', 'Ё': '~',
	'я': 'z', 'ч': 'x', 'с': 'c', 'м': 'v', 'и': 'b', 'т': 'n', 'ь': 'm', 'б': ',',
	'Й': 'Q', 'Ц': 'W', 'У': 'E', 'К': 'R', 'Е': 'T', 'Н': 'Y', 'Г': 'U', 'Ш': 'I', 'Щ': 'O', 'З': 'P',
	'Ф': 'A', 'Ы': 'S', 'В': 'D', 'А': 'F', 'П': 'G', 'Р': 'H', 'О': 'J', 'Л': 'K', 'Д': 'L',
	'Я': 'Z', 'Ч': 'X', 'С': 'C', 'М': 'V', 'И': 'B', 'Т': 'N', 'Ь': 'M', 'Б': ',',
	'ю': '.', 'Ю': '.',
}

// NormalizeKeyForLang behaves like NormalizeKey while disambiguating the Russian ЙЦУКЕН
// physical '/' key (which emits '.') from the physical '.' key (which emits 'ю'/'Ю').
// In RU mode: physical '/' ('.') maps to "/" (Actions Hub), and 'ю'/'Ю' maps to "." (+1 turn).
// In EN mode: '/' maps to "/" and '.' maps to ".".
func NormalizeKeyForLang(msg tea.KeyMsg, lang string) string {
	if strings.EqualFold(strings.TrimSpace(lang), "ru") && msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && !msg.Alt {
		if msg.Runes[0] == '.' {
			return "/"
		}
	}
	return NormalizeKey(msg)
}

// NormalizeKey translates Russian ЙЦУКЕН letter keys to canonical lowercase QWERTY command keys
// while preserving layout-independent keys (enter, esc, tab, space, up, down, f1, ctrl+c, 1-4, ?)
// and isolating Alt-modified single letters so terminal Option/Meta shortcuts never trigger bare commands.
func NormalizeKey(msg tea.KeyMsg) string {
	switch msg.Type {
	case tea.KeyCtrlC:
		return "ctrl+c"
	case tea.KeyCtrlG:
		return "ctrl+g"
	case tea.KeyCtrlH:
		return "backspace"
	case tea.KeyCtrlL:
		return "ctrl+l"
	case tea.KeyCtrlA:
		return "ctrl+a"
	case tea.KeyCtrlP:
		return "ctrl+p"
	case tea.KeyCtrlK:
		return "ctrl+k"
	case tea.KeyCtrlN:
		return "ctrl+n"
	case tea.KeyEnter:
		return "enter"
	case tea.KeyEsc:
		return "esc"
	case tea.KeyBackspace:
		return "backspace"
	case tea.KeySpace:
		return "space"
	case tea.KeyTab:
		return "tab"
	case tea.KeyShiftTab:
		return "shift+tab"
	case tea.KeyUp:
		return "up"
	case tea.KeyDown:
		return "down"
	case tea.KeyLeft:
		return "left"
	case tea.KeyRight:
		return "right"
	case tea.KeyPgUp:
		return "pgup"
	case tea.KeyPgDown:
		return "pgdown"
	case tea.KeyHome:
		return "home"
	case tea.KeyEnd:
		return "end"
	case tea.KeyF1:
		return "f1"
	case tea.KeyF2:
		return "f2"
	case tea.KeyF4:
		return "f4"
	case tea.KeyRunes:
		if len(msg.Runes) == 1 {
			r := msg.Runes[0]
			if msg.Alt {
				if mapped, ok := cyrillicToQWERTY[r]; ok {
					return "alt+" + strings.ToLower(string(mapped))
				}
				return "alt+" + strings.ToLower(string(r))
			}
			if r == ' ' {
				return "space"
			}
			if r == '?' {
				return "?"
			}
			if mapped, ok := cyrillicToQWERTY[r]; ok {
				return strings.ToLower(string(mapped))
			}
			return strings.ToLower(string(r))
		}
	default:
	}
	s := strings.ToLower(msg.String())
	if s == " " {
		return "space"
	}
	return s
}
