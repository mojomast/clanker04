package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	progressContainerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("81"))

	progressFilledStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("86"))

	progressEmptyStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240"))

	progressPercentStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("81")).
				Bold(true)

	agentRunningStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("214"))

	agentDoneStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("42"))

	agentFailedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("196"))

	agentPendingStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("241"))
)

type ProgressBar struct {
	Width   int
	Percent float64
	Filled  string
	Empty   string
}

func NewProgressBar(width int, percent float64) ProgressBar {
	return ProgressBar{
		Width:   width,
		Percent: percent,
		Filled:  "█",
		Empty:   "░",
	}
}

func (p ProgressBar) View() string {
	if p.Width <= 0 {
		return ""
	}

	filled := int(float64(p.Width) * p.Percent)
	if filled > p.Width {
		filled = p.Width
	}
	empty := p.Width - filled

	bar := progressFilledStyle.Render(strings.Repeat(p.Filled, filled)) +
		progressEmptyStyle.Render(strings.Repeat(p.Empty, empty))

	return bar
}

func (p ProgressBar) ViewWithPercent() string {
	bar := p.View()
	percent := progressPercentStyle.Render(fmt.Sprintf(" %3.0f%%", p.Percent*100))
	return bar + percent
}

func StatusIcon(status string) string {
	switch status {
	case "running":
		return agentRunningStyle.Render("◉")
	case "completed", "done":
		return agentDoneStyle.Render("✓")
	case "failed":
		return agentFailedStyle.Render("✗")
	default:
		return agentPendingStyle.Render("◌")
	}
}

func StatusText(status string) string {
	switch status {
	case "running":
		return agentRunningStyle.Render("running")
	case "completed", "done":
		return agentDoneStyle.Render("done")
	case "failed":
		return agentFailedStyle.Render("failed")
	default:
		return agentPendingStyle.Render("pending")
	}
}

type AgentProgress struct {
	Name     string
	Status   string
	Progress int
	Message  string
	Width    int
}

func RenderAgentProgress(ap AgentProgress) string {
	icon := StatusIcon(ap.Status)
	width := ap.Width
	if width <= 0 {
		width = 30
	}

	barWidth := width - len(ap.Name) - 15
	if barWidth < 10 {
		barWidth = 10
	}

	bar := NewProgressBar(barWidth, float64(ap.Progress)/100)
	progressText := bar.ViewWithPercent()

	msg := ""
	if ap.Message != "" && ap.Status == "running" {
		maxMsgLen := width - len(ap.Name) - barWidth - 20
		if maxMsgLen > 10 {
			if len(ap.Message) > maxMsgLen {
				msg = " " + ap.Message[:maxMsgLen-3] + "..."
			} else {
				msg = " " + ap.Message
			}
		}
	}

	return fmt.Sprintf("  %s %-12s %s%s",
		icon,
		ap.Name,
		progressText,
		agentRunningStyle.Render(msg),
	)
}

type Table struct {
	Headers []string
	Rows    [][]string
	Width   int
}

func (t Table) View() string {
	if len(t.Headers) == 0 {
		return ""
	}

	colWidths := make([]int, len(t.Headers))
	for i, h := range t.Headers {
		colWidths[i] = len(h) + 2
	}

	for _, row := range t.Rows {
		for i, cell := range row {
			if i < len(colWidths) && len(cell)+2 > colWidths[i] {
				colWidths[i] = len(cell) + 2
			}
		}
	}

	totalWidth := 0
	for _, w := range colWidths {
		totalWidth += w
	}
	if t.Width > 0 && totalWidth > t.Width {
		scale := float64(t.Width) / float64(totalWidth)
		for i := range colWidths {
			colWidths[i] = int(float64(colWidths[i]) * scale)
		}
	}

	var b strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	for i, h := range t.Headers {
		headerStyle.Width(colWidths[i]).Render(h)
		b.WriteString(headerStyle.Width(colWidths[i]).Render(h))
	}
	b.WriteString("\n")

	sepStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("62"))
	for _, w := range colWidths {
		b.WriteString(sepStyle.Render(strings.Repeat("─", w)))
	}
	b.WriteString("\n")

	for _, row := range t.Rows {
		for i, cell := range row {
			if i < len(colWidths) {
				b.WriteString(lipgloss.NewStyle().Width(colWidths[i]).Render(cell))
			}
		}
		b.WriteString("\n")
	}

	return b.String()
}
