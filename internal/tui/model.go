package tui

import (
	"fmt"
	osexec "os/exec"
	"sort"
	"strings"
	"time"

	"github.com/allen-hsu/reddit-scanner/internal/analysis"
	"github.com/allen-hsu/reddit-scanner/internal/reddit"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ===== Styles =====
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF6B6B"))

	subStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4ECDC4")).
			Bold(true)

	painBadge = lipgloss.NewStyle().
			Background(lipgloss.Color("#FF6B6B")).
			Foreground(lipgloss.Color("#FFF")).
			Padding(0, 1).
			Bold(true)

	toolBadge = lipgloss.NewStyle().
			Background(lipgloss.Color("#45B7D1")).
			Foreground(lipgloss.Color("#FFF")).
			Padding(0, 1)

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666"))

	highlightStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFE66D"))

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#95E1D3"))

	commentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A8D8EA")).
			PaddingLeft(4)

	selectedStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color("#FF6B6B")).
			PaddingLeft(1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFE66D")).
			Border(lipgloss.DoubleBorder(), false, false, true, false).
			BorderForeground(lipgloss.Color("#333")).
			Width(60)
)

// ===== Messages =====
type scanDoneMsg struct {
	sub   string
	posts []analysis.PostAnalysis
	err   error
}

type commentsDoneMsg struct {
	index    int
	comments []reddit.Comment
	err      error
}

// ===== Model =====
type Model struct {
	subs       []string
	query      string
	period     string
	limit      int
	minUps     int
	painOnly   bool
	withComments bool

	results    []analysis.PostAnalysis
	scanning   bool
	scanIndex  int
	scanTotal  int
	status     string
	cursor     int
	offset     int
	height     int
	expanded   map[int]bool // which posts have expanded comments
	done       bool
}

func NewModel(subs []string, query, period string, limit, minUps int, painOnly, withComments bool) Model {
	return Model{
		subs:         subs,
		query:        query,
		period:       period,
		limit:        limit,
		minUps:       minUps,
		painOnly:     painOnly,
		withComments: withComments,
		scanning:     true,
		scanTotal:    len(subs),
		status:       "Starting scan...",
		expanded:     make(map[int]bool),
		height:       24,
	}
}

func (m Model) Init() tea.Cmd {
	if len(m.subs) == 0 {
		return tea.Quit
	}
	return m.scanNext()
}

func (m *Model) scanNext() tea.Cmd {
	if m.scanIndex >= len(m.subs) {
		return nil
	}
	sub := m.subs[m.scanIndex]
	query := m.query
	period := m.period
	limit := m.limit

	return func() tea.Msg {
		time.Sleep(2500 * time.Millisecond) // rate limit

		var posts []reddit.Post
		var err error

		if query != "" {
			posts, err = reddit.SearchSub(sub, query, period, limit)
		} else {
			posts, err = reddit.FetchPosts(sub, "top", period, limit)
		}

		if err != nil {
			return scanDoneMsg{sub: sub, err: err}
		}

		var analyzed []analysis.PostAnalysis
		for _, p := range posts {
			if p.Ups < 3 {
				continue
			}
			a := analysis.Analyze(p)
			analyzed = append(analyzed, a)
		}

		return scanDoneMsg{sub: sub, posts: analyzed}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.done = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				if m.cursor < m.offset {
					m.offset = m.cursor
				}
			}
		case "down", "j":
			if m.cursor < len(m.results)-1 {
				m.cursor++
				visible := m.visibleCount()
				if m.cursor >= m.offset+visible {
					m.offset = m.cursor - visible + 1
				}
			}
		case "enter", " ":
			// Toggle comment expansion
			if m.cursor < len(m.results) {
				if m.expanded[m.cursor] {
					delete(m.expanded, m.cursor)
				} else {
					m.expanded[m.cursor] = true
					// Fetch comments if not loaded
					r := m.results[m.cursor]
					if len(r.Comments) == 0 && r.Post.Ups > 10 {
						idx := m.cursor
						permalink := r.Post.Permalink
						return m, func() tea.Msg {
							comments, err := reddit.FetchComments(permalink, 8)
							return commentsDoneMsg{index: idx, comments: comments, err: err}
						}
					}
				}
			}
		case "o":
			// Open in browser
			if m.cursor < len(m.results) {
				url := m.results[m.cursor].Post.URL
				openBrowser(url)
			}
		case "p":
			// Toggle pain-only filter
			m.painOnly = !m.painOnly
			m.cursor = 0
			m.offset = 0
		}

	case tea.WindowSizeMsg:
		m.height = msg.Height

	case scanDoneMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("❌ r/%s: %v", msg.sub, msg.err)
		} else {
			for _, p := range msg.posts {
				if p.Post.Ups >= m.minUps {
					if !m.painOnly || p.HasPain {
						m.results = append(m.results, p)
					}
				}
			}
			m.status = fmt.Sprintf("✅ r/%s — %d posts", msg.sub, len(msg.posts))
		}

		m.scanIndex++
		if m.scanIndex >= len(m.subs) {
			m.scanning = false
			m.status = fmt.Sprintf("Done! %d results from %d subs", len(m.results), len(m.subs))
			// Sort by score
			sort.Slice(m.results, func(i, j int) bool {
				return m.results[i].Score > m.results[j].Score
			})
			return m, nil
		}
		return m, m.scanNext()

	case commentsDoneMsg:
		if msg.err == nil && msg.index < len(m.results) {
			m.results[msg.index].Comments = msg.comments
		}
	}

	return m, nil
}

