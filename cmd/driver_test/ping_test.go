package drivertest

import (
	"testing"
)

func TestPing(t *testing.T) {
	if err := DB.Ping(); err != nil {
		t.Fatalf("Ping Failed: %v", err)
	}
}

func TestPingContext(t *testing.T) {
	if err := DB.PingContext(t.Context()); err != nil {
		t.Fatalf("PingContext Failed: %v", err)
	}
}

func TestPingConn(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	if err := conn.PingContext(t.Context()); err != nil {
		t.Fatalf("PingContext Failed: %v", err)
	}
}
