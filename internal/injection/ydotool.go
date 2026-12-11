package injection

import (
	"context"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"
	"unicode/utf8"
)

type ydotoolBackend struct {
	keyDelay time.Duration
	keyHold  time.Duration
}

func NewYdotoolBackend(keyDelay, keyHold time.Duration) Backend {
	return &ydotoolBackend{keyDelay: keyDelay, keyHold: keyHold}
}

func (y *ydotoolBackend) Name() string {
	return "ydotool"
}

func (y *ydotoolBackend) Available() error {
	if _, err := exec.LookPath("ydotool"); err != nil {
		return fmt.Errorf("ydotool not found: %w (install ydotool package)", err)
	}

	// Only check socket if ydotoold exists
	if _, err := exec.LookPath("ydotoold"); err == nil {
		socketPath := y.getSocketPath()
		if socketPath == "" {
			return fmt.Errorf("ydotoold socket not found - ensure ydotoold is running")
		}

		// ydotoold v1.0.4+ uses SOCK_DGRAM (unixgram) sockets.
		// Try unixgram first, then fall back to stream for older versions.
		// Note: unixgram dials are effectively instant (no handshake), but we
		// use a dialer with a deadline to stay consistent and guard against edge cases.
		dialer := net.Dialer{Timeout: 500 * time.Millisecond}
		conn, err := dialer.Dial("unixgram", socketPath)
		if err != nil {
			conn, err = net.DialTimeout("unix", socketPath, 500*time.Millisecond)
		}
		if err != nil {
			return fmt.Errorf("ydotoold not responding at %s: %w", socketPath, err)
		}
		conn.Close()
	}

	return nil
}

func (y *ydotoolBackend) getSocketPath() string {
	// Check YDOTOOL_SOCKET env var first
	if sock := os.Getenv("YDOTOOL_SOCKET"); sock != "" {
		if _, err := os.Stat(sock); err == nil {
			return sock
		}
	}

	// Check common locations
	paths := []string{
		"/run/user/" + fmt.Sprint(os.Getuid()) + "/.ydotool_socket",
		"/tmp/.ydotool_socket",
	}

	// Also check XDG_RUNTIME_DIR
	if xdg := os.Getenv("XDG_RUNTIME_DIR"); xdg != "" {
		paths = append([]string{filepath.Join(xdg, ".ydotool_socket")}, paths...)
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}

	return ""
}

// typingTimeout treats the configured timeout as overhead beyond the estimated
// typing time. Saturate on overflow so large settings cannot wrap to a negative
// duration and immediately cancel the command.
func (y *ydotoolBackend) typingTimeout(text string, base time.Duration) time.Duration {
	characters := time.Duration(utf8.RuneCountInString(text))
	if characters == 0 {
		return base
	}
	const max = time.Duration(math.MaxInt64)
	if y.keyDelay > max-y.keyHold {
		return max
	}
	perKey := y.keyDelay + y.keyHold
	if perKey > (max-base)/characters {
		return max
	}
	return base + characters*perKey
}

func (y *ydotoolBackend) Inject(ctx context.Context, text string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, y.typingTimeout(text, timeout))
	defer cancel()

	if err := y.Available(); err != nil {
		return err
	}

	// ydotool expects integer milliseconds for both timing options.
	cmd := exec.CommandContext(ctx, "ydotool", "type",
		fmt.Sprintf("--key-delay=%d", y.keyDelay.Milliseconds()),
		fmt.Sprintf("--key-hold=%d", y.keyHold.Milliseconds()),
		"--", text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ydotool failed: %w", err)
	}

	return nil
}
