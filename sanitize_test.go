package main

import "testing"

func TestSanitize(t *testing.T) {
	cases := map[string]string{
		"  Umowa   najmu ":      "Umowa najmu",
		"../../etc/passwd":      "etcpasswd",
		"Faktura 12/2026: żółw": "Faktura 122026 żółw",
		"...":                   "",
	}
	for in, want := range cases {
		if got := sanitize(in); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", in, got, want)
		}
	}
}
