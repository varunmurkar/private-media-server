package main

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Color palette
	primaryColor   = lipgloss.Color("#7C3AED") // Purple
	secondaryColor = lipgloss.Color("#06B6D4") // Cyan
	successColor   = lipgloss.Color("#10B981") // Green
	errorColor     = lipgloss.Color("#EF4444") // Red
	warningColor   = lipgloss.Color("#F59E0B") // Amber
	mutedColor     = lipgloss.Color("#6B7280") // Gray
	
	// Base styles
	titleStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			Padding(1, 2)
	
	subtitleStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			Italic(true).
			Padding(0, 2)
	
	// Box styles
	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(1, 2).
			Margin(1, 0)
	
	selectedBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(secondaryColor).
				Padding(1, 2).
				Margin(1, 0).
				Bold(true)
	
	// List item styles
	listItemStyle = lipgloss.NewStyle().
			Padding(0, 2)
	
	selectedItemStyle = lipgloss.NewStyle().
				Foreground(secondaryColor).
				Padding(0, 2).
				Bold(true)
	
	// Status styles
	successStyle = lipgloss.NewStyle().
			Foreground(successColor).
			Bold(true)
	
	errorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)
	
	warningStyle = lipgloss.NewStyle().
			Foreground(warningColor).
			Bold(true)
	
	mutedStyle = lipgloss.NewStyle().
			Foreground(mutedColor)
	
	// Help text style
	helpStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			Italic(true).
			Padding(1, 0)
	
	// Progress bar style
	progressBarStyle = lipgloss.NewStyle().
				Foreground(secondaryColor)
	
	progressEmptyStyle = lipgloss.NewStyle().
				Foreground(mutedColor)
)

// Helper functions for styled text
func renderTitle(text string) string {
	return titleStyle.Render(text)
}

func renderSubtitle(text string) string {
	return subtitleStyle.Render(text)
}

func renderSuccess(text string) string {
	return successStyle.Render("✓ " + text)
}

func renderError(text string) string {
	return errorStyle.Render("✗ " + text)
}

func renderWarning(text string) string {
	return warningStyle.Render("⚠ " + text)
}

func renderHelp(text string) string {
	return helpStyle.Render(text)
}
