package ui

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"cmd-history-mate/internal/domain"
	"cmd-history-mate/internal/ui/components"
	"cmd-history-mate/internal/usecase"
)

type activePane int

const (
	paneFileTree activePane = iota
	paneCmdList
	paneOutput
)

type Model struct {
	ctx        context.Context
	cmdService *usecase.CommandService
	catService *usecase.CategoryService
	tagService *usecase.TagService

	// State
	activePane activePane
	width      int
	height     int
	ready      bool

	// Components
	fileTree   components.FileTreeModel
	cmdList    components.CmdListModel
	form       components.FormModel
	outputView viewport.Model

	// Execution Confirmation
	execInput       textinput.Model
	showExecConfirm bool
	execCmd         *domain.Command
	lastExecutedCmd string

	// Directory Picker
	dirPicker components.DirPickerModel

	// State
	showHelp bool

	// Temporary data for testing
	outputContent string
}

func NewModel(ctx context.Context, cmdSvc *usecase.CommandService, catSvc *usecase.CategoryService, tagSvc *usecase.TagService, bmSvc *usecase.BookmarkService) Model {
	ti := textinput.New()
	ti.Placeholder = "Command to execute..."
	ti.CharLimit = 1000
	ti.Width = 50

	m := Model{
		ctx:        ctx,
		cmdService: cmdSvc,
		catService: catSvc,
		tagService: tagSvc,
		activePane: paneCmdList, // Default focus
		fileTree:   components.NewFileTreeModel(bmSvc),
		cmdList:    components.NewCmdListModel(),
		form:       components.NewFormModel(),
		outputView: viewport.New(0, 0),
		execInput:  ti,
		dirPicker:  components.NewDirPickerModel(),
	}

	// Load initial commands
	cmds, _ := cmdSvc.List(ctx, domain.CommandFilter{})
	m.cmdList.SetCommands(cmds)

	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	// Handle Form updates if active
	if m.form.Active {
		m.form, cmd = m.form.Update(msg)
		cmds = append(cmds, cmd)

		// Check for submission
		if msg, ok := msg.(tea.KeyMsg); ok && msg.String() == "enter" && m.form.Focused == len(m.form.Inputs)-1 {
			// Submit form
			newCmd := m.form.GetCommand()
			if newCmd.ID == 0 {
				m.cmdService.Create(m.ctx, newCmd)
			} else {
				m.cmdService.Update(m.ctx, newCmd)
			}
			m.form.Active = false
			m.form.Reset()
			// Refresh list
			list, _ := m.cmdService.List(m.ctx, domain.CommandFilter{})
			m.cmdList.SetCommands(list)
		}
		return m, tea.Batch(cmds...)
	}

	// Handle Directory Picker (overlay on top of exec confirm)
	if m.dirPicker.Active {
		var pickerCmd tea.Cmd
		m.dirPicker, pickerCmd = m.dirPicker.Update(msg)

		// If picker closed with selection, insert path into execInput
		if !m.dirPicker.Active && m.dirPicker.Selected != "" {
			// Get current value and cursor position
			currentVal := m.execInput.Value()
			cursorPos := m.execInput.Position()

			// Insert path at cursor position
			newVal := currentVal[:cursorPos] + m.dirPicker.Selected + currentVal[cursorPos:]
			m.execInput.SetValue(newVal)
			m.execInput.SetCursor(cursorPos + len(m.dirPicker.Selected))
			m.dirPicker.Selected = "" // Reset selection
		}
		return m, pickerCmd
	}

	// Handle Execution Confirmation
	if m.showExecConfirm {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				cmdStr := m.execInput.Value()
				m.showExecConfirm = false
				m.execInput.Blur()
				m.lastExecutedCmd = cmdStr
				return m, m.executeCommand(cmdStr)
			case "esc":
				m.showExecConfirm = false
				m.execInput.Blur()
				return m, nil
			case "ctrl+t":
				// Open directory picker at current directory
				m.dirPicker.SetSize(50, 15)
				m.dirPicker.OpenCurrentDir()
				return m, nil
			}
		}
		m.execInput, cmd = m.execInput.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.showHelp {
			if msg.String() == "esc" || msg.String() == "?" {
				m.showHelp = false
				return m, nil
			}
			// Consume other keys while help is open
			return m, nil
		}

		// Check if cmdList is in filtering mode - don't intercept keys then
		isFiltering := m.activePane == paneCmdList && m.cmdList.IsFiltering()

		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			// Only quit if not filtering
			if !isFiltering {
				return m, tea.Quit
			}
		case "tab":
			if !isFiltering {
				m.cycleFocus()
			}
		case "enter":
			if m.activePane == paneFileTree {
				m.fileTree.EnterDirectory()
			} else if m.activePane == paneCmdList && !isFiltering {
				cmd := m.cmdList.SelectedCommand()
				if cmd != nil {
					// Pre-fill and show confirmation
					m.execCmd = cmd
					m.execInput.SetValue(cmd.CmdText)
					m.showExecConfirm = true
					m.execInput.Focus()
					return m, textinput.Blink
				}
			}
		case "a":
			if m.activePane == paneCmdList && !isFiltering {
				m.form.Active = true
				m.form.Reset()
				return m, nil
			}
		case "e":
			if m.activePane == paneCmdList && !isFiltering {
				cmd := m.cmdList.SelectedCommand()
				if cmd != nil {
					m.form.Active = true
					m.form.SetContent(cmd)
					return m, nil
				}
			}
		case "s":
			if m.activePane == paneCmdList && !isFiltering && m.lastExecutedCmd != "" {
				m.form.Active = true
				m.form.Reset()
				// Pre-fill with last executed command
				m.form.Inputs[0].SetValue(m.lastExecutedCmd)
				return m, nil
			}
		case "?":
			if !isFiltering {
				m.showHelp = !m.showHelp
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		m.recalculateLayout()

	case execFinishedMsg:
		if msg.err != nil {
			m.outputContent = "Error: " + msg.err.Error()
		} else {
			m.outputContent = string(msg.output)
		}
		m.outputView.SetContent(m.outputContent)
	}

	// Update sub-components based on focus
	if m.activePane == paneFileTree {
		m.fileTree, cmd = m.fileTree.Update(msg)
		cmds = append(cmds, cmd)
	} else if m.activePane == paneCmdList {
		m.cmdList, cmd = m.cmdList.Update(msg)
		cmds = append(cmds, cmd)
	} else if m.activePane == paneOutput {
		m.outputView, cmd = m.outputView.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if !m.ready {
		return "Initializing..."
	}

	// Layout logic
	// Left Column: FileTree (30%)
	// Right Column: CmdList (Top 50%) | Output (Bottom 50%)
	// Available Height = m.height - 1 (Status Bar)

	availableHeight := m.height - 1
	leftWidth := int(float64(m.width)*0.3) - 2
	rightWidth := m.width - leftWidth - 4

	// Left Pane Content Height = Available - 2 (Border)
	leftHeight := availableHeight - 2

	// Right Column Split
	rightTotalHeight := availableHeight
	rightTopTotalHeight := int(float64(rightTotalHeight) * 0.5)
	rightBotTotalHeight := rightTotalHeight - rightTopTotalHeight

	rightTopContentHeight := rightTopTotalHeight - 2
	rightBotContentHeight := rightBotTotalHeight - 2

	// Styles
	filePaneStyle := PaneStyle.Copy().Width(leftWidth).Height(leftHeight)
	cmdPaneStyle := PaneStyle.Copy().Width(rightWidth).Height(rightTopContentHeight)
	outPaneStyle := PaneStyle.Copy().Width(rightWidth).Height(rightBotContentHeight)

	// Focus highlighting
	if m.activePane == paneFileTree {
		filePaneStyle = FocusedBorderStyle.Copy().Inherit(filePaneStyle)
	} else if m.activePane == paneCmdList {
		cmdPaneStyle = FocusedBorderStyle.Copy().Inherit(cmdPaneStyle)
	} else if m.activePane == paneOutput {
		outPaneStyle = FocusedBorderStyle.Copy().Inherit(outPaneStyle)
	}

	// Render Views
	fileView := filePaneStyle.Render(m.fileTree.View())
	cmdView := cmdPaneStyle.Render(m.cmdList.View())
	outView := outPaneStyle.Render(m.outputView.View())

	rightCol := lipgloss.JoinVertical(lipgloss.Left, cmdView, outView)
	mainRow := lipgloss.JoinHorizontal(lipgloss.Top, fileView, rightCol)

	// Status Bar
	var helpKeys string
	switch m.activePane {
	case paneFileTree:
		if m.fileTree.BookmarkFocus {
			helpKeys = "Up/Down: Nav | Enter: Select | Esc: Files"
		} else if m.fileTree.InputMode {
			helpKeys = "Enter: Go | Esc: Cancel"
		} else {
			helpKeys = "i: Path | p: Toggle Bookmark | Shift+B: Bookmarks | Enter: Enter Dir"
		}
	case paneCmdList:
		helpKeys = "a: Add | e: Edit | s: Save Last | /: Search | Enter: Exec"
	case paneOutput:
		helpKeys = "Scroll: Up/Down"
	}

	statusText := fmt.Sprintf(" %s | %s | Tab: Switch Pane | ?: Help | q: Quit", m.activePaneString(), helpKeys)
	statusBar := StatusBarStyle.Width(m.width).Render(statusText)

	mainView := lipgloss.JoinVertical(lipgloss.Left, mainRow, statusBar)

	// Overlay Form
	if m.form.Active {
		return placeOverlay(m.width, m.height, m.form.View(), mainView)
	}

	// Overlay Help
	if m.showHelp {
		helpText := `
		Help
		
		Navigation
		Tab: Switch Pane
		Up/Down: Navigate List
		Enter: Select Command / Enter Directory
		
		Commands
		a: Add Command
		e: Edit Command
		/: Search (in Command List)
		
		General
		?: Toggle Help
		q: Quit
		`
		helpView := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1, 2).
			Render(helpText)
		return placeOverlay(m.width, m.height, helpView, mainView)
	}

	// Overlay Execution Confirmation
	if m.showExecConfirm {
		// If directory picker is active, show it on top
		if m.dirPicker.Active {
			return placeOverlay(m.width, m.height, m.dirPicker.View(), mainView)
		}

		confirmView := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1, 2).
			BorderForeground(lipgloss.Color("205")).
			Render(lipgloss.JoinVertical(lipgloss.Left,
				"Execute Command?",
				"",
				m.execInput.View(),
				"",
				"Enter: Çalıştır | Esc: İptal | Ctrl+T: Dizin Seç",
			))
		return placeOverlay(m.width, m.height, confirmView, mainView)
	}

	return mainView
}

