package kit

// IconMode selects the active glyph set for HUD, navigation, Life Story, and modals.
type IconMode int

const (
	// IconUnicode uses safe single-cell BMP Unicode glyphs universally supported in monospace fonts.
	IconUnicode IconMode = iota
	// IconNerd uses patched Nerd Font glyphs (every 2-cell icon carries a trailing space to prevent overlap).
	IconNerd
	// IconASCII uses strict 7-bit ASCII symbols for dumb/minimal terminals.
	IconASCII
)

// IconSet holds semantic UI glyphs resolved for the active IconMode.
type IconSet struct {
	Play       string
	Pause      string
	Health     string
	Stress     string
	Education  string
	Reputation string
	Cash       string
	TabLife    string
	TabMoney   string
	TabWorld   string
	Good       string
	Bad        string
	News       string
	Queue      string
	Opp        string
	Pin        string
	Lock       string
	Death      string
	Bullet     string
}

// IconsFor returns the canonical semantic IconSet for mode.
// All Nerd Font 2-cell icons include a mandatory trailing ASCII space.
func IconsFor(mode IconMode) IconSet {
	switch mode {
	case IconNerd:
		return IconSet{
			Play:       " ",
			Pause:      " ",
			Health:     "󰋑 ",
			Stress:     "󱐋 ",
			Education:  "󰑴 ",
			Reputation: "󰓎 ",
			Cash:       "󰇀 ",
			TabLife:    " ",
			TabMoney:   "󰃖 ",
			TabWorld:   "󰖟 ",
			Good:       " ",
			Bad:        " ",
			News:       " ",
			Queue:      "󱎫 ",
			Opp:        "󰛨 ",
			Pin:        " ",
			Lock:       " ",
			Death:      "󰯈 ",
			Bullet:     " ",
		}
	case IconASCII:
		return IconSet{
			Play:      ">",
			Pause:     "||",
			Health:    "",
			Stress:    "",
			Education: "",
			Cash:      "",
			TabLife:   "",
			TabMoney:  "",
			TabWorld:  "",
			Good:      "+ ",
			Bad:       "- ",
			News:      "* ",
			Queue:     "~ ",
			Opp:       "! ",
			Pin:       "* ",
			Lock:      "",
			Death:     "[+] ",
			Bullet:    "* ",
		}
	default: // IconUnicode — strictly safe 1-cell BMP glyphs (zero emoji/double-width drift; HUD vitals stay compact for 120-col RU).
		return IconSet{
			Play:       "▸",
			Pause:      "‖",
			Health:     "",
			Stress:     "",
			Education:  "",
			Reputation: "",
			Cash:       "",
			TabLife:    "● ",
			TabMoney:   "◆ ",
			TabWorld:   "◎ ",
			Good:       "▲ ",
			Bad:        "▼ ",
			News:       "◇ ",
			Queue:      "◷ ",
			Opp:        "★ ",
			Pin:        "★ ",
			Lock:       "× ",
			Death:      "† ",
			Bullet:     "● ",
		}
	}
}

// IconModeLabel returns the human-readable localized label for mode.
func IconModeLabel(mode IconMode, ru bool) string {
	switch mode {
	case IconNerd:
		return "Nerd Fonts"
	case IconASCII:
		return "ASCII"
	default:
		if ru {
			return "Юникод"
		}
		return "Unicode"
	}
}
