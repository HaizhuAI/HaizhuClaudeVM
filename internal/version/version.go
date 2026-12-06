package version

import (
	"fmt"
	"runtime"
)

// Build-time variables overridden via -ldflags.
var (
	Version   = "1.0.10bate"
	Commit    = "dev"
	BuildDate = "2026-12-06"
	AppName   = "HaizhuClaudeVM"
	RepoURL   = "https://github.com/HaizhuAI/HaizhuClaudeVM"
)

// Info describes the running build metadata.
type Info struct {
	AppName   string `json:"app_name"`
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"build_date"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	RepoURL   string `json:"repo_url"`
}

// Get returns structured version metadata.
func Get() Info {
	return Info{
		AppName:   AppName,
		Version:   Version,
		Commit:    Commit,
		BuildDate: BuildDate,
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		RepoURL:   RepoURL,
	}
}

// String returns a compact human-readable version banner.
func String() string {
	return fmt.Sprintf("%s v%s (%s, %s, %s/%s)", AppName, Version, Commit, BuildDate, runtime.GOOS, runtime.GOARCH)
}
