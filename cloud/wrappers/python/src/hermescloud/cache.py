import json
import threading
import typing

from websocket import create_connection

from .utils import Utils

# The path of the websocket on the server
SOCKET_PATH: str = "/ws/hermes"

# The minimum word length if none is provided
DEFAULT_MIN_WORD_LENGTH: int = 3


# Wrapper for the Hermes cache
class Cache:
    def __init__(self, addr: str):
        # Socket
        self.ws = create_connection(f"ws://{addr}{SOCKET_PATH}")

        # Threading lock
        self.lock = threading.Lock()

    # Close the connection. The server only accepts one connection at a time, so
    # another client can't connect until this is called or the program ends
    def close(self) -> None:
        self.ws.close()

    # Close the connection at the end of a with statement
    def __enter__(self) -> "Cache":
        return self

    def __exit__(self, *_: object) -> None:
        self.close()

    # Send a request and get the response as a string
    def _request_raw(self, request: dict[str, typing.Any]) -> str:
        message: str = json.dumps(request)

        with self.lock:
            response: str = self._exchange(message)

        # The server never sends an empty response, so this means that it closed the connection
        if not response:
            raise ConnectionError("the server closed the connection")

        return response

    # Send a message and wait for the response. The connection is closed if that's interrupted,
    # because the next request would otherwise get this response instead of its own
    def _exchange(self, message: str) -> str:
        try:
            self.ws.send(message)

            return self.ws.recv()
        except BaseException:
            self.ws.close()
            raise

    # Send a request and get the decoded response
    def _request(self, request: dict[str, typing.Any]) -> typing.Any:
        return json.loads(self._request_raw(request))

    # Encode a value the way that the server expects it, which is as base64 encoded json
    def _encode(self, value: typing.Any) -> str:
        return Utils.tob64(json.dumps(value))

    # With full text
    def with_ft(self, value: str) -> dict[str, typing.Any]:
        return {
            "$hermes.value": value,
            "$hermes.full_text": True,
        }

    # Set a value in the cache
    def set(self, key: str, value: dict[str, typing.Any]) -> dict:
        return self._request({
            "function": "cache.set",
            "key": key,
            "value": self._encode(value),
        })

    # Get a value from the cache
    def get(self, key: str) -> dict:
        return self._request({
            "function": "cache.get",
            "key": key,
        })

    # Delete a value from the cache
    def delete(self, key: str) -> dict:
        return self._request({
            "function": "cache.delete",
            "key": key,
        })

    # Get all keys in the cache
    def keys(self) -> dict:
        return self._request({
            "function": "cache.keys",
        })

    # Get all values in the cache
    def values(self) -> dict:
        return self._request({
            "function": "cache.values",
        })

    # Get the cache length
    def length(self) -> dict:
        return self._request({
            "function": "cache.length",
        })

    # Clear the cache
    def clean(self) -> dict:
        return self._request({
            "function": "cache.clean",
        })

    # Get the cache info
    def info(self) -> str:
        return self._request_raw({
            "function": "cache.info",
        })

    # Get cache info for testing
    def info_testing(self) -> str:
        return self._request_raw({
            "function": "cache.info.testing",
        })

    # Check if value exists in the cache
    def exists(self, key: str) -> dict:
        return self._request({
            "function": "cache.exists",
            "key": key,
        })

    # Initialize the full text cache
    def ft_init(
        self,
        maxbytes: int,
        maxlength: int,
        minwordlength: int = DEFAULT_MIN_WORD_LENGTH,
    ) -> dict:
        return self._request({
            "function": "ft.init",
            "maxbytes": maxbytes,
            "maxsize": maxlength,
            "minwordlength": minwordlength,
        })

    # Clean the full text cache
    def ft_clean(self) -> dict:
        return self._request({
            "function": "ft.clean",
        })

    # Search the full text cache
    def ft_search(
        self,
        query: str,
        strict: bool,
        limit: int,
        schema: dict[str, bool],
    ) -> dict:
        return self._request({
            "function": "ft.search",
            "query": query,
            "strict": strict,
            "limit": limit,
            "schema": self._encode(schema),
        })

    # Search one word in the full text cache
    def ft_search_one(
        self,
        query: str,
        strict: bool,
        limit: int,
    ) -> dict:
        return self._request({
            "function": "ft.search.oneword",
            "query": query,
            "strict": strict,
            "limit": limit,
        })

    # Search value in the full text cache
    def ft_search_values(
        self,
        query: str,
        limit: int,
        schema: dict[str, bool],
    ) -> dict:
        return self._request({
            "function": "ft.search.values",
            "query": query,
            "limit": limit,
            "schema": self._encode(schema),
        })

    # Search values with a key in the full text cache
    def ft_search_with_key(self, query: str, key: str, limit: int) -> dict:
        return self._request({
            "function": "ft.search.withkey",
            "query": query,
            "key": key,
            "limit": limit,
        })

    # Set the max bytes of the full text cache
    def ft_set_max_bytes(self, max_bytes: int) -> dict:
        return self._request({
            "function": "ft.maxbytes.set",
            "maxbytes": max_bytes,
        })

    # Set the max length of the full text storage
    def ft_set_max_length(self, max_length: int) -> dict:
        return self._request({
            "function": "ft.maxsize.set",
            "maxsize": max_length,
        })

    # Set the minimum length of the words in the full text storage
    def ft_set_min_word_length(self, min_word_length: int) -> dict:
        return self._request({
            "function": "ft.minwordlength.set",
            "minwordlength": min_word_length,
        })

    # Get the full text storage
    def ft_storage(self) -> dict:
        return self._request({
            "function": "ft.storage",
        })

    # Get the full text storage size
    def ft_size(self) -> dict:
        return self._request({
            "function": "ft.storage.size",
        })

    # Get the full text storage length
    def ft_length(self) -> dict:
        return self._request({
            "function": "ft.storage.length",
        })

    # Get whether the full text cache is initialized
    def ft_initialized(self) -> dict:
        return self._request({
            "function": "ft.isinitialized",
        })

    # Sequence the ft indices
    def ft_sequence(self) -> dict:
        return self._request({
            "function": "ft.indices.sequence",
        })
