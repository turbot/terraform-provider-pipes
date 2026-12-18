package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// These tests guard the repo's PR rules file. `develop` requires Shipyard's
// `shipyard/changelog-line` check, which fails a PR body with no `Changelog:`
// line. `.claude/fleet/pr.md` is where a fleet run learns to write that line,
// and where its body lint and opener check for it.

const (
	prRulesFile  = ".claude/fleet/pr.md"
	shipyardFile = ".github/shipyard.yml"
)

// changelogRule returns the expression of the `requires: Changelog line = ...`
// rule line in pr.md, or fails the test when there is none.
func changelogRule(t *testing.T) *regexp.Regexp {
	t.Helper()
	text, err := os.ReadFile(prRulesFile)
	if err != nil {
		t.Fatalf("the repo's PR rules file is missing: %v", err)
	}
	const prefix = "- requires: Changelog line = "
	for _, line := range strings.Split(string(text), "\n") {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		re, err := regexp.Compile(strings.TrimSpace(strings.TrimPrefix(line, prefix)))
		if err != nil {
			t.Fatalf("the Changelog rule in %s is not a regular expression: %v", prRulesFile, err)
		}
		return re
	}
	t.Fatalf("%s has no `%s...` rule line", prRulesFile, prefix)
	return nil
}

// bodyHasChangelog is how the rule is applied: some line of the PR body matches.
func bodyHasChangelog(re *regexp.Regexp, body string) bool {
	for _, line := range strings.Split(body, "\n") {
		if re.MatchString(line) {
			return true
		}
	}
	return false
}

func TestPRRulesRequireChangelogLine(t *testing.T) {
	re := changelogRule(t)

	accepted := map[string]string{
		"a line":               "Fixes #1\n\nChangelog: Verify the Pipes API's TLS certificate.\n\n## Proof",
		"a line mid-body":      "What was wrong\n\nChangelog: Adds a new data source.\nMore text",
		"a line with CRLF end": "Changelog: Fixes a crash.\r\nMore",
	}
	for name, body := range accepted {
		if !bodyHasChangelog(re, body) {
			t.Errorf("%s: the rule refused a body it should accept: %q", name, body)
		}
	}

	refused := map[string]string{
		"no line":                 "Fixes #1\n\n## What was wrong\n\nA crash.",
		"an empty body":           "",
		"a bare label":            "Changelog:",
		"a blank value":           "Changelog:   ",
		"no space after colon":    "Changelog:Fixes a crash.",
		"lowercase label":         "changelog: Fixes a crash.",
		"label not at line start": "- Changelog: Fixes a crash.",
		"the word in prose":       "Please add a Changelog line.",
	}
	for name, body := range refused {
		if bodyHasChangelog(re, body) {
			t.Errorf("%s: the rule accepted a body it should refuse: %q", name, body)
		}
	}
}

// The prose of pr.md names every path Shipyard treats as not shipped, so the rule
// and the check cannot drift apart without this test saying so.
func TestPRRulesNameEveryNotShippedPath(t *testing.T) {
	rules, err := os.ReadFile(prRulesFile)
	if err != nil {
		t.Fatalf("the repo's PR rules file is missing: %v", err)
	}
	shipyard, err := os.ReadFile(shipyardFile)
	if err != nil {
		t.Fatalf("cannot read %s: %v", shipyardFile, err)
	}

	var paths []string
	inList := false
	for _, line := range strings.Split(string(shipyard), "\n") {
		switch {
		case strings.HasPrefix(line, "notShipped:"):
			inList = true
		case inList && strings.HasPrefix(strings.TrimSpace(line), "- "):
			paths = append(paths, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- ")))
		case inList && strings.TrimSpace(line) != "":
			inList = false
		}
	}
	if len(paths) == 0 {
		t.Fatalf("found no notShipped paths in %s", shipyardFile)
	}
	for _, p := range paths {
		if !strings.Contains(string(rules), "`"+p+"`") {
			t.Errorf("%s does not name the not-shipped path `%s` from %s", prRulesFile, p, shipyardFile)
		}
	}
}
