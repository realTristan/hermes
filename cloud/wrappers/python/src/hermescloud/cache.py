import json, typing, threading
from .utils import Utils
from websocket import create_connection

# Wrapper for the Hermes cache
class Cache:
    def __init__(self, addr: str):
        # socket
        self.ws = create_connection(f"ws://{addr}/ws/hermes")
        # threading lock
        self.lock = threading.Lock()

    # Send a request and get the response as a string
    def _request_raw(self, request: dict[str, typing.Any]) -> str:
        with self.lock:
            self.ws.send(json.dumps(request))
            return self.ws.recv()

    # Send a request and get the decoded response
    def _request(self, request: dict[str, typing.Any]) -> typing.Any:
        return json.loads(self._request_raw(request))

    # With full text
    def with_ft(self, value: str) -> dict[str, typing.Any]:
        return {
            "$hermes.value": value,
            "$hermes.full_text": True
        }

    # Set a value in the cache
    def set(self, key: str, value: dict[str, typing.Any]) -> dict:
        # convert the value to a json string
        json_value: str = json.dumps(value)
        # base64 encode the value
        b64_value: str = Utils.tob64(json_value)
        # send the request
        return self._request({
            "function": "cache.set",
            "key": key,
            "value": b64_value,
        })

    # Get a value from the cache
    def get(self, key: str) -> dict:
        # send the request
        return self._request({
            "function": "cache.get",
            "key": key
        })

    # Delete a value from the cache
    def delete(self, key: str) -> dict:
        # send the request
        return self._request({
            "function": "cache.delete",
            "key": key
        })

    # Get all keys in the cache
    def keys(self) -> dict:
        # send the request
        return self._request({
            "function": "cache.keys"
        })

    # Get all values in the cache
    def values(self) -> dict:
        # send the request
        return self._request({
            "function": "cache.values"
        })

    # Get the cache length
    def length(self) -> dict:
        # send the request
        return self._request({
            "function": "cache.length"
        })

    # Clear the cache
    def clean(self) -> dict:
        # send the request
        return self._request({
            "function": "cache.clean"
        })

    # Get the cache info
    def info(self) -> str:
        # send the request
        return self._request_raw({
            "function": "cache.info"
        })

    # Get cache info for testing
    def info_testing(self) -> str:
        # send the request
        return self._request_raw({
            "function": "cache.info.testing"
        })

    # Check if value exists in the cache
    def exists(self, key: str) -> dict:
        # send the request
        return self._request({
            "function": "cache.exists",
            "key": key
        })

    # Intialize the full text cache
    def ft_init(self, maxbytes: int, maxlength: int, minwordlength: int = 3) -> dict:
        # send the request
        return self._request({
            "function": "ft.init",
            "maxbytes": maxbytes,
            "maxsize": maxlength,
            "minwordlength": minwordlength
        })

    # Clean the full text cache
    def ft_clean(self) -> dict:
        # send the request
        return self._request({
            "function": "ft.clean"
        })

    # Search the full text cache
    def ft_search(self, query: str, strict: bool, limit: int, schema: dict[str, bool]) -> dict:
        # convert the schema to a json string
        json_schema: str = json.dumps(schema)
        # base64 encode the schema
        b64_schema: str = Utils.tob64(json_schema)
        # send the request
        return self._request({
            "function": "ft.search",
            "query": query,
            "strict": strict,
            "limit": limit,
            "schema": b64_schema
        })

    # Search one word in the full text cache
    def ft_search_one(self, query: str, strict: bool, limit: int) -> dict:
        # send the request
        return self._request({
            "function": "ft.search.oneword",
            "query": query,
            "strict": strict,
            "limit": limit
        })

    # Search value in the full text cache
    def ft_search_values(self, query: str, limit: int, schema: dict[str, bool]) -> dict:
        # convert the schema to a json string
        json_schema: str = json.dumps(schema)
        # base64 encode the schema
        b64_schema: str = Utils.tob64(json_schema)
        # send the request
        return self._request({
            "function": "ft.search.values",
            "query": query,
            "limit": limit,
            "schema": b64_schema
        })

    # Search values with a key in the full text cache
    def ft_search_with_key(self, query: str, key: str, limit: int) -> dict:
        # send the request
        return self._request({
            "function": "ft.search.withkey",
            "query": query,
            "key": key,
            "limit": limit
        })

    # Set the max bytes of the full text cache
    def ft_set_max_bytes(self, max_bytes: int) -> dict:
        # send the request
        return self._request({
            "function": "ft.maxbytes.set",
            "maxbytes": max_bytes
        })

    # Set the max length of the full text storage
    def ft_set_max_length(self, max_length: int) -> dict:
        # send the request
        return self._request({
            "function": "ft.maxsize.set",
            "maxsize": max_length
        })

    # Get the full text storage
    def ft_storage(self) -> dict:
        # send the request
        return self._request({
            "function": "ft.storage"
        })

    # Get the full text storage size
    def ft_size(self) -> dict:
        # send the request
        return self._request({
            "function": "ft.storage.size"
        })

    # Get the full text storage length
    def ft_length(self) -> dict:
        # send the request
        return self._request({
            "function": "ft.storage.length"
        })

    # Get whether the full text cache is initialized
    def ft_initialized(self) -> dict:
        # send the request
        return self._request({
            "function": "ft.isinitialized"
        })

    # Sequence the ft indices
    def ft_sequence(self) -> dict:
        # send the request
        return self._request({
            "function": "ft.indices.sequence"
        })
