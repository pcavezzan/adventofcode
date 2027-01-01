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
		name    string
		args    args
		want    Grid
		wantErr bool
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
		{
			name: "should return error when more columns than rows",
			args: args{
				forest: `.#...#
......
......
.#...#
......`,
			},
			wantErr: true,
		},
		{
			name: "should return error when more rows than columns",
			args: args{
				forest: `.#..#
.....
.....
.#..#
.....
.....`,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseGrid([]byte(tt.args.forest))
			if tt.wantErr && err == nil {
				t.Fatalf("expected error but none")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error but got: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseGrid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGrid_SquareCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		grid Grid
		want int
	}{
		{
			name: "should return the coiner 5x5",
			grid: Grid{
				points: [][]Point{
					{tree, ground, ground, ground, tree},
					{ground, ground, ground, ground, ground},
					{ground, ground, ground, ground, ground},
					{ground, ground, ground, ground, ground},
					{tree, ground, ground, ground, tree},
				},
			},
			want: 1,
		},
		{
			name: "should return the inner 4x4",
			grid: Grid{
				points: [][]Point{
					{ground, tree, ground, ground, tree},
					{ground, ground, ground, ground, ground},
					{ground, ground, ground, ground, ground},
					{ground, tree, ground, ground, tree},
					{ground, ground, ground, ground, ground},
				},
			},
			want: 1,
		},
		{
			name: "should return the inner 2x2",
			grid: Grid{
				points: [][]Point{
					{ground, ground, ground, ground, ground},
					{ground, ground, ground, ground, ground},
					{ground, tree, tree, ground, ground},
					{ground, tree, tree, ground, ground},
					{ground, ground, ground, ground, ground},
				},
			},
			want: 1,
		},
		{
			name: "should return the inner 4x4 among multiple random trees",
			grid: Grid{
				points: [][]Point{
					{tree, ground, tree, tree, tree},
					{ground, tree, tree, ground, tree},
					{tree, tree, ground, tree, tree},
					{ground, tree, ground, tree, ground},
					{ground, tree, tree, ground, tree},
				},
			},
			want: 1,
		},
		{
			name: "should return two squares - outer and center",
			grid: Grid{
				points: [][]Point{
					{tree, ground, ground, tree},
					{ground, tree, tree, ground},
					{ground, tree, tree, ground},
					{tree, ground, ground, tree},
				},
			},
			want: 2,
		},
		{
			name: "should return two squares - outer and left bottom corner",
			grid: Grid{
				points: [][]Point{
					{tree, ground, ground, ground, tree},
					{ground, ground, ground, ground, ground},
					{ground, ground, tree, ground, tree},
					{ground, ground, ground, ground, ground},
					{tree, ground, tree, ground, tree},
				},
			},
			want: 2,
		},
		{
			name: "should return two squares - smallest ones",
			grid: Grid{
				points: [][]Point{
					{ground, tree, tree, ground, ground},
					{ground, tree, tree, ground, tree},
					{ground, ground, ground, ground, tree},
					{tree, ground, tree, tree, ground},
					{ground, ground, tree, tree, ground},
				},
			},
			want: 2,
		},
		{
			name: "should return five squares",
			grid: Grid{
				points: [][]Point{
					{tree, ground, tree, ground, tree},
					{ground, ground, ground, ground, ground},
					{tree, ground, tree, ground, tree},
					{ground, ground, ground, ground, ground},
					{tree, ground, tree, ground, tree},
				},
			},
			want: 5,
		},
		{
			name: "should return five squares",
			grid: Grid{
				points: [][]Point{
					{tree, tree, tree, tree, tree},
					{tree, tree, tree, tree, tree},
					{tree, tree, tree, tree, tree},
					{tree, tree, tree, tree, tree},
					{tree, tree, tree, tree, tree},
				},
			},
			want: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.grid.SquareCount()

			if got != tt.want {
				t.Errorf("SquareCount() = %v, want %v", got, tt.want)
			}
		})
	}
}
