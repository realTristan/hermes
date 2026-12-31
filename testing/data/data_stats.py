import json
import sys
import typing

DATA_PATH: str = "data_array.json"


# Load the json data
def load_data() -> list[dict[str, typing.Any]]:
    with open(DATA_PATH, "r") as file:
        return json.load(file)


# Get the text of a value, which is in a map if it's a full-text value
def get_text(value: typing.Any) -> str:
    if isinstance(value, dict):
        return value["$hermes.value"]

    return value


# Count the alphanumeric words in a value
def count_words(value: typing.Any) -> int:
    words: list[str] = get_text(value).split()

    return sum(1 for word in words if word.isalnum())


# Count the alphanumeric words in the entire data set
def count_all_words(data: list[dict[str, typing.Any]]) -> int:
    total_words: int = 0

    for item in data:
        for value in item.values():
            total_words += count_words(value)

    return total_words


def main() -> None:
    data = load_data()

    print(f"Total words: {count_all_words(data)}")
    print(f"Total keys: {len(data)}")
    print(f"Data size: {sys.getsizeof(data)} bytes")


# Run the main function
if __name__ == "__main__":
    main()
