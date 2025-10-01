package driver

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_muxHandler(t *testing.T) {
	type testCase struct {
		name          string
		endpoint      string
		body          map[string]any
		expectedKey   string
		expectedValue any
		d             driver
	}

	cases := []testCase{
		{
			name:          "startLogging-driverOK-validBody",
			endpoint:      "/LogDriver.StartLogging",
			body:          map[string]any{},
			expectedKey:   "Err",
			expectedValue: "errRet return",
			d:             newMockDriver(t, true),
		},
		{
			name:          "stopLogging-driverOK-validBody",
			endpoint:      "/LogDriver.StartLogging",
			body:          map[string]any{},
			expectedKey:   "Err",
			expectedValue: "errRet return",
			d:             newMockDriver(t, true),
		},
		{
			name:          "capabilities-driverOK-validBody",
			endpoint:      httpRouteCapabilities,
			body:          nil,
			expectedKey:   "ReadLogs",
			expectedValue: false,
			d:             newMockDriver(t, true),
		},
		{
			name:          "pluginActivate-driverOK-validBody",
			endpoint:      httpRoutePluginActivate,
			body:          nil,
			expectedKey:   "Implements",
			expectedValue: []string{"LogDriver"},
			d:             newMockDriver(t, true),
		},
	}

	for _, c := range cases {
		mux := muxHandler(c.d)

		buf := &bytes.Buffer{}

		if c.body != nil {
			require.Nil(t, json.NewEncoder(buf).Encode(c.body), "could not encode body")
		}

		r := httptest.NewRequest(http.MethodPost, c.endpoint, buf)
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, r)

		response := w.Result()

		body := map[string]any{}

		require.Nilf(t, json.NewDecoder(response.Body).Decode(&body), "non-json response, expected map[string]string")

		val, ok := body[c.expectedKey]
		assert.Truef(t, ok, "'%s' key not found in response", c.expectedKey)
		assert.Equalf(t, ok, true, "unexpected '%s' value, got:'%s', want '%s'", c.expectedKey, val, c.expectedValue)

		t.Cleanup(func() {
			response.Body.Close()
		})
	}
}

type mock struct {
	errRet bool
}

func (m *mock) startLogging(string, contextInfo) error {
	if m.errRet {
		return errors.New("errRet return")
	}
	return nil
}

func (m *mock) stopLogging(string) error {
	if m.errRet {
		return errors.New("errRet return")
	}
	return nil

}

func newMockDriver(t *testing.T, errReturn bool) driver {
	t.Helper()
	return &mock{errReturn}
}
