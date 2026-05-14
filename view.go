package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("7"))
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Background(lipgloss.Color("4"))
	selStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Background(lipgloss.Color("4"))
	dirStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	mp3Style    = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	fileStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
	statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	labelStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	valueStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

func (m model) View() string {
	if m.width == 0 {
		return ""
	}

	if m.modal != nil {
		return m.modalView()
	}

	var b strings.Builder

	m.renderTitle(&b)
	if m.err != nil {
		m.renderError(&b)
	}
	m.renderContent(&b)
	m.renderStatus(&b)

	return b.String()
}

func (m model) modalView() string {
	var modalContent string
	if m.modal.bulkMode {
		modalContent = m.renderBulkModal()
	} else {
		modalContent = m.renderModalBody()
	}
	modalLines := strings.Count(modalContent, "\n") + 1

	topPad := (m.height - modalLines) / 2
	if topPad < 0 {
		topPad = 0
	}

	var b strings.Builder
	b.WriteString(strings.Repeat("\n", topPad))
	b.WriteString(modalContent)

	fillLines := m.height - topPad - modalLines
	if fillLines > 0 {
		b.WriteString(strings.Repeat("\n", fillLines))
	}

	return b.String()
}

func (m model) renderTitle(b *strings.Builder) {
	title := fmt.Sprintf(" tagfix  %s ", m.cwd)
	title = truncate(title, m.width)
	b.WriteString(titleStyle.Render(title))
	b.WriteString("\n")
}

func (m model) renderError(b *strings.Builder) {
	msg := fmt.Sprintf(" %s ", m.err.Error())
	msg = truncate(msg, m.width)
	b.WriteString(errorStyle.Render(msg))
	b.WriteString("\n")
}

func (m model) renderContent(b *strings.Builder) {
	contentHeight := m.height - 2
	if m.err != nil {
		contentHeight--
	}
	if contentHeight < 0 {
		contentHeight = 0
	}

	end := m.offset + contentHeight
	if end > len(m.entries) {
		end = len(m.entries)
	}

	for i := m.offset; i < end; i++ {
		e := m.entries[i]
		line := m.formatEntry(e, i)

		_, selected := m.selected[i]
		if i == m.cursor {
			line = cursorStyle.Render(line)
		} else if selected {
			line = selStyle.Render(line)
		}
		b.WriteString(line)
		if i < end-1 || end-m.offset == contentHeight {
			b.WriteString("\n")
		}
	}

	rendered := end - m.offset
	for rendered < contentHeight {
		b.WriteString("\n")
		rendered++
	}
}

func (m model) renderStatus(b *strings.Builder) {
	line := ""
	if len(m.selected) > 0 {
		line = fmt.Sprintf(" %d selected", len(m.selected))
		if m.cursor < len(m.entries) {
			e := m.entries[m.cursor]
			if e.isMp3 {
				line = fmt.Sprintf(" %d selected | %s", len(m.selected), e.name)
			}
		}
	} else if m.cursor < len(m.entries) {
		e := m.entries[m.cursor]
		if e.isMp3 {
			line = fmt.Sprintf(" %s ", e.name)
		}
	}
	line = truncate(line, m.width)
	b.WriteString(statusStyle.Render(line))
}

func (m model) formatEntry(e entry, idx int) string {
	marker := "  "
	if idx == m.cursor {
		marker = "> "
	}

	var checkbox string
	if e.isMp3 {
		if _, ok := m.selected[idx]; ok {
			checkbox = "[x] "
		} else {
			checkbox = "[ ] "
		}
	}

	if e.isDir {
		if e.name == ".." {
			return fmt.Sprintf("%s%s%s", marker, checkbox, dimStyle.Render(".."))
		}
		return fmt.Sprintf("%s%s%s", marker, checkbox, dirStyle.Render("/"+e.name))
	}

	if e.isMp3 && e.info != nil {
		if e.info.Artist == "" && e.info.Album == "" && e.info.Title == "" {
			return fmt.Sprintf("%s%s%s", marker, checkbox, mp3Style.Render(e.name))
		}
		display := fmt.Sprintf("%s - %s - %s", e.info.Artist, e.info.Album, e.info.Title)
		return fmt.Sprintf("%s%s%s", marker, checkbox, mp3Style.Render(display))
	}

	return fmt.Sprintf("%s%s%s", marker, checkbox, fileStyle.Render(e.name))
}

func (m model) renderModalBody() string {
	ms := m.modal
	if ms == nil {
		return ""
	}

	var content strings.Builder

	content.WriteString(labelStyle.Render("File: "))
	content.WriteString(valueStyle.Render(ms.filename))
	content.WriteString("\n\n")

	content.WriteString(dimStyle.Render("Current Tags:"))
	content.WriteString("\n")

	writeTagLine(&content, "Artist", ms.currentTags.Artist)
	writeTagLine(&content, "Album ", ms.currentTags.Album)
	writeTagLine(&content, "Title ", ms.currentTags.Title)

	content.WriteString("\n")
	content.WriteString(labelStyle.Render("Fixed Tags:"))
	content.WriteString("\n")

	writeTagLine(&content, "Artist", ms.fixedTags.Artist)
	writeTagLine(&content, "Album ", ms.fixedTags.Album)
	writeTagLine(&content, "Title ", ms.fixedTags.Title)

	content.WriteString("\n")
	content.WriteString(dimStyle.Render("  [Enter] Apply  [Esc] Cancel"))

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("4")).
		Padding(1, 2).
		Width(m.width - 8)

	return boxStyle.Render(content.String())
}

func (m model) renderBulkModal() string {
	var content strings.Builder

	content.WriteString(labelStyle.Render(fmt.Sprintf("Bulk Fix (%d files)", len(m.modal.bulkEntries))))
	content.WriteString("\n\n")

	for _, be := range m.modal.bulkEntries {
		fullPath := be.filePath
		if strings.HasPrefix(fullPath, m.cwd+"/") {
			fullPath = fullPath[len(m.cwd)+1:]
		}

		var fixedStr string
		if be.fixed != nil {
			fixedStr = fmt.Sprintf("%s - %s - %s", be.fixed.Artist, be.fixed.Album, be.fixed.Title)
		} else {
			fixedStr = dimStyle.Render("(no tags)")
		}

		line := fmt.Sprintf("  %s: %s", mp3Style.Render(fullPath), valueStyle.Render(fixedStr))
		line = truncate(line, m.width-12)
		content.WriteString(line)
		content.WriteString("\n")
	}

	content.WriteString("\n")
	content.WriteString(dimStyle.Render("  [Enter] Apply  [Esc] Cancel"))

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("4")).
		Padding(1, 2).
		Width(m.width - 8)

	return boxStyle.Render(content.String())
}

func writeTagLine(b *strings.Builder, label, value string) {
	val := value
	if val == "" {
		val = dimStyle.Render("(empty)")
	}
	b.WriteString(fmt.Sprintf("  %s: %s\n", labelStyle.Render(label), val))
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}
