package views

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mojomast/clanker04/internal/orchestrator"
	"github.com/mojomast/clanker04/internal/tui/components"
)

type ListView struct {
	runs     []*orchestrator.Run
	selected int
	width    int
	height   int
}

var (
	listTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("86")).
			Padding(0, 1)

	listItemStyle = lipgloss.NewStyle().
			Padding(0, 2)

	listSelectedItemStyle = lipgloss.NewStyle().
				Padding(0, 2).
				Foreground(lipgloss.Color("229")).
				Background(lipgloss.Color("62"))

	listBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62"))

	helpTextStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
)

func NewListView(runs []*orchestrator.Run) ListView {
	return ListView{
		runs:     runs,
		selected: 0,
	}
}

func (v *ListView) SetSelected(i int) {
	v.selected = i
}

func (v *ListView) SetSize(width, height int) {
	v.width = width
	v.height = height
}

func (v ListView) View() string {
	var b strings.Builder

	b.WriteString(listTitleStyle.Render(" ParallelForge - Runs "))
	b.WriteString("\n\n")

	if len(v.runs) == 0 {
		b.WriteString("  No runs found.\n")
		b.WriteString("  Start a new run with: pforge run \"your task\"\n")
	} else {
		b.WriteString(v.renderHeader())
		b.WriteString("\n")

		for i, run := range v.runs {
			b.WriteString(v.renderRunItem(run, i == v.selected))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(helpTextStyle.Render("  up/k up  down/j down  Enter select  q quit"))

	return listBorderStyle.Width(v.width - 2).Height(v.height - 2).Render(b.String())
}

func (v ListView) renderHeader() string {
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("81"))

	return fmt.Sprintf("  %-12s %-30s %-12s %s",
		headerStyle.Render("ID"),
		headerStyle.Render("Task"),
		headerStyle.Render("Status"),
		headerStyle.Render("Created"),
	)
}

func (v ListView) renderRunItem(run *orchestrator.Run, selected bool) string {
	task := run.Prompt
	if len(task) > 28 {
		task = task[:25] + "..."
	}

	createdAt := run.CreatedAt.Format("2006-01-02 15:04")
	if time.Since(run.CreatedAt) < 24*time.Hour {
		createdAt = run.CreatedAt.Format("15:04:05")
	}

	statusIcon := components.StatusIcon(string(run.Status))
	statusText := v.formatStatus(string(run.Status))

	id := run.ID
	if len(id) > 10 {
		id = id[:10]
	}

	line := fmt.Sprintf("  %-12s %-30s %-12s %s",
		id,
		task,
		statusIcon+" "+statusText,
		createdAt,
	)

	if selected {
		return listSelectedItemStyle.Render(line)
	}
	return listItemStyle.Render(line)
}

func (v ListView) formatStatus(status string) string {
	switch status {
	case string(orchestrator.StatusRunning):
		return lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render("running")
	case string(orchestrator.StatusCompleted):
		return lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Render("completed")
	case string(orchestrator.StatusFailed):
		return lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("failed")
	case string(orchestrator.StatusEvaluating):
		return lipgloss.NewStyle().Foreground(lipgloss.Color("183")).Render("evaluating")
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("pending")
	}
}
