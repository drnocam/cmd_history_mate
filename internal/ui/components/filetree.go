package components

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"cmd-history-mate/internal/domain"
	"cmd-history-mate/internal/usecase"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type fileItem struct {
	name  string
	path  string
	isDir bool
}

func (i fileItem) Title() string {
	if i.isDir {
		return i.name + "/"
	}
	return i.name
}
func (i fileItem) Description() string { return i.path }
func (i fileItem) FilterValue() string { return i.name }

type FileTreeModel struct {
	List        list.Model
	Input       textinput.Model
	CurrentPath string
	Bookmarks   []domain.Bookmark

	// Services
	bookmarkSvc *usecase.BookmarkService

	// State
	InputMode     bool // True if editing path manually
	BookmarkFocus bool // True if focus is on bookmarks list
	BookmarkIndex int  // Selected index in bookmarks list
}

func NewFileTreeModel(bmSvc *usecase.BookmarkService) FileTreeModel {
	// Compact delegate
	d := list.NewDefaultDelegate()
	d.ShowDescription = false
	d.Styles.NormalTitle.Padding(0, 0, 0, 1)
	d.Styles.SelectedTitle.Padding(0, 0, 0, 1)
	d.Styles.SelectedTitle.BorderLeft(false)
	d.Styles.SelectedTitle.Foreground(lipgloss.Color("205"))
	d.SetSpacing(0)

	l := list.New(nil, d, 0, 0)
	l.Title = "File System"
	l.SetShowHelp(false)
	l.SetFilteringEnabled(true)

	ti := textinput.New()
	ti.Placeholder = "/path/to/dir"
	ti.CharLimit = 200
	ti.Width = 30

	cwd, _ := os.Getwd()
	m := FileTreeModel{
		List:        l,
		Input:       ti,
		CurrentPath: cwd,
		bookmarkSvc: bmSvc,
	}
	m.loadFiles()
	m.loadBookmarks()
	return m
}

func (m *FileTreeModel) loadBookmarks() {
	bms, err := m.bookmarkSvc.List(context.Background())
	if err == nil {
		m.Bookmarks = bms
	}
}

func (m *FileTreeModel) loadFiles() {
	entries, err := os.ReadDir(m.CurrentPath)
	if err != nil {
		return
	}

	var items []list.Item
	// Add parent directory option if not root
	if m.CurrentPath != "/" {
		items = append(items, fileItem{name: "..", path: filepath.Dir(m.CurrentPath), isDir: true})
	}

	// Sort: Directories first, then files
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() && !entries[j].IsDir() {
			return true
		}
		if !entries[i].IsDir() && entries[j].IsDir() {
			return false
		}
		return entries[i].Name() < entries[j].Name()
	})

	for _, e := range entries {
		// Skip hidden files for now
		if e.Name()[0] == '.' {
			continue
		}
		items = append(items, fileItem{
			name:  e.Name(),
			path:  filepath.Join(m.CurrentPath, e.Name()),
			isDir: e.IsDir(),
		})
	}
	m.List.SetItems(items)
}

func (m FileTreeModel) Init() tea.Cmd {
	return nil
}

