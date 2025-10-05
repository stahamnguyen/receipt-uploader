package validator

import "testing"

func TestValidateUUID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{
			name:    "valid UUID",
			id:      "550e8400-e29b-41d4-a716-446655440000",
			wantErr: false,
		},
		{
			name:    "invalid UUID - too short",
			id:      "550e8400-e29b-41d4-a716",
			wantErr: true,
		},
		{
			name:    "invalid UUID - wrong format",
			id:      "not-a-uuid",
			wantErr: true,
		},
		{
			name:    "empty string",
			id:      "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUUID(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateUUID() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateImageDimensions(t *testing.T) {
	tests := []struct {
		name    string
		width   int
		height  int
		wantErr bool
	}{
		{
			name:    "valid dimensions",
			width:   800,
			height:  600,
			wantErr: false,
		},
		{
			name:    "width only",
			width:   800,
			height:  0,
			wantErr: false,
		},
		{
			name:    "height only",
			width:   0,
			height:  600,
			wantErr: false,
		},
		{
			name:    "both zero",
			width:   0,
			height:  0,
			wantErr: true,
		},
		{
			name:    "negative width",
			width:   -100,
			height:  600,
			wantErr: true,
		},
		{
			name:    "too large",
			width:   20000,
			height:  600,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateImageDimensions(tt.width, tt.height)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateImageDimensions() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
