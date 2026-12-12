package terminal

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// Demo is a pretend shell for demo mode: a prompt that answers a few
// commands, so the terminal panel can be tried without Azure.
type Demo struct {
	t      Target
	out    *io.PipeReader
	w      *io.PipeWriter
	mu     sync.Mutex
	line   []byte
	closed bool
}

// NewDemo starts a demo session for t.
func NewDemo(t Target) *Demo {
	r, w := io.Pipe()
	d := &Demo{t: t, out: r, w: w}
	go func() {
		time.Sleep(200 * time.Millisecond)
		d.say("Demo mode: a simulated shell on %s through %s (nothing is really connected).\r\n"+
			"Try: hostname, whoami, uptime, df -h, exit\r\n\r\n", t.VMName, t.BastionName)
		d.prompt()
	}()
	return d
}

func (d *Demo) say(f string, a ...any) { _, _ = fmt.Fprintf(d.w, f, a...) }
func (d *Demo) prompt()                { d.say("\x1b[32m%s@%s\x1b[0m:~$ ", d.t.AdminUsername, d.t.VMName) }

func (d *Demo) Read(p []byte) (int, error) { return d.out.Read(p) }

// Write takes keystrokes: echoes them and runs a line on Enter.
func (d *Demo) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return 0, io.ErrClosedPipe
	}
	for _, c := range p {
		switch c {
		case '\r', '\n':
			d.say("\r\n")
			if d.run(strings.TrimSpace(string(d.line))) {
				return len(p), nil
			}
			d.line = d.line[:0]
			d.prompt()
		case 0x7f, 0x08:
			if len(d.line) > 0 {
				d.line = d.line[:len(d.line)-1]
				d.say("\b \b")
			}
		case 0x03:
			d.line = d.line[:0]
			d.say("^C\r\n")
			d.prompt()
		default:
			if c >= 0x20 {
				d.line = append(d.line, c)
				_, _ = d.w.Write([]byte{c})
			}
		}
	}
	return len(p), nil
}

// run answers one command; true when the shell exits.
func (d *Demo) run(cmd string) bool {
	switch cmd {
	case "":
	case "hostname":
		d.say("%s\r\n", d.t.VMName)
	case "whoami":
		d.say("%s\r\n", d.t.AdminUsername)
	case "uptime":
		d.say(" %s up 2 days,  3:14,  1 user,  load average: 0.08, 0.03, 0.01\r\n", time.Now().Format("15:04:05"))
	case "df -h":
		d.say("Filesystem      Size  Used Avail Use%% Mounted on\r\n/dev/root        29G  2.1G   27G   8%% /\r\n")
	case "exit", "logout":
		d.say("logout\r\n")
		d.closed = true
		_ = d.w.Close()
		return true
	default:
		d.say("%s: command not found (demo mode)\r\n", strings.Fields(cmd)[0])
	}
	return false
}

func (d *Demo) Resize(int, int) error { return nil }
func (d *Demo) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	return d.w.Close()
}
