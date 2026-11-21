package main

import "testing"

func TestListenAddr(t *testing.T) {
	tests := []struct {
		name     string
		flagAddr string
		port     string
		want     string
	}{
		{"no PORT uses the flag", "127.0.0.1:9000", "", "127.0.0.1:9000"},
		{"PORT wins over the flag", "127.0.0.1:9000", "8081", ":8081"},
		{"PORT wins over the default", ":8080", "3000", ":3000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := listenAddr(tt.flagAddr, tt.port); got != tt.want {
				t.Errorf("listenAddr(%q, %q) = %q, want %q", tt.flagAddr, tt.port, got, tt.want)
			}
		})
	}
}
