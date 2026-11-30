package main

import "testing"

func TestParseAddrPortValid(t *testing.T) {
	addrPort, err := parseAddrPort("127.0.0.1:9000")
	if err != nil {
		t.Fatalf("parseAddrPort returned unexpected error: %v", err)
	}

	if got := addrPort.String(); got != "127.0.0.1:9000" {
		t.Fatalf("parseAddrPort returned %q, want %q", got, "127.0.0.1:9000")
	}
}

func TestParseAddrPortInvalid(t *testing.T) {
	if _, err := parseAddrPort("not-an-address"); err == nil {
		t.Fatal("parseAddrPort succeeded for invalid input, want error")
	}
}
