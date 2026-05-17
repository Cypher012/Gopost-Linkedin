package projectanalysis

import (
	"os/exec"
	"path/filepath"
	"strings"
)

var skipDiffPaths = []string{
	// generated files
	"docs/",
	"docs.go",
	"swagger.json",
	"swagger.yaml",
	"routeTree.gen.ts",
	"_templ.go",

	// lockfiles
	"go.sum",
	"bun.lock",
	"package-lock.json",
	"yarn.lock",
	"pnpm-lock.yaml",

	// config/infra noise
	".gitignore",
	"makefile",
	"dockerfile",
	".air.toml",
	"wrangler.jsonc",
	"docker-compose",
}

var keepDiffExtensions = []string{
	".go", ".ts", ".tsx", ".js", ".jsx",
	".py", ".rs", ".java", ".kt", ".sql",
}

func shouldSkipDiffFile(path string) bool {
	lower := strings.ToLower(path)
	for _, skip := range skipDiffPaths {
		if strings.Contains(lower, strings.ToLower(skip)) {
			return true
		}
	}
	return false
}

func shouldKeepDiffFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, keep := range keepDiffExtensions {
		if ext == keep {
			return true
		}
	}
	return false
}

func GitStat(dir string) string {
	var b strings.Builder

	if stat := gitRun(dir, "diff", "--stat"); stat != "" {
		b.WriteString(stat)
	}
	if stat := gitRun(dir, "diff", "--cached", "--stat"); stat != "" {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(stat)
	}

	return b.String()
}

func filteredDiff(dir string) string {
	gitRoot := gitRun(dir, "rev-parse", "--show-toplevel")
	if strings.TrimSpace(gitRoot) != "" {
		dir = strings.TrimSpace(gitRoot)
	}

	// get changed files
	out := gitRun(dir, "diff", "--name-only")
	if out == "" {
		out = gitRun(dir, "diff", "--cached", "--name-only")
	}
	if out == "" {
		return "no changes\n"
	}

	var b strings.Builder
	for _, file := range strings.Split(strings.TrimSpace(out), "\n") {
		if file == "" {
			continue
		}
		if shouldSkipDiffFile(file) || !shouldKeepDiffFile(file) {
			continue
		}
		diff := gitRun(dir, "diff", "--unified=3", "--", file)
		if diff == "" {
			diff = gitRun(dir, "diff", "--cached", "--unified=3", "--", file)
		}
		if diff == "" {
			continue
		}
		b.WriteString(diff)
		b.WriteString("\n")
	}

	result := b.String()
	if len(result) > 8000 {
		result = result[:8000] + "\n... [diff truncated]\n"
	}

	return result
}

func gitRun(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}
