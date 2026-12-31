package shared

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
	ErrKeyNotProvided   error = errors.New("key not provided")
	ErrQueryNotProvided error = errors.New("query not provided")
	ErrInvalidKey       error = InvalidParam(KeyParam)
	ErrInvalidQuery     error = InvalidParam(QueryParam)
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
