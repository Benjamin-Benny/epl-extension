package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	base := map[string]string{"FOOTBALL_DATA_TOKEN": "secret"}

	tests := []struct {
		name    string
		args    []string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "once with defaults",
			args: []string{"--once"},
			want: Config{
				Mode: ModeOnce, OutDir: "out", Interval: 15 * time.Minute,
				FootballDataToken: "secret", PublishTarget: PublishFS,
			},
		},
		{
			name: "loop with custom out, interval and base url",
			args: []string{"--loop", "--out", "/tmp/data"},
			env: map[string]string{
				"INGEST_INTERVAL":        "5m",
				"FOOTBALL_DATA_BASE_URL": "http://localhost:9999/v4",
			},
			want: Config{
				Mode: ModeLoop, OutDir: "/tmp/data", Interval: 5 * time.Minute,
				FootballDataBaseURL: "http://localhost:9999/v4", FootballDataToken: "secret",
				PublishTarget: PublishFS,
			},
		},
		{
			name: "s3 target",
			args: []string{"--once"},
			env: map[string]string{
				"PUBLISH_TARGET":       "s3",
				"S3_ENDPOINT":          "https://acct.r2.cloudflarestorage.com",
				"S3_BUCKET":            "matchday",
				"S3_ACCESS_KEY_ID":     "id",
				"S3_SECRET_ACCESS_KEY": "key",
			},
			want: Config{
				Mode: ModeOnce, OutDir: "out", Interval: 15 * time.Minute,
				FootballDataToken: "secret", PublishTarget: PublishS3,
				S3: S3{
					Endpoint: "https://acct.r2.cloudflarestorage.com", Region: "auto",
					Bucket: "matchday", AccessKeyID: "id", SecretAccessKey: "key",
				},
			},
		},
		{name: "unknown target", args: []string{"--once"}, env: map[string]string{"PUBLISH_TARGET": "ftp"}, wantErr: true},
		{name: "s3 missing settings", args: []string{"--once"}, env: map[string]string{"PUBLISH_TARGET": "s3"}, wantErr: true},
		{
			name: "s3 plain http endpoint",
			args: []string{"--once"},
			env: map[string]string{
				"PUBLISH_TARGET": "s3", "S3_ENDPOINT": "http://acct.r2.cloudflarestorage.com",
				"S3_BUCKET": "b", "S3_ACCESS_KEY_ID": "id", "S3_SECRET_ACCESS_KEY": "key",
			},
			wantErr: true,
		},
		{name: "both modes", args: []string{"--once", "--loop"}, wantErr: true},
		{name: "no mode", args: nil, wantErr: true},
		{name: "empty out", args: []string{"--once", "--out", ""}, wantErr: true},
		{name: "unknown flag", args: []string{"--once", "--nope"}, wantErr: true},
		{name: "missing token", args: []string{"--once"}, env: map[string]string{"FOOTBALL_DATA_TOKEN": ""}, wantErr: true},
		{name: "bad interval", args: []string{"--once"}, env: map[string]string{"INGEST_INTERVAL": "soon"}, wantErr: true},
		{name: "interval too short", args: []string{"--once"}, env: map[string]string{"INGEST_INTERVAL": "10s"}, wantErr: true},
		{name: "relative base url", args: []string{"--once"}, env: map[string]string{"FOOTBALL_DATA_BASE_URL": "/v4"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := map[string]string{}
			for k, v := range base {
				env[k] = v
			}
			for k, v := range tt.env {
				env[k] = v
			}
			got, err := Load(tt.args, func(k string) string { return env[k] })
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