func (m FileTreeModel) Update(msg tea.Msg) (FileTreeModel, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	// Handle Input Mode
	if m.InputMode {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				path := m.Input.Value()
				info, err := os.Stat(path)
				if err == nil && info.IsDir() {
					m.CurrentPath = path
					m.loadFiles()
					m.InputMode = false
					m.Input.Blur()
				}
			case "esc":
				m.InputMode = false
				m.Input.Blur()
			}
		}
		m.Input, cmd = m.Input.Update(msg)
		return m, cmd
	}

	// Handle List Mode
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Bookmark Navigation
		if m.BookmarkFocus {
			switch msg.String() {
			case "down", "j":
				if m.BookmarkIndex < len(m.Bookmarks)-1 {
					m.BookmarkIndex++
				}
				return m, nil
			case "up", "k":
				if m.BookmarkIndex > 0 {
					m.BookmarkIndex--
				}
				return m, nil
			case "enter":
				if len(m.Bookmarks) > 0 {
					selected := m.Bookmarks[m.BookmarkIndex]
					m.CurrentPath = selected.Path
					m.loadFiles()
					m.BookmarkFocus = false // Return focus to files
				}
				return m, nil
			case "esc", "tab":
				m.BookmarkFocus = false
				return m, nil
			}
		}

		switch msg.String() {
		case "i": // Edit path
			m.InputMode = true
			m.Input.SetValue(m.CurrentPath)
			m.Input.Focus()
			return m, textinput.Blink
		case "p": // Toggle bookmark
			// Check if exists
			_, err := m.bookmarkSvc.GetByPath(context.Background(), m.CurrentPath)
			if err == nil {
				// Exists, remove
				m.bookmarkSvc.DeleteByPath(context.Background(), m.CurrentPath)
			} else {
				// Not exists, add
				m.bookmarkSvc.Add(context.Background(), m.CurrentPath, filepath.Base(m.CurrentPath))
			}
			m.loadBookmarks()
			return m, nil
		case "B": // Switch to bookmarks (Shift+b)
			if len(m.Bookmarks) > 0 {
				m.BookmarkFocus = true
				m.BookmarkIndex = 0
			}
			return m, nil
		}
	}

	if !m.BookmarkFocus {
		m.List, cmd = m.List.Update(msg)
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m FileTreeModel) View() string {
	if m.InputMode {
		return lipgloss.JoinVertical(lipgloss.Left,
			"Enter Path:",
			m.Input.View(),
			"",
			m.List.View(),
		)
	}

	// Truncate path if too long
	width := m.List.Width()
	displayPath := m.CurrentPath
	if len(displayPath) > width {
		if width > 3 {
			displayPath = "..." + displayPath[len(displayPath)-width+3:]
		} else {
			displayPath = displayPath[:width]
		}
	}

	// Header with current path
	header := lipgloss.NewStyle().
		Foreground(lipgloss.Color("205")).
		Bold(true).
		Render(displayPath)

	// Bookmarks Section
	var bookmarksView string
	if len(m.Bookmarks) > 0 {
		var bLines []string
		titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
		if m.BookmarkFocus {
			titleStyle = titleStyle.Foreground(lipgloss.Color("205")).Bold(true)
		}
		bLines = append(bLines, titleStyle.Render("Bookmarks (Shift+B):"))

		for i, b := range m.Bookmarks {
			style := lipgloss.NewStyle().Foreground(lipgloss.Color("62"))
			prefix := "• "
			if m.BookmarkFocus && i == m.BookmarkIndex {
				style = style.Foreground(lipgloss.Color("205")).Bold(true)
				prefix = "> "
			}
			bLines = append(bLines, style.Render(fmt.Sprintf("%s%s", prefix, b.Name)))
		}
		// Removed spacer to reduce gap
		bookmarksView = lipgloss.JoinVertical(lipgloss.Left, bLines...)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		bookmarksView,
		header,
		m.List.View(),
	)
}

func (m *FileTreeModel) SetSize(width, height int) {
	// We need to account for the header height (1 line) + Bookmarks height
	// Bookmarks height = 1 (Label) + len(Bookmarks) + 1 (Spacer)
	// If no bookmarks, 0.

	bookmarksHeight := 0
	if len(m.Bookmarks) > 0 {
		bookmarksHeight = 1 + len(m.Bookmarks) + 1
	}

	headerHeight := 1
	listHeight := height - headerHeight - bookmarksHeight
	if listHeight < 0 {
		listHeight = 0
	}

	m.List.SetSize(width, listHeight)
}

func (m *FileTreeModel) EnterDirectory() {
	selected := m.List.SelectedItem()
	if selected == nil {
		return
	}
	item := selected.(fileItem)
	if item.isDir {
		m.CurrentPath = item.path
		m.loadFiles()
		m.List.ResetSelected()
	}
}

func (m *FileTreeModel) SelectedPath() string {
	selected := m.List.SelectedItem()
	if selected == nil {
		return ""
	}
	return selected.(fileItem).path
}
