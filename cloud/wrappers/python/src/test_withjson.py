import json
import time

from hermescloud import Cache

SERVER_ADDRESS: str = "localhost:3000"
DATA_PATH: str = "data/data_hash.json"
SEARCH_QUERY: str = "computer"
SEARCH_LIMIT: int = 100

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


# Set everything from the data file in the cache
def set_data(cache: Cache) -> None:
    with open(DATA_PATH, "r") as file:
        data = json.load(file)

    for key, value in data.items():
        cache.set(key, value)


# Search for a value, and print the duration
def search(cache: Cache) -> None:
    start_time: float = time.time()

    cache.ft_search(SEARCH_QUERY, False, SEARCH_LIMIT, SEARCH_SCHEMA)

    print(time.time() - start_time)


# The server keeps its data, so only initialize the full-text search engine
# and call set_data the first time that this is used:
#   cache.ft_init(-1, -1)
#   set_data(cache)
def main() -> None:
    cache = Cache(SERVER_ADDRESS)

    search(cache)


# Run the main function
if __name__ == "__main__":
    main()
