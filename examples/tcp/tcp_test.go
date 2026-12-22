package tcp

import (
	"net"
	"testing"
	"time"
)

func TestEcho(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	errCh := make(chan error, 1)
	go func() {
		errCh <- Serve(ln)
	}()

	got, err := Echo(ln.Addr().String(), "yes we are\n")
	if err != nil {
		t.Fatal(err)
	}
	if got != "yes we are\n" {
		t.Fatalf("Echo = %q, want %q", got, "yes we are\n")
	}

	ln.Close()
	select {
	case <-errCh:
	case <-time.After(2 * time.Second):
		t.Fatal("Serve did not return after listener close")
	}
}

func TestEchoDialError(t *testing.T) {
	if _, err := Echo("127.0.0.1:1", "hi\n"); err == nil {
		t.Fatal("Echo to a closed port succeeded")
	}
}
