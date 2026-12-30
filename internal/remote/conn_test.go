package remote

import (
	"testing"

	"github.com/nginxui/plugin-git-backup/internal/settings"
)

func TestProxyOptions(t *testing.T) {
	conn := NewConn(settings.Settings{HTTPProxy: "http://proxy.example.com:8080"})
	options := conn.proxyOptions()
	if options.URL != "http://proxy.example.com:8080" {
		t.Fatalf("proxy URL = %q", options.URL)
	}

	conn = NewConn(settings.Settings{})
	options = conn.proxyOptions()
	if options.URL != "" || options.Username != "" || options.Password != "" {
		t.Fatalf("empty proxy options = %+v", options)
	}
}
