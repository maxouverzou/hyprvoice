package injection

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestYdotoolTypingTimeout(t *testing.T) {
	for _, tt := range []struct {
		name                    string
		text                    string
		base, delay, hold, want time.Duration
	}{
		{"empty", "", 5 * time.Second, 20 * time.Millisecond, 20 * time.Millisecond, 5 * time.Second},
		{"long text", strings.Repeat("a", 500), 5 * time.Second, 20 * time.Millisecond, 20 * time.Millisecond, 25 * time.Second},
		{"fast typing", strings.Repeat("a", 500), 5 * time.Second, time.Millisecond, time.Millisecond, 6 * time.Second},
		{"zero timings", "abc", 5 * time.Second, 0, 0, 5 * time.Second},
		{"unicode characters", "é界", time.Second, time.Millisecond, 2 * time.Millisecond, time.Second + 6*time.Millisecond},
		{"multiply overflow", "abc", time.Second, time.Duration(math.MaxInt64 / 2), 0, time.Duration(math.MaxInt64)},
		{"timing sum overflow", "a", time.Second, time.Duration(math.MaxInt64), time.Millisecond, time.Duration(math.MaxInt64)},
		{"base sum overflow", "a", time.Duration(math.MaxInt64), time.Millisecond, 0, time.Duration(math.MaxInt64)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			y := &ydotoolBackend{keyDelay: tt.delay, keyHold: tt.hold}
			if got := y.typingTimeout(tt.text, tt.base); got != tt.want {
				t.Fatalf("timeout = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestYdotoolTypingTimeoutApplied(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ydotool"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	injector := NewInjector(Config{
		Backends:        []string{"ydotool"},
		YdotoolTimeout:  time.Nanosecond,
		YdotoolKeyDelay: time.Second,
		YdotoolKeyHold:  time.Second,
	})
	// A one-nanosecond base alone cannot start a process. Estimated typing
	// time must be added before constructing the command's context.
	if err := injector.Inject(context.Background(), "abc"); err != nil {
		t.Fatalf("typing allowance was not applied: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := injector.Inject(ctx, "abc"); err == nil {
		t.Fatal("typing allowance must not override parent cancellation")
	}
	deadlineCtx, deadlineCancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer deadlineCancel()
	if err := injector.Inject(deadlineCtx, "abc"); err == nil {
		t.Fatal("typing allowance must not override an earlier parent deadline")
	}
}

// Use a fake executable: these tests must never type into the user's session.
func TestYdotoolTimingArguments(t *testing.T) {
	for _, tt := range []struct {
		name                string
		delay, hold         time.Duration
		wantDelay, wantHold string
	}{
		{"custom", time.Millisecond, 2 * time.Millisecond, "1", "2"},
		{"zero", 0, 0, "0", "0"},
		{"original defaults", 20 * time.Millisecond, 20 * time.Millisecond, "20", "20"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			output := filepath.Join(dir, "args")
			fake := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$HYPRVOICE_TEST_ARGS\"\n"
			if err := os.WriteFile(filepath.Join(dir, "ydotool"), []byte(fake), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			t.Setenv("HYPRVOICE_TEST_ARGS", output)
			injector := NewInjector(Config{
				Backends:        []string{"ydotool"},
				YdotoolTimeout:  time.Second,
				YdotoolKeyDelay: tt.delay,
				YdotoolKeyHold:  tt.hold,
			})
			text := "--text with spaces and 'quotes'"
			if err := injector.Inject(context.Background(), text); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
			want := []string{"type", "--key-delay=" + tt.wantDelay, "--key-hold=" + tt.wantHold, "--", text}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("args = %q, want %q", got, want)
			}
		})
	}
}
