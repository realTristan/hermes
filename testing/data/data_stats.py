import json
import sys

DATA_PATH: str = "data.json"


# Load the json data
def load_data() -> list[dict[str, str]]:
    with open(DATA_PATH, "r") as file:
        return json.load(file)


# Count the alphanumeric words in a value
def count_words(value: str) -> int:
    words: list[str] = value.split()

    return sum(1 for word in words if word.isalnum())


# Count the alphanumeric words in the entire data set
def count_all_words(data: list[dict[str, str]]) -> int:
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
