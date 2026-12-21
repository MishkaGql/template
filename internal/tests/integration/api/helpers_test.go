package api_test

import (
	"fmt"
	"io/fs"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gkampitakis/go-snaps/match"
	"github.com/gkampitakis/go-snaps/snaps"
	"github.com/google/uuid"
	"gotest.tools/v3/assert"
)

var responseSnaps = snaps.WithConfig(
	snaps.Dir("testdata/response"),
	snaps.JSON(snaps.JSONConfig{Indent: "  ", SortKeys: true}),
	snaps.Update(false),
)

func matchUUID(path, want string) match.JSONMatcher {
	return match.Custom(path, func(value any) (any, error) {
		id, _ := value.(string)
		parsed, err := uuid.Parse(id)
		if err != nil || parsed == uuid.Nil || parsed.String() != id {
			return nil, fmt.Errorf("expected a nonzero UUID, got %v", value)
		}
		if want != "" && id != want {
			return nil, fmt.Errorf("expected UUID %s, got %s", want, id)
		}
		return "<UUID>", nil
	})
}

func matchTimestamp(value any) (any, error) {
	raw, _ := value.(string)
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil || parsed.IsZero() || parsed.UTC().Format(time.RFC3339Nano) != raw {
		return nil, fmt.Errorf("expected a nonzero RFC3339 timestamp in UTC, got %v", value)
	}
	return "<RFC3339 UTC>", nil
}

func readJSON(t *testing.T, name string) string {
	t.Helper()

	data, err := fs.ReadFile(os.DirFS("testdata"), name)
	assert.NilError(t, err)
	return string(data)
}

func withTripID(path, id string) string {
	return strings.ReplaceAll(path, "{tripId}", url.PathEscape(id))
}

func (f *fixture) sendRequest(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)

	return w
}
