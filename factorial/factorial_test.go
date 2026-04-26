package factorial

import (
	"testing"
)

func TestFactorial(t *testing.T) {
	tests := []struct {
		name    string
		input   int
		want    int
		wantErr bool
	}{
		{
			name:    "factorial of 0",
			input:   0,
			want:    1,
			wantErr: false,
		},
		{
			name:    "factorial of 1",
			input:   1,
			want:    1,
			wantErr: false,
		},
		{
			name:    "factorial of 5",
			input:   5,
			want:    120,
			wantErr: false,
		},
		{
			name:    "negative input",
			input:   -1,
			want:    0,
			wantErr: true,
		},
		{
			name:    "factorial of 3",
			input:   3,
			want:    6,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Factorial(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Factorial(%d) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Factorial(%d) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}