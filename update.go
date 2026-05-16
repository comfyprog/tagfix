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
		m.selected = nil
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.entries = msg.entries
		if m.prevDir != "" {
			for i, e := range m.entries {
				if e.name == m.prevDir {
					m.cursor = i
					break
				}
			}
			m.prevDir = ""
		}
		if m.cursor >= len(m.entries) {
			m.cursor = 0
		}
		if m.offset >= len(m.entries) {
			m.offset = 0
		}
		m.clampOffset()
		return m, nil

	case saveResultMsg:
		m.modal = nil
		m.selected = nil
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
	case "home":
		m.cursor = 0
		m.clampOffset()
	case "end":
		m.cursor = len(m.entries) - 1
		m.clampOffset()
	case "pgup":
		pageSize := m.height - 2
		if pageSize < 1 {
			pageSize = 1
		}
		m.cursor -= pageSize
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.clampOffset()
	case "pgdown":
		pageSize := m.height - 2
		if pageSize < 1 {
			pageSize = 1
		}
		m.cursor += pageSize
		if m.cursor >= len(m.entries) {
			m.cursor = len(m.entries) - 1
		}
		m.clampOffset()
	case " ":
		return m.toggleSelection()
	case "enter":
		return m.activateEntry()
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func (m model) toggleSelection() (tea.Model, tea.Cmd) {
	if m.cursor >= len(m.entries) {
		return m, nil
	}
	e := m.entries[m.cursor]
	if !e.isMp3 {
		return m, nil
	}
	if m.selected == nil {
		m.selected = make(map[int]struct{})
	}
	if _, ok := m.selected[m.cursor]; ok {
		delete(m.selected, m.cursor)
	} else {
		m.selected[m.cursor] = struct{}{}
	}
	if m.cursor < len(m.entries)-1 {
		m.cursor++
		m.clampOffset()
	}
	return m, nil
}

func (m model) handleModalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "tab":
		if m.modal.fixFocus < 2 {
			m.modal.fixFocus++
		} else {
			m.modal.fixFocus = 0
		}
		return m, nil
	case "shift+tab":
		if m.modal.fixFocus > 0 {
			m.modal.fixFocus--
		} else {
			m.modal.fixFocus = 2
		}
		return m, nil
	case " ":
		switch m.modal.fixFocus {
		case 0:
			m.modal.fixArtist = !m.modal.fixArtist
		case 1:
			m.modal.fixAlbum = !m.modal.fixAlbum
		case 2:
			m.modal.fixTitle = !m.modal.fixTitle
		}
		return m, nil
	case "enter":
		if m.modal.bulkMode {
			for i := range m.modal.bulkEntries {
				m.modal.bulkEntries[i].fixed = filterTags(m.modal.bulkEntries[i].fixed, m.modal.bulkEntries[i].original, m.modal.fixArtist, m.modal.fixAlbum, m.modal.fixTitle)
			}
			return m, saveAllTags(m.modal.bulkEntries)
		}
		if m.modal.fixedTags != nil {
			fixed := filterTags(m.modal.fixedTags, m.modal.currentTags, m.modal.fixArtist, m.modal.fixAlbum, m.modal.fixTitle)
			return m, saveTags(m.modal.filePath, fixed)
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

func saveAllTags(entries []bulkEntry) tea.Cmd {
	return func() tea.Msg {
		for _, e := range entries {
			if err := tags.Write(e.filePath, e.fixed); err != nil {
				return saveResultMsg{err: err}
			}
		}
		return saveResultMsg{bulkMode: true}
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

func filterTags(fixed, original *tags.Info, fixArtist, fixAlbum, fixTitle bool) *tags.Info {
	if fixed == nil {
		return nil
	}
	result := &tags.Info{}
	if fixArtist {
		result.Artist = fixed.Artist
	} else if original != nil {
		result.Artist = original.Artist
	}
	if fixAlbum {
		result.Album = fixed.Album
	} else if original != nil {
		result.Album = original.Album
	}
	if fixTitle {
		result.Title = fixed.Title
	} else if original != nil {
		result.Title = original.Title
	}
	return result
}

func (m model) activateEntry() (tea.Model, tea.Cmd) {
	if m.cursor >= len(m.entries) {
		return m, nil
	}
	e := m.entries[m.cursor]
	fullPath := filepath.Join(m.cwd, e.name)

	if e.isDir {
		if e.name == ".." {
			m.prevDir = filepath.Base(m.cwd)
			m.cwd = filepath.Dir(m.cwd)
		} else {
			m.cwd = fullPath
		}
		m.cursor = 0
		m.offset = 0
		m.loading = true
		return m, loadDir(m.cwd)
	}

	if len(m.selected) > 0 {
		return m.openBulkModal()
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
			fixArtist: true,
			fixAlbum:  true,
			fixTitle:  true,
			fixFocus:  -1,
		}
	}

	return m, nil
}

func (m model) openBulkModal() (tea.Model, tea.Cmd) {
	entries := make([]bulkEntry, 0, len(m.selected))
	for idx := range m.selected {
		if idx < 0 || idx >= len(m.entries) {
			continue
		}
		e := m.entries[idx]
		if !e.isMp3 {
			continue
		}
		info := e.info
		var fixed *tags.Info
		if info != nil {
			fixed = &tags.Info{
				Artist: encoding.FixEncoding(info.Artist),
				Album:  encoding.FixEncoding(info.Album),
				Title:  encoding.FixEncoding(info.Title),
			}
		}
		entries = append(entries, bulkEntry{
			filename: e.name,
			filePath: filepath.Join(m.cwd, e.name),
			fixed:    fixed,
			original: info,
		})
	}
	slices.SortFunc(entries, func(a, b bulkEntry) int {
		return strings.Compare(a.filename, b.filename)
	})
	m.modal = &modalState{
		bulkMode:    true,
		bulkEntries: entries,
		fixArtist:   true,
		fixAlbum:    true,
		fixTitle:    true,
		fixFocus:    -1,
	}
	return m, nil
}
