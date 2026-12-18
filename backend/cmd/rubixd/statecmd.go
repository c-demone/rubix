package main

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/state"
)

const stateUsage = `usage:
  rubixd state list [--data-dir DIR]
      the state Rubix keeps (one per diagram and connection)
  rubixd state pull KEY [--decrypt] [--data-dir DIR]
      write a state to stdout: encrypted as stored, or with --decrypt as the
      engine's plain JSON (holds secrets: keep it safe, delete it after use)
`

// stateCmd is break-glass access to encrypted state without the app. It
// needs the same keychain key the app uses, so it works only as the user who
// deployed, on the same computer.
func stateCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, stateUsage)
		return 2
	}
	fs := flag.NewFlagSet("state", flag.ContinueOnError)
	fs.SetOutput(stderr)
	data := fs.String("data-dir", defaultDir(), "Rubix's data folder")
	decrypt := fs.Bool("decrypt", false, "decrypt to the engine's JSON")
	sub := args[0]
	var key string
	rest := args[1:]
	if sub == "pull" && len(rest) > 0 && rest[0] != "" && rest[0][0] != '-' {
		key, rest = rest[0], rest[1:]
	}
	if err := fs.Parse(rest); err != nil {
		return 2
	}
	if key == "" && fs.NArg() > 0 {
		key = fs.Arg(0)
	}
	secrets, err := keystore.New()
	if err != nil {
		fmt.Fprintln(stderr, "keychain:", err)
		return 1
	}
	l := &state.Local{Dir: filepath.Join(*data, "state"), Keys: &state.Keychain{Secrets: secrets}}
	switch sub {
	case "list":
		keys, err := l.List()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		for _, k := range keys {
			raw, _ := l.Raw(k)
			if e, err := state.Parse(raw); err == nil {
				fmt.Fprintf(stdout, "%s\tserial %d\t%s\t%s\n", k, e.Serial, e.WrittenAt.Format("2006-01-02 15:04Z"), e.WrittenBy)
			} else {
				fmt.Fprintf(stdout, "%s\t(unreadable)\n", k)
			}
		}
		return 0
	case "pull":
		if key == "" {
			fmt.Fprint(stderr, stateUsage)
			return 2
		}
		var out []byte
		if *decrypt {
			out, err = l.Get(key)
		} else {
			out, err = l.Raw(key)
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if out == nil {
			fmt.Fprintf(stderr, "no state for %s (rubixd state list shows what there is)\n", key)
			return 1
		}
		_, _ = stdout.Write(out)
		return 0
	default:
		fmt.Fprint(stderr, stateUsage)
		return 2
	}
}
