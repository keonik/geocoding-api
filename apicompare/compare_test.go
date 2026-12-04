// Package apicompare checks two builds answer the main endpoints identically; scripts/api-compare.sh runs it.
package apicompare

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"testing"
	"time"
)

var requests = []struct {
	method, path, body string
	status             int
}{
	{"GET", "/api/v1/coverage", "", 200},
	{"GET", "/api/v1/coverage?state=OH", "", 200},
	{"GET", "/api/v1/geocode/43215", "", 200},
	{"GET", "/api/v1/geocode/99999", "", 404},
	{"GET", "/api/v1/geocode/abc", "", 400},
	{"POST", "/api/v1/geocode/batch", `{"items":[{"id":"a","zip_code":"43215"},{"id":"b","zip_code":"00000"},{"id":"c","query":"Columbus, OH"}]}`, 200},
	{"GET", "/api/v1/reverse?lat=39.9612&lng=-82.9988", "", 200},
	{"POST", "/api/v1/reverse/batch", `{"items":[{"id":"a","lat":39.9612,"lng":-82.9988},{"id":"b","lat":0,"lng":0}]}`, 200},
	{"GET", "/api/v1/enrich?lat=39.9612&lng=-83.0007", "", 200},
	{"GET", "/api/v1/enrich?lat=abc&lng=-83", "", 400},
	{"POST", "/api/v1/address/validate", `{"address":"100 N High St, Columbus, OH 43215"}`, 200},
	{"GET", "/api/v1/search?city=Columbus&state=OH&limit=5", "", 200},
	{"GET", "/api/v1/distance/43215/10001", "", 200},
	{"GET", "/api/v1/nearby/43215?radius=5&limit=10", "", 200},
	{"GET", "/api/v1/proximity/43215/43085?radius=20", "", 200},
	{"GET", "/api/v1/addresses?city=Columbus&limit=3", "", 200},
	{"GET", "/api/v1/counties", "", 200},
	{"GET", "/api/v1/cities?city=Columbus&state=OH&limit=3", "", 200},
	{"GET", "/api/v1/cities/zips?city=Columbus&state=OH", "", 200},
	{"GET", "/api/v1/states/OH", "", 200},
	{"GET", "/api/v1/states/OH/boundary", "", 200},
	{"GET", "/api/v1/states?region=Midwest", "", 200},
	{"GET", "/api/v1/states/lookup?lat=39.9612&lng=-82.9988", "", 200},
}

// Each build loads its own database, so these record when that load or request ran.
var runTimes = map[string]bool{"created_at": true, "updated_at": true, "generated_at": true}

var client = &http.Client{Timeout: 30 * time.Second}

func TestBuildsAnswerTheSame(t *testing.T) {
	base, branch := os.Getenv("BASE_URL"), os.Getenv("NEW_URL")
	if base == "" || branch == "" {
		t.Skip("BASE_URL and NEW_URL not set")
	}
	baseKey, branchKey := apiKey(t, base), apiKey(t, branch)

	for _, r := range requests {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			mainStatus, mainBody := call(t, base, r.method, r.path, r.body, "X-API-Key", baseKey)
			branchStatus, branchBody := call(t, branch, r.method, r.path, r.body, "X-API-Key", branchKey)
			if mainStatus != branchStatus {
				t.Fatalf("status: main %d, branch %d", mainStatus, branchStatus)
			}
			mainBody, branchBody = withoutRunTimes(mainBody), withoutRunTimes(branchBody)
			if !reflect.DeepEqual(mainBody, branchBody) {
				m, _ := json.MarshalIndent(mainBody, "", " ")
				b, _ := json.MarshalIndent(branchBody, "", " ")
				t.Fatalf("body differs\nmain:   %s\nbranch: %s", m, b)
			}
			if mainStatus != r.status {
				t.Fatalf("both builds answered %d, want %d: %v", mainStatus, r.status, mainBody)
			}
		})
	}
}

// withoutRunTimes replaces run timestamps with a marker, so their presence and format still compare.
func withoutRunTimes(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if s, ok := val.(string); ok && runTimes[k] {
				if _, err := time.Parse(time.RFC3339Nano, s); err == nil {
					x[k] = "<run time>"
				}
				continue
			}
			x[k] = withoutRunTimes(val)
		}
	case []any:
		for i := range x {
			x[i] = withoutRunTimes(x[i])
		}
	}
	return v
}

func apiKey(t *testing.T, server string) string {
	t.Helper()
	email := fmt.Sprintf("compare-%d@example.com", time.Now().UnixNano())
	creds := fmt.Sprintf(`{"email":%q,"password":"compare-password-1","name":"API compare"}`, email)
	if s, b := call(t, server, "POST", "/api/v1/auth/register", creds, "", ""); s >= 300 {
		t.Fatalf("register: %d %v", s, b)
	}
	s, login := call(t, server, "POST", "/api/v1/auth/login", creds, "", "")
	token := dig(login, "data", "token")
	if s != 200 || token == "" {
		t.Fatalf("login: %d %v", s, login)
	}
	_, created := call(t, server, "POST", "/api/v1/user/api-keys", `{"name":"compare","permissions":["*"]}`, "Authorization", "Bearer "+token)
	key := dig(created, "data", "key_string")
	if key == "" {
		t.Fatalf("no api key in %v", created)
	}
	return key
}

func call(t *testing.T, server, method, path, body, header, value string) (int, any) {
	t.Helper()
	req, err := http.NewRequest(method, server+path, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if header != "" {
		req.Header.Set(header, value)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return res.StatusCode, string(raw)
	}
	return res.StatusCode, v
}

func dig(v any, keys ...string) string {
	for _, k := range keys {
		m, ok := v.(map[string]any)
		if !ok {
			return ""
		}
		v = m[k]
	}
	s, _ := v.(string)
	return s
}
