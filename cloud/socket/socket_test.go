package ws_test

import (
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fasthttp/websocket"
	"github.com/gofiber/fiber/v2"
	hermes "github.com/realTristan/hermes"
	ws "github.com/realTristan/hermes/cloud/socket"
)

// serve starts a server on a random port and returns its address.
func serve(t *testing.T, config ...ws.Config) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	if len(config) > 0 {
		ws.SetRouterWithConfig(app, hermes.InitCache(), config[0])
	} else {
		ws.SetRouter(app, hermes.InitCache())
	}

	go func() { _ = app.Listener(listener) }()

	t.Cleanup(func() { _ = app.ShutdownWithTimeout(time.Second) })

	return "ws://" + listener.Addr().String()
}

// connect connects to the server. The previous connection might
// still be closing, so it's tried more than once.
func connect(t *testing.T, addr string) *websocket.Conn {
	t.Helper()

	for i := 0; ; i++ {
		conn, _, err := websocket.DefaultDialer.Dial(addr+"/ws/hermes", nil)
		if err == nil {
			t.Cleanup(func() { conn.Close() })

			return conn
		} else if i == 20 {
			t.Fatalf("connecting: %v", err)
		}

		time.Sleep(25 * time.Millisecond)
	}
}

// send sends a message, and decodes the response.
func send(t *testing.T, conn *websocket.Conn, message string) any {
	t.Helper()

	if err := conn.WriteMessage(websocket.TextMessage, []byte(message)); err != nil {
		t.Fatalf("%s: %v", message, err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("%s: %v", message, err)
	}

	var response any
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatalf("%s: invalid response %q: %v", message, data, err)
	}

	return response
}

func b64(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func success(data any) any {
	return map[string]any{"success": true, "data": data}
}

func TestFunctions(t *testing.T) {
	conn := connect(t, serve(t))
	user := map[string]any{"name": "tristan simpson", "age": 17.0}
	value := b64(`{"name":{"$hermes.full_text":true,"$hermes.value":"tristan simpson"},"age":17}`)

	for _, test := range []struct {
		message string
		want    any
	}{
		// Sequencing the indices without an index doesn't do anything
		{`{"function":"ft.indices.sequence"}`, success(nil)},
		{`{"function":"ft.isinitialized"}`, success(false)},
		{`{"function":"ft.init","maxbytes":-1,"maxsize":-1,"minwordlength":3}`, success(nil)},
		{`{"function":"ft.isinitialized"}`, success(true)},
		{`{"function":"cache.set","key":"user_id","value":"` + value + `"}`, success(nil)},
		{`{"function":"cache.exists","key":"user_id"}`, success(true)},
		{`{"function":"cache.length"}`, success(1.0)},
		{`{"function":"cache.get","key":"user_id"}`, user},
		{`{"function":"cache.get","key":"unknown"}`, nil},
		{`{"function":"cache.get.all"}`, map[string]any{"user_id": user}},
		{`{"function":"cache.keys"}`, []any{"user_id"}},
		{`{"function":"cache.values"}`, []any{user}},
		{`{"function":"ft.search","query":"tristan","strict":false,"limit":10}`, []any{user}},
		{`{"function":"ft.search","query":"  ","strict":false,"limit":10}`, map[string]any{"success": false, "error": "invalid query"}},
		{`{"function":"ft.search.oneword","query":"tristan","strict":true,"limit":10}`, []any{user}},
		{`{"function":"ft.search.values","query":"tristan","limit":10,"schema":"` + b64(`{"name":true}`) + `"}`, []any{user}},
		{`{"function":"ft.search.withkey","query":"tristan","key":"name","limit":10}`, []any{user}},
		{`{"function":"ft.maxbytes.set","maxbytes":-1}`, success(nil)},
		{`{"function":"ft.maxsize.set","maxsize":100}`, success(nil)},
		{`{"function":"ft.maxsize.set","maxsize":-1}`, success(nil)},
		{`{"function":"ft.storage"}`, map[string]any{"tristan": 1.0, "simpson": 1.0}},
		{`{"function":"ft.storage.length"}`, success(2.0)},
		{`{"function":"ft.minwordlength.set","minwordlength":8}`, success(nil)},
		{`{"function":"ft.storage.length"}`, success(0.0)},
		{`{"function":"ft.minwordlength.set","minwordlength":3}`, success(nil)},
		{`{"function":"ft.storage.length"}`, success(2.0)},
		{`{"function":"cache.delete","key":"user_id"}`, success(nil)},
		{`{"function":"ft.storage.length"}`, success(0.0)},
		{`{"function":"ft.clean"}`, success(nil)},
		{`{"function":"cache.clean"}`, success(nil)},
	} {
		if got := send(t, conn, test.message); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s = %v, want %v", test.message, got, test.want)
		}
	}

	// These have to be valid JSON
	for _, function := range []string{"cache.info", "cache.info.testing"} {
		res := send(t, conn, `{"function":"`+function+`"}`).(map[string]any)
		if data, ok := res["data"].(map[string]any); !ok || data["keys"] != 0.0 {
			t.Errorf("%s = %v", function, res)
		}
	}
}

