package race

import "testing"

func TestRace(t *testing.T) {
	for _, tc := range []struct{ items, workers int }{{1, 2}, {3, 8}, {8, 8}, {100, 5}, {1, 100}} {
		got := int64(min(tc.items, tc.workers))
		left := int64(tc.workers) - got
		// Chạy nhiều lần: kết quả không được phụ thuộc vào lịch chạy goroutine.
		for range 50 {
			want := CheckThenPop{SawItem: int64(tc.workers), Got: got, Missed: left}
			if r := RunCheckThenPop(tc.items, tc.workers); r != want {
				t.Fatalf("%+v: check-then-pop = %+v, cần %+v", tc, r, want)
			}
			if r := RunPopOnly(tc.items, tc.workers); r != (PopOnly{Got: got, ToldEmpty: left}) {
				t.Fatalf("%+v: pop-only = %+v", tc, r)
			}
		}
	}
}
