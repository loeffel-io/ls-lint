package linter

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/loeffel-io/ls-lint/v2/internal/config"
	"github.com/loeffel-io/ls-lint/v2/internal/debug"
	"github.com/loeffel-io/ls-lint/v2/internal/rule"
)

type lockedFS struct{ fstest.MapFS }

func (l lockedFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == "locked" {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	}
	return l.MapFS.ReadDir(name)
}

func TestLinter_RunUnreadableDir(t *testing.T) {
	l := NewLinter(".", config.NewConfig(config.Ls{".txt": "lowercase"}, nil),
		debug.NewStatistic(), []*rule.Error{})

	err := l.Run(lockedFS{fstest.MapFS{"locked/BadName.txt": &fstest.MapFile{}}}, nil, false)
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("got %v, want permission error", err)
	}
}
