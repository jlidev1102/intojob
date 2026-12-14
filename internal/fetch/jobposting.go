package fetch

import (
	"encoding/json"
	stdhtml "html"
	"strconv"
	"strings"
)

const maxPostings = 3

// jobPostings turns schema.org JobPosting blocks (from <script type="application/ld+json">)
// into text. Many job boards that draw their page with JavaScript, such as
// Ashby, still embed the full posting this way. Broken or unrelated JSON is skipped.
func jobPostings(blocks []string) string {
	var out []string
	for _, raw := range blocks {
		var v any
		if json.Unmarshal([]byte(raw), &v) != nil {
			continue
		}
		for _, p := range findPostings(v) {
			if len(out) < maxPostings {
				out = append(out, postingText(p))
			}
		}
	}
	return strings.Join(out, "\n\n")
}

// findPostings walks arrays, objects and @graph looking for JobPosting objects.
func findPostings(v any) []map[string]any {
	switch x := v.(type) {
	case []any:
		var out []map[string]any
		for _, e := range x {
			out = append(out, findPostings(e)...)
		}
		return out
	case map[string]any:
		if isJobPosting(x["@type"]) {
			return []map[string]any{x}
		}
		if g, ok := x["@graph"]; ok {
			return findPostings(g)
		}
	}
	return nil
}

func isJobPosting(t any) bool {
	switch x := t.(type) {
	case string:
		return x == "JobPosting"
	case []any:
		for _, e := range x {
			if s, ok := e.(string); ok && s == "JobPosting" {
				return true
			}
		}
	}
	return false
}

func postingText(p map[string]any) string {
	var lines []string
	if s := str(p["title"]); s != "" {
		lines = append(lines, "Job title: "+s)
	}
	if s := orgName(p["hiringOrganization"]); s != "" {
		lines = append(lines, "Employer: "+s)
	}
	if s := salary(p["baseSalary"]); s != "" {
		lines = append(lines, "Salary: "+s)
	}
	if d := str(p["description"]); d != "" {
		// Some sites escape the HTML inside the JSON string a second time.
		if !strings.Contains(d, "<") && strings.Contains(d, "&lt;") {
			d = stdhtml.UnescapeString(d)
		}
		lines = append(lines, toText(d, "text/html"))
	}
	return strings.Join(lines, "\n")
}

func str(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func orgName(v any) string {
	if m, ok := v.(map[string]any); ok {
		return str(m["name"])
	}
	return str(v)
}

// salary renders a MonetaryAmount such as "USD 190000 - 230000 per YEAR".
func salary(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	val, _ := m["value"].(map[string]any)
	if val == nil {
		return ""
	}
	lo, hi, one := num(val["minValue"]), num(val["maxValue"]), num(val["value"])
	var amount string
	switch {
	case lo != "" && hi != "":
		amount = lo + " - " + hi
	case lo != "":
		amount = lo
	case hi != "":
		amount = hi
	default:
		amount = one
	}
	if amount == "" {
		return ""
	}
	parts := []string{str(m["currency"]), amount}
	if u := str(val["unitText"]); u != "" {
		parts = append(parts, "per "+u)
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

func num(v any) string {
	switch x := v.(type) {
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		return strings.TrimSpace(x)
	}
	return ""
}
