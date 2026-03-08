package analysis

import (
	"math"
	"strings"

	"github.com/allen-hsu/reddit-scanner/internal/reddit"
)

var PainWords = []string{
	"hate", "frustrated", "terrible", "worst", "alternative", "replace",
	"expensive", "sucks", "annoying", "looking for", "switch", "better",
	"wish", "manual", "spreadsheet", "pain", "nightmare", "broken",
	"awful", "overpriced", "overkill", "struggle", "tired of", "fed up",
	"clunky", "outdated", "garbage", "useless", "why doesn't", "someone should build",
	"would pay", "shut up and take my money", "there has to be a better way",
	"too complicated", "cancell", "migrating", "moved away from",
	"anyone know a", "recommend me", "what do you use for",
}

var ToolWords = []string{
	"software", "app", "system", "tool", "platform", "crm", "ehr", "emr",
	"pos", "booking", "scheduling", "invoice", "workflow", "automation",
	"template", "tracking", "subscription", "saas", "dashboard", "api",
	"integration", "plugin", "extension", "spreadsheet", "google sheets",
	"notion", "airtable", "zapier",
}

type PostAnalysis struct {
	Post       reddit.Post
	PainHits   []string
	ToolHits   []string
	HasPain    bool
	HasTool    bool
	Score      float64
	Comments   []reddit.Comment
}

func Analyze(post reddit.Post) PostAnalysis {
	text := strings.ToLower(post.Title + " " + post.SelfText)

	var painHits, toolHits []string
	for _, w := range PainWords {
		if strings.Contains(text, w) {
			painHits = append(painHits, w)
		}
	}
	for _, w := range ToolWords {
		if strings.Contains(text, w) {
			toolHits = append(toolHits, w)
		}
	}

	hasPain := len(painHits) > 0
	hasTool := len(toolHits) > 0

	score := math.Log(float64(post.Ups+1)) * 1.5
	if hasPain && hasTool {
		score += 6
	} else if hasPain {
		score += 3
	} else if hasTool {
		score += 2
	}
	score += float64(len(painHits)) * 0.5
	score += float64(len(toolHits)) * 0.3
	score += math.Log(float64(post.Comments+1)) * 0.5

	return PostAnalysis{
		Post:     post,
		PainHits: painHits,
		ToolHits: toolHits,
		HasPain:  hasPain,
		HasTool:  hasTool,
		Score:    score,
	}
}
