package stackapi

import (
	"cmp"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"stacklab/internal/stack"
)

func TestAPI(t *testing.T) {
	mux := http.NewServeMux()
	Routes(mux, "numbers", stack.NewSync(2, cmp.Compare[int]), CleanNumber)
	Routes(mux, "words", stack.NewSync(2, strings.Compare), CleanWord)
	RaceRoute(mux)

	const numbers, words = "/api/stacks/numbers", "/api/stacks/words"
	// Chạy lần lượt trên cùng một server, nên thứ tự có ý nghĩa.
	for _, tc := range []struct {
		method, path, body string
		status             int
		contains           string
	}{
		{"GET", numbers, "", 200, `{"items":[],"mins":[],"top":null,"min":null,"capacity":2}`},
		{"POST", numbers + "/pop", "", 409, "rỗng"},
		{"POST", numbers + "/push", `{}`, 400, "Hãy nhập"},
		{"POST", numbers + "/push", `{"value":null}`, 400, "Hãy nhập"},
		{"POST", numbers + "/push", `{"value":"3"}`, 400, "không hợp lệ"},
		{"POST", numbers + "/push", `{"value":1.5}`, 400, "không hợp lệ"},
		{"POST", numbers + "/push", `{"value":1000000001}`, 400, "Số phải từ"},
		{"POST", numbers + "/push", `{"value":0}`, 200, `"items":[0]`},
		{"POST", numbers + "/push", `{"value":-4}`, 200, `"min":-4`},
		{"POST", numbers + "/push", `{"value":9}`, 409, "đã đầy"},
		{"POST", numbers + "/pop", "", 200, `"popped":-4,"stack":{"items":[0]`},
		{"DELETE", numbers, "", 200, `"items":[]`},
		{"POST", words + "/push", `{"value":"  cam "}`, 200, `"items":["cam"]`},
		{"POST", words + "/push", `{"value":"   "}`, 400, "khoảng trắng"},
		{"POST", words + "/push", `{"value":"\u200b"}`, 400, "khoảng trắng"},
		{"POST", words + "/push", `{"value":"` + strings.Repeat("ạ", 21) + `"}`, 400, "tối đa 20"},
		{"POST", words + "/push", `{"value":"` + strings.Repeat("ạ", 20) + `"}`, 200, `"top":"ạ`},
		{"GET", "/api/stacks/dates", "", 404, ""},
		{"POST", "/api/race", `{"items":3,"workers":8}`, 200, `"sawItem":8,"got":3,"missed":5`},
		{"POST", "/api/race", `{"items":0,"workers":8}`, 400, "từ 1 đến 100"},
		{"POST", "/api/race", `{"items":3,"workers":101}`, 400, "từ 1 đến 100"},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s %s %s = %d %s; cần %d có %q",
				tc.method, tc.path, tc.body, w.Code, w.Body, tc.status, tc.contains)
		}
	}
}
