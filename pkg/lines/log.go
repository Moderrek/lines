package lines

import (
	"fmt"
	"os"
)

// TODO: use writer from config.

// logVerbosef logs a formatted message if verbose mode is enabled in config.
func (c *Counter) logVerbosef(format string, v ...any) {
	if !c.Config.Verbose {
		return
	}
	fmt.Fprintf(os.Stderr, "info: "+format+"\n", v...)
}
