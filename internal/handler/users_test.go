package handler

import (
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestCreateUserRequestValidation(t *testing.T) {
	validate := validator.New()

	tests := []struct {
		name    string
		req     createUserRequest
		wantErr bool
	}{
		{
			name: "Valid request",
			req: createUserRequest{
				Name: "John Doe",
				DOB:  "2000-01-01",
			},
			wantErr: false,
		},
		{
			name: "Missing name",
			req: createUserRequest{
				Name: "",
				DOB:  "2000-01-01",
			},
			wantErr: true,
		},
		{
			name: "Missing dob",
			req: createUserRequest{
				Name: "John Doe",
				DOB:  "",
			},
			wantErr: true,
		},
		{
			name: "Invalid dob format",
			req: createUserRequest{
				Name: "John Doe",
				DOB:  "01-01-2000",
			},
			wantErr: true,
		},
		{
			name: "Invalid dob format 2",
			req: createUserRequest{
				Name: "John Doe",
				DOB:  "2000/01/01",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.Struct(&tt.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validate.Struct() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}
