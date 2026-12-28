package notify

import (
	"context"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// mergeWindow is how long a repeated identical notification replaces the
// previous card instead of stacking a new one.
const mergeWindow = 3 * time.Second

// Notifier sends transient notifications through notify-send. Transient
// cards are not kept in the notification history. A Notifier is safe for
// concurrent use; the zero value is not usable, call New.
type Notifier struct {
	run func(ctx context.Context, args []string) (string, error)
	now func() time.Time

	mu     sync.Mutex
	lastID string
	body   string
	at     time.Time
}

// New returns a Notifier backed by notify-send, or nil when notifications are
// unavailable (non-Linux, or notify-send not installed). A nil Notifier's
// Send is a no-op.
func New() *Notifier {
	if runtime.GOOS != "linux" {
		return nil
	}
	bin, err := exec.LookPath("notify-send")
	if err != nil {
		return nil
	}
	return &Notifier{
		run: func(ctx context.Context, args []string) (string, error) {
			out, err := exec.CommandContext(ctx, bin, args...).Output()
			return string(out), err
		},
		now: time.Now,
	}
}

// Send shows body under the Airvoice title. An identical body sent within
// mergeWindow replaces the previous card.
func (n *Notifier) Send(body string) {
	if n == nil || strings.TrimSpace(body) == "" {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()

	now := n.now()
	args := []string{
		"--app-name=Airvoice",
		"--icon=airvoice",
		"--hint=boolean:transient:true",
		"--print-id",
	}
	if n.lastID != "" && n.body == body && now.Sub(n.at) < mergeWindow {
		args = append(args, "--replace-id="+n.lastID)
	}
	args = append(args, "Airvoice", body)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := n.run(ctx, args)
	if err != nil {
		return
	}
	if _, convErr := strconv.Atoi(strings.TrimSpace(out)); convErr == nil {
		n.lastID = strings.TrimSpace(out)
	}
	n.body = body
	n.at = now
}
