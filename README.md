# Hermes ![Stars](https://img.shields.io/github/stars/realTristan/hermes?color=brightgreen) ![Watchers](https://img.shields.io/github/watchers/realTristan/hermes?label=Watchers)
![The Hermes website, with an example of the cache](.github/website.webp)

# How to contribute
Hermes is still in development. The best ways to help are adding test cases and benchmarks, or making it faster and lighter on memory.

## Hermes Go
Direct access to the hermes cache/nocache functions.
```
go get github.com/realTristan/hermes
```

## Hermes Cloud
Access the hermes cache functions via websocket.

### Python
Run this after cloning the repository.
```
pip install ./cloud/wrappers/python
```

# Running it locally
You need [Go](https://go.dev/dl/) 1.21 or newer. Hermes uses Go 1.27, which older versions download by themselves.
```
git clone https://github.com/realTristan/hermes.git
cd hermes
```

Build everything and run the tests. `./...` doesn't include the server, because it's a separate module.
```
go build ./... ./cloud/app/server/...
go test ./... ./cloud/app/server/...
```
Add `-race` to check for data races. This needs a C compiler.

Run the benchmarks with the dataset in testing/data
```
go test -run '^$' -bench . . ./nocache
```

Run an example. It has to be started from its own folder, because the path to the dataset is relative.
```
cd examples/basic
go run .
```

Start the websocket server on port 3000 from the main folder. Clients connect to ws://localhost:3000/ws/hermes, one at a time. The data is only stored in memory, so it's gone once the server stops.
```
go run ./cloud/app/server serve -p 3000
```

The website is in its own folder, and needs [Node.js](https://nodejs.org). Its README shows how to run it.

# Security
The websocket and HTTP servers don't have any authentication. Anyone who can connect to them can read, change and delete everything in the cache, so don't expose them to the internet without putting your own authentication in front of them.

- The server only listens on 127.0.0.1, so other computers can't connect. Use `-host 0.0.0.0` to let them. The docker image does this, but docker-compose only publishes the port on 127.0.0.1.
- Websites can only connect to the websocket if they're on the same host as the server, because browsers would otherwise let any website connect to a server on your computer. If the connection is to a loopback address like 127.0.0.1, then the website also has to be on `localhost` or a loopback address, because any website can point its domain there. The server can't check that in docker, or if you connect using another address. To allow others, use `socket.SetRouterWithConfig` with `AllowedOrigins`. This is also needed if a proxy on the same computer is in front of the server, or if one changes the Host header. Clients that aren't browsers aren't affected.
- A websocket message can be up to 32MB. Use `MaxMessageSize` to change this. For the HTTP API, use the `BodyLimit` and `ReadBufferSize` settings from fiber. It reads the values from the url, so they have to fit in `ReadBufferSize`, which is 4KB by default.
- The server closes connections that take over 10 seconds to send their request, or 30 seconds to receive a websocket response. If you use your own fiber app, set its `ReadTimeout`.
- The HTTP API doesn't check which website a request comes from. If you use it, add fiber's CSRF or your own authentication middleware before calling `api.SetRoutes`.

# What is Hermes?
Hermes is an extremely fast full-text search and caching framework written in Go. There are two versions:
- **With-Cache** stores keys and values that you can set, get and delete at any time.
- **NoCache** loads an array or a JSON file once, and only searches it.

With the dataset from the benchmarks below, searching for a word takes a few µs with either one. Phrases take longer. `SearchValues`, `SearchWithKey` and words with punctuation like `student's` check every value, so they take milliseconds.

# Example of NoCache
If you want to use only the full-text-search features, then import `hermes/nocache`, and load the data from a .json file or an array of maps. NoCache loads faster and uses less memory than the With-Cache algorithm, but you can't update the data.

A query with one word returns the entries that have a word containing it, or that exact word if Strict is true. A query with more than one word, or with punctuation like in `student's`, returns the entries that have a value containing the entire query. If there's more than one word, then the first one has to be a full word. The maps that are returned are the ones that Hermes stores, so don't modify them. This is the same for both algorithms.

## Code
```go
package main

import (
  "fmt"

  hermes "github.com/realTristan/hermes/nocache"
)

func main() {
  // Initialize the full-text cache, MinWordLength: 3
  ft, err := hermes.InitWithJson("data.json", 3)
  if err != nil {
    panic(err)
  }

  // Search for a word in the cache
  res, err := ft.Search(hermes.SearchParams{
    Query:  "tristan",
    Limit:  100,
    Strict: false,
  })
  if err != nil {
    panic(err)
  }

  fmt.Println(res)
}
```

### Benchmarks
```
Dataset Map Entries: 4,115
Dataset Total Words: 208,092
Dataset Map Size: ≈ 2.3MB
CPU: Intel Xeon @ 2.30GHz, median of 10 runs

Query: Computer, Limit: 100, Strict: False => 3.4µs
Query: Computer, Limit: 100, Strict: True => 1.2µs
```

### data.json
Used with hermes.InitWithJson(). Only the values with `$hermes.full_text` are added to the index. In Go, use hermes.WithFT() to create them for hermes.InitWithMapSlice().
```json
[
  {
    "id": 1,
    "name": {
      "$hermes.full_text": true,
      "$hermes.value": "Tristan Simpson"
    }
  }
]
```

# With-Cache Example
The with-cache algorithm lets you set and delete data at any time. It uses more memory than the no-cache algorithm, because it uses a map to store the data and not an array. Import hermes directly to use the with-cache features.

A key can only be set once. To change a value, delete the key before setting it again.

## Code
```go
package main

import (
  "fmt"

  hermes "github.com/realTristan/hermes"
)

func main() {
  // Initialize the cache
  cache := hermes.InitCache()

  // MaxSize: 10, MaxBytes: -1 (no limit), MinWordLength: 3
  if err := cache.FTInit(10, -1, 3); err != nil {
    panic(err)
  }

  // Set the value in the cache
  if err := cache.Set("user_id", map[string]any{
    "name": cache.WithFT("tristan"),
    "age":  17,
  }); err != nil {
    panic(err)
  }

  // Search for a word in the cache and print the result
  result, err := cache.Search(hermes.SearchParams{
    Query:  "tristan",
    Limit:  100,
    Strict: false,
  })
  if err != nil {
    panic(err)
  }

  fmt.Println(result)
}
```

### Benchmarks
```
Dataset Map Entries: 4,115
Dataset Total Words: 208,092
Dataset Map Size: ≈ 2.3MB
CPU: Intel Xeon @ 2.30GHz, median of 10 runs

Query: Computer, Limit: 100, Strict: False => 3.8µs
Query: Computer, Limit: 100, Strict: True => 1.2µs
```

### data.json
Used with cache.FTInitWithJson(). Only the values with `$hermes.full_text` are added to the index. In Go, use cache.WithFT() to create them.
```json
{
  "user_id": {
    "age": 17,
    "name": {
      "$hermes.full_text": true,
      "$hermes.value": "Tristan Simpson"
    }
  }
}
```

# Memory
This is how much memory the dataset in testing/data uses, compared to the version before the index was changed to a single byte slice with 32-bit ids.

| | With-Cache | No-Cache |
| --- | --- | --- |
| Everything, after loading | 9.1MB => 5.6MB | 7.6MB => 4.9MB |
| Only the full-text index | 4.9MB => 1.5MB | 3.8MB => 1.1MB |
| Highest while loading | 26MB => 12MB | 24MB => 11MB |

To measure it yourself, run
```
go test -run '^$' -bench Memory -benchtime 3x . ./nocache
```

# Hermes Cloud App
[Running it locally](#running-it-locally) shows how to start the server. To use your own fiber app instead:
```go
package main

import (
  "github.com/gofiber/fiber/v2"
  hermes "github.com/realTristan/hermes"
  socket "github.com/realTristan/hermes/cloud/socket"
)

func main() {
  // Cache and fiber app
  cache := hermes.InitCache()
  app := fiber.New()

  // Set the router
  socket.SetRouter(app, cache)

  // Listen on port 3000
  app.Listen("localhost:3000")
}
```

# Websocket API
Send a JSON object with the name of the function and its parameters to `ws://localhost:3000/ws/hermes`. The clients take turns: another one can only connect once the current one disconnects.
```json
{
  "function": "ft.search",
  "query": "tristan",
  "strict": false,
  "limit": 100
}
```

`value`, `json`, and `schema` are JSON objects that are encoded using base64. All the other parameters are plain strings, numbers, and booleans. If there's an error, then every function responds with
```json
{
  "success": false,
  "error": "invalid query"
}
```

The functions in these tables that return `data` respond with `{"success": true, "data": ...}`. The other ones respond with only the JSON value from the table.

## Cache
| Function | Parameters | Response | About |
| --- | --- | --- | --- |
| `cache.set` | `key`, `value` | data: null | Set a value in the cache. The key can't be in the cache already. |
| `cache.delete` | `key` | data: null | Delete a key and its value from the cache. |
| `cache.get` | `key` | object | Get the value of a key. The response is null if the key doesn't exist. |
| `cache.get.all` | | object with objects | Get all of the keys and values in the cache. |
| `cache.keys` | | array of strings | Get all of the keys in the cache. |
| `cache.values` | | array of objects | Get all of the values in the cache. |
| `cache.length` | | data: number | Get the amount of keys stored in the cache. |
| `cache.exists` | `key` | data: boolean | Get whether a key exists in the cache. |
| `cache.clean` | | data: null | Clean all the data in the cache, and full-text storage. |
| `cache.info` | | data: object | Get the cache and full-text storage statistics. |
| `cache.info.testing` | | data: object | The same as cache.info, with everything that's stored. |

## Full-Text
| Function | Parameters | Response | About |
| --- | --- | --- | --- |
| `ft.init` | `maxsize`, `maxbytes`, `minwordlength` | data: null | Initialize the full-text cache. Use -1 for no limit. |
| `ft.init.json` | `maxsize`, `maxbytes`, `minwordlength`, `json` | data: null | Initialize the full-text cache, and add an object with keys and values to it. |
| `ft.clean` | | data: null | Clean all of the data in the full-text storage. |
| `ft.isinitialized` | | data: boolean | Get whether the full-text storage has been initialized. |
| `ft.search` | `query`, `strict`, `limit` | array of objects | Search for a query in the full-text storage. |
| `ft.search.oneword` | `query`, `strict`, `limit` | array of objects | Search for a single word in the full-text storage. |
| `ft.search.values` | `query`, `limit`, `schema` | array of objects | Search in the cache data values. (Slower) The schema has the fields to search in, for example `{"name": true}`. |
| `ft.search.withkey` | `query`, `key`, `limit` | array of objects | Search in one field of the cache data values. This is a key of the values, and not a cache key. |
| `ft.maxsize.set` | `maxsize` | data: null | Set the maximum amount of words in the full-text storage. |
| `ft.maxbytes.set` | `maxbytes` | data: null | Set the maximum full-text storage size in bytes. |
| `ft.minwordlength.set` | `minwordlength` | data: null | Set the minimum length of the words in the full-text storage. |
| `ft.storage` | | object | Get the words in the full-text storage, with the indices of their values. |
| `ft.storage.size` | | data: number | Get the current full-text storage size in bytes. |
| `ft.storage.length` | | data: number | Get the current amount of words in the full-text storage. |
| `ft.indices.sequence` | | data: null | Sequence the full-text storage indices. |

# HTTP API
`api.SetRoutes` from `github.com/realTristan/hermes/cloud/api` adds the same functions to a fiber app. The paths are in [routes.go](cloud/api/routes.go), and the parameters are in the url. The responses are the same as the ones from the websocket.
```
curl -X POST 'http://localhost:3000/ft/init?maxsize=-1&maxbytes=-1&minwordlength=3'
curl 'http://localhost:3000/ft/search?query=tristan&strict=false&limit=100'
```

# To-do
- More documentation
- Wrappers for other languages

# License
MIT License, see [LICENSE](LICENSE).
