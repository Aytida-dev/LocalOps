package tui

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"localops/internal/core"
	"localops/internal/lab"
	"localops/internal/personal"
)

var (
	mint     = lg.NewStyle().Foreground(lg.Color("#59E2BE")).Bold(true)
	lilac    = lg.NewStyle().Foreground(lg.Color("#B6A4FF")).Bold(true)
	muted    = lg.NewStyle().Foreground(lg.Color("#90A2BE"))
	gold     = lg.NewStyle().Foreground(lg.Color("#FFCB74"))
	red      = lg.NewStyle().Foreground(lg.Color("#FF8895"))
	bright   = lg.NewStyle().Bold(true)
	selected = lg.NewStyle().Bold(true).Foreground(lg.Color("#EEFAFF")).Background(lg.Color("#263D58"))
	logo     = lg.NewStyle().Bold(true).Foreground(lg.Color("#102639")).Background(lg.Color("#59E2BE"))
	frame    = lg.NewStyle().Border(lg.RoundedBorder()).BorderForeground(lg.Color("#475E78")).Padding(0, 1)
)

func clean(text string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, ansi.Strip(text))
}

func spread(left, right string, width int) string {
	free := width - lg.Width(right)
	if free < 4 {
		return ansi.Truncate(left, width, "…")
	}
	left = ansi.Truncate(left, free-1, "…")
	return left + strings.Repeat(" ", free-lg.Width(left)) + right
}

func went(r personal.Review) string {
	text := "Solved in " + r.Elapsed.Round(time.Second).String()
	switch r.Failed {
	case 0:
		return text + " on the first try"
	case 1:
		return text + " after 1 failed check"
	}
	return fmt.Sprintf("%s after %d failed checks", text, r.Failed)
}

func (m *model) details(r core.Row, w int) []string {
	w = max(w, 10)
	var lines []string
	block := func(title, body string) {
		lines = append(lines, "", lilac.Render(title))
		lines = append(lines, strings.Split(ansi.Wrap(clean(body), w, ""), "\n")...)
	}
	if m.solution {
		code := func(title, body string) {
			lines = append(lines, "", gold.Render(title))
			lines = append(lines, strings.Split(ansi.Hardwrap(clean(body), w, true), "\n")...)
		}
		if r.Exercise.Review != "" {
			block("EXPLANATION", r.Exercise.Review)
		}
		if m.Marks[r.Key].Passed && m.past.Elapsed > 0 {
			block("HOW IT WENT", went(m.past))
			if m.past.Commands != "" {
				code("WHAT YOU RAN", m.past.Commands)
			}
		}
		fix := r.Exercise.Fix()
		if fix == "" {
			fix = "No reference fix available."
		}
		code("REFERENCE FIX   /   inside /tmp", fix)
		return lines
	}
	if m.hint {
		block("HINT", r.Exercise.Hint)
		return lines
	}
	lines = append(lines, strings.Split(bright.Render(ansi.Wrap(clean(r.Exercise.Title), w, "")), "\n")...)
	groups := strings.Join(lab.Categories(r.Exercise.Topic), " · ")
	lines = append(lines, strings.Split(mint.Render(ansi.Wrap(groups, w, "")), "\n")...)
	meta := r.Level + "  /  " + r.Exercise.Topic
	if m.running[r.Key] != "" {
		meta += "  /  RUNNING"
	}
	lines = append(lines, muted.Render(ansi.Truncate(clean(meta), w, "…")))
	if r.Note.ID != 0 {
		block(fmt.Sprintf("NOTE #%d   %s", r.Note.ID, r.Note.Updated.Format("02 Jan 2006 15:04")), r.Note.Body)
	}
	if m.tab == history {
		status := "FAIL"
		if r.Attempt.Passed {
			status = "PASS"
		}
		block(status+"   /   "+r.Attempt.Elapsed.String(), fmt.Sprintf("%s  •  Session %d", r.Attempt.Submitted.Format("02 Jan 2006 15:04:05 -0700"), r.Attempt.Session))
	}
	block("OBJECTIVE", r.Exercise.Task)
	if m.tab != history {
		count := 0
		latest := ""
		for _, a := range m.Attempts {
			if a.Lab != r.Key {
				continue
			}
			if count == 0 {
				status := "Fail"
				if a.Passed {
					status = "Pass"
				}
				latest = fmt.Sprintf("%s  •  %s  •  %s", status, a.Elapsed, a.Submitted.Format("02 Jan 15:04"))
			}
			count++
		}
		if count > 0 {
			block(fmt.Sprintf("ATTEMPTS   %d", count), latest)
		}
	}
	if m.tab != notes {
		for _, n := range m.Notes {
			if n.Lab == r.Key {
				block(fmt.Sprintf("NOTE #%d", n.ID), n.Body)
			}
		}
	}
	return lines
}

