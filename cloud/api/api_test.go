package api_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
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
		{"POST", "/ft/maxsize", url.Values{"maxsize": {"abc"}}, false},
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

	if res, ok := request(t, app, "GET", "/cache/get/all", nil).(map[string]any); !ok || len(res) != 0 {
		t.Errorf("/cache/get/all = %v", res)
	}
}
