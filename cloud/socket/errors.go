package ws

import (
	utils "github.com/realTristan/hermes/cloud/socket/utils"
)

// Check whether the error is a close error by converting
// the error to a string and checking if it contains the
// word "close".
func IsCloseError(err error) bool {
	return utils.IsCloseError(err)
}
