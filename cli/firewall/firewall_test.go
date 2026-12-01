package firewall

import "testing"

func TestAllowCommandFormats(t *testing.T) {
	if got := AllowCommand(FrontendUFW, 7654); got != "sudo ufw allow 7654/tcp" {
		t.Fatalf("ufw: %q", got)
	}
	want := "sudo firewall-cmd --add-port=9000/tcp --permanent && sudo firewall-cmd --reload"
	if got := AllowCommand(FrontendFirewalld, 9000); got != want {
		t.Fatalf("firewalld: %q", got)
	}
	if got := AllowCommand(FrontendUFW, 0); got != "" {
		t.Fatalf("invalid port should be empty, got %q", got)
	}
}
