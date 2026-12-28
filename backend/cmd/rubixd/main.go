// Command rubixd is the Rubix backend. Electron starts it, waits for the
// RUBIX_READY line on stdout, then talks to it over loopback HTTP.
//
// Environment:
//
//	RUBIX_TOKEN   required, at least 16 chars; Electron generates it per launch
//	RUBIX_ORIGINS optional, comma-separated extra allowed origins (dev server)
package main

import (
	"crypto/rand"
	"encoding/hex"

	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/assistant"
	"github.com/c-demone/rubix/backend/icons"
	"github.com/c-demone/rubix/backend/mcp"
	"github.com/c-demone/rubix/backend/terminal"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/auth"
	awsauth "github.com/c-demone/rubix/backend/auth/aws"
	azauth "github.com/c-demone/rubix/backend/auth/azure"
	demoauth "github.com/c-demone/rubix/backend/auth/demo"
	gcpauth "github.com/c-demone/rubix/backend/auth/gcp"
	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/chats"
	_ "github.com/c-demone/rubix/backend/compiler/azure" // registers the Azure compiler
	"github.com/c-demone/rubix/backend/deploy"
	"github.com/c-demone/rubix/backend/deploy/faketf"
	"github.com/c-demone/rubix/backend/directory"
	"github.com/c-demone/rubix/backend/engine"
	"github.com/c-demone/rubix/backend/options"
	"github.com/c-demone/rubix/backend/pricing"
	"github.com/c-demone/rubix/backend/rules"
	"github.com/c-demone/rubix/backend/spend"
	"github.com/c-demone/rubix/backend/state"
)

