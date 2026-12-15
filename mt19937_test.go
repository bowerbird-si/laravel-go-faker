package faker_test

import (
	"math"
	"slices"
	"testing"

	"github.com/bowerbird-si/laravel-go-faker"
)

func TestMT19937NextInt31MatchesPHP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		seed int64
		want []int64
	}{
		{
			name: "seed_42",
			seed: 42,
			want: []int64{
				804318771, 1710563033, 2041643438, 393923207,
				1571945013, 1674373667, 1285609310, 1281725962,
				335047475, 957418556, 334995689, 214694507,
			},
		},
		{
			name: "seed_0",
			seed: 0,
			want: []int64{
				1178568022, 1273124119, 1535857466, 1813046880,
				1294424481, 1842424189, 1170127713, 1819459251,
			},
		},
		{
			name: "seed_neg1",
			seed: -1,
			want: []int64{
				209663185, 239673489, 1959327238, 1208374819,
				1694440410, 1130266400, 1675044971, 1654882557,
			},
		},
		{
			name: "seed_max32",
			seed: 2147483647,
			want: []int64{
				844801015, 1915574197, 1410170574, 1372373286,
				185308076, 1502314740, 2070998392, 1971228308,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rng := faker.NewMT19937(tc.seed)
			got := make([]int64, len(tc.want))
			for i := range got {
				got[i] = rng.NextInt31()
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("seed %d:\ngot  %v\nwant %v", tc.seed, got, tc.want)
			}
		})
	}
}

func TestMT19937TwistBoundaryMatchesPHP(t *testing.T) {
	t.Parallel()

	rng := faker.NewMT19937(42)
	for range 620 {
		_ = rng.NextInt31()
	}
	want := []int64{
		942683949, 1597819420, 168483803, 538718892,
		54440306, 395853548, 2067271738, 173673374,
		1795253643, 919798335, 1494593220, 1478542277,
	}
	got := make([]int64, len(want))
	for i := range got {
		got[i] = rng.NextInt31()
	}
	if !slices.Equal(got, want) {
		t.Fatalf("twist boundary:\ngot  %v\nwant %v", got, want)
	}
}

func TestMT19937IntRangeMatchesPHP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		seed int64
		min  int64
		max  int64
		want []int64
	}{
		{
			name: "0_to_9",
			seed: 42,
			min:  0,
			max:  9,
			want: []int64{2, 7, 6, 4, 6, 5, 0, 4, 0, 3, 8, 4, 0, 4, 1},
		},
		{
			name: "1_to_100",
			seed: 42,
			min:  1,
			max:  100,
			want: []int64{43, 68, 77, 15, 27, 36, 21, 25, 51, 14, 79, 15, 11, 55, 32},
		},
		{
			name: "neg500_to_500",
			seed: 12345,
			min:  -500,
			max:  500,
			want: []int64{-492, -485, -280, 231, -352, -358, -492, -312, -3, -224, 232, 349},
		},
		{
			name: "high_rejection_32bit",
			seed: 42,
			min:  0,
			max:  0x80000000,
			want: []int64{
				1608637542, 787846414, 670094950, 1914837113,
				669991378, 429389014, 249467210, 1972458954,
				1433267572, 613608295, 88409749, 242285876,
			},
		},
		{
			name: "full_uint32",
			seed: 42,
			min:  0,
			max:  0xffffffff,
			want: []int64{
				1608637542, 3421126067, 4083286876, 787846414,
				3143890026, 3348747335, 2571218620, 2563451924,
			},
		},
		{
			name: "range_64bit",
			seed: 42,
			min:  -1000000000000,
			max:  1000000000000,
			want: []int64{
				-425140604438, -413517528467, -710471145194, -818986008847,
				-221831960683, 773060755417, -299622400229, 351874445625,
			},
		},
		{
			name: "full_int64",
			seed: 42,
			min:  math.MinInt64,
			max:  math.MaxInt64,
			want: []int64{
				5470252538011966566, -5839597450370612388,
				5159388252681270378, 1786570144164720316,
				-999209258682624410, -7379160263793098286,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rng := faker.NewMT19937(tc.seed)
			got := make([]int64, len(tc.want))
			for i := range got {
				got[i] = rng.IntRange(tc.min, tc.max)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("%s:\ngot  %v\nwant %v", tc.name, got, tc.want)
			}
		})
	}
}

func TestMT19937EqualRangeConsumesState(t *testing.T) {
	t.Parallel()

	rng := faker.NewMT19937(42)
	if got := rng.IntRange(7, 7); got != 7 {
		t.Fatalf("IntRange(7, 7) = %d, want 7", got)
	}
	if got := rng.NextInt31(); got != 1710563033 {
		t.Fatalf("NextInt31 after IntRange(7, 7) = %d, want 1710563033", got)
	}
}

func TestMT19937SwappedBoundsAndReseed(t *testing.T) {
	t.Parallel()

	a := faker.NewMT19937(42)
	b := faker.NewMT19937(42)
	if gotA, gotB := a.IntRange(100, 1), b.IntRange(1, 100); gotA != gotB {
		t.Fatalf("swapped bounds diverged: %d vs %d", gotA, gotB)
	}

	a.Seed(42)
	if got := a.NextInt31(); got != 804318771 {
		t.Fatalf("after Seed(42): got %d, want 804318771", got)
	}
}

func TestMT19937FloatsAndRandomSeed(t *testing.T) {
	t.Parallel()

	rng := faker.NewMT19937(42)
	f1 := rng.Float64()
	if f1 < 0 || f1 > 1 {
		t.Fatalf("Float64 out of [0,1]: %v", f1)
	}
	f2 := rng.Float64HalfOpen()
	if f2 < 0 || f2 >= 1 {
		t.Fatalf("Float64HalfOpen out of [0,1): %v", f2)
	}

	randRNG := faker.NewRandomMT19937()
	v := randRNG.NextInt31()
	if v < 0 || v > faker.MTGetRandMax {
		t.Fatalf("NextInt31 out of range: %d", v)
	}
}
