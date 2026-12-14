package incidents

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// A failed setup answers 500 and is not kept, so a later request retries.
func TestFailedSetupIsRetried(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://nobody@127.0.0.1:1/none?connect_timeout=1&sslmode=disable")
	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		Handle(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("request %d: got %d", i, rec.Code)
		}
		if server != nil {
			t.Fatalf("request %d: a failed setup was kept", i)
		}
	}
}

func TestEnvFallback(t *testing.T) {
	t.Setenv("SURVEY_TEST_VAR", "")
	if env("SURVEY_TEST_VAR", "x") != "x" {
		t.Error("fallback not used")
	}
	t.Setenv("SURVEY_TEST_VAR", "y")
	if env("SURVEY_TEST_VAR", "x") != "y" {
		t.Error("value not read")
	}
}
