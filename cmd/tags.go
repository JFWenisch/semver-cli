/*
Copyright © 2022 Jean-Fabian Wenisch <hello@wenisch.tech>
*/
package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
)

var Latest bool
var DryRun bool
var releaseBranch string
var BumpType string
var tagPrefix string
var Release bool
var platform, apiURL, apiToken string

// tagsCmd represents the tags command
var tagsCmd = &cobra.Command{
	Use:   "tags",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			fmt.Println("Error: must also specify a subcommand")

		}

	},
}

func init() {
	tagsListCmd.PersistentFlags().BoolVarP(&Latest, "latest", "l", false, "Only display latest tag")
	tagsCmd.AddCommand(tagsListCmd)

	tagsBumpCmd.Flags().BoolVarP(&DryRun, "dry-run", "d", false, "Outputs the next determined version without creating it")
	tagsBumpCmd.Flags().StringVarP(&releaseBranch, "release-branches", "r", "main,master", "Comma seperated list of release branches. When command is executed on a non-release branch, a pre-release version is created'")
	tagsBumpCmd.Flags().StringVarP(&BumpType, "type", "t", "", "Type of commit, e.g. 'major', 'minor', 'patch' or 'detect'")
	tagsBumpCmd.Flags().StringVarP(&tagPrefix, "prefix", "p", "", "The prefix for tagging e.g. 'v'")
	tagsBumpCmd.Flags().BoolVar(&Release, "release", false, "Also creates a release (with changelog from conventional commits) on GitHub, Forgejo or GitLab")
	tagsBumpCmd.Flags().StringVar(&platform, "platform", "", "Platform for --release: 'github', 'forgejo' or 'gitlab' (default: detected from CI environment)")
	tagsBumpCmd.Flags().StringVar(&apiURL, "api-url", "", "API base URL for --release (default: detected from CI environment)")
	tagsBumpCmd.Flags().StringVar(&apiToken, "token", "", "API token for --release (default: GITHUB_TOKEN / CI_JOB_TOKEN)")
	tagsBumpCmd.MarkFlagRequired("type")
	tagsCmd.AddCommand(tagsBumpCmd)
	rootCmd.AddCommand(tagsCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// tagsCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// tagsCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

var tagsListCmd = &cobra.Command{
	Use:   "list",
	Short: "lists tags",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		if Latest {
			fmt.Println(GetLatestTag())
		} else {
			fmt.Println(GetTags())
		}

	},
}

var tagsBumpCmd = &cobra.Command{
	Use:   "bump",
	Short: "creates the next tag",
	Long: `Funcitionality to identify and/or create the next tag in relation to semver conventions. For example:

	semver-cli tags bump -t patch  -p v 
	`,
	Run: func(cmd *cobra.Command, args []string) {
		if BumpType != "major" && BumpType != "minor" && BumpType != "patch" && BumpType != "detect" {
			fmt.Fprintln(os.Stderr, "specified type is not 'major','minor', 'patch' or 'detect'")
			os.Exit(-1)
		}

		var branch string = GetCurrentBranch()
		var releaseBranchActive = isReleaseBranch(branch, releaseBranch)
		var tag string = GetLatestTagFromBranch(branch, releaseBranchActive)
		if IsVerbose() {
			fmt.Println("The latest found tag is '" + tag + "'")
		}
		var bumpType = BumpType
		if bumpType == "detect" && releaseBranchActive {
			bumpType = DetectBumpTypeFromTag(tag)
		}
		nextTag, err := generateNextTag(branch, tag, bumpType, tagPrefix, releaseBranch)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(-1)
		}

		var changelog string
		if Release {
			changelog = BuildChangelog(getCommitMessagesSinceTag(tag))
		}
		var request *releaseRequest
		if Release {
			request, err = buildReleaseRequest(platform, apiURL, apiToken, nextTag, changelog, !releaseBranchActive)
			if err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
				os.Exit(-1)
			}
		}

		if DryRun {
			fmt.Println(nextTag)
			if Release {
				fmt.Println("\n" + changelog)
			}
			return
		}
		CreateTag(nextTag)
		if request != nil {
			if err := CreateRelease(request); err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
				os.Exit(-1)
			}
			if IsVerbose() {
				fmt.Println("Release " + nextTag + " created")
			}
		}
	},
}
