package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("7"))
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Background(lipgloss.Color("4"))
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

	var b strings.Builder

	m.renderTitle(&b)
	if m.err != nil {
		m.renderError(&b)
	}
	m.renderContent(&b)
	m.renderStatus(&b)

	if m.modal != nil {
		return overlay(b.String(), m.renderModal(), m.width, m.height)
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

		if i == m.cursor {
			line = cursorStyle.Render(line)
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
	if m.cursor < len(m.entries) {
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

	if e.isDir {
		if e.name == ".." {
			return fmt.Sprintf("%s%s", marker, dimStyle.Render(".."))
		}
		return fmt.Sprintf("%s%s", marker, dirStyle.Render("/"+e.name))
	}

	if e.isMp3 && e.info != nil {
		if e.info.Artist == "" && e.info.Album == "" && e.info.Title == "" {
			return fmt.Sprintf("%s%s", marker, mp3Style.Render(e.name))
		}
		display := fmt.Sprintf("%s - %s - %s", e.info.Artist, e.info.Album, e.info.Title)
		return fmt.Sprintf("%s%s", marker, mp3Style.Render(display))
	}

	return fmt.Sprintf("%s%s", marker, fileStyle.Render(e.name))
}

func (m model) renderModal() string {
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

func writeTagLine(b *strings.Builder, label, value string) {
	val := value
	if val == "" {
		val = dimStyle.Render("(empty)")
	}
	b.WriteString(fmt.Sprintf("  %s: %s\n", labelStyle.Render(label), val))
}

func overlay(base, overlay string, width, height int) string {
	baseLines := strings.Split(base, "\n")
	overlayLines := strings.Split(overlay, "\n")

	overlayWidth := 0
	for _, l := range overlayLines {
		w := stringWidth(l)
		if w > overlayWidth {
			overlayWidth = w
		}
	}
	overlayHeight := len(overlayLines)

	x := (width - overlayWidth) / 2
	if x < 0 {
		x = 0
	}
	y := (height - overlayHeight) / 2
	if y < 0 {
		y = 0
	}

	result := make([]string, len(baseLines))
	copy(result, baseLines)

	for i := 0; i < overlayHeight && y+i < len(result); i++ {
		line := result[y+i]
		if x < len(line) {
			before := line[:x]
			ovLine := overlayLines[i]
			after := ""
			if x+len(ovLine) < len(line) {
				after = line[x+len(ovLine):]
			}
			result[y+i] = before + ovLine + after
		}
	}

	return strings.Join(result, "\n")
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

func stringWidth(s string) int {
	count := 0
	for _, r := range s {
		if r > 0x7F {
			count += 2
		} else {
			count++
		}
	}
	return count
}
