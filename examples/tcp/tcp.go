package tcp

import (
	"bufio"
	"fmt"
	"io"
	"net"
)

// Serve accepts connections on ln and echoes each line back to the client.
func Serve(ln net.Listener) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadString('\n')
		if len(line) > 0 {
			if _, werr := conn.Write([]byte(line)); werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// Echo dials addr, writes msg, and returns the echoed response.
func Echo(addr, msg string) (string, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	if _, err := io.WriteString(conn, msg); err != nil {
		return "", err
	}
	if tcp, ok := conn.(*net.TCPConn); ok {
		if err := tcp.CloseWrite(); err != nil {
			return "", err
		}
	}

	buf, err := io.ReadAll(conn)
	if err != nil {
		return "", err
	}
	if len(buf) == 0 {
		return "", fmt.Errorf("empty echo from %s", addr)
	}
	return string(buf), nil
}
