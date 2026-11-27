// Package cli wires flags, help and the rename pipeline.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/TechieQuokka/rename/internal/group"
	"github.com/TechieQuokka/rename/internal/pattern"
	"github.com/TechieQuokka/rename/internal/plan"
	"github.com/TechieQuokka/rename/internal/source"
)

// Exit codes.
const (
	ExitOK    = 0
	ExitError = 1
	ExitUsage = 2
)

type options struct {
	path       string
	pattern    string
	patternSet bool
	typ        string
	all        bool
	apply      bool
}

// stringFlag records whether it was set, so that an explicit empty value
// can be rejected.
type stringFlag struct {
	val *string
	set *bool
}

func (f stringFlag) String() string {
	if f.val == nil {
		return ""
	}
	return *f.val
}

func (f stringFlag) Set(s string) error {
	*f.val = s
	*f.set = true
	return nil
}

// Run executes the command and returns the exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if topic, ok := helpRequest(args); ok {
		if text, found := helpTopics[topic]; found {
			fmt.Fprint(stdout, text)
		} else {
			fmt.Fprint(stdout, helpOverview)
		}
		return ExitOK
	}

	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "rename: %v\nRun 'rename --help' for usage.\n", err)
		return ExitUsage
	}
	if err := run(opts, stdout); err != nil {
		fmt.Fprintf(stderr, "rename: %v\n", err)
		return ExitError
	}
	return ExitOK
}

// helpRequest reports whether -h/--help is present, and its topic if the
// next argument is a known topic.
func helpRequest(args []string) (topic string, ok bool) {
	for i, a := range args {
		if a == "--" {
			return "", false
		}
		if a == "-h" || a == "-help" || a == "--help" {
			if i+1 < len(args) {
				if _, known := helpTopics[args[i+1]]; known {
					return args[i+1], true
				}
			}
			return "", true
		}
	}
	return "", false
}

// parseArgs parses flags placed before or after the path.
func parseArgs(args []string) (*options, error) {
	o := &options{}
	fs := flag.NewFlagSet("rename", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	pf := stringFlag{&o.pattern, &o.patternSet}
	fs.Var(pf, "p", "")
	fs.Var(pf, "pattern", "")
	fs.StringVar(&o.typ, "t", "", "")
	fs.StringVar(&o.typ, "type", "", "")
	fs.BoolVar(&o.all, "all", false, "")
	fs.BoolVar(&o.apply, "apply", false, "")

	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		consumed := len(args) - len(rest)
		if consumed > 0 && args[consumed-1] == "--" {
			positional = append(positional, rest...)
			break
		}
		if len(rest) == 0 {
			break
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}

	switch len(positional) {
	case 0:
		return nil, errors.New("missing <path>")
	case 1:
		o.path = positional[0]
	default:
		return nil, fmt.Errorf("expected one <path>, got %d", len(positional))
	}
	if o.patternSet && o.pattern == "" {
		return nil, errors.New("empty pattern")
	}
	return o, nil
}

func run(o *options, stdout io.Writer) error {
	var pat *pattern.Pattern
	if o.patternSet {
		p, err := pattern.Parse(o.pattern)
		if err != nil {
			return fmt.Errorf("pattern: %w", err)
		}
		pat = p
	}
	var forced group.Type
	if o.typ != "" {
		t, err := group.Parse(o.typ)
		if err != nil {
			return err
		}
		forced = t
	}

	src, err := source.Open(o.path)
	if err != nil {
		return err
	}
	listing, err := src.List()
	if err != nil {
		return err
	}
	pl, err := plan.Build(src.Label(), listing, pat, forced)
	if err != nil {
		return err
	}

	pl.Write(stdout, o.all)
	if o.apply && len(pl.Renames) > 0 {
		if err := src.Apply(pl.Renames); err != nil {
			return err
		}
	}
	fmt.Fprintln(stdout, pl.Summary(o.apply))
	return nil
}
