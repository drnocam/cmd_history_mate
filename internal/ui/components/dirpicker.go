package components

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DirPickerItem represents a file or directory item
type DirPickerItem struct {
	Path  string
	Name  string
	IsDir bool
}

// DirPickerModel is a directory picker component
type DirPickerModel struct {
	items       []DirPickerItem
	cursor      int
	Active      bool
	CurrentPath string
	Selected    string // Selected file/directory path
	width       int
	height      int
	offset      int // scroll offset
}

// NewDirPickerModel creates a new directory picker
func NewDirPickerModel() DirPickerModel {
	return DirPickerModel{
		Active:      false,
		CurrentPath: "",
		width:       50,
		height:      15,
		cursor:      0,
		offset:      0,
	}
}

// OpenAtPath opens the directory picker at the given path
func (m *DirPickerModel) OpenAtPath(path string) {
	m.Active = true
	m.CurrentPath = path
	m.loadEntries()
	m.cursor = 0
	m.offset = 0
}

// OpenCurrentDir opens the directory picker at the current working directory
func (m *DirPickerModel) OpenCurrentDir() {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "/"
	}
	m.OpenAtPath(cwd)
}

// OpenRootDir opens the directory picker at the root directory
func (m *DirPickerModel) OpenRootDir() {
	m.OpenAtPath("/")
}

// loadEntries loads the entries from the current path
func (m *DirPickerModel) loadEntries() {
	entries, err := os.ReadDir(m.CurrentPath)
	if err != nil {
		return
	}

	m.items = nil

	// Add current directory entry  (.)
	m.items = append(m.items, DirPickerItem{
		Path:  m.CurrentPath,
		Name:  ".",
		IsDir: true,
	})

	// Add parent directory entry (..)
	if m.CurrentPath != "/" {
		m.items = append(m.items, DirPickerItem{
			Path:  filepath.Dir(m.CurrentPath),
			Name:  "..",
			IsDir: true,
		})
	}

	// Sort: directories first, then files
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
	})

	for _, entry := range entries {
		// Skip hidden files (except . and ..)
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		m.items = append(m.items, DirPickerItem{
			Path:  filepath.Join(m.CurrentPath, entry.Name()),
			Name:  entry.Name(),
			IsDir: entry.IsDir(),
		})
	}
}

// SelectedItem returns the currently selected item
func (m *DirPickerModel) SelectedItem() *DirPickerItem {
	if len(m.items) == 0 || m.cursor >= len(m.items) {
		return nil
	}
	return &m.items[m.cursor]
}

// SelectedPath returns the currently selected path
func (m *DirPickerModel) SelectedPath() string {
	item := m.SelectedItem()
	if item == nil {
		return ""
	}
	return item.Path
}

// SelectedIsDir returns true if the selected item is a directory
func (m *DirPickerModel) SelectedIsDir() bool {
	item := m.SelectedItem()
	if item == nil {
		return false
	}
	return item.IsDir
}

// SetSize sets the size of the directory picker
func (m *DirPickerModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// visibleItems returns the number of visible items in the list
func (m *DirPickerModel) visibleItems() int {
	return m.height - 6 // header, path, help lines
}

// moveUp moves cursor up
func (m *DirPickerModel) moveUp() {
	if m.cursor > 0 {
		m.cursor--
		if m.cursor < m.offset {
			m.offset = m.cursor
		}
	}
}

// moveDown moves cursor down
func (m *DirPickerModel) moveDown() {
	if m.cursor < len(m.items)-1 {
		m.cursor++
		visible := m.visibleItems()
		if m.cursor >= m.offset+visible {
			m.offset = m.cursor - visible + 1
		}
	}
}

func (m DirPickerModel) Update(msg tea.Msg) (DirPickerModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "k", "up":
			m.moveUp()
			return m, nil
		case "j", "down":
			m.moveDown()
			return m, nil
		case "h", "left":
			// Go to parent directory
			if m.CurrentPath != "/" {
				m.CurrentPath = filepath.Dir(m.CurrentPath)
				m.loadEntries()
				m.cursor = 0
				m.offset = 0
			}
			return m, nil
		case "l", "right", "enter":
			item := m.SelectedItem()
			if item == nil {
				return m, nil
			}
			if item.Name == "." {
				// Select current directory
				m.Selected = item.Path
				m.Active = false
				return m, nil
			}
			if item.IsDir {
				// Enter directory
				m.CurrentPath = item.Path
				m.loadEntries()
				m.cursor = 0
				m.offset = 0
			} else {
				// File selected, return it
				m.Selected = item.Path
				m.Active = false
			}
			return m, nil
		case "tab":
			// Select current item and close
			m.Selected = m.SelectedPath()
			m.Active = false
			return m, nil
		case "esc":
			m.Active = false
			m.Selected = ""
			return m, nil
		}
	}

	return m, nil
}

func (m DirPickerModel) View() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205"))

	pathStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("243"))

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(true)

	normalStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252"))

	dirStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("39"))

	// Build item list
	var listLines []string
	visible := m.visibleItems()
	end := m.offset + visible
	if end > len(m.items) {
		end = len(m.items)
	}

	for i := m.offset; i < end; i++ {
		item := m.items[i]
		prefix := "  "
		if i == m.cursor {
			prefix = "▸ "
		}

		name := item.Name
		if item.IsDir && item.Name != "." && item.Name != ".." {
			name = name + "/"
		}

		line := prefix + name
		if i == m.cursor {
			line = selectedStyle.Render(line)
		} else if item.IsDir {
			line = dirStyle.Render(line)
		} else {
			line = normalStyle.Render(line)
		}
		listLines = append(listLines, line)
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("📂 Dizin Seçici"),
		pathStyle.Render(m.CurrentPath),
		strings.Join(listLines, "\n"),
		helpStyle.Render("h/l:Gir/Çık j/k:Yukarı/Aşağı Enter:Seç Tab:Yol Al Esc:İptal"),
	)

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("205")).
		Padding(0, 1).
		Render(content)
}
