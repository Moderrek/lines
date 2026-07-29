package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Moderrek/lines/pkg/lines"
	"github.com/fatih/color"
	"github.com/mattn/go-isatty"
)

func run(stdout, stderr io.Writer, args []string) error {
	opts, fs, err := parseFlags(stderr, args)
	if err != nil {
		return err
	}

	targets := make([]string, 0, len(opts.dirs)+len(fs.Args()))
	targets = append(targets, opts.dirs...)
	targets = append(targets, fs.Args()...)
	if len(targets) == 0 {
		targets = []string{"."}
	}

	isStdoutTerminal := isatty.IsTerminal(os.Stdout.Fd())
	isStderrTerminal := isatty.IsTerminal(os.Stderr.Fd())

	useColor := (isStdoutTerminal || opts.color) && !opts.noColor
	color.NoColor = !useColor

	if opts.version {
		fmt.Printf("%s version %s created by %s\n", ProgramName, Version, Author)
		return nil
	}

	if opts.help {
		fmt.Fprintf(stdout, "Usage: %s [options] [--dir PATH ...] [PATH ...]\n", ProgramName)
		fmt.Fprintln(stdout, "")
		fmt.Fprintln(stdout, "You can pass multiple directories or files using repeated --dir flags or positional arguments.")
		fmt.Fprintln(stdout, "")
		fs.SetOutput(stdout)
		fs.PrintDefaults()
		return nil
	}

	config := lines.Config{
		Verbose:       opts.verbose,
		IncludeHidden: opts.hidden,
		NumWorkers:    int(opts.jobs),
	}
	counter := lines.NewCounter(config)

	stopProgress := make(chan struct{})

	startTime := time.Now()

	showProgress := isStderrTerminal && !opts.json
	if showProgress {
		go startProgressReporter(stderr, stopProgress, startTime, counter)
	}

	result, err := counter.Run(targets)
	if err != nil {
		return err
	}

	if showProgress {
		close(stopProgress)
		reportProgress(stderr, startTime, counter)
		fmt.Fprintf(stderr, "\n")
	}

	if opts.json {
		return printJSONOutput(stdout, result)
	}

	printHumanOutput(stdout, result, opts)

	return nil
}

func startProgressReporter(w io.Writer, stop chan struct{}, startTime time.Time, counter *lines.Counter) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			reportProgress(w, startTime, counter)
		}
	}
}

func reportProgress(w io.Writer, startTime time.Time, counter *lines.Counter) {
	processed := counter.FilesProcessed.Load()
	found := counter.FilesFound.Load()

	elapsed := time.Since(startTime)

	inQueue := found - processed
	if inQueue < 0 {
		inQueue = 0
	}

	fmt.Fprintf(w, "\r\033[KProcessed: %d | In Queue: %d | Elapsed: %v", processed, inQueue, elapsed)
}