func (m *model) listPane(w, h int) string {
	inner := w - 4
	pos := 0
	if len(m.rows) > 0 {
		pos = m.index + 1
	}
	title := fmt.Sprintf("%s  %d/%d", strings.ToUpper(tabs[m.tab]), pos, len(m.rows))
	lines := []string{spread(mint.Render(title), muted.Render("★ saved   ✓ pass"), inner)}
	if len(m.rows) == 0 {
		msg := "No results. Press Esc to clear search."
		if m.category != "" && m.query == "" {
			msg = "No matches here. Esc clears the category."
		} else if m.query == "" {
			msg = []string{"No labs available.", "Press b on a lab to save it.", "Submit with c to see your results.", "Press n on a lab to add a note."}[m.tab]
		}
		lines = append(lines, "", muted.Render(msg))
	} else {
		start := min(max(0, m.index-h/2), max(0, len(m.rows)-h))
		for i := start; i < min(start+h, len(m.rows)); i++ {
			r := m.rows[i]
			cursor := "  "
			if i == m.index {
				cursor = "› "
			}
			star, pass := " ", " "
			if m.Marks[r.Key].Saved {
				star = "★"
			}
			if m.Marks[r.Key].Passed {
				pass = "✓"
			}
			code := "   "
			if r.Key != r.Slug {
				code = fmt.Sprintf("%2s ", r.Key)
			}
			label := code + r.Slug
			right := r.Level
			if m.running[r.Key] != "" {
				right = "● Live"
			}
			switch m.tab {
			case history:
				if inner >= 47 {
					label = r.Attempt.Submitted.Format("02 Jan 15:04") + "  " + r.Slug
				} else {
					label = r.Slug
				}
				right = "FAIL " + r.Attempt.Elapsed.String()
				if r.Attempt.Passed {
					right = "PASS " + r.Attempt.Elapsed.String()
				}
			case notes:
				label = r.Slug + " · " + strings.Join(strings.Fields(clean(r.Note.Body)), " ")
				right = fmt.Sprintf("#%d", r.Note.ID)
			}
			if i == m.index {
				lines = append(lines, selected.Render(spread(cursor+star+pass+" "+label, right, inner)))
			} else {
				style := muted
				switch {
				case right == "Easy", strings.HasPrefix(right, "PASS"), right == "● Live":
					style = mint
				case right == "Medium":
					style = gold
				case right == "Hard", strings.HasPrefix(right, "FAIL"):
					style = red
				}
				lines = append(lines, spread(cursor+gold.Render(star)+mint.Render(pass)+" "+label, style.Render(right), inner))
			}
		}
	}
	return frame.Width(w).Height(h + 3).Render(strings.Join(lines, "\n"))
}

func (m *model) status() string {
	key := bright.Render("o") + " "
	if m.linking && m.app.Reconnecting() {
		return key + muted.Render("◌ Reconnecting…")
	}
	if m.linking {
		return key + muted.Render("◌ Connecting…")
	}
	if m.app.Online() {
		return key + mint.Render("● Online")
	}
	text := "○ Offline"
	if at := m.app.Saved(); m.width >= 90 && !at.IsZero() {
		text += " • saved " + at.Format("02 Jan")
	}
	return key + gold.Render(text)
}

