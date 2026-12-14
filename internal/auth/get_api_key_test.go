package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	emptyHeader := http.Header{}
	malformedHeader := http.Header{}
	malformedHeader.Set("wrongKeyword", "asasadsdsdf")
	properHeader := http.Header{}
	properHeader.Set("Authorization", "ApiKey askowei323mdsomdsoo3")

	tests := []struct {
		name    string
		input   http.Header
		want    string
		wantErr bool
	}{
		{"Missing authorization header", emptyHeader, "", true},
		{"Malformed header", malformedHeader, "", true},
		{"Proper header", properHeader, "askowei323mdsomdsoo3", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetAPIKey(tt.input)
			if tt.wantErr && err == nil {
				t.Errorf("Was expecting error")
			} else if !tt.wantErr && err != nil {
				t.Errorf("Error running GetAPIKey with %v and %v", tt.input, err)
			}
			if tt.want != got {
				t.Errorf("Expected output '%v' doesnt match '%v'", tt.want, got)
			}
		})
	}
}
