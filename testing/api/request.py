import base64
import json
import time
import typing

import requests

SERVER_URL: str = "http://localhost:3000"
DATA_PATH: str = "data/data_hash.json"
HEADERS: dict[str, str] = {"Content-Type": "application/json"}
TEST_KEY: str = "b4a3261059ea6f1b48eb8039e720e0b48d087583"

# The fields to search in
SEARCH_SCHEMA: dict[str, bool] = {
    "id": False,
    "components": False,
    "units": False,
    "description": True,
    "name": True,
    "pre_requisites": True,
    "title": True,
}


# Encode a value the way that the API expects it, which is as base64 encoded json
def encode(value: typing.Any) -> str:
    json_value: str = json.dumps(value)

    return base64.b64encode(json_value.encode("utf-8")).decode("utf-8")


# Send a GET request, and return the response body
def get(path: str, params: dict[str, typing.Any] | None = None) -> str:
    return requests.get(SERVER_URL + path, params=params, headers=HEADERS).text


# Send a POST request, and return the response body
def post(path: str, params: dict[str, typing.Any] | None = None) -> str:
    return requests.post(SERVER_URL + path, params=params, headers=HEADERS).text


def test_search() -> None:
    print(get("/ft/search", {
        "query": "computer",
        "strict": "false",
        "limit": 100,
        "schema": encode(SEARCH_SCHEMA),
    }))


def test_set_json(data: dict[str, typing.Any]) -> None:
    for key, value in data.items():
        post("/cache/set", {"key": key, "value": encode(value)})


def test_set() -> None:
    print(post("/cache/set", {"key": "testing", "value": encode({"name": "tristan"})}))


def test_init_ft_json(data: dict[str, typing.Any]) -> None:
    print(post("/ft/init/json", {
        "maxsize": -1,
        "maxbytes": -1,
        "minwordlength": 3,
        "json": encode(data),
    }))


def test_init_ft() -> None:
    print(post("/ft/init", {
        "maxsize": -1,
        "maxbytes": -1,
        "minwordlength": 3,
    }))


def test_get() -> None:
    print(get("/cache/get", {"key": TEST_KEY}))


def test_cache_info() -> None:
    print(get("/cache/info/testing"))


# Load the json data
def load_data() -> dict[str, typing.Any]:
    with open(DATA_PATH, "r") as file:
        return json.load(file)


# Print the duration of a search
def measure_search() -> None:
    start_time: float = time.time()

    test_search()

    print(time.time() - start_time)


# These can also be added here:
#   test_init_ft_json(load_data()), test_set_json(load_data())
#   test_set(), test_get(), test_cache_info()
def main() -> None:
    test_init_ft()
    measure_search()


# Run the main function
if __name__ == "__main__":
    main()