func TestInvalidMessages(t *testing.T) {
	conn := connect(t, serve(t))
	for _, message := range []string{
		`invalid`,
		`{}`,
		`{"function":"unknown"}`,
		`{"function":"ft.search","query":"a","strict":false,"limit":1.5}`,
		`{"function":"ft.init","maxsize":1e300,"maxbytes":-1,"minwordlength":3}`,
		`{"function":"cache.set","key":"a","value":"!"}`,
		`{"function":"cache.set","key":"a","value":"` + b64(`"string"`) + `"}`,
	} {
		if res, ok := send(t, conn, message).(map[string]any); !ok || res["success"] != false || res["error"] == "" {
			t.Errorf("%s = %v", message, res)
		}
	}
	// The connection is still usable
	send(t, conn, `{"function":"cache.length"}`)
}

// TestInitWithNull used to make the next cache.set panic.
func TestInitWithNull(t *testing.T) {
	conn := connect(t, serve(t))
	send(t, conn, `{"function":"ft.init.json","maxbytes":-1,"maxsize":-1,"minwordlength":3,"json":"`+b64("null")+`"}`)

	if got := send(t, conn, `{"function":"cache.set","key":"a","value":"`+b64("{}")+`"}`); !reflect.DeepEqual(got, success(nil)) {
		t.Errorf("got %v", got)
	}
}

func TestReconnect(t *testing.T) {
	addr := serve(t)

	// Only one connection is allowed at a time
	conn := connect(t, addr)
	send(t, conn, `{"function":"cache.length"}`)

	if _, res, err := websocket.DefaultDialer.Dial(addr+"/ws/hermes", nil); err == nil {
		t.Error("connected twice")
	} else if res == nil || res.StatusCode != http.StatusLocked {
		t.Errorf("got response %v, %v", res, err)
	}

	// Close the connection without a close message
	conn.NetConn().(*net.TCPConn).SetLinger(0)
	conn.Close()
	conn = connect(t, addr)
	send(t, conn, `{"function":"cache.length"}`)
	conn.Close()

	// A failed upgrade doesn't lock out the next connection
	if _, _, err := websocket.DefaultDialer.Dial(addr+"/ws/unknown", nil); err == nil {
		t.Error("connected to an unknown path")
	}

	send(t, connect(t, addr), `{"function":"cache.length"}`)
}

// originHeader returns the headers that a browser sends. The ones that are empty are left out.
func originHeader(addr string, origin string, host string) http.Header {
	header := http.Header{}
	if origin != "" {
		header.Set("Origin", strings.Replace(origin, "HOST", strings.TrimPrefix(addr, "ws://"), 1))
	}

	if host != "" {
		header.Set("Host", host)
	}

	return header
}

func TestAllowedOrigins(t *testing.T) {
	for _, test := range []struct {
		name    string
		allowed []string
		origin  string // HOST is replaced by the address of the server
		host    string // The Host header, or the address of the server if it's empty
		ok      bool
	}{
		{"no origin", nil, "", "", true},
		{"same host", nil, "http://HOST", "", true},
		{"localhost", nil, "http://localhost:3000", "localhost:3000", true},
		{"domain that points to this computer", nil, "http://evil.com:3000", "evil.com:3000", false},
		{"allowed domain behind a proxy", []string{"https://example.com"}, "https://example.com", "example.com", true},
		{"other website", nil, "https://example.com", "", false},
		{"other port", nil, "http://127.0.0.1:1", "", false},
		{"null", nil, "null", "", false},
		{"allowed website", []string{"https://example.com"}, "https://example.com", "", true},
		{"website that isn't allowed", []string{"https://example.com"}, "https://example.com.evil.com", "", false},
		{"allow everything", []string{"*"}, "https://example.com", "", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			addr := serve(t, ws.Config{AllowedOrigins: test.allowed})
			header := originHeader(addr, test.origin, test.host)

			conn, res, err := websocket.DefaultDialer.Dial(addr+"/ws/hermes", header)
			if err == nil {
				defer conn.Close()
			}

			if (err == nil) != test.ok {
				t.Fatalf("got error %v", err)
			}

			if !test.ok && (res == nil || res.StatusCode != http.StatusForbidden) {
				t.Errorf("got response %v", res)
			}
		})
	}
}

func TestMaxMessageSize(t *testing.T) {
	addr := serve(t, ws.Config{MaxMessageSize: 100})
	conn := connect(t, addr)
	send(t, conn, `{"function":"cache.length"}`)

	// Too big, so the connection is closed
	if err := conn.WriteMessage(websocket.TextMessage, make([]byte, 101)); err != nil {
		t.Fatal(err)
	}

	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
		t.Errorf("got error %v", err)
	}

	conn.Close()
	send(t, connect(t, addr), `{"function":"cache.length"}`)
}
