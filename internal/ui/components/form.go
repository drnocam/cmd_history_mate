package components

import (
	"cmd-history-mate/internal/domain"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type FormModel struct {
	Inputs  []textinput.Model
	Focused int
	Active  bool
	EditID  int64 // If editing, this is the ID
}

func NewFormModel() FormModel {
	inputs := make([]textinput.Model, 3)

	inputs[0] = textinput.New()
	inputs[0].Placeholder = "Command"
	inputs[0].Focus()
	inputs[0].CharLimit = 200
	inputs[0].Width = 50

	inputs[1] = textinput.New()
	inputs[1].Placeholder = "Description"
	inputs[1].CharLimit = 200
	inputs[1].Width = 50

	inputs[2] = textinput.New()
	inputs[2].Placeholder = "Category (ID for now)"
	inputs[2].CharLimit = 20
	inputs[2].Width = 50

	return FormModel{
		Inputs:  inputs,
		Focused: 0,
		Active:  false,
	}
}

func (m FormModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m FormModel) Update(msg tea.Msg) (FormModel, tea.Cmd) {
	if !m.Active {
		return m, nil
	}

	var cmds []tea.Cmd = make([]tea.Cmd, len(m.Inputs))

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			m.Inputs[m.Focused].Blur()
			m.Focused = (m.Focused + 1) % len(m.Inputs)
			m.Inputs[m.Focused].Focus()
		case "shift+tab", "up":
			m.Inputs[m.Focused].Blur()
			m.Focused--
			if m.Focused < 0 {
				m.Focused = len(m.Inputs) - 1
			}
			m.Inputs[m.Focused].Focus()
		case "enter":
			if m.Focused == len(m.Inputs)-1 {
				// Submit handled by parent
			} else {
				m.Inputs[m.Focused].Blur()
				m.Focused++
				m.Inputs[m.Focused].Focus()
			}
		case "esc":
			m.Active = false
			m.Reset()
		}
	}

	for i := range m.Inputs {
		m.Inputs[i], cmds[i] = m.Inputs[i].Update(msg)
	}

	return m, tea.Batch(cmds...)
}

func (m FormModel) View() string {
	if !m.Active {
		return ""
	}

	var b strings.Builder
	b.WriteString("Add/Edit Command\n\n")

	for i := range m.Inputs {
		b.WriteString(m.Inputs[i].View())
		b.WriteString("\n")
	}

	b.WriteString("\n[Enter] Submit  [Esc] Cancel")

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		Render(b.String())
}

func (m *FormModel) Reset() {
	for i := range m.Inputs {
		m.Inputs[i].Reset()
	}
	m.Inputs[0].Focus()
	m.Focused = 0
	m.EditID = 0
}

func (m *FormModel) SetContent(cmd *domain.Command) {
	m.Inputs[0].SetValue(cmd.CmdText)
	m.Inputs[1].SetValue(cmd.Description)
	// TODO: Handle Category Name/ID mapping better
	// m.Inputs[2].SetValue(...)
	m.EditID = cmd.ID
}

func (m *FormModel) GetCommand() *domain.Command {
	return &domain.Command{
		ID:          m.EditID,
		CmdText:     m.Inputs[0].Value(),
		Description: m.Inputs[1].Value(),
		// CategoryID: ... (Needs parsing)
	}
}
