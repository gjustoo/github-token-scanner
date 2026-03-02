package main

import "regexp"

type Finding struct {
	File   string
	Line   int
	Text   string
	Commit string
}

var ignoredExtensions = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".pdf":  true,
	".zip":  true,
	".tar":  true,
	".gz":   true,
	".mp4":  true,
	".mp3":  true,
	".exe":  true,
	".dll":  true,
	".so":   true,
	".bin":  true,
}

var ignoredDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"dist":         true,
	"build":        true,
	"target":       true,
	"vendor":       true,
}
var tokenPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)api[_-]?key\s*=\s*["']?[A-Za-z0-9\-_]{8,}["']?`),
	regexp.MustCompile(`(?i)api[_-]?token\s*=\s*["']?[A-Za-z0-9\-_]{8,}["']?`),
	regexp.MustCompile(`(?i)secret[_-]?key\s*=\s*["']?[A-Za-z0-9\-_]{8,}["']?`),
	regexp.MustCompile(`(?i)bearer\s+["']?[A-Za-z0-9\-_]{8,}["']?`),
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{36}`), // GitHub
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),          // AWS
	regexp.MustCompile(`(?i)api[_-]?key\s*=\s*["'][^"']{16,}`),
	regexp.MustCompile(`(?i)secret\s*=\s*["'][^"']{16,}`),
	regexp.MustCompile(`(?i)token\s*=\s*["'][^"']{16,}`),
}
var placeholderPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)api[_-]?token\s*=\s*[{][$A-Z0-9_]+[}]?`),
	regexp.MustCompile(`(?i)api[_-]?key\s*=\s*[{][$A-Z0-9_]+[}]?`),
	regexp.MustCompile(`(?i)secret\s*=\s*[{][$A-Z0-9_]+[}]?`),
	regexp.MustCompile(`(?i)os\.Getenv\(["']?[A-Z0-9_]+["']?\)`),
	regexp.MustCompile(`(?i)getenv\(["']?[A-Z0-9_]+["']?\)`),
}
