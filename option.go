package pget

import (
	"bytes"
	"fmt"

	"github.com/Code-Hex/updater"
	"github.com/jessevdk/go-flags"
	"github.com/pkg/errors"
)

// Options struct for parse command line arguments
type Options struct {
	Help          bool   `short:"h" long:"help"`
	NumConnection int    `short:"p" long:"procs" default:"1"`
	Output        string `short:"o" long:"output"`
	Timeout       int    `short:"t" long:"timeout" default:"10"`
	UserAgent     string `short:"u" long:"user-agent"`
	Referer       string `long:"referer"`
	Update        bool   `long:"check-update"`
	Trace         bool   `long:"trace"`
	Recursive     bool   `short:"r" long:"recursive"`
	Level         int    `short:"l" long:"level" default:"5"`
}

func (opts *Options) parse(argv []string, version string) ([]string, error) {
	p := flags.NewParser(opts, flags.PrintErrors)
	args, err := p.ParseArgs(argv)

	if err != nil {
		stdout.Write(opts.usage(version))
		return nil, errors.Wrap(err, "invalid command line options")
	}

	return args, nil
}

func (opts Options) usage(version string) []byte {
	buf := bytes.Buffer{}

	msg := "Pget %s, The fastest file download client\n"
	fmt.Fprintf(&buf, msg+
		`Usage: pget [options] URL
  Options:
  -h,  --help                   print usage and exit
  -p,  --procs <num>            the number of connections for a single URL (default 1)
  -o,  --output <filename>      output file to <filename>
  -t,  --timeout <seconds>      timeout of checking request in seconds (default 10s)
  -u,  --user-agent <agent>     identify as <agent>
  --referer <referer>           identify as <referer>
  -r,  --recursive               recursive download
  -l,  --level <num>             maximum recursion depth (default 5)
  --check-update                check if there is update available
  --trace                       display detail error messages
`, version)
	return buf.Bytes()
}

func (opts Options) isupdate(version string) ([]byte, error) {
	buf := bytes.Buffer{}
	result, err := updater.CheckWithTag("Code-Hex", "pget", version)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(&buf, "%s\n", result)

	return buf.Bytes(), nil
}
