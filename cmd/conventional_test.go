package cmd

import "testing"

func TestDetermineBumpType(t *testing.T) {
	tests := []struct {
		name     string
		messages []string
		want     string
	}{
		{"none", []string{"chore: x", "random message"}, ""},
		{"fix", []string{"fix: a"}, "patch"},
		{"feat", []string{"fix: a", "feat: b"}, "minor"},
		{"scope", []string{"feat(api): b"}, "minor"},
		{"bang", []string{"feat!: b"}, "major"},
		{"bang scope", []string{"fix(core)!: b"}, "major"},
		{"footer", []string{"fix: a\n\nbody\n\nBREAKING CHANGE: gone"}, "major"},
		{"footer hyphen", []string{"feat: a\n\nBREAKING-CHANGE: gone"}, "major"},
		{"not a type", []string{"prefix: a", "feat:nospace"}, ""},
		{"case", []string{"Feat: a"}, "minor"},
		{"empty", []string{"", "\n"}, ""},
	}
	for _, tt := range tests {
		if got := DetermineBumpType(tt.messages); got != tt.want {
			t.Errorf("%s: got %q want %q", tt.name, got, tt.want)
		}
	}
}

func TestGenerateNextTag(t *testing.T) {
	tests := []struct {
		branch, tag, bump, prefix, want string
	}{
		{"main", "v1.2.3", "patch", "v", "v1.2.4"},
		{"main", "v1.2.3", "minor", "v", "v1.3.0"},
		{"main", "v1.2.3", "major", "v", "v2.0.0"},
		{"master", "11.22.33", "minor", "", "11.23.0"},
		{"main", "0.0.0", "minor", "", "0.1.0"},
		{"feature/test", "1.0.0", "minor", "", "1.0.0-feature-test.1"},
		{"feature/test", "1.0.0-feature-test.1", "patch", "", "1.0.0-feature-test.2"},
		{"feature/test", "v1.0.0-feature-test.9", "patch", "v", "v1.0.0-feature-test.10"},
		{"feature/v2", "1.0.0-other.4", "patch", "", "1.0.0-feature-v2.1"},
	}
	for _, tt := range tests {
		got, err := generateNextTag(tt.branch, tt.tag, tt.bump, tt.prefix, "main,master")
		if err != nil || got != tt.want {
			t.Errorf("%s %s %s: got %q (%v) want %q", tt.branch, tt.tag, tt.bump, got, err, tt.want)
		}
	}
	if _, err := generateNextTag("main", "garbage", "patch", "", "main"); err == nil {
		t.Error("expected error for unparsable tag")
	}
}
