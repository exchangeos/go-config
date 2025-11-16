// Package sources provides implementations of the config.Source interface for various configuration sources.
package sources

import (
	"bufio"
	"os"
	"strings"
)

// DotenvSource loads configuration from a .env file.
// The file should contain key-value pairs in the format KEY=VALUE.
type DotenvSource struct {
	path     string
	priority int
}

// Dotenv creates a new DotenvSource with a default priority.
func Dotenv(path string) *DotenvSource {
	return &DotenvSource{path, 0}
}

// DotenvWithPriority creates a new DotenvSource with a custom priority.
func DotenvWithPriority(path string, priority int) *DotenvSource {
	return &DotenvSource{path, priority}
}

// Name returns a descriptive name for the source.
func (s *DotenvSource) Name() string { return "dotenv:" + s.path }

// Priority returns the priority level of this configuration source.
func (s *DotenvSource) Priority() int { return s.priority }

// Load reads the .env file and returns the key-value pairs.
// It ignores empty lines and lines starting with '#'.
func (s *DotenvSource) Load() (map[string]any, error) {
	f, err := os.Open(s.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := make(map[string]any)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.IndexByte(line, '='); i > 0 {
			k, v := line[:i], line[i+1:]
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out, sc.Err()
}

// WatchPaths returns the path to the .env file to watch for changes.
func (s *DotenvSource) WatchPaths() []string { return []string{s.path} }