package components

import (
	"cmd-history-mate/internal/domain"

	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type item struct {
	command domain.Command
}

func (i item) Title() string {
	return fmt.Sprintf("%s  %s", i.command.CmdText, lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(i.command.Description))
}
func (i item) Description() string { return "" }
func (i item) FilterValue() string { return i.command.CmdText + " " + i.command.Description }

type CmdListModel struct {
	List list.Model
}

func NewCmdListModel() CmdListModel {
	// Custom delegate for single line
	d := list.NewDefaultDelegate()
	d.ShowDescription = false
	d.Styles.NormalTitle.Padding(0, 0, 0, 2)
	d.Styles.SelectedTitle.Padding(0, 0, 0, 2)
	d.Styles.SelectedTitle.BorderLeft(false)
	d.Styles.SelectedTitle.Foreground(lipgloss.Color("205"))
	d.Styles.SelectedTitle.Bold(true)
	d.SetSpacing(0)

	l := list.New(nil, d, 0, 0)
	l.Title = "Commands"
	l.SetShowHelp(true)
	l.SetFilteringEnabled(true)
	return CmdListModel{List: l}
}

func (m CmdListModel) Init() tea.Cmd {
	return nil
}

func (m CmdListModel) Update(msg tea.Msg) (CmdListModel, tea.Cmd) {
	var cmd tea.Cmd
	m.List, cmd = m.List.Update(msg)
	return m, cmd
}

func (m CmdListModel) View() string {
	return m.List.View()
}

func (m *CmdListModel) SetCommands(commands []domain.Command) {
	items := make([]list.Item, len(commands))
	for i, c := range commands {
		items[i] = item{command: c}
	}
	m.List.SetItems(items)
}

func (m *CmdListModel) SelectedCommand() *domain.Command {
	if i, ok := m.List.SelectedItem().(item); ok {
		return &i.command
	}
	return nil
}

func (m *CmdListModel) SetSize(width, height int) {
	m.List.SetSize(width, height)
}

// IsFiltering returns true if the list is in filtering/search mode
func (m *CmdListModel) IsFiltering() bool {
	return m.List.FilterState() == list.Filtering
}
