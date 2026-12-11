package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestYdotoolTimingDefaults(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Injection.YdotoolKeyDelay != 20*time.Millisecond || cfg.Injection.YdotoolKeyHold != 20*time.Millisecond {
		t.Fatalf("unexpected defaults: %+v", cfg.Injection)
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := SaveDefaultConfig(); err != nil {
		t.Fatal(err)
	}
	path, err := GetConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{`ydotool_key_delay = "20ms"`, `ydotool_key_hold = "20ms"`} {
		if !strings.Contains(string(content), line) {
			t.Errorf("default config missing %s", line)
		}
	}
}

func TestYdotoolTimingLoadSaveConvert(t *testing.T) {
	for _, tt := range []struct {
		name                string
		delay, hold         time.Duration
		omitDelay, omitHold bool
	}{
		{name: "omitted", delay: 20 * time.Millisecond, hold: 20 * time.Millisecond, omitDelay: true, omitHold: true},
		{name: "custom", delay: time.Millisecond, hold: 2 * time.Millisecond},
		{name: "zero", delay: 0, hold: 0},
		{name: "independent defaults", delay: 0, hold: 20 * time.Millisecond, omitHold: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			cfg := createTestConfig()
			cfg.Injection.YdotoolKeyDelay = tt.delay
			cfg.Injection.YdotoolKeyHold = tt.hold
			if err := Save(cfg); err != nil {
				t.Fatal(err)
			}
			path, err := GetConfigPath()
			if err != nil {
				t.Fatal(err)
			}
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var lines []string
			for _, line := range strings.Split(string(content), "\n") {
				if tt.omitDelay && strings.Contains(line, "ydotool_key_delay") {
					continue
				}
				if tt.omitHold && strings.Contains(line, "ydotool_key_hold") {
					continue
				}
				lines = append(lines, line)
			}
			if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0600); err != nil {
				t.Fatal(err)
			}
			loaded, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if err := loaded.Validate(); err != nil {
				t.Fatal(err)
			}
			converted := loaded.ToInjectionConfig()
			if converted.YdotoolKeyDelay != tt.delay || converted.YdotoolKeyHold != tt.hold {
				t.Fatalf("got delay=%s hold=%s, want delay=%s hold=%s", converted.YdotoolKeyDelay, converted.YdotoolKeyHold, tt.delay, tt.hold)
			}
		})
	}
}

func TestYdotoolTimingValidation(t *testing.T) {
	for _, field := range []string{"ydotool_key_delay", "ydotool_key_hold"} {
		for _, duration := range []time.Duration{-time.Millisecond, time.Microsecond, 1500 * time.Microsecond, 0, time.Millisecond, time.Second} {
			t.Run(field+"/"+duration.String(), func(t *testing.T) {
				cfg := createTestConfig()
				if field == "ydotool_key_delay" {
					cfg.Injection.YdotoolKeyDelay = duration
				} else {
					cfg.Injection.YdotoolKeyHold = duration
				}
				err := cfg.Validate()
				invalid := duration < 0 || duration%time.Millisecond != 0
				if invalid {
					if err == nil || !strings.Contains(err.Error(), field) {
						t.Fatalf("expected error for %s, got %v", field, err)
					}
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
