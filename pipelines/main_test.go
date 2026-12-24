package main

import "testing"

// printf '%s' '1.0.0|abc|1|4' | openssl dgst -sha256 -hmac test-key
const testSignature = "8c8d3795e0e1ac7f42f12fb327e63a30e286ca89b761169dcbe04091fbd5e663"

func info() buildInfo {
	return buildInfo{Version: "1.0.0", Commit: "abc", Run: "1", Tests: "4", Signature: testSignature}
}

func TestSigned(t *testing.T) {
	if !signed(info(), "test-key") {
		t.Fatal("a build signed with the key must verify")
	}
}

func TestWrongKey(t *testing.T) {
	if signed(info(), "other-key") {
		t.Fatal("another key must not verify")
	}
}

func TestTampered(t *testing.T) {
	b := info()
	b.Commit = "def"
	if signed(b, "test-key") {
		t.Fatal("a changed commit must not verify")
	}
}

func TestNoKey(t *testing.T) {
	if signed(info(), "") {
		t.Fatal("an empty key must not verify")
	}
}
