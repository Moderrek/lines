package main

import (
	"flag"
	"io"
	"strings"
)

type cliOptions struct {
	dirs    multiStringFlag
	version bool
	help    bool
	hidden  bool
	top     uint
	noColor bool
	color   bool
	json    bool
	jobs    uint
	verbose bool
}

type multiStringFlag []string

func (m *multiStringFlag) String() string {
	return strings.Join(*m, ",")
}

func (m *multiStringFlag) Set(value string) error {
	*m = append(*m, value)
	return nil
}

func parseFlags(stderr io.Writer, args []string) (*cliOptions, *flag.FlagSet, error) {
	opts := &cliOptions{}
	fs := flag.NewFlagSet(ProgramName, flag.ContinueOnError)
	fs.SetOutput(stderr)

	fs.Var(&opts.dirs, "dir", "The directories or files to analyze. Can be repeated.")
	fs.BoolVar(&opts.version, "version", false, "Print the version and exit")
	fs.BoolVar(&opts.version, "v", false, "Print the version and exit")
	fs.BoolVar(&opts.help, "help", false, "Print the help message and exit")
	fs.BoolVar(&opts.hidden, "hidden", false, "Allows to analyze hidden files")
	fs.UintVar(&opts.top, "top", 0, "Print the top N extensions")
	fs.UintVar(&opts.jobs, "jobs", 0, "Specifies the number of jobs")
	fs.BoolVar(&opts.noColor, "no-color", false, "Disable color output")
	fs.BoolVar(&opts.color, "color", false, "Force color output (e.g. when piping)")
	fs.BoolVar(&opts.json, "json", false, "Output results in JSON format")
	fs.BoolVar(&opts.verbose, "verbose", false, "Verbose output")

	err := fs.Parse(args[1:])
	if err != nil {
		return nil, nil, err
	}

	return opts, fs, nil
}
