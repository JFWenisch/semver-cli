package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"strings"
)

func GetTags() string {
	if IsVerbose() {
		fmt.Println("Running 'git tag'")
	}
	gitCmd := exec.Command("git", "tag")
	stdout, err := gitCmd.Output()

	if err != nil {
		fmt.Println("Exception running 'git tag'")
		fmt.Println(err.Error())
		os.Exit(-1)
	}

	result := strings.TrimRight(string(stdout), "\r\n")
	return (result)

}
func GetLatestTag() string {
	if getAmountOfTags() < 1 {
		if IsVerbose() {
			fmt.Println("No tags found. Using '0.0.0'")
		}
		return "0.0.0"
	}
	gitCmd := exec.Command("git", "describe", "--tags", "--abbrev=0")
	stdout, err := gitCmd.Output()

	if err != nil {
		fmt.Println(err.Error())
		os.Exit(-1)
	}
	result := strings.TrimRight(string(stdout), "\r\n")
	return (result)

}

// GetLatestReleaseTag returns the latest tag without a pre-release suffix, or '0.0.0'.
func GetLatestReleaseTag() string {
	if getAmountOfTags() < 1 {
		if IsVerbose() {
			fmt.Println("No tags found. Using '0.0.0'")
		}
		return "0.0.0"
	}
	stdout, err := exec.Command("git", "describe", "--tags", "--abbrev=0", "--exclude", "*-*").Output()
	if err != nil {
		if IsVerbose() {
			fmt.Println("No release tag found. Using '0.0.0'")
		}
		return "0.0.0"
	}
	return strings.TrimRight(string(stdout), "\r\n")
}

// GetLatestTagFromBranch returns the tag the next version is derived from.
// Release branches: the latest release tag.
// Other branches: the latest '<version>-<branch-slug>.<n>' tag reachable from HEAD,
// falling back to the latest release tag.
func GetLatestTagFromBranch(branch string, releaseBranch bool) string {
	if releaseBranch {
		if IsVerbose() {
			fmt.Println("The supplied branch '" + branch + "' is set as release branch")
		}
		return GetLatestReleaseTag()
	}
	match := "*-" + branchSlug(branch) + ".*"
	if IsVerbose() {
		fmt.Println("Searching latest tag on '" + branch + "' using 'git describe --tags --abbrev=0 --match " + match + "'")
	}
	stdout, err := exec.Command("git", "describe", "--tags", "--abbrev=0", "--match", match).Output()
	if err != nil {
		if IsVerbose() {
			fmt.Println("No tag found for branch '" + branch + "', using latest release tag")
		}
		return GetLatestReleaseTag()
	}
	return strings.TrimRight(string(stdout), "\r\n")
}

// getCommitMessagesSinceTag returns the full messages (subject + body) of all commits since tag.
func getCommitMessagesSinceTag(tag string) []string {
	args := []string{"log", "--format=%B%x00"}
	if tag != "0.0.0" {
		args = append(args, tag+"..HEAD")
	}
	stdout, err := exec.Command("git", args...).Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not read commits: "+err.Error())
		os.Exit(-1)
	}
	return strings.Split(string(stdout), "\x00")
}

// DetectBumpTypeFromTag derives the bump type from the conventional commits since tag.
func DetectBumpTypeFromTag(tag string) string {
	bumpType := DetermineBumpType(getCommitMessagesSinceTag(tag))
	if bumpType == "" {
		fmt.Fprintln(os.Stderr, "No releasable conventional commit (feat, fix, breaking change) found since '"+tag+"'")
		os.Exit(-1)
	}
	if IsVerbose() {
		fmt.Println("Detected bump type '" + bumpType + "'")
	}
	return bumpType
}

func getAmountOfTags() int {
	if IsVerbose() {
		fmt.Println("Checking if there are already tags by running 'git tag --list'")
	}
	stdout, err := exec.Command("git", "tag", "--list").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not list tags: "+err.Error())
		os.Exit(-1)
	}
	return len(strings.Fields(string(stdout)))
}
func CreateTag(version string) {
	if IsVerbose() {
		fmt.Println("Trying to create a new tag running 'git tag " + version + "'")
	}
	gitTagCreateCmd := exec.Command("git", "tag", version)
	stdout, err := gitTagCreateCmd.Output()

	if err != nil {
		fmt.Println("error creating tag " + version + " " + err.Error())
		os.Exit(-1)

	}
	if IsVerbose() {
		fmt.Println("Tag successfully created")
		fmt.Println(string(stdout))
		fmt.Println("Trying to push tag running 'git push origin " + version + "'")
	}

	gitTagPushCmd := exec.Command("git", "push", "origin", version)
	gitTagPushCmdOut, gitTagPushCmdErr := gitTagPushCmd.CombinedOutput()
	fmt.Println(string(gitTagPushCmdOut))
	if gitTagPushCmdErr != nil {

		fmt.Println("error pushing tag " + version + " " + gitTagPushCmdErr.Error())
		os.Exit(-1)
	}
	if IsVerbose() {
		fmt.Println("Successfully created tag'")
		fmt.Println(string(gitTagPushCmdOut))
	}

}
func GetCurrentBranch() string {
	if IsVerbose() {
		fmt.Println("Trying to get current branch running 'git rev-parse --abbrev-ref HEAD'")
	}
	gitCmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	stdout, err := gitCmd.Output()

	if err != nil {
		fmt.Println("Exception running 'git branch --show-current'")
		fmt.Println(err.Error())

	}
	result := strings.TrimRight(string(stdout), "\r\n")
	if IsVerbose() {
		fmt.Println("The current branch is '" + result + "'")
	}
	return (result)

}
