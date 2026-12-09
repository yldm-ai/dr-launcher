package main

import (
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"dr-launcher/internal/config"
)

// Settings holds the settings, a signal the app follows, and keeps them
// in their TOML file: a change made in the settings window is saved at
// once, and a change made to the file by hand shows within a second.
type Settings struct {
	app   *core.Scope
	path  string // "" keeps them in memory, as tests do
	value *core.Signal[config.Config]
	// problem says what was wrong with the file when it was last read.
	problem *core.Signal[Problem]

	mu   sync.Mutex
	seen time.Time // the file's time when it was last read or written
}

// OpenSettings reads the settings at path, writing the defaults there on
// the first run so the file can be found and edited, and follows it.
func OpenSettings(app *core.Scope, path string) *Settings {
	s := &Settings{app: app, path: path, value: core.NewSignal(app, config.Default()), problem: core.NewSignal(app, Problem{})}
	if path == "" {
		return s
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		s.save(config.Default())
	}
	s.reload()
	go s.watch()
	return s
}

// Get returns the settings, and subscribes the running computation.
func (s *Settings) Get() config.Config { return s.value.Get() }

// Problem is what was wrong with the settings file when it was last read:
// Unreadable with the error, or the values that were fixed; Text is ""
// when nothing was.
type Problem struct {
	Unreadable bool
	Text       string
}

// Problem says what was wrong with the file.
func (s *Settings) Problem() Problem { return s.problem.Get() }

// Path is the file's.
func (s *Settings) Path() string { return s.path }

// Update changes the settings, as the settings window does, and saves
// them.
func (s *Settings) Update(change func(c *config.Config)) {
	c := s.value.GetUntracked()
	change(&c)
	c, _ = c.Normalized()
	if c == s.value.GetUntracked() {
		return
	}
	s.value.Set(c)
	s.problem.Set(Problem{})
	if s.path != "" {
		s.save(c)
	}
}

func (s *Settings) save(c config.Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := config.Save(s.path, c); err != nil {
		log.Printf("save settings: %v", err)
		return
	}
	if fi, err := os.Stat(s.path); err == nil {
		s.seen = fi.ModTime()
	}
}

// reload reads the file into the signal, on the app's goroutine. A file
// that cannot be read leaves the settings as they were.
func (s *Settings) reload() {
	c, fixed, err := config.Load(s.path)
	if fi, statErr := os.Stat(s.path); statErr == nil {
		s.mu.Lock()
		s.seen = fi.ModTime()
		s.mu.Unlock()
	}
	switch {
	case err != nil:
		log.Printf("read settings: %v", err)
		s.problem.Set(Problem{Unreadable: true, Text: err.Error()})
		return
	case len(fixed) > 0:
		log.Printf("settings: fixed %s", strings.Join(fixed, ", "))
		s.problem.Set(Problem{Text: strings.Join(fixed, ", ")})
	default:
		s.problem.Set(Problem{})
	}
	s.value.Set(c)
}

// watch reloads the file when its time changes, until the app ends.
func (s *Settings) watch() {
	for range time.Tick(time.Second) {
		if s.app.Disposed() {
			return
		}
		fi, err := os.Stat(s.path)
		if err != nil {
			continue
		}
		s.mu.Lock()
		changed := !fi.ModTime().Equal(s.seen)
		s.mu.Unlock()
		if changed {
			s.app.Post(s.reload)
		}
	}
}
