package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mojomast/clanker04/internal/orchestrator"
	"github.com/mojomast/clanker04/internal/tui/components"
)

type ResultsView struct {
	run    *orchestrator.Run
	width  int
	height int
}

var (
	resultsTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("86")).
				Padding(0, 1)

	resultsBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("62"))

	winnerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("226")).
			Bold(true)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("81"))

	scoreStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("86"))
)

func NewResultsView() ResultsView {
	return ResultsView{}
}

func (v *ResultsView) SetRun(run *orchestrator.Run) {
	v.run = run
}

func (v *ResultsView) SetSize(width, height int) {
	v.width = width
	v.height = height
}

func (v ResultsView) View() string {
	if v.run == nil {
		return resultsBorderStyle.Width(v.width - 2).Render("No run selected")
	}

	var b strings.Builder

	title := resultsTitleStyle.Render(" ParallelForge - Results ")
	b.WriteString(title)
	b.WriteString("\n\n")

	b.WriteString(headerStyle.Render(" Task: "))
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("229")).Render(v.run.Prompt))
	b.WriteString("\n\n")

	b.WriteString(v.renderResultsTable())

	if v.run.WinnerID != "" {
		b.WriteString("\n")
		b.WriteString(winnerStyle.Render("  Winner selected: " + v.run.WinnerID))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(v.renderHelp())

	return resultsBorderStyle.Width(v.width - 2).Height(v.height - 2).Render(b.String())
}

func (v ResultsView) renderResultsTable() string {
	var b strings.Builder

	b.WriteString(headerStyle.Render(" Comparison Results:"))
	b.WriteString("\n")

	colWidths := []int{4, 16, 10, 8, 8, 10}
	totalWidth := 0
	for _, w := range colWidths {
		totalWidth += w
	}

	headers := []string{"#", "Agent", "Status", "Files", "Tests", "Score"}
	for i, h := range headers {
		b.WriteString(headerStyle.Width(colWidths[i]).Render(h))
	}
	b.WriteString("\n")

	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("62")).Render(strings.Repeat("─", totalWidth)))
	b.WriteString("\n")

	for i, agent := range v.run.AgentRuns {
		if agent == nil {
			continue
		}
		b.WriteString(v.renderResultRow(agent, i+1, colWidths))
		b.WriteString("\n")
	}

	return b.String()
}

func (v ResultsView) renderResultRow(agent *orchestrator.AgentRun, num int, colWidths []int) string {
	var row strings.Builder

	isWinner := v.run.WinnerID == agent.ID
	star := "  "
	if isWinner {
		star = winnerStyle.Render("* ")
	}
	row.WriteString(star)

	row.WriteString(fmt.Sprintf("%-2d", num))
	row.WriteString(strings.Repeat(" ", colWidths[0]-4))

	name := agent.AgentName
	if name == "" {
		name = fmt.Sprintf("agent-%d", num)
	}
	if len(name) > colWidths[1]-2 {
		name = name[:colWidths[1]-3] + "."
	}
	if isWinner {
		row.WriteString(winnerStyle.Width(colWidths[1]).Render(name))
	} else {
		row.WriteString(lipgloss.NewStyle().Width(colWidths[1]).Render(name))
	}

	status := components.StatusIcon(string(agent.Status))
	statusLen := min(4, len(string(agent.Status)))
	row.WriteString(lipgloss.NewStyle().Width(colWidths[2]).Render(status + " " + string(agent.Status)[:statusLen]))

	files := "-"
	row.WriteString(lipgloss.NewStyle().Width(colWidths[3]).Render(files))

	tests := "-"
	row.WriteString(lipgloss.NewStyle().Width(colWidths[4]).Render(tests))

	score := "-"
	if isWinner {
		row.WriteString(winnerStyle.Width(colWidths[5]).Render(score))
	} else {
		row.WriteString(scoreStyle.Width(colWidths[5]).Render(score))
	}

	return row.String()
}

func (v ResultsView) renderHelp() string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(
		"  m merge winner  c compare diffs  b back  q quit",
	)
}
