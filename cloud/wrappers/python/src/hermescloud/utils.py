import base64

# The encoding of the strings that are converted to base64
ENCODING: str = "utf-8"


class Utils:
    # Convert a string to base64
    @staticmethod
    def tob64(value: str) -> str:
        encoded: bytes = base64.b64encode(value.encode(ENCODING))

        return encoded.decode(ENCODING)
