package operations

import "errors"

// The names of the request parameters.
const (
	FunctionParam      string = "function"
	KeyParam           string = "key"
	ValueParam         string = "value"
	QueryParam         string = "query"
	LimitParam         string = "limit"
	StrictParam        string = "strict"
	SchemaParam        string = "schema"
	JSONParam          string = "json"
	MaxSizeParam       string = "maxsize"
	MaxBytesParam      string = "maxbytes"
	MinWordLengthParam string = "minwordlength"
)

// Errors from missing request parameters.
var (
	errKeyNotProvided   error = errors.New("key not provided")
	errQueryNotProvided error = errors.New("query not provided")
	errInvalidKey       error = InvalidParam(KeyParam)
	errInvalidQuery     error = InvalidParam(QueryParam)
)

// InvalidParam is a function that returns the error for a parameter that is missing or has the wrong type.
// Parameters:
//   - name (string): The name of the parameter.
//
// Returns:
//   - error: The error.
func InvalidParam(name string) error {
	return errors.New("invalid " + name)
}

// Params is an interface for the parameters of a request. The HTTP and websocket
// servers each have their own implementation of it.
type Params interface {
	// String returns a parameter, or an empty string if it's missing.
	String(name string) string

	// Int returns a parameter, or an error if it isn't a number.
	Int(name string) (int, error)

	// Bool returns a parameter, or an error if it isn't true or false.
	Bool(name string) (bool, error)
}

// Encoded decodes a parameter that is encoded using JSON and base64.
// Parameters:
//   - p (Params): The parameters.
//   - name (string): The name of the parameter.
//   - value (*T): A pointer to store the decoded value in.
//
// Returns:
//   - error: An error if the parameter is missing or can't be decoded, or nil if successful.
func Encoded[T any](p Params, name string, value *T) error {
	s := p.String(name)
	if len(s) == 0 {
		return InvalidParam(name)
	}

	return Decode(s, value)
}

// Store stores the result of a function in a pointer, unless there is an error.
func Store[T any](to *T, value T, err error) error {
	if err == nil {
		*to = value
	}

	return err
}
