package lines

// TODO: consider storing ignored directories and extensions as slices instead of maps.
// We can convert them to maps during initialization.
// This would make the configuration more user-friendly while still allowing for efficient lookups during analysis.

// Config holds settings for the line counting process.
type Config struct {
	// IncludeHidden analyzes hidden files and directories (starting with '.').
	IncludeHidden bool
	// IgnoredDirs are directories to skip during analysis. Defaults to ["node_modules", "vendor", ".git", "target"].
	IgnoredDirs map[string]struct{}
	// IgnoredExtensions are file extensions to skip. Defaults to common binary and media formats.
	IgnoredExtensions map[string]struct{}
	// ReaderInitialBufferSize is the initial buffer size for the scanner.
	ReaderInitialBufferSize int
	// NumWorkers is the number of workers to use for file analysis.
	NumWorkers int
	// Verbose enables logging while file analysis.
	Verbose bool
}
