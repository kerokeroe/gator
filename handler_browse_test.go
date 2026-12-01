package main

import "testing"

func TestParseLimit(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		want    int
		wantErr bool
	}{
		{name: "no args gives default", args: []string{}, want: 2, wantErr: false},
		{name: "number below one gives error", args: []string{"-1"}, want: 0, wantErr: true},
		{name: "not a number gives error", args: []string{"haha"}, want: 0, wantErr: true},
		{name: "more than one sets limit to that number", args: []string{"5"}, want: 5, wantErr: false},
		{name: " 1 sets the limit to 1", args: []string{"1"}, want: 1, wantErr: false},
		{name: "0 gives an error", args: []string{"0"}, want: 0, wantErr: true},
	}

	for _, c := range cases {
		got, err := parseLimit(c.args)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: got error %v, wantErr %v", c.name, err, c.wantErr)
		}
		if got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
