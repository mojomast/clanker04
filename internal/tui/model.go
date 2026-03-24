package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mojomast/clanker04/internal/orchestrator"
	"github.com/mojomast/clanker04/internal/tui/views"
)

type Model struct {
	runs     []*orchestrator.Run
	selected int
	view     string
	width    int
	height   int
	err      error

	listView    views.ListView
	detailView  views.DetailView
	resultsView views.ResultsView
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("86")).
			Padding(0, 1)

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("81"))

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("42"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))

	warningStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
)

func NewModel(runs []*orchestrator.Run) Model {
	return Model{
		runs:        runs,
		selected:    0,
		view:        "list",
		listView:    views.NewListView(runs),
		detailView:  views.NewDetailView(),
		resultsView: views.NewResultsView(),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

type TickMsg struct{}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			if m.view == "list" {
				return m, tea.Quit
			}
			m.view = "list"
			return m, nil
		case "enter":
			if m.view == "list" && len(m.runs) > 0 {
				m.view = "detail"
				m.detailView.SetRun(m.runs[m.selected])
			}
		case "b":
			if m.view == "detail" || m.view == "results" {
				m.view = "list"
			}
		case "m":
			if m.view == "detail" || m.view == "results" {
				m.view = "results"
				if m.runs[m.selected] != nil {
					m.resultsView.SetRun(m.runs[m.selected])
				}
			}
		case "c":
			if m.view == "results" {
				m.view = "diff"
			}
		case "up", "k":
			if m.view == "list" && m.selected > 0 {
				m.selected--
				m.listView.SetSelected(m.selected)
			}
		case "down", "j":
			if m.view == "list" && m.selected < len(m.runs)-1 {
				m.selected++
				m.listView.SetSelected(m.selected)
			}
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.listView.SetSize(msg.Width, msg.Height)
		m.detailView.SetSize(msg.Width, msg.Height)
		m.resultsView.SetSize(msg.Width, msg.Height)
	}

	return m, cmd
}

func (m Model) View() string {
	if m.err != nil {
		return errorStyle.Render("Error: " + m.err.Error())
	}

	var content string
	switch m.view {
	case "list":
		content = m.listView.View()
	case "detail":
		content = m.detailView.View()
	case "results":
		content = m.resultsView.View()
	case "diff":
		content = m.renderDiffView()
	default:
		content = m.listView.View()
	}

	return content
}

func (m Model) renderDiffView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(" Diff View "))
	b.WriteString("\n\n")
	b.WriteString(helpStyle.Render("Press 'b' to go back, 'm' to merge winner"))
	return borderStyle.Width(m.width - 2).Render(b.String())
}

func (m Model) SetRuns(runs []*orchestrator.Run) {
	m.runs = runs
	m.listView = views.NewListView(runs)
}

func (m Model) GetSelectedRun() *orchestrator.Run {
	if m.selected >= 0 && m.selected < len(m.runs) {
		return m.runs[m.selected]
	}
	return nil
}
