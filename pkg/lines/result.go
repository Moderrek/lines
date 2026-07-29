package lines

// TODO: add processed files count.
// TODO: add total lines count.

// Result represents the results of the line counting process.
type Result struct {
	// LinesByExtension maps file extensions to their total line counts.
	LinesByExtension map[string]int
}

// MergeResults merges multiple results into single new result.
func MergeResults(results ...Result) Result {
	merged := Result{
		LinesByExtension: make(map[string]int),
	}
	for _, result := range results {
		for ext, count := range result.LinesByExtension {
			merged.LinesByExtension[ext] += count
		}
	}
	return merged
}
