import time

from hermescloud import Cache

SERVER_ADDRESS: str = "localhost:3000"
USER_KEY: str = "user_id"
USER_NAME: str = "tristan"
SEARCH_LIMIT: int = 100


# Set a user with a full-text name
def set_user(cache: Cache) -> None:
    cache.set(USER_KEY, {"name": cache.with_ft(USER_NAME)})


# Search for the user, and print the results and duration
def search_user(cache: Cache) -> None:
    start_time: float = time.time()

    print(cache.ft_search(USER_NAME, False, SEARCH_LIMIT, {"name": True}))

    # Average: 0.0006s
    print(f"Duration: {time.time() - start_time}s")


def main() -> None:
    cache = Cache(SERVER_ADDRESS)

    # Initialize the full-text search engine
    print(cache.ft_init(-1, -1))

    # Set, get, and search for a value
    set_user(cache)
    print(cache.get(USER_KEY))
    search_user(cache)

    # Delete the value
    print(cache.delete(USER_KEY))
    print(cache.get(USER_KEY))


# Run the main function
if __name__ == "__main__":
    main()
