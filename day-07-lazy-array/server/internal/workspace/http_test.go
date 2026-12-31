package workspace

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func newServer(t *testing.T) http.Handler {
	t.Helper()
	w, err := New() // 1 là nguồn, 2 = 1.map(×2), 3 = 2.map(+1).
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	w.Routes(mux)
	return mux
}

func call(t *testing.T, h http.Handler, method, path, body string, status int) Reply {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, "/api"+path, strings.NewReader(body)))
	if rec.Code != status {
		t.Fatalf("%s %s %s: status %d, muốn %d: %s", method, path, body, rec.Code, status, rec.Body)
	}
	var reply Reply
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	return reply
}

func TestReadsReportResultAndCalls(t *testing.T) {
	h := newServer(t)
	// Nguồn là 3 1 4 1 5 9 2 6, nên array 3 là 7 3 9 3 11 19 5 13.
	steps := []struct {
		path, body    string
		result, calls int
	}{
		{"/arrays/3/index-of", `{"value":9}`, 2, 6},    // 3 phần tử, mỗi phần tử qua 2 hàm.
		{"/arrays/3/index-of", `{"value":9}`, 2, 0},    // Đã nhớ.
		{"/arrays/2/at", `{"index":0}`, 6, 0},          // Array cha cũng đã nhớ.
		{"/arrays/3/at", `{"index":7}`, 13, 2},         // Không tính các phần tử ở giữa.
		{"/arrays/1/index-of", `{"value":100}`, -1, 0}, // Array nguồn không có hàm.
		{"/arrays/2/values", ``, 8, 4},
		{"/arrays/3/values", ``, 8, 4},
	}
	for _, s := range steps {
		got := call(t, h, "POST", s.path, s.body, 200)
		if got.Result != s.result || got.Calls != s.calls {
			t.Errorf("%s %s: result %d, calls %d; muốn %d, %d",
				s.path, s.body, got.Result, got.Calls, s.result, s.calls)
		}
	}
	state := call(t, h, "POST", "/arrays/3/values", ``, 200).State
	if state.Calls != 16 || state.EagerCalls != 16 {
		t.Errorf("tổng %d và %d, muốn 16 và 16", state.Calls, state.EagerCalls)
	}
}

func TestLookingComputesNothing(t *testing.T) {
	h := newServer(t)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/arrays", nil))
	var state State
	if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if state.Calls != 0 || state.EagerCalls != 16 {
		t.Errorf("tổng %d và %d, muốn 0 và 16", state.Calls, state.EagerCalls)
	}
	if state.Arrays[0].Cells[0] == nil || state.Arrays[1].Cells[0] != nil {
		t.Error("chỉ array nguồn được có sẵn giá trị")
	}
}

func TestChildrenFollowTheirParent(t *testing.T) {
	h := newServer(t)
	call(t, h, "POST", "/arrays", `{"parentId":1,"op":"add","k":-5}`, 200)
	reply := call(t, h, "POST", "/arrays", `{"parentId":2,"op":"mod","k":3}`, 200)
	var got string
	for _, a := range reply.State.Arrays {
		got += fmt.Sprintf("%d<%d ", a.ID, a.ParentID)
	}
	if want := "1<0 2<1 3<2 5<2 4<1 "; got != want || reply.Result != 5 {
		t.Errorf("thứ tự %q, muốn %q; ID mới %d", got, want, reply.Result)
	}
}

func TestModOfNegativeIsNotNegative(t *testing.T) {
	h := newServer(t)
	source := call(t, h, "PUT", "/source", `{"items":[-7]}`, 200).Result
	body := fmt.Sprintf(`{"parentId":%d,"op":"mod","k":3}`, source)
	id := call(t, h, "POST", "/arrays", body, 200).Result
	if got := call(t, h, "POST", fmt.Sprintf("/arrays/%d/at", id), `{"index":0}`, 200); got.Result != 2 {
		t.Errorf("-7 mod 3 = %d, muốn 2", got.Result)
	}
}

func TestResetStartsOver(t *testing.T) {
	h := newServer(t)
	call(t, h, "POST", "/arrays/3/values", ``, 200)
	reply := call(t, h, "PUT", "/source", `{"items":[7]}`, 200)
	if len(reply.State.Arrays) != 1 || reply.Calls != 0 || reply.State.Calls != 0 {
		t.Errorf("còn sót trạng thái cũ: %+v", reply)
	}
	call(t, h, "POST", "/arrays/3/values", ``, 404) // ID cũ không trỏ sang array mới.
}

// Có ý nghĩa khi chạy với -race: thiếu khóa thì các tab đọc và ghi chồng lên nhau.
func TestTabsRunConcurrently(t *testing.T) {
	w, err := New()
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				source, err := w.Reset([]int{1, 2, 3})
				if err != nil {
					t.Error(err)
				}
				// Tab khác có thể đã bỏ array này, nên lỗi ở đây là bình thường.
				w.Map(source.Result, "add", 1)
				w.Values(source.Result + 1)
				w.State()
			}
		})
	}
	wg.Wait()
}

func TestBadRequests(t *testing.T) {
	h := newServer(t)
	thirteen := `{"items":[` + strings.Repeat("1,", 12) + `1]}`
	for _, c := range []struct {
		method, path, body string
		status             int
	}{
		{"POST", "/arrays/3/at", `{"index":-1}`, 400},
		{"POST", "/arrays/3/at", `{"index":8}`, 400},
		{"POST", "/arrays/3/at", `{`, 400},
		{"POST", "/arrays/3/at", `{"index":1}x`, 400},
		{"POST", "/arrays/3/at", `{}`, 400},
		{"POST", "/arrays/3/index-of", `null`, 400},
		{"POST", "/arrays", `{"parentId":1,"op":"add"}`, 400},
		{"PUT", "/source", `{"items":[null,1]}`, 400},
		{"POST", "/arrays/x/values", ``, 400},
		{"POST", "/arrays/99/values", ``, 404},
		{"POST", "/arrays/3/index-of", `{"value":1.5}`, 400},
		{"POST", "/arrays", `{"parentId":99,"op":"add","k":1}`, 404},
		{"POST", "/arrays", `{"parentId":1,"op":"div","k":1}`, 400},
		{"POST", "/arrays", `{"parentId":1,"op":"mod","k":0}`, 400},
		{"POST", "/arrays", `{"parentId":1,"op":"mul","k":11}`, 400},
		{"PUT", "/source", `{"items":[]}`, 400},
		{"PUT", "/source", `{"items":[101]}`, 400},
		{"PUT", "/source", thirteen, 400},
	} {
		call(t, h, c.method, c.path, c.body, c.status)
	}
	for range 4 { // Đã có sẵn 2 phép map.
		call(t, h, "POST", "/arrays", `{"parentId":1,"op":"add","k":1}`, 200)
	}
	call(t, h, "POST", "/arrays", `{"parentId":1,"op":"add","k":1}`, 409)
}