func (m Model) activePaneString() string {
	switch m.activePane {
	case paneFileTree:
		return "File Tree"
	case paneCmdList:
		return "Command List"
	case paneOutput:
		return "Output"
	}
	return "Unknown"
}

func placeOverlay(width, height int, overlay, background string) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, overlay, lipgloss.WithWhitespaceChars(" "), lipgloss.WithWhitespaceForeground(lipgloss.NoColor{}))
}

type execFinishedMsg struct {
	output []byte
	err    error
}

func (m Model) executeCommand(cmdStr string) tea.Cmd {
	// Universal Interactive Execution
	// We use 'script' to capture output while showing it interactively.
	// script -q -c "command" /tmp/cmd_output

	outputFile := "/tmp/cmd-history-mate-last-output"
	// Clean up previous output
	os.Remove(outputFile)

	// Construct the command to run with script
	// -q: quiet
	// -c: command to run
	// /dev/null: script defaults to typescript file, we want specific file but script syntax varies.
	// Linux script: script -q -c "cmd" file

	// We need to be careful with quoting.
	// Best approach: write the command to a temp shell script and run that with script?
	// Or just run directly.

	fullCmd := exec.Command("script", "-q", "-c", cmdStr, outputFile)

	// If script is not available, fallback to direct execution (but no capture if interactive)
	// For now assuming Linux environment where script is standard.

	return tea.ExecProcess(fullCmd, func(err error) tea.Msg {
		// Read the output file
		content, readErr := os.ReadFile(outputFile)
		if readErr != nil {
			if err != nil {
				return execFinishedMsg{err: fmt.Errorf("exec error: %v, read error: %v", err, readErr)}
			}
			return execFinishedMsg{err: readErr}
		}
		return execFinishedMsg{output: content, err: err}
	})
}