func (m Model) visibleCount() int {
	return max(m.height-6, 5)
}

func (m Model) View() string {
	var b strings.Builder

	// Header
	b.WriteString(headerStyle.Render("🔍 Reddit Niche Scanner"))
	b.WriteString("\n")

	// Status bar
	if m.scanning {
		progress := fmt.Sprintf("[%d/%d]", m.scanIndex, m.scanTotal)
		b.WriteString(statusStyle.Render(fmt.Sprintf("⏳ %s %s", progress, m.status)))
	} else {
		b.WriteString(statusStyle.Render(m.status))
	}
	b.WriteString("\n")

	// Help
	help := dimStyle.Render("↑↓/jk: navigate  enter: comments  o: open  p: pain-only  q: quit")
	b.WriteString(help)
	b.WriteString("\n\n")

	// Results
	filtered := m.filteredResults()
	if len(filtered) == 0 {
		if m.scanning {
			b.WriteString(dimStyle.Render("  Scanning..."))
		} else {
			b.WriteString(dimStyle.Render("  No results found."))
		}
		return b.String()
	}

	visible := m.visibleCount()
	end := min(m.offset+visible, len(filtered))

	for i := m.offset; i < end; i++ {
		r := filtered[i]
		isSelected := i == m.cursor

		// Badges
		var badges []string
		if r.HasPain {
			badges = append(badges, painBadge.Render("PAIN"))
		}
		if r.HasTool {
			badges = append(badges, toolBadge.Render("TOOL"))
		}
		badgeStr := strings.Join(badges, " ")

		// Title line
		sub := subStyle.Render(fmt.Sprintf("r/%s", r.Post.Sub))
		stats := dimStyle.Render(fmt.Sprintf("%d⬆ %d💬", r.Post.Ups, r.Post.Comments))
		titleLine := fmt.Sprintf("%s %s %s", sub, stats, badgeStr)

		// Post title
		title := r.Post.Title
		if len(title) > 80 {
			title = title[:77] + "..."
		}
		titleText := titleStyle.Render(title)

		// Pain signals
		var signalLine string
		if len(r.PainHits) > 0 {
			signalLine = highlightStyle.Render("  ⚡ " + strings.Join(r.PainHits, ", "))
		}

		// Snippet
		snippet := ""
		if r.Post.SelfText != "" {
			s := r.Post.SelfText
			if len(s) > 120 {
				s = s[:117] + "..."
			}
			s = strings.ReplaceAll(s, "\n", " ")
			snippet = dimStyle.Render("  " + s)
		}

		// Build post block
		var postBlock strings.Builder
		postBlock.WriteString(titleLine + "\n")
		postBlock.WriteString("  " + titleText + "\n")
		if signalLine != "" {
			postBlock.WriteString(signalLine + "\n")
		}
		if snippet != "" {
			postBlock.WriteString(snippet + "\n")
		}

		// Comments (if expanded)
		if m.expanded[i] && len(r.Comments) > 0 {
			postBlock.WriteString(commentStyle.Render("📝 Top comments:") + "\n")
			for _, c := range r.Comments {
				if c.Score < 2 {
					continue
				}
				body := c.Body
				if len(body) > 150 {
					body = body[:147] + "..."
				}
				body = strings.ReplaceAll(body, "\n", " ")
				postBlock.WriteString(commentStyle.Render(
					fmt.Sprintf("[%d⬆] %s", c.Score, body),
				) + "\n")
			}
		}

		if isSelected {
			b.WriteString(selectedStyle.Render(postBlock.String()))
		} else {
			b.WriteString(postBlock.String())
		}
		b.WriteString("\n")
	}

	// Scroll indicator
	if len(filtered) > visible {
		b.WriteString(dimStyle.Render(fmt.Sprintf("\n  showing %d-%d of %d", m.offset+1, end, len(filtered))))
	}

	return b.String()
}

func (m Model) filteredResults() []analysis.PostAnalysis {
	if !m.painOnly {
		return m.results
	}
	var out []analysis.PostAnalysis
	for _, r := range m.results {
		if r.HasPain {
			out = append(out, r)
		}
	}
	return out
}

func openBrowser(rawURL string) {
	go func() {
		cmd := osexec.Command("open", rawURL)
		_ = cmd.Run()
	}()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
