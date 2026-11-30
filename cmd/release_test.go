package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func clearCIEnv(t *testing.T) {
	for _, name := range []string{"GITLAB_CI", "FORGEJO_ACTIONS", "GITEA_ACTIONS", "GITHUB_ACTIONS", "GITHUB_API_URL", "GITHUB_REPOSITORY", "GITHUB_TOKEN", "FORGEJO_TOKEN", "GITEA_TOKEN", "CI_API_V4_URL", "CI_PROJECT_ID", "CI_JOB_TOKEN", "GITLAB_TOKEN"} {
		t.Setenv(name, "")
	}
}

func TestDetectPlatform(t *testing.T) {
	clearCIEnv(t)
	if got := detectPlatform(); got != "" {
		t.Errorf("got %q", got)
	}
	t.Setenv("GITHUB_ACTIONS", "true")
	if got := detectPlatform(); got != platformGitHub {
		t.Errorf("got %q", got)
	}
	t.Setenv("FORGEJO_ACTIONS", "true") // Forgejo sets both
	if got := detectPlatform(); got != platformForgejo {
		t.Errorf("got %q", got)
	}
	t.Setenv("GITLAB_CI", "true")
	if got := detectPlatform(); got != platformGitLab {
		t.Errorf("got %q", got)
	}
}

func TestBuildReleaseRequestGitHub(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_API_URL", "https://api.github.com/")
	t.Setenv("GITHUB_REPOSITORY", "o/r")
	if _, err := buildReleaseRequest("", "", "", "v1", "x", false); err == nil {
		t.Error("expected missing token error")
	}
	t.Setenv("GITHUB_TOKEN", "tok")
	req, err := buildReleaseRequest("", "", "", "v1", "notes", true)
	if err != nil {
		t.Fatal(err)
	}
	if req.URL != "https://api.github.com/repos/o/r/releases" || req.Headers["Authorization"] != "Bearer tok" {
		t.Errorf("unexpected request %+v", req)
	}
	if req.Body["tag_name"] != "v1" || req.Body["body"] != "notes" || req.Body["prerelease"] != true {
		t.Errorf("unexpected body %+v", req.Body)
	}
}

func TestBuildReleaseRequestGitLab(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("CI_API_V4_URL", "https://gitlab.example/api/v4")
	t.Setenv("CI_PROJECT_ID", "42")
	t.Setenv("CI_JOB_TOKEN", "job")
	req, err := buildReleaseRequest("", "", "", "1.0.0", "notes", false)
	if err != nil {
		t.Fatal(err)
	}
	if req.URL != "https://gitlab.example/api/v4/projects/42/releases" || req.Headers["JOB-TOKEN"] != "job" {
		t.Errorf("unexpected request %+v", req)
	}
	if req.Body["description"] != "notes" {
		t.Errorf("unexpected body %+v", req.Body)
	}
	req, _ = buildReleaseRequest("", "", "pat", "1.0.0", "n", false)
	if req.Headers["PRIVATE-TOKEN"] != "pat" {
		t.Errorf("expected PRIVATE-TOKEN, got %+v", req.Headers)
	}
}

func TestCreateRelease(t *testing.T) {
	var gotAuth, gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		data, _ := io.ReadAll(r.Body)
		gotBody = string(data)
		if strings.Contains(gotBody, "fail") {
			http.Error(w, "boom", http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	req := &releaseRequest{URL: server.URL, Headers: map[string]string{"Authorization": "Bearer t"}, Body: map[string]interface{}{"tag_name": "v1"}}
	if err := CreateRelease(req); err != nil || gotAuth != "Bearer t" || !strings.Contains(gotBody, `"tag_name":"v1"`) {
		t.Errorf("err=%v auth=%q body=%q", err, gotAuth, gotBody)
	}
	req.Body["tag_name"] = "fail"
	if err := CreateRelease(req); err == nil || !strings.Contains(err.Error(), "409") {
		t.Errorf("expected 409 error, got %v", err)
	}
}

func TestBuildChangelog(t *testing.T) {
	got := BuildChangelog([]string{
		"fix(core): a bug",
		"feat: new thing",
		"chore: nothing",
		"refactor!: gone",
		"feat: x\n\nBREAKING CHANGE: api changed",
	})
	want := "### Breaking changes\n\n- gone\n- api changed\n\n### Features\n\n- new thing\n- x\n\n### Fixes\n\n- **core:** a bug"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if BuildChangelog([]string{"chore: x"}) != "" {
		t.Error("expected empty changelog")
	}
}
