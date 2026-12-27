package nav

import (
	_ "charm.land/bubbletea/v2"
	tea "charm.land/bubbletea/v2"
)

type NavMsg struct {
	Route Route
}

func Navigate(r Route) tea.Cmd {
	return func() tea.Msg {
		return NavMsg{Route: r}
	}
}
