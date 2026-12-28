package api

import "testing"

func TestNewClientDropsATrailingSlash(t *testing.T) {
	if got := NewClient("https://api.example.com/v1/", "nim_x").BaseURL; got != "https://api.example.com/v1" {
		t.Errorf("BaseURL = %q", got)
	}
}
