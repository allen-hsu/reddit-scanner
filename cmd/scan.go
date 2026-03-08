package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/allen-hsu/reddit-scanner/internal/analysis"
	"github.com/allen-hsu/reddit-scanner/internal/reddit"
	"github.com/allen-hsu/reddit-scanner/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var (
	query        string
	period       string
	minUps       int
	limit        int
	painOnly     bool
	withComments bool
	plainOutput  bool
)

var scanCmd = &cobra.Command{
	Use:   "scan [subreddits...]",
	Short: "Scan subreddits for pain points and opportunities",
	Long: `Scan one or more subreddits for posts with pain signals and tool complaints.

Examples:
  reddit-scanner scan r/bartenders r/HVAC r/Locksmith
  reddit-scanner scan r/bartenders -q "checklist OR routine"
  reddit-scanner scan r/plumbing -p month --pain-only
  reddit-scanner scan r/hairstylist r/Barber --comments`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		subs := make([]string, 0, len(args))
		for _, a := range args {
			subs = append(subs, strings.TrimPrefix(a, "r/"))
		}

		if plainOutput {
			return runPlain(subs)
		}

		m := tui.NewModel(subs, query, period, limit, minUps, painOnly, withComments)
		p := tea.NewProgram(m, tea.WithAltScreen())
		_, err := p.Run()
		return err
	},
}

func runPlain(subs []string) error {
	fmt.Fprintf(os.Stderr, "🔍 Scanning %d subs...\n", len(subs))

	var allResults []analysis.PostAnalysis

	for _, sub := range subs {
		fmt.Fprintf(os.Stderr, "  r/%s...", sub)
		time.Sleep(2500 * time.Millisecond)

		var posts []reddit.Post
		var err error
		if query != "" {
			posts, err = reddit.SearchSub(sub, query, period, limit)
		} else {
			posts, err = reddit.FetchPosts(sub, "top", period, limit)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, " ❌ %v\n", err)
			continue
		}

		count := 0
		for _, p := range posts {
			if p.Ups < minUps {
				continue
			}
			a := analysis.Analyze(p)
			if painOnly && !a.HasPain {
				continue
			}

			if withComments && a.Post.Ups > 20 && (a.HasPain || a.HasTool) {
				comments, cerr := reddit.FetchComments(p.Permalink, 8)
				if cerr == nil {
					a.Comments = comments
				}
				time.Sleep(1500 * time.Millisecond)
			}

			allResults = append(allResults, a)
			count++
		}
		fmt.Fprintf(os.Stderr, " ✅ %d posts\n", count)
	}

	// Sort
	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].Score > allResults[j].Score
	})

	// Output
	fmt.Printf("\n%s\n", strings.Repeat("=", 60))
	fmt.Printf("🔍 Results: %d posts from %d subs\n", len(allResults), len(subs))
	fmt.Printf("%s\n\n", strings.Repeat("=", 60))

	for _, r := range allResults {
		pain := "⚪"
		if r.HasPain {
			pain = "🔴"
		}
		tool := "  "
		if r.HasTool {
			tool = "🔧"
		}

		fmt.Printf("%s%s [r/%s] %d⬆ %d💬\n", pain, tool, r.Post.Sub, r.Post.Ups, r.Post.Comments)
		fmt.Printf("   %s\n", r.Post.Title)

		if len(r.PainHits) > 0 {
			fmt.Printf("   ⚡ Pain: %s\n", strings.Join(r.PainHits, ", "))
		}
		if len(r.ToolHits) > 0 {
			fmt.Printf("   🔧 Tool: %s\n", strings.Join(r.ToolHits, ", "))
		}

		if r.Post.SelfText != "" {
			snippet := r.Post.SelfText
			if len(snippet) > 150 {
				snippet = snippet[:147] + "..."
			}
			snippet = strings.ReplaceAll(snippet, "\n", " ")
			fmt.Printf("   > %s\n", snippet)
		}

		fmt.Printf("   %s\n", r.Post.URL)

		if len(r.Comments) > 0 {
			fmt.Println("   📝 Top comments:")
			for _, c := range r.Comments {
				if c.Score < 2 {
					continue
				}
				body := c.Body
				if len(body) > 150 {
					body = body[:147] + "..."
				}
				body = strings.ReplaceAll(body, "\n", " ")
				fmt.Printf("      [%d⬆] %s\n", c.Score, body)
			}
		}
		fmt.Println()
	}

	return nil
}

var openCmd = &cobra.Command{
	Use:    "open [url]",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			return exec.Command("open", args[0]).Run()
		}
		return nil
	},
}

func init() {
	scanCmd.Flags().StringVarP(&query, "query", "q", "", "Search query within subreddits")
	scanCmd.Flags().StringVarP(&period, "period", "p", "week", "Time period: day/week/month/year")
	scanCmd.Flags().IntVar(&minUps, "min-ups", 5, "Minimum upvotes")
	scanCmd.Flags().IntVar(&limit, "limit", 20, "Posts per subreddit")
	scanCmd.Flags().BoolVar(&painOnly, "pain-only", false, "Only show posts with pain signals")
	scanCmd.Flags().BoolVar(&withComments, "comments", false, "Fetch top comments for high-signal posts")
	scanCmd.Flags().BoolVar(&plainOutput, "plain", false, "Plain text output (no TUI)")

	rootCmd.AddCommand(scanCmd)
	rootCmd.AddCommand(openCmd)
}
