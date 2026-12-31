package api_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"testing"

	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	"github.com/realTristan/hermes/cloud/api"
)

func request(t *testing.T, app *fiber.App, method string, path string, params url.Values) any {
	t.Helper()

	res, err := app.Test(httptest.NewRequest(method, path+"?"+params.Encode(), nil))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}

	var response any
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("%s %s: invalid response %q: %v", method, path, body, err)
	}

	return response
}

// TestSetKeys makes sure that the keys don't change once their request is
// done. Fiber reuses the memory that the query parameters are stored in.
func TestSetKeys(t *testing.T) {
	cache := hermes.InitCache()
	app := fiber.New()
	api.SetRoutes(app, cache)

	value := base64.StdEncoding.EncodeToString([]byte(`{"name":"tristan"}`))
	want := []string{}

	for i := 10; i < 30; i++ {
		key := fmt.Sprintf("key%d", i)
		want = append(want, key)
		request(t, app, "POST", "/cache/set", url.Values{"key": {key}, "value": {value}})
	}

	got := cache.Keys()
	sort.Strings(got)

	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got keys %v, want %v", got, want)
	}
}

func TestResponsesAreJSON(t *testing.T) {
	app := fiber.New()
	api.SetRoutes(app, hermes.InitCache())

	limits := url.Values{"maxsize": {"-1"}, "maxbytes": {"-1"}, "minwordlength": {"3"}}

	for _, test := range []struct {
		method, path string
		params       url.Values
		success      bool
	}{
		// The error message contains quotes
		{"POST", "/cache/set", url.Values{"key": {"a\"b"}, "value": {"e30="}}, true},
		{"POST", "/cache/set", url.Values{"key": {"a\"b"}, "value": {"e30="}}, false},
		{"POST", "/ft/init", limits, true},
		{"GET", "/cache/info", nil, true},
		{"GET", "/cache/info/testing", nil, true},
		{"POST", "/ft/minwordlength", url.Values{"minwordlength": {"2"}}, true},
		{"POST", "/ft/indices/sequence", nil, true},
	} {
		res, _ := request(t, app, test.method, test.path, test.params).(map[string]any)
		if res["success"] != test.success {
			t.Errorf("%s %s = %v", test.method, test.path, res)
		}
	}

	if res, ok := request(t, app, "GET", "/cache/get/all", nil).(map[string]any); !ok || len(res) != 1 {
		t.Errorf("/cache/get/all = %v", res)
	}
}

// TestInvalidParams checks that the errors are the same as the ones from the websocket.
func TestInvalidParams(t *testing.T) {
	app := fiber.New()
	api.SetRoutes(app, hermes.InitCache())

	for _, test := range []struct {
		params url.Values
		want   string
	}{
		{url.Values{"query": {"a"}, "strict": {"true"}, "limit": {"abc"}}, "invalid limit"},
		{url.Values{"query": {"a"}, "strict": {"true"}, "limit": {"1.5"}}, "invalid limit"},
		{url.Values{"query": {"a"}, "strict": {"maybe"}, "limit": {"1"}}, "invalid strict"},
	} {
		res, _ := request(t, app, "GET", "/ft/search", test.params).(map[string]any)
		if res["error"] != test.want {
			t.Errorf("%v = %v, want %q", test.params, res, test.want)
		}
	}
}

func TestContentType(t *testing.T) {
	app := fiber.New()
	api.SetRoutes(app, hermes.InitCache())

	res, err := app.Test(httptest.NewRequest("GET", "/cache/keys", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if got := res.Header.Get(fiber.HeaderContentType); got != fiber.MIMEApplicationJSONCharsetUTF8 {
		t.Errorf("the content type is %q", got)
	}
}

// FuzzRequest checks that every request gets a JSON response, no matter what the parameters are.
func FuzzRequest(f *testing.F) {
	const user = "eyJuYW1lIjp7IiRoZXJtZXMuZnVsbF90ZXh0Ijp0cnVlLCIkaGVybWVzLnZhbHVlIjoiYSBiIn19"

	f.Add("POST", "/cache/set", "key=a&value="+user)
	f.Add("GET", "/cache/get", "key=%ff")
	f.Add("GET", "/ft/search", "query=a+b&limit=10&strict=false")
	f.Add("GET", "/ft/search/values", "query=a&limit=-1&schema=bnVsbA==")
	f.Add("GET", "/ft/search/withkey", "query=a&key=name&limit=1")
	f.Add("POST", "/ft/init/json", "maxsize=1&maxbytes=1&minwordlength=-1&json=bnVsbA==")
	f.Add("POST", "/ft/minwordlength", "minwordlength=99999999999999999999")

	f.Fuzz(func(t *testing.T, method string, path string, query string) {
		cache := hermes.InitCache()
		if err := cache.FTInit(-1, -1, 1); err != nil {
			t.Fatal(err)
		}

		app := fiber.New()
		api.SetRoutes(app, cache)

		req, err := http.NewRequest(method, "http://localhost"+path+"?"+query, nil)
		if err != nil {
			t.Skip()
		}

		// Requests that aren't valid HTTP are refused before they get to the handlers
		res, err := app.Test(req)
		if err != nil {
			t.Skip()
		}
		defer res.Body.Close()

		if res.StatusCode != http.StatusOK || path == "/dev/hermes" || method == http.MethodHead {
			t.Skip()
		}

		body, err := io.ReadAll(res.Body)
		if err != nil || !json.Valid(body) {
			t.Errorf("%s %s?%s: invalid response %q: %v", method, path, query, body, err)
		}
	})
}
