package logger

import (
	"fmt"
	"log/slog"
	"testing"
)

func TestLevelForStatus(t *testing.T) {
	tests := []struct {
		status int
		want   slog.Level
	}{
		{200, slog.LevelInfo},
		{302, slog.LevelInfo},
		{399, slog.LevelInfo},
		{400, slog.LevelWarn},
		{404, slog.LevelWarn},
		{499, slog.LevelWarn},
		{500, slog.LevelError},
		{503, slog.LevelError},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			if tc.want != LevelForStatus(tc.status) {
				t.Errorf("Status got = %v, want = %v", LevelForStatus(tc.status), tc.want)
			}
		})
	}
}
