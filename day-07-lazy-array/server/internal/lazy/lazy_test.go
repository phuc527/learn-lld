package lazy

import (
	"math/rand/v2"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// counted trả hàm nhân đôi, và bộ đếm số lần nó được gọi.
func counted() (func(int) int, *atomic.Int64) {
	var calls atomic.Int64
	return func(v int) int { calls.Add(1); return v * 2 }, &calls
}

func wantCalls(t *testing.T, calls *atomic.Int64, want int64) {
	t.Helper()
	if got := calls.Load(); got != want {
		t.Errorf("gọi hàm %d lần, muốn %d", got, want)
	}
}

func TestMapCallsNothing(t *testing.T) {
	double, calls := counted()
	a := From([]int{1, 2, 3}).Map(double).Map(double)
	for i := range a.Len() {
		if _, ok := a.Peek(i); ok {
			t.Errorf("phần tử %d đã được tính", i)
		}
	}
	wantCalls(t, calls, 0)
}

func TestMapDoesNotAllocatePerElement(t *testing.T) {
	a := From(make([]int, 1_000_000))
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range 1000 {
		a = a.Map(func(v int) int { return v })
	}
	runtime.ReadMemStats(&after)
	// Nếu Map cấp phát bộ nhớ đệm ngay, con số này là hàng chục GB.
	if got := after.TotalAlloc - before.TotalAlloc; got > 1<<20 {
		t.Errorf("1000 lần Map cấp phát %d byte", got)
	}
}

func TestIndexFuncStopsAtFirstMatch(t *testing.T) {
	double, calls := counted()
	a := From([]int{1, 2, 3, 2, 5}).Map(double)
	isFour := func(v int) bool { return v == 4 }
	for range 2 { // Lần thứ hai dùng lại những gì đã nhớ.
		if got := a.IndexFunc(isFour); got != 1 {
			t.Errorf("vị trí %d, muốn 1", got)
		}
		wantCalls(t, calls, 2)
	}
	if got := a.IndexFunc(func(v int) bool { return v == 7 }); got != -1 {
		t.Errorf("vị trí %d, muốn -1", got)
	}
	wantCalls(t, calls, 5)
}

func TestBranchesShareWork(t *testing.T) {
	double, calls := counted()
	parent := From([]int{1, 2, 3}).Map(double)
	parent.Map(func(v int) int { return v + 1 }).Values()
	parent.Map(strconv.Itoa).Values()
	wantCalls(t, calls, 3)
}

func TestFromCopiesItems(t *testing.T) {
	items := []int{1, 2}
	a := From(items)
	items[0] = 99
	a.Values()[1] = 99
	if got := a.Values(); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("được %v", got)
	}
}

func TestConcurrentReadsComputeOnce(t *testing.T) {
	const readers = 16
	var started sync.WaitGroup
	started.Add(readers)
	double, calls := counted()
	// Hàm chạy chậm và chờ đủ người đọc, để họ chắc chắn tranh nhau một phần tử.
	slow := func(v int) int {
		started.Wait()
		time.Sleep(20 * time.Millisecond)
		return double(v)
	}
	a := From([]int{1, 2}).Map(slow).Map(slow)
	var wg sync.WaitGroup
	for range readers {
		wg.Go(func() { started.Done(); a.Values() })
	}
	wg.Wait()
	wantCalls(t, calls, 4)
}

func TestDifferentElementsComputeInParallel(t *testing.T) {
	// Mỗi phần tử chờ phần tử kia bắt đầu. Một khóa chung sẽ làm test treo.
	var started sync.WaitGroup
	started.Add(2)
	a := From([]int{0, 1}).Map(func(v int) int { started.Done(); started.Wait(); return v })
	var wg sync.WaitGroup
	wg.Go(func() { a.At(0) })
	wg.Go(func() { a.At(1) })
	wg.Wait()
}

func TestPanicIsNotCached(t *testing.T) {
	fail := true
	a := From([]int{5}).Map(func(v int) int {
		if fail {
			panic("lỗi tạm thời")
		}
		return v
	})
	func() {
		defer func() {
			if recover() == nil {
				t.Error("panic phải tới được người gọi")
			}
		}()
		a.At(0)
	}()
	if _, ok := a.Peek(0); ok {
		t.Error("đã nhớ một phần tử tính lỗi")
	}
	fail = false
	if got := a.At(0); got != 5 {
		t.Errorf("tính lại được %d, muốn 5", got)
	}
}

func TestLongChain(t *testing.T) {
	a := From([]int{0})
	for range 10_000 {
		a = a.Map(func(v int) int { return v + 1 })
	}
	if got := a.At(0); got != 10_000 {
		t.Errorf("được %d", got)
	}
}

func TestEmpty(t *testing.T) {
	a := From[int](nil).Map(strconv.Itoa)
	if a.Len() != 0 || len(a.Values()) != 0 || a.IndexFunc(func(string) bool { return true }) != -1 {
		t.Error("array rỗng cho kết quả sai")
	}
}

// Chạy lệnh ngẫu nhiên trên một cây array, và so với cách tính ngay bằng slice.
func TestMatchesEager(t *testing.T) {
	for seed := range uint64(200) {
		rng := rand.New(rand.NewPCG(seed, 0))
		eager := [][]int{make([]int, rng.IntN(20))}
		for i := range eager[0] {
			eager[0][i] = rng.IntN(10)
		}
		arrays := []*Array[int]{From(eager[0])}
		for range 100 {
			at := rng.IntN(len(arrays))
			a, want := arrays[at], eager[at]
			switch rng.IntN(4) {
			case 0:
				k := rng.IntN(5)
				f := func(v int) int { return v*k + 1 }
				mapped := make([]int, len(want))
				for i, v := range want {
					mapped[i] = f(v)
				}
				arrays, eager = append(arrays, a.Map(f)), append(eager, mapped)
			case 1:
				if len(want) > 0 {
					if i := rng.IntN(len(want)); a.At(i) != want[i] {
						t.Fatalf("seed %d: At(%d) = %d, muốn %d", seed, i, a.At(i), want[i])
					}
				}
			case 2:
				x := rng.IntN(20)
				got := a.IndexFunc(func(v int) bool { return v == x })
				if got != slices.Index(want, x) {
					t.Fatalf("seed %d: tìm %d được %d trong %v", seed, x, got, want)
				}
			case 3:
				if got := a.Values(); !slices.Equal(got, want) {
					t.Fatalf("seed %d: Values = %v, muốn %v", seed, got, want)
				}
			}
		}
	}
}
