package main

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/soulteary/modelscope-open-world/internal/user"
)

func TestConnect(t *testing.T) {
	const jsonType = "application/json; charset=utf-8"
	for _, tc := range []struct {
		method, path, cookie string
		code                 int
		contentType, body    string
	}{
		{"GET", connectPath, "", 401, jsonType, `{"message":"Unauthorized"}`},
		{"GET", connectPath, "session=valid", 200, jsonType, `{"message":"Welcome","user":"Ada \u0026 Grace"}`},
		{"GET", connectPath, "session=expired", 500, jsonType, `{"message":"expired"}`},
		{"POST", connectPath, "", 404, "text/plain", "404 page not found"},
		{"HEAD", connectPath, "", 404, "text/plain", "404 page not found"},
		{"GET", connectPath + "/?a=b", "", 301, "text/html; charset=utf-8", ""},
	} {
		t.Run(tc.method+tc.path+tc.cookie, func(t *testing.T) {
			called := false
			h := newHandler(func(cookie string) (user.Info, error) {
				called = true
				if cookie != tc.cookie {
					t.Fatalf("unexpected cookie %q", cookie)
				}
				if cookie == "session=expired" {
					return user.Info{}, errors.New("expired")
				}
				return user.Info{Name: "Ada & Grace"}, nil
			})
			r := httptest.NewRequest(tc.method, tc.path, nil)
			r.Header.Set("Cookie", tc.cookie)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.code || w.Header().Get("Content-Type") != tc.contentType || (tc.body != "" && w.Body.String() != tc.body) || called != (tc.cookie != "") {
				t.Fatalf("%d %v %q, called=%v", w.Code, w.Header(), w.Body.String(), called)
			}
			if tc.code == 301 && w.Header().Get("Location") != connectPath+"?a=b" {
				t.Fatal(w.Header())
			}
		})
	}
}
