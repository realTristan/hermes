package utils

import "github.com/gofiber/contrib/websocket"

// IsSocketCloseError is a function that checks if an error is a WebSocket close error.
// Parameters:
//   - err (error): The error to check.
//
// Returns:
//   - bool: true if the error is a WebSocket close error, false otherwise.
func IsSocketCloseError(err error) bool {
	return websocket.IsCloseError(
		err,
		websocket.CloseNormalClosure,
		websocket.CloseGoingAway,
		websocket.CloseAbnormalClosure,
		websocket.CloseNoStatusReceived,
		websocket.CloseInvalidFramePayloadData,
		websocket.ClosePolicyViolation,
		websocket.CloseMessageTooBig,
		websocket.CloseMandatoryExtension,
		websocket.CloseInternalServerErr,
		websocket.CloseServiceRestart,
		websocket.CloseTryAgainLater,
		websocket.CloseTLSHandshake,
		websocket.CloseMessage,
		websocket.CloseProtocolError,
		websocket.CloseUnsupportedData,
	)
}
