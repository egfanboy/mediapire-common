package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouteCORS(t *testing.T) {
	router := NewRouter()
	base := NewV1RouteBuilder().
		SetMethod(http.MethodGet, http.MethodOptions).
		SetReturnCode(http.StatusOK).
		SetHandler(func(r *http.Request, _ RouteParams) (interface{}, error) {
			if r.Method == http.MethodOptions {
				t.Error("preflight reached the route handler")
			}
			return "ok", nil
		})

	private := base.SetCORS(false)
	base.SetPath("/default").Build(router)
	private.SetPath("/private").Build(router)
	private.SetCORS(true).SetPath("/public").Build(router)

	for _, tc := range []struct {
		method   string
		path     string
		wantCORS bool
		wantBody string
	}{
		{http.MethodGet, "/default", true, `"ok"`},
		{http.MethodOptions, "/default", true, ""},
		{http.MethodGet, "/private", false, `"ok"`},
		{http.MethodOptions, "/private", false, ""},
		{http.MethodGet, "/public", true, `"ok"`},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/v1"+tc.path, nil)
			req.Header.Set("Origin", "https://example.com")
			if tc.method == http.MethodOptions {
				req.Header.Set("Access-Control-Request-Method", http.MethodGet)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK || rec.Body.String() != tc.wantBody {
				t.Errorf("got %d %q, want 200 %q", rec.Code, rec.Body.String(), tc.wantBody)
			}
			for header, want := range map[string]string{
				"Access-Control-Allow-Origin":  "*",
				"Access-Control-Allow-Headers": "Origin, X-Requested-With, Content-Type, Accept, Authorization",
				"Access-Control-Allow-Methods": "DELETE, GET, POST, PUT, PATCH",
			} {
				if !tc.wantCORS {
					want = ""
				}
				if got := rec.Header().Get(header); got != want {
					t.Errorf("%s = %q, want %q", header, got, want)
				}
			}
		})
	}
}
