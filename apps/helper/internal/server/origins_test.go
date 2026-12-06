package server

import (
	"slices"
	"testing"
)

func TestDefaultAllowedOrigins_DevBuildAllowsLocalhost(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "")
	got := defaultAllowedOrigins("")
	for _, o := range devLocalOrigins {
		if !slices.Contains(got, o) {
			t.Errorf("開発ビルドで %s が許可されていない: %v", o, got)
		}
	}
}

func TestDefaultAllowedOrigins_ReleaseBuildExcludesLocalhost(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "")
	got := defaultAllowedOrigins("https://config.example.com/, https://old.example.com")
	for _, o := range devLocalOrigins {
		if slices.Contains(got, o) {
			t.Errorf("配布ビルドで %s が許可されている: %v", o, got)
		}
	}
	for _, want := range []string{"https://config.example.com", "https://old.example.com"} {
		if !slices.Contains(got, want) {
			t.Errorf("%s が許可されていない: %v", want, got)
		}
	}
}

func TestDefaultAllowedOrigins_PublicBaseURLIsAdded(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "https://staging.example.com")
	got := defaultAllowedOrigins("https://config.example.com")
	if !slices.Contains(got, "https://staging.example.com") {
		t.Errorf("PUBLIC_BASE_URL が許可されていない: %v", got)
	}
}
