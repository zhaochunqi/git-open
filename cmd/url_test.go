package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/spf13/cobra"
	"github.com/zhaochunqi/git-open/internal/testhelper"
)

func Test_urlCmd(t *testing.T) {
	tests := []struct {
		name      string
		remoteURL string
		branch    string
		want      string
	}{
		{"https URL main branch", "https://github.com/zhaochunqi/git-open.git", "main", "https://github.com/zhaochunqi/git-open\n"},
		{"https URL feature branch", "https://github.com/zhaochunqi/git-open.git", "feature-branch", "https://github.com/zhaochunqi/git-open/tree/feature-branch\n"},
		{"ssh URL feature branch", "git@github.com:zhaochunqi/git-open.git", "feature-branch", "https://github.com/zhaochunqi/git-open/tree/feature-branch\n"},
		{"gitlab feature branch", "https://gitlab.com/user/repo.git", "feature-branch", "https://gitlab.com/user/repo/-/tree/feature-branch\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cleanup := testhelper.SetupTestRepo(t, tt.remoteURL, tt.branch)
			defer cleanup()

			buf := new(bytes.Buffer)
			cmd := &cobra.Command{}
			cmd.SetOut(buf)

			if err := urlCmd.RunE(cmd, []string{}); err != nil {
				t.Fatalf("urlCmd.RunE() error = %v", err)
			}

			if got := buf.String(); got != tt.want {
				t.Errorf("urlCmd output = %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_urlCmd_InvalidRemoteURLFormat(t *testing.T) {
	originalGetRemoteURLFunc := getRemoteURLFunc
	defer func() { getRemoteURLFunc = originalGetRemoteURLFunc }()

	_, cleanup := testhelper.SetupTestRepo(t, "https://github.com/test/repo.git", "main")
	defer cleanup()

	getRemoteURLFunc = func(repo *git.Repository) (string, error) {
		return "invalid-remote", nil
	}

	cmd := &cobra.Command{}
	cmd.SetOut(new(bytes.Buffer))

	err := urlCmd.RunE(cmd, []string{})
	if err == nil {
		t.Fatal("urlCmd.RunE() expected error for invalid remote URL format, got nil")
	}
	if !strings.Contains(err.Error(), "unsupported remote URL format") {
		t.Fatalf("urlCmd.RunE() error = %v, want message containing 'unsupported remote URL format'", err)
	}
}
