package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	// <type>[optional scope][optional !]: <description>
	conventionalHeader = regexp.MustCompile(`^([A-Za-z]+)(\([^)]*\))?(!)?: \S`)
	// BREAKING CHANGE: / BREAKING-CHANGE: footer (must be at the start of a line)
	breakingFooter = regexp.MustCompile(`(?m)^BREAKING[ -]CHANGE: \S`)
	// <anything non-numeric>MAJOR.MINOR.PATCH[-prerelease]
	semverTag = regexp.MustCompile(`^[^0-9]*(\d+)\.(\d+)\.(\d+)(?:-(.+))?$`)
	// non [0-9A-Za-z-] characters in a branch name
	invalidBranchChars = regexp.MustCompile(`[^0-9A-Za-z-]+`)
)

// DetermineBumpType returns "major", "minor", "patch" or "" (nothing releasable)
// for the given full commit messages according to Conventional Commits 1.0.0.
func DetermineBumpType(messages []string) string {
	result := ""
	for _, message := range messages {
		message = strings.ReplaceAll(message, "\r\n", "\n")
		message = strings.TrimSpace(message)
		if message == "" {
			continue
		}
		header := strings.SplitN(message, "\n", 2)[0]
		match := conventionalHeader.FindStringSubmatch(header)
		if match == nil {
			continue
		}
		if match[3] == "!" || breakingFooter.MatchString(message) {
			return "major"
		}
		switch strings.ToLower(match[1]) {
		case "feat":
			result = "minor"
		case "fix":
			if result == "" {
				result = "patch"
			}
		}
	}
	return result
}

// branchSlug turns a branch name like 'feature/test' into 'feature-test'.
func branchSlug(branch string) string {
	return strings.Trim(invalidBranchChars.ReplaceAllString(branch, "-"), "-")
}

func isReleaseBranch(branch string, releaseBranches string) bool {
	for _, candidate := range strings.Split(releaseBranches, ",") {
		if strings.TrimSpace(candidate) == branch {
			return true
		}
	}
	return false
}

// generateNextTag computes the next tag.
// On a release branch the version is bumped by bumptype ('major', 'minor', 'patch').
// On any other branch the version of the latest tag is kept and a
// '-<branch-slug>.<n>' pre-release suffix is added/incremented.
func generateNextTag(branch, tag, bumptype, prefix, releaseBranches string) (string, error) {
	match := semverTag.FindStringSubmatch(tag)
	if match == nil {
		return "", fmt.Errorf("cannot parse tag '%s' as MAJOR.MINOR.PATCH", tag)
	}
	major, _ := strconv.Atoi(match[1])
	minor, _ := strconv.Atoi(match[2])
	patch, _ := strconv.Atoi(match[3])
	preRelease := match[4]

	if !isReleaseBranch(branch, releaseBranches) {
		slug := branchSlug(branch)
		counter := 1
		if m := regexp.MustCompile(`^` + regexp.QuoteMeta(slug) + `\.(\d+)$`).FindStringSubmatch(preRelease); m != nil {
			last, _ := strconv.Atoi(m[1])
			counter = last + 1
		}
		return fmt.Sprintf("%s%d.%d.%d-%s.%d", prefix, major, minor, patch, slug, counter), nil
	}

	switch bumptype {
	case "major":
		major, minor, patch = major+1, 0, 0
	case "minor":
		minor, patch = minor+1, 0
	case "patch":
		patch++
	default:
		return "", fmt.Errorf("unknown bump type '%s'", bumptype)
	}
	return fmt.Sprintf("%s%d.%d.%d", prefix, major, minor, patch), nil
}

// BuildChangelog renders the conventional commits as a markdown changelog
// grouped into breaking changes, features and fixes. Returns "" if nothing is releasable.
func BuildChangelog(messages []string) string {
	var breaking, features, fixes []string
	for _, message := range messages {
		message = strings.TrimSpace(strings.ReplaceAll(message, "\r\n", "\n"))
		header := strings.SplitN(message, "\n", 2)[0]
		match := conventionalHeader.FindStringSubmatch(header)
		if match == nil {
			continue
		}
		description := strings.TrimSpace(header[len(match[0])-1:])
		if scope := strings.Trim(match[2], "()"); scope != "" {
			description = "**" + scope + ":** " + description
		}
		line := "- " + description

		if match[3] == "!" {
			breaking = append(breaking, line)
		}
		for _, footer := range breakingFooter.FindAllStringIndex(message, -1) {
			text := message[footer[0]:]
			text = strings.SplitN(text, "\n", 2)[0]
			text = strings.TrimSpace(text[strings.Index(text, ":")+1:])
			breaking = append(breaking, "- "+text)
		}
		switch strings.ToLower(match[1]) {
		case "feat":
			features = append(features, line)
		case "fix":
			fixes = append(fixes, line)
		}
	}

	var sections []string
	for _, section := range []struct {
		title string
		lines []string
	}{{"Breaking changes", breaking}, {"Features", features}, {"Fixes", fixes}} {
		if len(section.lines) > 0 {
			sections = append(sections, "### "+section.title+"\n\n"+strings.Join(section.lines, "\n"))
		}
	}
	return strings.Join(sections, "\n\n")
}
