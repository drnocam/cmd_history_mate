package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	ColorPrimary   = lipgloss.Color("62")
	ColorSecondary = lipgloss.Color("205")
	ColorText      = lipgloss.Color("252")
	ColorSubtext   = lipgloss.Color("241")
	ColorBorder    = lipgloss.Color("238")
	ColorSuccess   = lipgloss.Color("42")
	ColorError     = lipgloss.Color("196")

	// Base Styles
	BaseStyle = lipgloss.NewStyle().
			Foreground(ColorText)

	// Border Styles
	BorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorBorder).
			Padding(0, 1)

	FocusedBorderStyle = BorderStyle.Copy().
				BorderForeground(ColorPrimary)

	// Pane Styles
	PaneStyle = BorderStyle.Copy()

	// Status Bar Styles
	StatusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("255")).
			Background(lipgloss.Color("234")).
			Padding(0, 1)

	ModeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("255")).
			Background(ColorPrimary).
			Padding(0, 1).
			Bold(true)
)
