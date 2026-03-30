package styles

import "charm.land/lipgloss/v2"

var (
	// Colors
	Purple = lipgloss.Color("#7C3AED")
	Green  = lipgloss.Color("#10B981")
	Red    = lipgloss.Color("#EF4444")
	Yellow = lipgloss.Color("#F59E0B")
	Dim    = lipgloss.Color("#6B7280")

	// Styles
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(Purple)

	Success = lipgloss.NewStyle().
		Bold(true).
		Foreground(Green)

	Error = lipgloss.NewStyle().
		Bold(true).
		Foreground(Red)

	Warning = lipgloss.NewStyle().
		Foreground(Yellow)

	Subtle = lipgloss.NewStyle().
		Foreground(Dim)

	Bold = lipgloss.NewStyle().
		Bold(true)
)
