package main

import "testing"

func TestPublishedFor(t *testing.T) {
	releases := []release{
		{TagName: "postgis-pg17-3.6.4", Assets: []asset{
			{Name: "postgis-pg17-3.6.4-build1-linux-x64.tar.gz"},
			{Name: "postgis-pg17-3.6.4-build1-macos-arm64.tar.gz"},
			{Name: "postgis-pg17-3.6.4.json"},
		}},
		// A different major that starts with the same digits must not match postgis-pg18.
		{TagName: "postgis-pg180-1.0.0", Assets: []asset{
			{Name: "postgis-pg180-1.0.0-build1-linux-x64.tar.gz"},
		}},
	}
	tests := []struct {
		pkg, platform string
		want          bool
	}{
		{"postgis-pg17", "linux-x64", true},
		{"postgis-pg17", "macos-arm64", true},
		{"postgis-pg17", "windows-x64", false}, // no build for that platform
		{"postgis-pg16", "linux-x64", false},   // no release of that major
		{"postgis-pg18", "linux-x64", false},   // pg180 must not count as pg18
	}
	for _, tt := range tests {
		if got := publishedFor(releases, tt.pkg, tt.platform); got != tt.want {
			t.Errorf("publishedFor(%s, %s) = %t, want %t", tt.pkg, tt.platform, got, tt.want)
		}
	}
}
