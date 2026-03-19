package format

import "io"

// OutputMode controls the output format.
type OutputMode int

const (
	ModeLinux  OutputMode = iota // Default: mimics Linux ip output
	ModeNative                   // --native: macOS-specific fields
	ModeJSON                     // -j: full structured JSON
)

// Options configures output formatting.
type Options struct {
	Mode    OutputMode
	Pretty  bool      // -p: indent JSON
	Brief   bool      // -br: compact output
	Oneline bool      // -o: one line per record
	Stats   bool      // -s: include statistics
	Details bool      // -d: include details
	Color   bool      // -c: ANSI colors
	Numeric bool      // -n: don't resolve service names (ss)
	Resolve bool      // -r: resolve IPs to hostnames (ip)
	Writer  io.Writer // output destination (default os.Stdout)
}

// writer returns the configured writer or a nop if nil.
func (o *Options) writer() io.Writer {
	if o.Writer != nil {
		return o.Writer
	}
	return io.Discard
}