// version is set at build time: go build -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == faketf.Flag {
		wd, _ := os.Getwd()
		os.Exit(faketf.Main(os.Args[2:], wd, os.Stdout))
	}
	if len(os.Args) > 1 && os.Args[1] == "rules" {
		os.Exit(rulesCmd(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		os.Exit(mcpCmd(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "state" {
		os.Exit(stateCmd(os.Args[2:], os.Stdout, os.Stderr))
	}
	port := flag.Int("port", 9147, "port to listen on (0 picks a free one)")
	data := flag.String("data-dir", defaultDir(), "where connections and working files live")
	demoMode := flag.Bool("demo", os.Getenv("RUBIX_DEMO") == "1", "simulate deployments: no cloud account or terraform needed")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	// Demo mode's made-up connection and runs never mix with the real ones.
	if *demoMode && *data == defaultDir() {
		*data = filepath.Join(*data, "demo")
	}
	if *showVersion {
		fmt.Println("rubixd", version)
		return
	}
	logger := log.New(os.Stderr, "[rubix] ", log.LstdFlags)

	token := os.Getenv("RUBIX_TOKEN")
	if len(token) < 16 {
		logger.Fatal("RUBIX_TOKEN must be set to at least 16 characters")
	}
	secrets, err := keystore.New()
	if err != nil {
		if !*demoMode {
			logger.Fatalf("keychain: %v", err)
		}
		logger.Printf("no OS keychain (%v); demo mode needs none", err)
		secrets = &keystore.Memory{}
	}
	methods := append(append(azauth.Methods(), awsauth.Methods()...), gcpauth.Methods()...)
	if *demoMode {
		methods = append(methods, demoauth.Method{})
	}
	mgr, err := auth.NewManager(filepath.Join(*data, "connections"), secrets, nil, methods...)
	if err != nil {
		logger.Fatal(err)
	}
	svc := &deploy.Service{Auth: mgr, WorkRoot: filepath.Join(*data, "work"),
		BackupRoot: filepath.Join(*data, "state-backups"), LogPath: filepath.Join(*data, "deploy-log.jsonl"),
		VersionRoot: filepath.Join(*data, "deployed"), HistoryDir: filepath.Join(*data, "history")}
	// Settings › Engine: OpenTofu (default) or Terraform, checked at start and
	// before every run. Demo mode runs neither.
	eng, err := engine.Open(filepath.Join(*data, "engine.json"))
	if err != nil {
		logger.Fatal(err)
	}
	svc.Engine = eng
	// State is encrypted at rest, its key in the OS keychain (demo mode
	// keeps nothing real). Backups taken before encryption are encrypted
	// now.
	if !*demoMode {
		svc.State = &state.Local{Dir: filepath.Join(*data, "state"), Keys: &state.Keychain{Secrets: secrets}}
		if n, err := svc.State.EncryptBackups(svc.BackupRoot); err != nil {
			logger.Printf("state backups: %v", err)
		} else if n > 0 {
			logger.Printf("encrypted %d state backup(s) kept in plain text", n)
		}
	}
	if !*demoMode {
		if st := eng.Check(context.Background()); st.OK {
			logger.Printf("engine: %s (%s)", st.Version, st.Bin)
		} else {
			logger.Printf("engine: %s", st.Message)
		}
	}
	if *demoMode {
		exe, err := os.Executable()
		if err != nil {
			logger.Fatal(err)
		}
		svc.TF = deploy.Terraform{Bin: exe, Prefix: []string{faketf.Flag}}
		if _, err := demoauth.EnsureConnection(mgr); err != nil {
			logger.Fatal(err)
		}
		logger.Print("DEMO MODE: deployments are simulated, nothing is created")
	}

	var origins []string
	for _, o := range strings.Split(os.Getenv("RUBIX_ORIGINS"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}
	// Cost estimates read Azure's public price list and cache it for a week.
	// RUBIX_NO_PRICE_LOOKUP=1 keeps rubixd off the network for prices (the
	// cache is still used), for machines that mustn't call out.
	cacheDir := filepath.Join(os.TempDir(), "rubix-cache")
	if d, err := os.UserCacheDir(); err == nil {
		cacheDir = filepath.Join(d, "Rubix")
	}
	prices := pricing.NewClient(filepath.Join(cacheDir, "prices"))
	prices.Disabled = os.Getenv("RUBIX_NO_PRICE_LOOKUP") == "1"
	// RUBIX_PRICE_URL points at a mirror or proxy of the price list (and at a
	// fake one in end-to-end tests).
	if u := os.Getenv("RUBIX_PRICE_URL"); u != "" {
		prices.BaseURL = u
	}

	// Pick lists and preflight ask Azure Resource Manager with the chosen
	// connection (read-only), cached for a day.
	opts := &options.Service{Auth: mgr, ARM: options.DefaultARM(), Prices: prices, CacheDir: filepath.Join(cacheDir, "options")}
	// RUBIX_ARM_URL points at another Azure cloud's Resource Manager (or a fake
	// one in end-to-end tests). Demo mode has no ARM unless it's set.
	if u := os.Getenv("RUBIX_ARM_URL"); u != "" {
		opts.ARM.BaseURL = strings.TrimRight(u, "/")
	} else if *demoMode {
		opts.ARM = nil
	}
	opts.Demo = *demoMode
	svc.Preflight = opts

	// Actual costs come from Azure Cost Management with the same sign-in
	// (read-only, asked at most once an hour).
	spent := &spend.Service{Auth: mgr, Demo: *demoMode}
	if opts.ARM != nil {
		spent.BaseURL = opts.ARM.BaseURL
	}

	// The Entra principal picker searches Microsoft Graph with the chosen
	// connection (read-only, nothing kept on disk). RUBIX_GRAPH_URL points at
	// another cloud's Graph or a fake one; demo mode searches a made-up
	// directory for the demo connection.
	dir := &directory.Service{Auth: mgr, Graph: directory.DefaultGraph()}
	if u := os.Getenv("RUBIX_GRAPH_URL"); u != "" {
		dir.Graph.BaseURL = strings.TrimRight(u, "/")
	}
	if *demoMode {
		dir.Demo = directory.DemoDirectory()
	}

	agentToken := randomToken()
	terms := terminal.NewManager()
	defer terms.CloseAll()
	h, err := api.New(api.Config{Token: token, Version: version, Origins: origins, Auth: mgr, Deploy: svc, Logger: logger,
		Prices: prices, Spend: spent, Options: opts, Directory: dir, Icons: &icons.Store{Dir: filepath.Join(*data, "icons", "azure")},
		Terminal: terms, TerminalHosts: filepath.Join(*data, "terminal-host-keys.json"), Engine: eng,
		Packs:  &rules.Packs{Dir: filepath.Join(*data, "packs"), Institution: institutionPacks()},
		Agents: &agent.Hub{}, AgentToken: agentToken, Secrets: secrets, Chats: &chats.Store{Dir: filepath.Join(*data, "chats")}, AssistantProvider: demoAssistant(*demoMode)})
	if err != nil {
		logger.Fatal(err)
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		logger.Fatal(err)
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(err)
		}
	}()
	// Electron parses exactly this line. Do not change it without updating main.ts.
	fmt.Printf("RUBIX_READY:%d\n", ln.Addr().(*net.TCPAddr).Port)
	// `rubixd mcp` finds the app through this file (this user only).
	if err := mcp.WriteDiscovery(*data, ln.Addr().(*net.TCPAddr).Port, agentToken); err != nil {
		logger.Printf("agents: %v", err)
	}
	defer mcp.RemoveDiscovery(*data, agentToken)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func defaultDir() string {
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "Rubix")
	}
	return filepath.Join(os.TempDir(), "rubix")
}

// institutionPacks is the folder an administrator puts rule packs in for
// everyone on the machine: RUBIX_PACKS_DIR, else the platform's machine-wide
// folder. Packs there are always on.
func institutionPacks() string {
	if d := os.Getenv("RUBIX_PACKS_DIR"); d != "" {
		return d
	}
	switch runtime.GOOS {
	case "darwin":
		return "/Library/Application Support/Rubix/packs"
	case "windows":
		if pd := os.Getenv("ProgramData"); pd != "" {
			return filepath.Join(pd, "Rubix", "packs")
		}
		return ""
	default:
		return "/etc/rubix/packs"
	}
}

func randomToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// demoAssistant answers chats in demo mode without a model or key.
func demoAssistant(demo bool) assistant.Provider {
	if demo {
		return assistant.Demo{}
	}
	return nil
}
