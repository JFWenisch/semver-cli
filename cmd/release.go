package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	platformGitHub  = "github"
	platformForgejo = "forgejo"
	platformGitLab  = "gitlab"
)

// detectPlatform identifies the CI system from the environment variables set by the runner.
// Forgejo/Gitea runners also set GITHUB_ACTIONS, so they have to be checked first.
func detectPlatform() string {
	switch {
	case os.Getenv("GITLAB_CI") != "":
		return platformGitLab
	case os.Getenv("FORGEJO_ACTIONS") != "" || os.Getenv("GITEA_ACTIONS") != "":
		return platformForgejo
	case os.Getenv("GITHUB_ACTIONS") != "":
		return platformGitHub
	}
	return ""
}

func firstEnv(names ...string) string {
	for _, name := range names {
		if value := os.Getenv(name); value != "" {
			return value
		}
	}
	return ""
}

// releaseRequest describes the HTTP request needed to create a release.
type releaseRequest struct {
	URL     string
	Headers map[string]string
	Body    map[string]interface{}
}

// buildReleaseRequest creates the platform specific release request.
// platform, apiURL and token override the values detected from the environment.
func buildReleaseRequest(platform, apiURL, token, tag, changelog string, preRelease bool) (*releaseRequest, error) {
	if platform == "" {
		platform = detectPlatform()
	}
	switch platform {
	case platformGitHub, platformForgejo:
		if apiURL == "" {
			apiURL = os.Getenv("GITHUB_API_URL")
		}
		repository := os.Getenv("GITHUB_REPOSITORY")
		if token == "" {
			token = firstEnv("GITHUB_TOKEN", "FORGEJO_TOKEN", "GITEA_TOKEN")
		}
		if apiURL == "" || repository == "" {
			return nil, fmt.Errorf("GITHUB_API_URL and GITHUB_REPOSITORY (or --api-url) are required to create a %s release", platform)
		}
		if token == "" {
			return nil, fmt.Errorf("no token found: set GITHUB_TOKEN in the job environment or use --token")
		}
		return &releaseRequest{
			URL:     strings.TrimRight(apiURL, "/") + "/repos/" + repository + "/releases",
			Headers: map[string]string{"Authorization": "Bearer " + token},
			Body: map[string]interface{}{
				"tag_name":   tag,
				"name":       tag,
				"body":       changelog,
				"prerelease": preRelease,
			},
		}, nil
	case platformGitLab:
		if apiURL == "" {
			apiURL = os.Getenv("CI_API_V4_URL")
		}
		project := os.Getenv("CI_PROJECT_ID")
		if apiURL == "" || project == "" {
			return nil, fmt.Errorf("CI_API_V4_URL and CI_PROJECT_ID (or --api-url) are required to create a gitlab release")
		}
		headers := map[string]string{}
		if token == "" {
			token = os.Getenv("GITLAB_TOKEN")
		}
		if token != "" {
			headers["PRIVATE-TOKEN"] = token
		} else if jobToken := os.Getenv("CI_JOB_TOKEN"); jobToken != "" {
			headers["JOB-TOKEN"] = jobToken
		} else {
			return nil, fmt.Errorf("no token found: CI_JOB_TOKEN, GITLAB_TOKEN or --token is required")
		}
		return &releaseRequest{
			URL:     strings.TrimRight(apiURL, "/") + "/projects/" + project + "/releases",
			Headers: headers,
			Body: map[string]interface{}{
				"tag_name":    tag,
				"name":        tag,
				"description": changelog,
			},
		}, nil
	}
	return nil, fmt.Errorf("could not detect the CI platform (GitHub, Forgejo, GitLab); use --platform")
}

// CreateRelease sends the release request to the platform.
func CreateRelease(request *releaseRequest) error {
	payload, err := json.Marshal(request.Body)
	if err != nil {
		return err
	}
	httpRequest, err := http.NewRequest(http.MethodPost, request.URL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Accept", "application/json")
	for name, value := range request.Headers {
		httpRequest.Header.Set(name, value)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(httpRequest)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(response.Body, 64*1024))
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("creating release failed: %s: %s", response.Status, strings.TrimSpace(string(body)))
	}
	return nil
}
