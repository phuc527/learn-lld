package twitter

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAPI(t *testing.T) {
	mux := http.NewServeMux()
	New([]User{{"a", "A"}, {"b", "B"}}, time.Now).Routes(mux)

	// Chạy lần lượt trên cùng một server, nên thứ tự có ý nghĩa.
	for _, tc := range []struct {
		method, path, body string
		status             int
		contains           string
	}{
		{"GET", "/a/feed", "", 200, `{"tweets":[],"nextBefore":0,"cost":{"lists":1,"tweets":0}}`},
		{"GET", "/x/feed", "", 404, "Không có người dùng"},
		{"GET", "/x/people", "", 404, "Không có người dùng"},
		{"GET", "/a/feed?strategy=magic", "", 400, "pull hoặc push"},
		{"GET", "/a/feed?before=abc", "", 400, "không hợp lệ"},
		{"GET", "/a/feed?before=-1", "", 400, "không hợp lệ"},
		{"GET", "/a/feed?limit=0", "", 400, "không hợp lệ"},
		{"GET", "/a/feed?limit=51", "", 400, "không hợp lệ"},
		{"POST", "/b/tweets", `{"text":" chào "}`, 201, `"text":"chào"`},
		{"POST", "/b/tweets", `{"text":""}`, 400, "1 đến 280"},
		{"POST", "/b/tweets", `{"text":5}`, 400, "không hợp lệ"},
		{"PUT", "/a/following/b", "", 200, `{"id":"b","name":"B","followers":1,"following":true}`},
		{"PUT", "/a/following/a", "", 400, "chính mình"},
		{"PUT", "/a/following/x", "", 404, "Không có người dùng"},
		{"GET", "/a/feed?strategy=push", "", 200, `"author":{"id":"b","name":"B"},"text":"chào"`},
		{"DELETE", "/a/tweets/1", "", 403, "tweet của mình"},
		{"DELETE", "/b/tweets/abc", "", 400, "không hợp lệ"},
		{"DELETE", "/b/tweets/1", "", 204, ""},
		{"DELETE", "/b/tweets/1", "", 204, ""},
		{"DELETE", "/a/following/b", "", 200, `"followers":0,"following":false}]`},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(tc.method, "/api/users"+tc.path, strings.NewReader(tc.body)))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s %s %s = %d %s; cần %d có %q",
				tc.method, tc.path, tc.body, w.Code, w.Body, tc.status, tc.contains)
		}
	}
}