func (m *Model) cycleFocus() {
	switch m.activePane {
	case paneFileTree:
		m.activePane = paneCmdList
	case paneCmdList:
		m.activePane = paneOutput
	case paneOutput:
		m.activePane = paneFileTree
	}
}

func (m *Model) recalculateLayout() {
	if !m.ready {
		return
	}
	// Resize viewport
	availableHeight := m.height - 1
	leftWidth := int(float64(m.width)*0.3) - 2
	rightWidth := m.width - leftWidth - 4

	// Left Pane Content Height = Available - 2 (Border)
	leftHeight := availableHeight - 2

	rightTotalHeight := availableHeight
	rightTopTotalHeight := int(float64(rightTotalHeight) * 0.5)
	rightBotTotalHeight := rightTotalHeight - rightTopTotalHeight

	rightTopContentHeight := rightTopTotalHeight - 2
	rightBotContentHeight := rightBotTotalHeight - 2

	m.outputView.Width = rightWidth - 2
	m.outputView.Height = rightBotContentHeight - 2

	// Resize components
	// FileTree list size = Pane Content Height - Header Height (1)
	m.fileTree.SetSize(leftWidth-2, leftHeight-1)
	m.cmdList.SetSize(rightWidth-2, rightTopContentHeight-2)
}

func injectCommand(cmd string) error {
	// Removed
	return nil
}
