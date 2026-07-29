package lines

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
)

// TODO: add handle log function.

// Counter analyzes directories and counts non-blank lines of code.
type Counter struct {
	Config Config

	linesLock sync.Mutex
	lines     map[string]int

	workers        sync.WaitGroup
	filesToAnalyze chan string

	FilesFound     atomic.Int64
	FilesProcessed atomic.Int64

	isWorking bool
}

// NewCounter creates a new Counter with the given configuration.
// If IgnoredDirs or IgnoredExtensions are empty, sensible defaults are used.
func NewCounter(config Config) *Counter {
	return &Counter{
		Config:         configWithDefaults(config),
		linesLock:      sync.Mutex{},
		lines:          make(map[string]int),
		workers:        sync.WaitGroup{},
		filesToAnalyze: nil,
		FilesFound:     atomic.Int64{},
		FilesProcessed: atomic.Int64{},
	}
}

func configWithDefaults(config Config) Config {
	if len(config.IgnoredDirs) == 0 {
		config.IgnoredDirs = DefaultIgnoredDirs()
	}
	if len(config.IgnoredExtensions) == 0 {
		config.IgnoredExtensions = DefaultIgnoredExtensions()
	}
	if config.ReaderInitialBufferSize == 0 {
		config.ReaderInitialBufferSize = 64 * 1024
	}
	if config.NumWorkers <= 0 {
		config.NumWorkers = runtime.NumCPU() * 2
	}
	return config
}

// checkTargets checks does target exists and it is directory or file.
func checkTargets(targets []string) (map[string]bool, error) {
	isDir := make(map[string]bool)
	for _, target := range targets {
		fileInfo, err := os.Stat(target)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf("target does not exists %q: %v\n", filepath.ToSlash(target), err)
			}
			return nil, err
		}
		isDir[target] = fileInfo.IsDir()
	}
	return isDir, nil
}

func (c *Counter) Run(targets []string) (*Result, error) {
	if len(targets) == 0 {
		targets = []string{"."}
	}

	isDir, err := checkTargets(targets)
	if err != nil {
		return nil, err
	}

	// initializes worker pool
	c.reset()

	workersCount := c.Config.NumWorkers
	maximumWaitingWork := workersCount * 4
	c.filesToAnalyze = make(chan string, maximumWaitingWork)
	c.logVerbosef("creating %d workers with work queue of capacity %d", workersCount, maximumWaitingWork)
	for range workersCount {
		c.workers.Add(1)
		go c.analyzeFilesWorker()
	}

	for _, target := range targets {
		if isDir[target] {
			err := c.walkDir(target)
			if err != nil {
				close(c.filesToAnalyze)
				c.workers.Wait()
				return nil, err
			}
		} else {
			c.FilesFound.Add(1)
			c.filesToAnalyze <- target
		}

	}

	close(c.filesToAnalyze)
	c.workers.Wait()

	result := Result{LinesByExtension: make(map[string]int)}
	c.linesLock.Lock()
	for ext, count := range c.lines {
		result.LinesByExtension[ext] = count
	}
	c.linesLock.Unlock()

	return &result, nil
}

func (c *Counter) startAnalysis() {
	c.reset()
}

// analyzeDirectory analyzes the given directory and returns the results.
// It recursively walks the directory tree using goroutines for performance.
func (c *Counter) analyzeDirectory(dir string) (*Result, error) {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, fmt.Errorf("directory %q does not exist", dir)
	}

	c.logVerbosef("starting analysis at: %q", filepath.ToSlash(dir))
	err := c.walkDir(dir)
	if err != nil {
		return nil, err
	}

	// Makes copy of result.
	c.logVerbosef("copying result")
	linesByExt := make(map[string]int)
	for ext, count := range c.lines {
		linesByExt[ext] = count
	}

	return &Result{
		LinesByExtension: linesByExt,
	}, nil
}

func (c *Counter) addLineCount(ext string, count int) {
	c.linesLock.Lock()
	c.lines[ext] += count
	c.linesLock.Unlock()
}

func (c *Counter) reset() {
	c.workers = sync.WaitGroup{}
	c.FilesFound.Store(0)
	c.FilesProcessed.Store(0)

	c.linesLock.Lock()
	c.lines = make(map[string]int)
	c.linesLock.Unlock()
}
