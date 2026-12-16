package tui

import (
	"reflect"
	"testing"
)

func TestParseBatchPaths(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr bool
	}{
		{name: "separated paths", input: "one.txt two.txt", want: []string{"one.txt", "two.txt"}},
		{name: "quoted path with spaces", input: `"my folder/file.txt" other.txt`, want: []string{"my folder/file.txt", "other.txt"}},
		{name: "single quoted path", input: `'folder with spaces'`, want: []string{"folder with spaces"}},
		{name: "unterminated quote", input: `"incomplete`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseBatchPaths(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseBatchPaths() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ParseBatchPaths() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
