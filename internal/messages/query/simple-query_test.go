package query

import (
	"bytes"
	"testing"
)

func Test_getSimpleQueryBytes(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		want    []byte
		wantErr bool
	}{
		{
			name:    "simple query",
			query:   "SELECT COUNT(id) FROM users WHERE is_active = TRUE;",
			want:    []byte{81, 0, 0, 0, 56, 83, 69, 76, 69, 67, 84, 32, 67, 79, 85, 78, 84, 40, 105, 100, 41, 32, 70, 82, 79, 77, 32, 117, 115, 101, 114, 115, 32, 87, 72, 69, 82, 69, 32, 105, 115, 95, 97, 99, 116, 105, 118, 101, 32, 61, 32, 84, 82, 85, 69, 59, 0},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := getSimpleQueryBytes(t.Context(), tt.query)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("getSimpleQueryBytes() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("getSimpleQueryBytes() succeeded unexpectedly")
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("getSimpleQueryBytes() = %v, want %v", got, tt.want)
			}
		})
	}
}
