package main

import "testing"

func TestValidateContact(t *testing.T) {
	tests := []struct {
		name    string
		input   contactInput
		wantErr bool
	}{
		{name: "valid contact", input: contactInput{Name: "Camille Martin", Email: "camille@example.com"}},
		{name: "missing name", input: contactInput{Email: "camille@example.com"}, wantErr: true},
		{name: "missing email", input: contactInput{Name: "Camille Martin"}, wantErr: true},
		{name: "invalid email", input: contactInput{Name: "Camille Martin", Email: "@example.com"}, wantErr: true},
		{name: "name too long", input: contactInput{Name: string(make([]byte, 121)), Email: "a@example.com"}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateContact(test.input)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateContact() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
