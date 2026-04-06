package main

import "testing"

func TestGetUTFLength(t *testing.T) {

	TestCases := []struct {
		name  string
		input []byte
		want  int
		err   error
	}{
		{"Normal", []byte("niggas"), 6, nil},
		{"Zero", []byte(""), 0, nil},
		{"invalid UTF8 - invalid sequence", []byte("Hello\xffWorld"), 0, ErrInvalidUTF8},
	}
	for _, tc := range TestCases {
		t.Run(tc.name, func(t *testing.T) {
			var got, err = GetUTFLength(tc.input)
			if got != tc.want {
				t.Errorf("Name = %v, Got = %v, Want %v err = %v", tc.name, got, tc.want, err)
			}
		})
	}
}
