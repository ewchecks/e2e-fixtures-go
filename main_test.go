package main

import "testing"

func TestRoundTrip(t *testing.T) {
	got, err := RoundTrip([]byte("hello"))
	if err != nil || string(got) != "hello" {
		t.Fatalf("RoundTrip = %q, %v", got, err)
	}
}

func TestServer(t *testing.T) {
	if _, err := Server("127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
}

func TestSSHClientConfig(t *testing.T) {
	if SSHClientConfig("e2e").User != "e2e" {
		t.Fatal("user not set")
	}
}
