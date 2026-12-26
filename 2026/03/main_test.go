package main

import (
	"reflect"
	"testing"
)

func Test_parsePoint(t *testing.T) {
	t.Parallel()

	type args struct {
		r rune
	}
	tests := []struct {
		name  string
		args  args
		want  Point
		panic string
	}{
		{
			name: "dash gives a tree",
			args: args{
				r: '#',
			},
			want: tree,
		},
		{
			name: "dot gives a ground",
			args: args{
				r: '.',
			},
			want: ground,
		},
		{
			name: "undefined panics",
			args: args{
				r: 'p',
			},
			panic: "only supported rune '#' or '.'",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if tt.panic != "" {
				defer func() {
					if rec := recover(); rec != nil {
						if msg, ok := rec.(string); ok && msg != tt.panic {
							t.Fatalf("got: %v, want: %v", msg, tt.panic)
						}
						return
					}
					t.Fatal("should have panicked")
				}()
				parsePoint(tt.args.r)
				return
			}

			if got := parsePoint(tt.args.r); got != tt.want {
				t.Errorf("parsePoint() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_parseGrid(t *testing.T) {
	t.Parallel()

	type args struct {
		forest string
	}
	tests := []struct {
		name string
		args args
		want Grid
	}{
		{
			name: "should return basic forest",
			args: args{
				forest: `#...#
.....
.....
.....
#...#`,
			},
			want: Grid{
				points: [][]Point{
					{tree, ground, ground, ground, tree},
					{ground, ground, ground, ground, ground},
					{ground, ground, ground, ground, ground},
					{ground, ground, ground, ground, ground},
					{tree, ground, ground, ground, tree},
				},
			},
		},
		{
			name: "should return 4x4 square based on 5x5 grid",
			args: args{
				forest: `.#..#
.....
.....
.#..#
.....`,
			},
			want: Grid{
				points: [][]Point{
					{ground, tree, ground, ground, tree},
					{ground, ground, ground, ground, ground},
					{ground, ground, ground, ground, ground},
					{ground, tree, ground, ground, tree},
					{ground, ground, ground, ground, ground},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := parseGrid([]byte(tt.args.forest)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseGrid() = %v, want %v", got, tt.want)
			}
		})
	}
}
