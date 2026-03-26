package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Entry struct {
	Path string
	Time int64
}

var DataFile string

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dir := filepath.Join(home, ".local", "share", "recent-files")
	os.MkdirAll(dir, 0755)
	DataFile = filepath.Join(dir, "history.tsv")
}

func Add(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}

	if strings.HasPrefix(abs, "/tmp") || strings.Contains(abs, "/tmp/") ||
		strings.HasSuffix(abs, ".swp") || strings.HasSuffix(abs, "~") ||
		strings.Contains(abs, "/.git/") {
		return nil
	}

	f, err := os.OpenFile(DataFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = fmt.Fprintf(f, "%d\t%s\n", time.Now().Unix(), abs)
	return err
}

func List(days int) ([]Entry, error) {
	data, err := os.ReadFile(DataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	cutoff := time.Now().AddDate(0, 0, -days).Unix()
	seen := make(map[string]int64)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		ts, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || ts < cutoff {
			continue
		}
		path := parts[1]
		if existing, ok := seen[path]; !ok || ts > existing {
			seen[path] = ts
		}
	}

	entries := make([]Entry, 0, len(seen))
	for p, t := range seen {
		entries = append(entries, Entry{Path: p, Time: t})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Time > entries[j].Time
	})

	return entries, nil
}

func Compact(days int) (int, error) {
	entries, err := List(days)
	if err != nil {
		return 0, err
	}

	f, err := os.Create(DataFile)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	for _, e := range entries {
		fmt.Fprintf(f, "%d\t%s\n", e.Time, e.Path)
	}
	return len(entries), nil
}

func Stats() (total int, unique int, fileSize int64, err error) {
	info, err := os.Stat(DataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, 0, 0, nil
		}
		return 0, 0, 0, err
	}
	fileSize = info.Size()

	data, err := os.ReadFile(DataFile)
	if err != nil {
		return 0, 0, 0, err
	}

	seen := make(map[string]struct{})
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	total = len(lines)
	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 {
			seen[parts[1]] = struct{}{}
		}
	}
	unique = len(seen)
	return total, unique, fileSize, nil
}
