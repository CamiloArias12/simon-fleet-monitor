// Errors returned by the services. Credential and device key errors are generic on purpose,
// so the API never reveals which emails or keys exist.

package service

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")

	ErrInvalidDeviceKey = errors.New("invalid device key")

	ErrNoValidReadings  = errors.New("no valid readings in the batch")
	ErrQueueUnavailable = errors.New("telemetry queue unavailable")
)

var (
	ErrVehicleNotFound = errors.New("vehicle not found")
	ErrAlertNotFound   = errors.New("alert not found")
	ErrInvalidQuery    = errors.New("invalid query")
)
