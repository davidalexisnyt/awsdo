package main

import (
	"net"
	"net/http"
	"testing"
	"time"
)

func TestStopDocsServerWhenNotRunning(t *testing.T) {
	if stopDocsServer() {
		t.Error("stopDocsServer reported a server that was never started")
	}
}

func TestStopDocsServerShutsDownRunningServer(t *testing.T) {
	server, url, err := newDocsServer()
	if err != nil {
		t.Fatal(err)
	}

	stopped := trackDocsServer(server)
	if stopped == nil {
		t.Fatal("trackDocsServer refused the first server")
	}

	go server.ListenAndServe()

	address := server.Addr
	waitForListener(t, address, true)

	if again := trackDocsServer(&http.Server{}); again != nil {
		t.Error("trackDocsServer accepted a second server while one was running")
	}

	if response, err := http.Get(url); err != nil {
		t.Fatalf("docs server not serving at %s: %v", url, err)
	} else {
		response.Body.Close()
	}

	if !stopDocsServer() {
		t.Fatal("stopDocsServer did not report the running server")
	}

	select {
	case <-stopped:
	default:
		t.Error("stopped channel was not closed")
	}

	waitForListener(t, address, false)

	if stopDocsServer() {
		t.Error("a second stop should find nothing running")
	}
}

func waitForListener(t *testing.T, address string, wantListening bool) {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", "localhost"+address, 200*time.Millisecond)
		if err == nil {
			connection.Close()
		}

		if (err == nil) == wantListening {
			return
		}

		time.Sleep(20 * time.Millisecond)
	}

	t.Fatalf("listener on %s: want listening=%v", address, wantListening)
}
