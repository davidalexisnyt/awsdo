package main

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

//go:embed help/general.txt
var helpGeneral string

//go:embed help/init.txt
var helpInit string

//go:embed help/login.txt
var helpLogin string

//go:embed help/get-credentials.txt
var helpGetCredentials string

//go:embed help/instances.txt
var helpInstances string

//go:embed help/terminal.txt
var helpTerminal string

//go:embed help/bastion.txt
var helpBastion string

//go:embed help/bastions.txt
var helpBastions string

//go:embed help/help.txt
var helpHelp string

//go:embed help/docs.txt
var helpDocs string

//go:embed help/repl.txt
var helpRepl string

//go:embed help/rm.txt
var helpRm string

//go:embed help/rename.txt
var helpRename string

//go:embed help/ls.txt
var helpLs string

//go:embed help/profiles.txt
var helpProfiles string

//go:embed help/history.txt
var helpHistory string

//go:embed help/shell-init.txt
var helpShellInit string

//go:embed help/unknown.txt
var helpUnknown string

//go:embed docs/index.html
var docsHTML string

//go:embed docs/styles.css
var docsCSS string

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// newDocsServer builds an HTTP server for the embedded documentation on the first free port from
// 8080 up, and returns it with its URL. The caller starts it.
func newDocsServer() (*http.Server, string, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/styles.css" {
			w.Header().Set("Content-Type", "text/css")
			fmt.Fprint(w, docsCSS)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, docsHTML)
	})

	port, err := findAvailableLocalPort(8080)
	if err != nil {
		return nil, "", fmt.Errorf("error finding available local port: %v", err)
	}

	server := &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: mux}

	return server, fmt.Sprintf("http://localhost:%d", port), nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// showDocs serves the documentation in the foreground until the user interrupts it.
func showDocs() error {
	server, url, err := newDocsServer()
	if err != nil {
		return err
	}

	fmt.Printf("\nStarting documentation server on %s...\n", url)
	fmt.Println("Press Ctrl+C to stop the documentation server.")

	sigChan := make(chan os.Signal, 1)
	setupSignalHandler(sigChan)

	serveErrors := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serveErrors <- err
		}
	}()

	go openBrowser(url)

	select {
	case err := <-serveErrors:
		return fmt.Errorf("error starting documentation server: %v", err)
	case <-sigChan:
	}

	fmt.Println("\nShutting down documentation server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		fmt.Printf("Documentation server shutdown error: %v\n", err)
	}

	return nil
}

// backgroundDocsServer is the documentation server started by the REPL, if any.
var backgroundDocsServer struct {
	sync.Mutex
	server  *http.Server
	stopped chan struct{}
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// trackDocsServer records server as the running background server. It returns nil when one is
// already running.
func trackDocsServer(server *http.Server) chan struct{} {
	backgroundDocsServer.Lock()
	defer backgroundDocsServer.Unlock()

	if backgroundDocsServer.server != nil {
		return nil
	}

	backgroundDocsServer.server = server
	backgroundDocsServer.stopped = make(chan struct{})

	return backgroundDocsServer.stopped
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// stopDocsServer shuts down the background documentation server. It reports whether one was running.
func stopDocsServer() bool {
	backgroundDocsServer.Lock()
	server, stopped := backgroundDocsServer.server, backgroundDocsServer.stopped
	backgroundDocsServer.server, backgroundDocsServer.stopped = nil, nil
	backgroundDocsServer.Unlock()

	if server == nil {
		return false
	}

	close(stopped)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		fmt.Printf("Documentation server shutdown error: %v\n", err)
	}

	return true
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// stopDocsServerCommand implements "docs stop" in the REPL.
func stopDocsServerCommand() error {
	if stopDocsServer() {
		fmt.Println("Documentation server stopped.")
	} else {
		fmt.Println("Documentation server is not running.")
	}

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// startDocsServerBackground starts the documentation HTTP server in the background and opens the
// browser, then returns immediately so the REPL can continue. The server is shut down by
// "docs stop" or when ctx is cancelled (i.e. when the REPL exits). If a server is already running,
// a message is printed and no new server is started.
func startDocsServerBackground(ctx context.Context) {
	server, url, err := newDocsServer()
	if err != nil {
		fmt.Println(err)
		return
	}

	stopped := trackDocsServer(server)
	if stopped == nil {
		fmt.Println("Documentation server is already running.")
		return
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Error starting documentation server: %v\n", err)
			stopDocsServer()
		}
	}()

	go openBrowser(url)

	go func() {
		select {
		case <-ctx.Done():
			stopDocsServer()
		case <-stopped:
		}
	}()

	fmt.Printf("Documentation server started at %s. Run 'docs stop' or exit the REPL to stop it.\n", url)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func openBrowser(url string) {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default: // linux and others
		cmd = exec.Command("xdg-open", url)
	}

	cmd.Run()
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func showHelp(command string) {
	fmt.Println()

	if command == "" {
		// General help - list all commands
		fmt.Print(helpGeneral)
		return
	}

	// Command-specific help
	switch command {
	case "init":
		fmt.Print(helpInit)
	case "login":
		fmt.Print(helpLogin)
	case "get-credentials", "credentials":
		fmt.Print(helpGetCredentials)
	case "instances":
		fmt.Print(helpInstances)
	case "instances find":
		fmt.Print(helpInstances)
	case "terminal":
		fmt.Print(helpTerminal)
	case "bastion":
		fmt.Print(helpBastion)
	case "bastions":
		fmt.Print(helpBastions)
	case "bastions list":
		fmt.Print(helpBastions)
	case "bastions add":
		fmt.Print(helpBastions)
	case "docs":
		fmt.Print(helpDocs)
	case "repl":
		fmt.Print(helpRepl)
	case "help":
		fmt.Print(helpHelp)
	case "rm", "remove":
		fmt.Print(helpRm)
	case "rename", "mv":
		fmt.Print(helpRename)
	case "ls", "list", "ls profiles", "list profiles":
		fmt.Print(helpLs)
	case "profiles", "profiles add", "profiles list", "profiles remove", "profiles rm":
		fmt.Print(helpProfiles)
	case "history":
		fmt.Print(helpHistory)
	case "shell-init":
		fmt.Print(helpShellInit)
	default:
		fmt.Printf(helpUnknown, command)
	}
}
