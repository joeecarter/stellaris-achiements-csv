package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
)

const (
	baseURL          = "https://stellaris.paradoxwikis.com"
	achievementsPage = baseURL + "/Achievements"
)

type Achievement struct {
	Name         string  `json:"name"`
	ImageURL     string  `json:"image_url"`
	Description  string  `json:"description"`
	Requirements string  `json:"requirements"`
	Hints        string  `json:"hints"`
	Difficulty   string  `json:"difficulty"`
	Version      string  `json:"version"`
	DLC          string  `json:"dlc"`
}

func main() {
	doc, err := fetchDocument()
	if err != nil {
		log.Fatalf("failed to fetch document: %v", err)
	}

	achievements, err := parseAchievements(doc)
	if err != nil {
		log.Fatalf("failed to parse achievements: %v", err)
	}

	if err := outputJSON(achievements); err != nil {
		log.Fatalf("failed to output JSON: %v", err)
	}
}

func fetchDocument() (*html.Node, error) {
	req, err := http.NewRequest("GET", achievementsPage, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return htmlquery.Parse(resp.Body)
}

func parseAchievements(doc *html.Node) ([]Achievement, error) {
	content, err := htmlquery.Query(doc, "//div[@id='mw-content-text']//div[contains(@class,'mw-parser-output')]")
	if err != nil || content == nil {
		content = doc
	}

	var achievements []Achievement
	var currentDLC string
	inAchievements := false

	for node := content.FirstChild; node != nil; node = node.NextSibling {
		if node.Type != html.ElementNode {
			continue
		}
		switch node.Data {
		case "h2":
			headline, _ := htmlquery.Query(node, ".//span[contains(@class,'mw-headline')]")
			inAchievements = strings.Contains(innerText(headline), "List of achievements")
		case "h3":
			if !inAchievements {
				continue
			}
			headline, _ := htmlquery.Query(node, ".//span[contains(@class,'mw-headline')]")
			name := innerText(headline)
			if strings.EqualFold(name, "base game") {
				currentDLC = "Base Game"
			} else if name != "" {
				currentDLC = name
			}
		case "table":
			if !inAchievements || !strings.Contains(htmlquery.SelectAttr(node, "class"), "sortable") {
				continue
			}
			rows, err := htmlquery.QueryAll(node, ".//tr[td]")
			if err != nil {
				return nil, fmt.Errorf("querying rows: %w", err)
			}
			for _, row := range rows {
				a, err := parseRow(row)
				if err != nil {
					return nil, err
				}
				if a != nil {
					a.DLC = currentDLC
					achievements = append(achievements, *a)
				}
			}
		}
	}
	return achievements, nil
}

func parseRow(row *html.Node) (*Achievement, error) {
	img, err := htmlquery.Query(row, ".//td[1]//a[contains(@class,'image')]/img")
	if err != nil {
		return nil, fmt.Errorf("querying image: %w", err)
	}
	if img == nil {
		return nil, nil
	}

	name, err := queryText(row, ".//td[1]//div[contains(@style,'font-size:larger')]")
	if err != nil {
		return nil, fmt.Errorf("querying name: %w", err)
	}
	desc, err := queryText(row, ".//td[1]//div[contains(@style,'font-size:smaller')]")
	if err != nil {
		return nil, fmt.Errorf("querying description: %w", err)
	}
	req, err := queryText(row, ".//td[2]")
	if err != nil {
		return nil, fmt.Errorf("querying requirements: %w", err)
	}
	hints, err := queryText(row, ".//td[3]")
	if err != nil {
		return nil, fmt.Errorf("querying hints: %w", err)
	}
	version, err := queryText(row, ".//td[4]")
	if err != nil {
		return nil, fmt.Errorf("querying version: %w", err)
	}
	difficulty, err := queryText(row, ".//td[5]")
	if err != nil {
		return nil, fmt.Errorf("querying difficulty: %w", err)
	}

	return &Achievement{
		ImageURL:     baseURL + htmlquery.SelectAttr(img, "src"),
		Name:         name,
		Description:  desc,
		Requirements: req,
		Hints:        hints,
		Version:      version,
		Difficulty:   expandDifficulty(difficulty),
	}, nil
}

func queryText(node *html.Node, xpath string) (string, error) {
	n, err := htmlquery.Query(node, xpath)
	if err != nil {
		return "", err
	}
	return innerText(n), nil
}

var difficultyNames = map[string]string{
	"VE": "Very Easy",
	"E":  "Easy",
	"M":  "Medium",
	"H":  "Hard",
	"VH": "Very Hard",
	"I":  "Insane",
	"UC": "Uncategorized",
}

func expandDifficulty(abbr string) string {
	if full, ok := difficultyNames[abbr]; ok {
		return full
	}
	return abbr
}

func innerText(n *html.Node) string {
	if n == nil {
		return ""
	}
	var sb strings.Builder
	extractText(n, &sb)
	return strings.Join(strings.Fields(sb.String()), " ")
}

func extractText(n *html.Node, sb *strings.Builder) {
	if n.Type == html.TextNode {
		sb.WriteString(n.Data)
		return
	}
	if n.Type == html.ElementNode && n.Data == "br" {
		sb.WriteString(" ")
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		extractText(c, sb)
	}
}

func outputJSON(achievements []Achievement) error {
	out, err := json.MarshalIndent(achievements, "", "\t")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return nil
}
