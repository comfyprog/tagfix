package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/comfyprog/tagfix/pkg/encoding"
	"github.com/comfyprog/tagfix/pkg/tags"
)

func (m model) Init() tea.Cmd {
	return loadDir(m.cwd)
}

func loadDir(path string) tea.Cmd {
	return func() tea.Msg {
		entries, err := readDir(path)
		if err != nil {
			return loadDirMsg{err: err}
		}
		return loadDirMsg{entries: entries}
	}
}

func readDir(path string) ([]entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	names, err := f.Readdirnames(-1)
	if err != nil {
		return nil, err
	}

	entries := make([]entry, 0, len(names)+1)
	entries = append(entries, entry{name: "..", isDir: true})

	var dirs, files []string
	for _, name := range names {
		if strings.HasPrefix(name, ".") {
			continue
		}
		fullPath := filepath.Join(path, name)
		fi, err := os.Stat(fullPath)
		if err != nil {
			continue
		}
		if fi.IsDir() {
			dirs = append(dirs, name)
		} else if strings.HasSuffix(strings.ToLower(name), ".mp3") {
			files = append(files, name)
		}
	}

	slices.Sort(dirs)
	slices.Sort(files)

	for _, d := range dirs {
		entries = append(entries, entry{name: d, isDir: true})
	}
	for _, f := range files {
		fullPath := filepath.Join(path, f)
		info, err := tags.Read(fullPath)
		if err != nil {
			info = nil
		}
		entries = append(entries, entry{name: f, isDir: false, isMp3: true, info: info})
	}

	return entries, nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.MouseMsg:
		return m, nil

	case tea.KeyMsg:
		if m.modal != nil {
			return m.handleModalKey(msg)
		}
		return m.handleListKey(msg)

	case loadDirMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.entries = msg.entries
		m.err = nil
		if m.cursor >= len(m.entries) {
			m.cursor = 0
		}
		if m.offset >= len(m.entries) {
			m.offset = 0
		}
		return m, nil

	case saveResultMsg:
		m.modal = nil
		if msg.err != nil {
			m.err = msg.err
		}
		return m, loadDir(m.cwd)
	}

	return m, nil
}

func (m model) handleListKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
			m.clampOffset()
		}
	case "down", "j":
		if m.cursor < len(m.entries)-1 {
			m.cursor++
			m.clampOffset()
		}
	case "enter":
		return m.activateEntry()
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func (m model) handleModalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if m.modal.fixedTags != nil {
			return m, saveTags(m.modal.filePath, m.modal.fixedTags)
		}
		m.modal = nil
		return m, nil
	case "esc":
		m.modal = nil
		return m, nil
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func saveTags(filePath string, info *tags.Info) tea.Cmd {
	return func() tea.Msg {
		err := tags.Write(filePath, info)
		return saveResultMsg{err: err}
	}
}

func (m *model) clampOffset() {
	contentHeight := m.height - 2
	if contentHeight < 1 {
		contentHeight = 1
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+contentHeight {
		m.offset = m.cursor - contentHeight + 1
	}
}

func (m model) activateEntry() (tea.Model, tea.Cmd) {
	if m.cursor >= len(m.entries) {
		return m, nil
	}
	e := m.entries[m.cursor]
	fullPath := filepath.Join(m.cwd, e.name)

	if e.isDir {
		if e.name == ".." {
			parent := filepath.Dir(m.cwd)
			m.cwd = parent
		} else {
			m.cwd = fullPath
		}
		m.cursor = 0
		m.offset = 0
		m.loading = true
		return m, loadDir(m.cwd)
	}

	if e.isMp3 && e.info != nil {
		m.modal = &modalState{
			filePath:    fullPath,
			filename:    e.name,
			currentTags: e.info,
			fixedTags: &tags.Info{
				Artist: encoding.FixEncoding(e.info.Artist),
				Album:  encoding.FixEncoding(e.info.Album),
				Title:  encoding.FixEncoding(e.info.Title),
			},
		}
	}

	return m, nil
}
