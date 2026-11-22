package teams

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	r, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if got := len(r.Contract().Teams); got != 20 {
		t.Errorf("got %d teams, want 20", got)
	}
	ids := r.SlugsByProviderID("footballdata")
	if len(ids) != 20 {
		t.Errorf("got %d football-data ids, want 20", len(ids))
	}
	if ids[57] != "arsenal" {
		t.Errorf("football-data id 57 = %q, want arsenal", ids[57])
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name, data, wantErr string
	}{
		{"invalid json", `{`, "parse teams"},
		{"no teams", `{"teams":[]}`, "no teams"},
		{"duplicate slug", `{"teams":[{"slug":"a"},{"slug":"a"}]}`, "duplicate slug"},
		{
			"duplicate provider id",
			`{"teams":[{"slug":"a","providerIds":{"x":1}},{"slug":"b","providerIds":{"x":1}}]}`,
			"duplicate x id 1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parse([]byte(tt.data))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("parse() error = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}