func (m *model) View() tea.View {
	w, h := m.width, m.height
	if w < 48 || h < 14 {
		v := tea.NewView(ansi.Wrap("LocalOps needs 48 columns and 14 rows. Resize or press q.", max(1, w), ""))
		v.AltScreen = true
		return v
	}
	name := ""
	if w >= 72 {
		name = mint.Render(m.app.Profile.Name) + "  "
	}
	count := muted.Render(fmt.Sprintf("%d running", len(m.running))) + "  "
	if m.offer.Version != "" {
		count = bright.Render("u") + " " + gold.Render("↑ Update "+m.offer.Version) + "  "
	}
	top := spread(logo.Render(" >_ LocalOps ")+"  "+muted.Render("Linux labs"), name+count+m.status(), w)
	active := m.active()
	if active.Key != "" {
		title := mint.Render("● Task started  ") + bright.Render(active.Slug)
		if w >= 72 {
			title = logo.Render(" >_ LocalOps ") + "  " + title
		}
		top = spread(title, name+m.status(), w)
	}
	var nav []string
	for i, tab := range tabs {
		name := fmt.Sprintf("%d %s", i+1, tab)
		if i == m.tab {
			nav = append(nav, mint.Underline(true).Render(name))
		} else {
			nav = append(nav, muted.Render(name))
		}
	}
	if m.picker >= 0 {
		n := h - 9
		inner := w - 4
		start := min(max(0, m.picker-n/2), max(0, len(m.categories)-n))
		items := []string{spread(mint.Render("CATEGORY"), muted.Render("PASSED / LABS"), inner)}
		for i := start; i < min(start+n, len(m.categories)); i++ {
			g := m.categories[i]
			name := g.Name
			if name == "" {
				name = "All categories"
			}
			if g.Name == m.category {
				name += "  ✓"
			}
			progress := fmt.Sprintf("%2d / %2d", g.Passed, g.Total)
			if w >= 64 {
				width := min(24, w-52)
				filled := width * g.Passed / max(1, g.Total)
				progress = strings.Repeat("━", filled) + strings.Repeat("─", width-filled) + "   " + progress
			}
			if i == m.picker {
				items = append(items, selected.Render(spread("› "+name, progress, inner)))
			} else {
				items = append(items, spread("  "+name, muted.Render(progress), inner))
			}
		}
		pane := frame.Width(w).Height(n + 3).Render(strings.Join(items, "\n"))
		v := tea.NewView(strings.Join([]string{top, strings.Join(nav, "  "), lilac.Render("Filter by category"), pane, muted.Render("Progress across all labs in this profile"), bright.Render("↑↓ select   enter apply   esc cancel"), muted.Render("Mixed labs appear in each relevant category.")}, "\n"))
		v.AltScreen = true
		return v
	}
	search := muted.Render("/ Search by name, ID, topic or difficulty")
	if m.query != "" {
		search = lilac.Render("/ ") + clean(m.query) + "   " + muted.Render("esc clear")
	}
	if m.mode != "" {
		search = m.input.View()
	} else {
		label := "f Categories"
		if m.category != "" {
			label = "f " + m.category
		}
		search = mint.Render(label) + "   " + search
	}
	n := h - 9
	left := w
	if m.detail {
		left = 0
	} else if w >= 78 && len(m.rows) > 0 {
		left = min(56, w*46/100)
	}
	var body string
	if left > 0 {
		body = m.listPane(left, n)
	}
	if left < w && len(m.rows) > 0 {
		r := m.rows[m.index]
		rw := w - left
		lines := m.details(r, rw-4)
		offset := min(m.scroll, max(0, len(lines)-n))
		tail := ""
		if len(lines) > n {
			tail = "enter more"
			if m.detail {
				tail = fmt.Sprintf("%d/%d", min(offset+n, len(lines)), len(lines))
			}
		}
		title := spread(mint.Render(r.Slug), muted.Render(tail), rw-4)
		text := []string{title}
		for _, line := range lines[offset:min(offset+n, len(lines))] {
			text = append(text, ansi.Truncate(line, rw-4, "…"))
		}
		detail := frame.Width(rw).Height(n + 3).Render(strings.Join(text, "\n"))
		if left == 0 {
			body = detail
		} else {
			body = lg.JoinHorizontal(lg.Top, body, detail)
		}
	}
	info := muted.Render("↑↓ move   enter details   / search   tab switch")
	if m.detail {
		info = muted.Render("↑↓ scroll   esc back   enter start")
	}
	if m.solution {
		info = muted.Render("↑↓ scroll   enter back to the lab")
	}
	keys := "s start   c check   d stop   b bookmark   n note"
	answer := "v solution"
	if len(m.rows) > 0 && m.Marks[m.rows[m.index].Key].Passed {
		answer = "v review"
	}
	more := "g random  h hint  " + answer + "  r refresh  q quit"
	if m.tab == notes {
		more = "e edit   x delete   h hint   " + answer + "   q quit"
	}
	if active.Key != "" {
		keys = "c submit task   d close task   b mark   n note"
		if len(m.rows) > 0 && m.rows[m.index].Key == active.Key {
			keys = "s resume  c submit  d close  b mark  n note"
		}
		if m.detail && !m.solution {
			info = muted.Render("↑↓ scroll   esc back")
		}
	}
	if m.notice != "" {
		style := gold
		if strings.HasPrefix(m.notice, "PASS") {
			style = mint
		} else if strings.HasPrefix(m.notice, "FAIL") {
			style = red
		}
		info = style.Render(strings.Join(strings.Fields(clean(m.notice)), " "))
	}
	if m.busy != "" {
		info = mint.Render("Working • " + m.busy + "…")
		if n := m.percent.Load(); m.busy == "update" && n < 100 {
			info = mint.Render(fmt.Sprintf("Downloading %s • %d%%", m.offer.Version, n))
		} else if m.busy == "update" {
			info = mint.Render("Installing " + m.offer.Version + "…")
		}
	}
	if m.mode != "" {
		if m.mode != "search" && m.notice == "" {
			info = muted.Render("Note for " + m.rows[m.index].Slug)
		}
		keys = "enter save   esc cancel"
		more = ""
		if m.mode == "search" {
			info = muted.Render("Search by name, ID, topic or difficulty")
			keys = "enter apply   esc clear"
		}
	}
	if m.confirm != "" {
		prompt := "Delete this note?"
		switch m.confirm {
		case "stop":
			prompt = "Close " + m.pending.Slug + " and discard its files?"
		case "setup":
			prompt = "This lab needs a one-time image download. Get it now?"
		}
		info = gold.Bold(true).Render(prompt)
		keys = "y confirm   esc cancel"
		more = ""
	}
	lines := []string{top, strings.Join(nav, "  "), ansi.Truncate(search, w, "…"), body, ansi.Truncate(info, w, "…"), bright.Render(ansi.Truncate(keys, w, "…")), muted.Render(ansi.Truncate(more, w, "…"))}
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	return v
}
