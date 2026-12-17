package appbrand

// Only the older signal style interprets a pack's site tokens this way.
type signals struct {
	page, darkPage, darkSurface string
	primary, onPrimary          string
	hasLightSignals             bool
}

func signalColours(light, dark variables) *signals {
	s := &signals{page: light.colour("ground"), hasLightSignals: light.colour("signal-highlight") != ""}
	if dark.colour("ground") != "" && dark.colour("surface") != "" {
		s.darkPage, s.darkSurface = dark.colour("ground"), dark.colour("surface")
		if dark.colour("accent") != "" && dark.colour("accent-ink") != "" {
			s.primary, s.onPrimary = dark.colour("accent"), dark.colour("accent-ink")
		}
	}
	return s
}

func (s *signals) apply(th *theme, light, dark variables) {
	add := func(m variables, set []token) []token {
		focus := m.colour("signal-highlight")
		if focus == "" {
			return set
		}
		for _, n := range []string{"signal-highlight", "signal-accent-1", "signal-accent-2", "signal-accent-3"} {
			if v := m.colour(n); v != "" {
				set = append(set, token{n, v})
			}
		}
		return append(set, token{"focus", focus})
	}
	th.Light = add(light, th.Light)
	th.Dark = add(dark, th.Dark)
	if s.primary != "" {
		for k, t := range th.Dark {
			switch t.Name {
			case "primary":
				th.Dark[k].Value = s.primary
			case "on-primary":
				th.Dark[k].Value = s.onPrimary
			}
		}
	}
}
