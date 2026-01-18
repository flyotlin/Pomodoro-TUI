package ui

import "github.com/charmbracelet/lipgloss"

var (
	AppStyle = lipgloss.NewStyle().Margin(1, 2)

	TitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#25A065")).
			Padding(0, 1)

	ListHeaderStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			MarginBottom(1)

	// Status styles
	StatusRunningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205")) // Pink/Magenta
	StatusDoneStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))  // Green
)
