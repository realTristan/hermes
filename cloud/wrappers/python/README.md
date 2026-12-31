# Hermes ![Stars](https://img.shields.io/github/stars/realTristan/Hermes?color=brightgreen) ![Watchers](https://img.shields.io/github/watchers/realTristan/Hermes?label=Watchers)
![banner](https://user-images.githubusercontent.com/75189508/230987049-665418b1-3576-49b7-861e-29036859ad8a.png)

Access the [hermes](https://github.com/realTristan/hermes) cache functions from Python, via websocket. Hermes is an extremely fast full-text search algorithm and caching system written in Go.

# Install
Run this from the main folder of the repository after cloning it.
```
pip install ./cloud/wrappers/python
```
This needs Python 3.11 or newer.

# Example
Start a server first. The [main README](https://github.com/realTristan/hermes#running-it-locally) shows how to do that.
```python
from hermescloud import Cache

cache = Cache("localhost:3000")

# MaxBytes: -1 (no limit), MaxLength: -1 (no limit)
cache.ft_init(-1, -1)

# Set a value
cache.set("user_id", {"name": cache.with_ft("tristan"), "age": 17})

# Search for a value
print(cache.ft_search("tristan", False, 100))
```

# Good to know
- The server only accepts one connection at a time. Use `cache.close()` or `with Cache("localhost:3000") as cache:` to let the next client connect. Multiple threads can share one `Cache`.
- A key can only be set once. To change a value, delete the key before setting it again.
- The methods return the decoded response from the server. The [websocket API](https://github.com/realTristan/hermes#websocket-api) shows what they look like. `info` and `info_testing` return it as a string.

# Methods
| Method | Function |
| --- | --- |
| `set(key, value)` | cache.set |
| `get(key)` | cache.get |
| `delete(key)` | cache.delete |
| `keys()` | cache.keys |
| `values()` | cache.values |
| `length()` | cache.length |
| `clean()` | cache.clean |
| `info()` | cache.info |
| `info_testing()` | cache.info.testing |
| `exists(key)` | cache.exists |
| `ft_init(maxbytes, maxlength, minwordlength)` | ft.init |
| `ft_clean()` | ft.clean |
| `ft_search(query, strict, limit)` | ft.search |
| `ft_search_one(query, strict, limit)` | ft.search.oneword |
| `ft_search_values(query, limit, schema)` | ft.search.values |
| `ft_search_with_key(query, key, limit)` | ft.search.withkey |
| `ft_set_max_bytes(max_bytes)` | ft.maxbytes.set |
| `ft_set_max_length(max_length)` | ft.maxsize.set |
| `ft_set_min_word_length(min_word_length)` | ft.minwordlength.set |
| `ft_storage()` | ft.storage |
| `ft_size()` | ft.storage.size |
| `ft_length()` | ft.storage.length |
| `ft_initialized()` | ft.isinitialized |
| `ft_sequence()` | ft.indices.sequence |

`with_ft(value)` creates a value that is added to the full-text index.

# Release a new version
1. Change `version` in `setup.cfg`, and merge it into master. PyPI never accepts the same version twice.
2. Open the [release-python workflow](https://github.com/realTristan/hermes/actions/workflows/release-python.yml) on GitHub and press "Run workflow".

This only works after PyPI knows the workflow, which has to be done once. Open the [publishing settings](https://pypi.org/manage/project/hermescloud/settings/publishing/) of the project and add a GitHub publisher with the owner `realTristan`, the repository `hermes`, the workflow `release-python.yml` and the environment `pypi`.

# License
MIT License, see [LICENSE](https://github.com/realTristan/hermes/blob/master/LICENSE).
