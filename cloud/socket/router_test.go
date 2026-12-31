package ws

import (
	"encoding/json"
	"slices"
	"testing"

	hermes "github.com/realTristan/hermes"
)

// FuzzHandleMessage makes sure that no message can cause a panic or an invalid response.
func FuzzHandleMessage(f *testing.F) {
	for function := range Functions {
		for _, params := range []string{
			``,
			`,"key":"name","value":"eyJuYW1lIjp7IiRoZXJtZXMuZnVsbF90ZXh0Ijp0cnVlLCIkaGVybWVzLnZhbHVlIjoiYSBiIn19"`,
			`,"key":"name","query":"a b","strict":false,"limit":10,"schema":"eyJuYW1lIjp0cnVlfQ=="`,
			`,"key":"name","query":" ","strict":true,"limit":-1e300,"schema":"bnVsbA=="`,
			`,"maxsize":-1,"maxbytes":-1,"minwordlength":-1,"json":"bnVsbA=="`,
			`,"maxsize":1e300,"maxbytes":1,"minwordlength":0,"json":"e30="`,
		} {
			f.Add([]byte(`{"function":"` + function + `"` + params + `}`))
		}
	}

	f.Add([]byte(`null`))
	f.Add([]byte(`[]`))
	f.Fuzz(func(t *testing.T, msg []byte) {
		cache := hermes.InitCache()
		// Use every message with and without a full-text index
		for _, m := range [][]byte{msg, []byte(`{"function":"ft.init","maxsize":-1,"maxbytes":-1,"minwordlength":1}`), msg, msg} {
			if res := handleMessage(slices.Clone(m), cache); !json.Valid(res) {
				t.Fatalf("%s: invalid response %q", m, res)
			}
		}
	})
}
