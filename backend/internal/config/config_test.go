package config

import "testing"

func TestLoad(t *testing.T) {
	env := map[string]string{"FOOTBALL_DATA_TOKEN": "secret"}
	getenv := func(k string) string { return env[k] }

	tests := []struct {
		name    string
		args    []string
		want    Config
		wantErr bool
	}{
		{
			name: "once with default out",
			args: []string{"--once"},
			want: Config{Mode: ModeOnce, OutDir: "out", FootballDataToken: "secret"},
		},
		{
			name: "loop with custom out",
			args: []string{"--loop", "--out", "/tmp/data"},
			want: Config{Mode: ModeLoop, OutDir: "/tmp/data", FootballDataToken: "secret"},
		},
		{name: "both modes", args: []string{"--once", "--loop"}, wantErr: true},
		{name: "no mode", args: nil, wantErr: true},
		{name: "empty out", args: []string{"--once", "--out", ""}, wantErr: true},
		{name: "unknown flag", args: []string{"--once", "--nope"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(tt.args, getenv)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Load(%v) = %+v, want error", tt.args, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load(%v) error: %v", tt.args, err)
			}
			if got != tt.want {
				t.Errorf("Load(%v) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}
