package main

import "testing"

func TestTravel(t *testing.T) {
	tests := []struct {
		name    string
		current rune
		target  rune
		want    int
		wantErr bool
	}{
		{"next color", 'r', 'o', 1, false},
		{"jump ahead", 'o', 'b', 3, false},
		{"same color", 'b', 'b', 6, false},
		{"same color at start", 'r', 'r', 6, false},
		{"wrap backward", 'v', 'b', 5, false},
		{"wrap by one", 'v', 'r', 1, false},
		{"longest wrap", 'o', 'r', 5, false},
		{"longest forward", 'r', 'v', 5, false},

		{"unknown current", 'x', 'o', 0, true},
		{"unknown target", 'r', 'x', 0, true},
		{"newline target", 'r', '\n', 0, true},
		{"uppercase is not a waypoint", 'R', 'o', 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := travel(tc.current, tc.target)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("travel(%q, %q) = %d, nil; want an error", tc.current, tc.target, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("travel(%q, %q) returned unexpected error: %v", tc.current, tc.target, err)
			}
			if got != tc.want {
				t.Errorf("travel(%q, %q) = %d, want %d", tc.current, tc.target, got, tc.want)
			}
		})
	}
}

func TestTotalDistance(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    int
		wantErr bool
	}{
		{"puzzle example", "obbvb", 16, false},
		{"single step", "o", 1, false},
		{"full loop of reds", "rrr", 18, false},
		{"every color once", "oygbvr", 6, false},

		{"invalid color in path", "obxb", 0, true},
		{"trailing newline", "obbvb\n", 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := totalDistance('r', tc.path)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("totalDistance(%q) = %d, nil; want an error", tc.path, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("totalDistance(%q) returned unexpected error: %v", tc.path, err)
			}
			if got != tc.want {
				t.Errorf("totalDistance(%q) = %d, want %d", tc.path, got, tc.want)
			}
		})
	}
}

func TestReArrange(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{"empty", "", ""},
		{"single color", "b", "b"},
		{"already in order", "rvbgyo", "rvbgyo"},
		{"cycle order", "roygbv", "rvbgyo"},
		{"reversed cycle order", "vbgyor", "rvbgyo"},
		{"shuffled", "bvor", "rvbo"},
		{"duplicates grouped", "brbr", "rrbb"},
		{"all the same", "ggg", "ggg"},
		{"part 1 example", "obbvb", "vbbbo"},
		{"part 2 example rybryb", "rybryb", "rrbbyy"},
		{"part 2 example vrvbvg", "vrvbvg", "rvvvbg"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := reArrange(tc.path)
			if got != tc.want {
				t.Errorf("reArrange(%q) = %q, want %q", tc.path, got, tc.want)
			}
		})
	}
}

func TestReArrangedDistance(t *testing.T) {
	tests := []struct {
		path string
		want int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			got, err := totalDistance('r', reArrange(tc.path))
			if err != nil {
				t.Fatalf("totalDistance(reArrange(%q)) returned unexpected error: %v", tc.path, err)
			}
			if got != tc.want {
				t.Errorf("totalDistance(reArrange(%q)) = %d, want %d", tc.path, got, tc.want)
			}
		})
	}
}

func TestParseProgram(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"no newline", "obbvb", "obbvb"},
		{"trailing newline", "obbvb\n", "obbvb"},
		{"windows line ending", "obbvb\r\n", "obbvb"},
		{"surrounding spaces", "  obbvb  \n", "obbvb"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseProgram([]byte(tc.content))
			if got != tc.want {
				t.Errorf("parseProgram(%q) = %q, want %q", tc.content, got, tc.want)
			}
		})
	}
}
