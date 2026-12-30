package main

import (
	"fmt"
	"net"
	"testing"
	"time"
)

func TestTCPKnock(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	go tcpKnock(port)
	time.Sleep(100 * time.Millisecond)
	// TCP connect succeeds
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
	if err != nil {
		t.Fatalf("TCP 应当可连: %v", err)
	}
	c.Close()
	// a second connect also works (listener keeps accepting)
	c2, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
	if err != nil {
		t.Fatalf("第二次 TCP 连接应当可连: %v", err)
	}
	c2.Close()
}

func TestUDPPorts(t *testing.T) {
	st := &State{Hy2: &Hy2{Port: 5001}, TUIC: &TUIC{Port: 5002}}
	got := st.udpPorts()
	if len(got) != 2 || got[0] != 5001 || got[1] != 5002 {
		t.Fatalf("udpPorts = %v", got)
	}
}
