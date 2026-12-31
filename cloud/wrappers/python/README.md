# Hermes ![Stars](https://img.shields.io/github/stars/realTristan/Hermes?color=brightgreen) ![Watchers](https://img.shields.io/github/watchers/realTristan/Hermes?label=Watchers)
![banner](https://user-images.githubusercontent.com/75189508/230987049-665418b1-3576-49b7-861e-29036859ad8a.png)

# Hermes Go
Direct access to the hermes cache/nocache functions.
## Import
```
go get github.com/realTristan/hermes
```

# Hermes Cloud
Access the hermes cache functions via websocket.
## Python Install
```
pip install hermescloud
```
This needs Python 3.11 or newer.

## Example
Start a server first. The [main README](https://github.com/realTristan/hermes#running-it-locally) shows how to do that.
```python
from hermescloud import Cache

cache = Cache("localhost:3000")

# MaxBytes: -1 (no limit), MaxLength: -1 (no limit)
cache.ft_init(-1, -1)

# Set a value
cache.set("user_id", {"name": cache.with_ft("tristan"), "age": 17})

# Search for a value
print(cache.ft_search("tristan", False, 100, {"name": True}))
```

# What is Hermes?
Hermes is an extremely fast full-text search algorithm and caching system written in Go. It's designed for API implementations which can be used by wrappers in other languages.
Hermes has two notable algorithms. The first being the with-cache algorithm. When using the with-cache algorithm, you can set, get, store, etc. keys and values into the cache. The second
being a no-cache algorithm that reads data from a map, or json file, and uses and array to store the data. Both of these algorithms provide full-text search query times from 1µs to 300µs.

# Example of NoCache
If you want to use only the full-text-search features, then import hermes/nocache. Load the data using a .json file or array of maps. No Cache is much faster than the With-Cache algorithm, but you can't update the data.

A query with one word returns the entries that have a word containing it, or that exact word if Strict is true. A query with more than one word returns the entries that have a value containing the entire query, where the first word has to be a full word. The maps that are returned are the ones that Hermes stores, so don't modify them. This is the same for both algorithms.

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

Query: Computer, Limit: 100, Strict: False => 9.5µs
Query: Computer, Limit: 100, Strict: True => 1.1µs
```

### data.json
Used with hermes.InitWithJson()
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
The with-cache algorithm is slower than the no-cache algorithm. Why? Because the with-cache algorithm uses maps to store data and not an array. Import hermes directly to use the with-cache features.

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

Query: Computer, Limit: 100, Strict: False => 15.7µs
Query: Computer, Limit: 100, Strict: True => 4.7µs
```

### data.json
Used with cache.FTInitWithJson()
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

# Hermes Cloud App
## Install
```
Coming Soon
```

## Custom Implementation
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
If there's an error, then every function responds with
```go
{
  "success": false, 
  "error": string
}
```

## Cache

### [cache.set](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/set.go)

#### About
```
Set a value in the cache with the corresponding key.
```

#### Example Request
```go
{
  "function": "cache.set",
  "key": "user_id",
  "value": base64{
    "name": "tristan"
  }
}
```

#### Response
```go
{
  "success": true/false, 
  "data": nil
}
```

### [cache.delete](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/delete.go)

#### About
```
Delete the provided key, and the data correlated to it from the cache.
```

#### Example Request
```go
{
  "function": "cache.delete",
  "key": "user_id"
}
```

#### Response
```go
{
  "success": true/false, 
  "data": nil
}
```

### [cache.get](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/get.go)

#### About
```
Get data from the cache using a key. The response is null if the key doesn't exist.
```

#### Example Request
```go
{
  "function": "cache.get",
  "key": "user_id"
}
```

#### Response
```go
map[string]any
```

### [cache.get.all](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/get.go)

#### About
```
Get all of the keys and values in the cache.
```

#### Example Request
```go
{
  "function": "cache.get.all"
}
```

#### Response
```go
map[string]map[string]any
```

### [cache.keys](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/keys.go)

#### About
```
Get all of the keys in the cache.
```

#### Example Request
```go
{
  "function": "cache.keys"
}
```

#### Response
```go
[]string
```

### [cache.values](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/values.go)

#### About
```
Get all of the values in the cache.
```

#### Example Request
```go
{
  "function": "cache.values"
}
```

#### Response
```go
[]map[string]any
```

### [cache.length](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/length.go)

#### About
```
Get the amount of keys stored in the cache.
```

#### Example Request
```go
{
  "function": "cache.length"
}
```

#### Response
```go
{
  "success": true/false, 
  "data": int
}
```

### [cache.clean](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/clean.go)

#### About
```
Clean all the data in the cache, and full-text storage.
```

#### Example Request
```go
{
  "function": "cache.clean"
}
```

#### Response
```go
{
  "success": true/false, 
  "data": nil
}
```

### [cache.info](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/info.go)

#### About
```
Get the cache and full-text storage statistics.
```

#### Example Request
```go
{
  "function": "cache.info"
}
```

#### Response
```go
{
  "success": true/false, 
  "data": map[string]any
}
```

### [cache.exists](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/exists.go)

#### About
```
Get whether a key exists in the cache.
```

#### Example Request
```go
{
  "function": "cache.exists",
  "key": "user_id"
}
```

#### Response
```go
{
  "success": true/false, 
  "data": bool
}
```

## Full-Text

### [ft.init](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/init.go)

#### About
```
Intialize the full text cache.
```

#### Example Request
```go
{
  "function": "ft.init",
  "maxbytes": -1,
  "maxsize": -1,
  "minwordlength": 3
}
```

#### Response
```go
{
  "success": true/false, 
  "data": nil
}
```

### [ft.clean](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/clean.go)

#### About
```
Clean all of the data in the full-text storage.
```

#### Example Request
```go
{
  "function": "ft.clean"
}
```

#### Response
```go
{
  "success": true/false, 
  "data": nil
}
```

### [ft.search](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/search.go)

#### About
```
Search for a query in the full-text storage.
```

#### Example Request
```go
{
  "function": "ft.search",
  "query": "tristan",
  "strict": false,
  "limit": 10
}
```

#### Response
```go
[]map[string]any
```

### [ft.search.oneword](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/search.go)

#### About
```
Search for a single word in the full-text storage.
```

#### Example Request
```go
{
  "function": "ft.search.oneword",
  "query": "tristan",
  "strict": false,
  "limit": 10
}
```

#### Response
```go
[]map[string]any
```

### [ft.search.values](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/search.go)

#### About
```
Search in the cache data values. (Slower)
```

#### Example Request
```go
{
  "function": "ft.search.values",
  "query": "tristan",
  "limit": 10,
  "schema": base64{
    "name": true
  }
}
```

#### Response
```go
[]map[string]any
```

### [ft.search.withkey](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/search.go)

#### About
```
Search in the cache data values for a specific key. This is a key of the values, and not a cache key.
```

#### Example Request
```go
{
  "function": "ft.search.withkey",
  "query": "tristan",
  "key": "name",
  "limit": 10
}
```

#### Response
```go
[]map[string]any
```

### [ft.maxbytes.set](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/fulltext.go)

#### About
```
Set the maximum full-text storage size in bytes.
```

#### Example Request
```go
{
  "function": "ft.maxbytes.set",
  "maxbytes": -1
}
```

#### Response
```go
{
  "success": true/false, 
  "data": nil
}
```

### [ft.maxsize.set](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/fulltext.go)

#### About
```
Set the maximum full-text storage words allowed to be stored.
```

#### Example Request
```go
{
  "function": "ft.maxsize.set",
  "maxsize": -1
}
```

#### Response
```go
{
  "success": true/false, 
  "data": nil
}
```

### [ft.storage](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/fulltext.go)

#### About
```
Get the current full-text storage.
```

#### Example Request
```go
{
  "function": "ft.storage"
}
```

#### Response
```go
map[string]int or []int
```

### [ft.storage.size](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/fulltext.go)

#### About
```
Get the current full-text storage size in bytes.
```

#### Example Request
```go
{
  "function": "ft.storage.size"
}
```

#### Response
```go
{
  "success": true/false, 
  "data": int
}
```

### [ft.storage.length](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/fulltext.go)

#### About
```
Get the current full-text storage length.
```

#### Example Request
```go
{
  "function": "ft.storage.length"
}
```

#### Response
```go
{
  "success": true/false, 
  "data": int
}
```

### [ft.isinitialized](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/fulltext.go)

#### About
```
Get whether the full-text storage has been initialized.
```

#### Example Request
```go
{
  "function": "ft.isinitialized"
}
```

#### Response
```go
{
  "success": true/false, 
  "data": bool
}
```

### [ft.indices.sequence](https://github.com/realTristan/hermes/blob/master/cloud/socket/handlers/indices.go)

#### About
```
Sequence the full-text storage indices.
```

#### Example Request
```go
{
  "function": "ft.indices.sequence"
}
```

#### Response
```go
{
  "success": true/false, 
  "data": nil
}
```

# To-do
- More Documentation
- More Examples
- Wrappers for other languages

# License
MIT License

Copyright (c) 2023 Tristan

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
