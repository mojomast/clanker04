package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mojomast/clanker04/internal/orchestrator"
	"github.com/mojomast/clanker04/internal/tui/components"
)

type DetailView struct {
	run    *orchestrator.Run
	width  int
	height int
}

var (
	detailTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("86")).
				Padding(0, 1)

	detailBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("62"))

	taskStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("229"))

	sectionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("81"))
)

func NewDetailView() DetailView {
	return DetailView{}
}

func (v *DetailView) SetRun(run *orchestrator.Run) {
	v.run = run
}

func (v *DetailView) SetSize(width, height int) {
	v.width = width
	v.height = height
}

func (v DetailView) View() string {
	if v.run == nil {
		return detailBorderStyle.Width(v.width - 2).Render("No run selected")
	}

	var b strings.Builder

	title := detailTitleStyle.Render(" ParallelForge - Run Detail ")
	b.WriteString(title)
	b.WriteString("\n\n")

	b.WriteString(sectionStyle.Render(" Task: "))
	b.WriteString(taskStyle.Render(v.run.Prompt))
	b.WriteString("\n")

	agentCount := len(v.run.AgentRuns)
	b.WriteString(sectionStyle.Render(" Agents: "))
	b.WriteString(fmt.Sprintf("%d", agentCount))
	b.WriteString("\n\n")

	b.WriteString(sectionStyle.Render(" Status: "))
	b.WriteString(v.formatRunStatus(string(v.run.Status)))
	b.WriteString("\n\n")

	if agentCount > 0 {
		b.WriteString(v.renderAgentsSection())
	}

	b.WriteString("\n")
	b.WriteString(v.renderHelp())

	return detailBorderStyle.Width(v.width - 2).Height(v.height - 2).Render(b.String())
}

func (v DetailView) renderAgentsSection() string {
	var b strings.Builder

	b.WriteString(sectionStyle.Render(" Agents Progress:"))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", min(50, v.width-4)))
	b.WriteString("\n")

	for i, agent := range v.run.AgentRuns {
		if agent == nil {
			continue
		}
		b.WriteString(v.renderAgentLine(agent, i+1))
		b.WriteString("\n")
	}

	return b.String()
}

func (v DetailView) renderAgentLine(agent *orchestrator.AgentRun, num int) string {
	icon := components.StatusIcon(string(agent.Status))

	progress := agent.Progress
	if progress > 100 {
		progress = 100
	}

	barWidth := min(25, v.width-40)
	bar := components.NewProgressBar(barWidth, float64(progress)/100)
	progressStr := bar.ViewWithPercent()

	msg := ""
	if agent.Message != "" && agent.Status == orchestrator.AgentStatusRunning {
		maxLen := min(25, v.width-60)
		if len(agent.Message) > maxLen {
			msg = " \"" + agent.Message[:maxLen-3] + "...\""
		} else {
			msg = " \"" + agent.Message + "\""
		}
	}

	name := agent.AgentName
	if name == "" {
		name = fmt.Sprintf("agent-%d", num)
	}

	return fmt.Sprintf(" %s %-2d %-12s %s%s",
		icon,
		num,
		name,
		progressStr,
		lipgloss.NewStyle().Foreground(lipgloss.Color("183")).Render(msg),
	)
}

func (v DetailView) formatRunStatus(status string) string {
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

func (v DetailView) renderHelp() string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(
		"  1-3 view agent  b back  m merge winner  q quit",
	)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
