package cli

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

var (
	headerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#7AA2F7")).Bold(true).Align(lipgloss.Center)
	iDColStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#565F89"))
	boaderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#565F89"))

	amountStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#9ECE6A")).Align(lipgloss.Right).Render
	noteStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#C0CAF5")).Render
	dateStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#737AA2")).Render
)

func categoryStyle(ct string) string {
	base := lipgloss.NewStyle()
	switch ct {
	case "food":
		return base.Foreground(lipgloss.Color("#E0AF68")).Render(ct)
	case "bills":
		return base.Foreground(lipgloss.Color("#BB9AF7")).Render(ct)
	case "transport":
		return base.Foreground(lipgloss.Color("#7DCFFF")).Render(ct)
	case "other":
		return base.Foreground(lipgloss.Color("#FF9E64")).Render(ct)
	default:
		return base.Foreground(lipgloss.Color("#FFFFFF")).Render(ct)
	}
}

func CustomTheme() huh.Theme {
	return huh.ThemeFunc(func(isDark bool) *huh.Styles {
		t := huh.ThemeCharm(false)

		t.Focused.Base = t.Focused.Base.
			Border(lipgloss.ThickBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color("#9ECE6A"))

		t.Blurred.Base = t.Blurred.Base.
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color("#3B4261"))
		return t
	})
}
