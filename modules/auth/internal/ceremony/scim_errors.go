package ceremony

// Typed, fail-closed SCIM 2.0 provisioning errors. Codes and details are safe
// wire identifiers and bounded messages; they never include authorization
// credentials, secrets, tokens, passwords, or upstream payloads.

import (
	"errors"
	"fmt"

	"github.com/irovee/irovee/modules/auth/store"
)

const (
	SCIMCodeUnauthorized         = "scim.unauthorized"
	SCIMCodeCredentialRevoked    = "scim.credential_revoked"
	SCIMCodeCredentialExpired    = "scim.credential_expired"
	SCIMCodeFeatureDisabled      = "scim.feature_disabled"
	SCIMCodeConnectionDisabled   = "scim.connection_disabled"
	SCIMCodeConnectionNotFound   = "scim.connection_not_found"
	SCIMCodeConnectionInvalid    = "scim.connection_invalid"
	SCIMCodeInvalidRequest       = "scim.invalid_request"
	SCIMCodeInvalidFilter        = "scim.invalid_filter"
	SCIMCodeInvalidPath          = "scim.invalid_path"
	SCIMCodeInvalidValue         = "scim.invalid_value"
	SCIMCodeUnsupported          = "scim.unsupported"
	SCIMCodeNotFound             = "scim.not_found"
	SCIMCodeConflict             = "scim.conflict"
	SCIMCodePreconditionFailed   = "scim.precondition_failed"
	SCIMCodePayloadTooLarge      = "scim.payload_too_large"
	SCIMCodeUnsupportedMediaType = "scim.unsupported_media_type"
	SCIMCodePrivilegeDenied      = "scim.privilege_denied"
	SCIMCodeMisconfigured        = "scim.misconfigured"
	SCIMCodeInternalError        = "scim.internal_error"
)

// SCIMError is a coded provisioning error with RFC 7644 response fields.
type SCIMError struct {
	Code     string
	Message  string
	Status   int
	SCIMType string
	Cause    error
}

func (e *SCIMError) Error() string {
	if e == nil {
		return "scim: error"
	}
	if e.Message == "" {
		return "scim: " + e.Code
	}
	return "scim: " + e.Code + ": " + e.Message
}

func (e *SCIMError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func scimErr(code string, status int, scimType, message string) error {
	return &SCIMError{Code: code, Message: message, Status: status, SCIMType: scimType}
}

func scimErrCause(code string, status int, scimType, message string, cause error) error {
	return &SCIMError{Code: code, Message: message, Status: status, SCIMType: scimType, Cause: cause}
}

func scimErrf(code string, status int, scimType, format string, args ...any) error {
	return &SCIMError{Code: code, Message: fmt.Sprintf(format, args...), Status: status, SCIMType: scimType}
}

// NewSCIMError builds a coded SCIM error for integrations outside this
// package.
func NewSCIMError(code, message string) error {
	if code == "" {
		code = SCIMCodeInternalError
	}
	return &SCIMError{Code: code, Message: message, Status: 400}
}

// SCIMErrorCode extracts the stable SCIM error code from err.
func SCIMErrorCode(err error) string {
	var se *SCIMError
	if errors.As(err, &se) {
		return se.Code
	}
	return ""
}

// IsSCIMError reports whether err carries the exact SCIM error code.
func IsSCIMError(err error, code string) bool {
	return err != nil && SCIMErrorCode(err) == code
}

func mapSCIMStoreError(err error) error {
	if err == nil {
		return nil
	}
	var se *SCIMError
	if errors.As(err, &se) {
		return err
	}
	switch {
	case errors.Is(err, store.ErrSCIMResourceNotFound):
		return scimErrCause(SCIMCodeNotFound, 404, "", "scim resource was not found", err)
	case errors.Is(err, store.ErrSCIMVersionConflict):
		return scimErrCause(SCIMCodePreconditionFailed, 412, "", "scim resource version does not match", err)
	case errors.Is(err, store.ErrSCIMResourceConflict):
		return scimErrCause(SCIMCodeConflict, 409, "uniqueness", "scim resource conflicts with an existing resource", err)
	case errors.Is(err, store.ErrSCIMConnectionNotFound), errors.Is(err, store.ErrSCIMConnectionAmbiguous):
		return scimErrCause(SCIMCodeConnectionNotFound, 404, "", "scim connection was not found", err)
	case errors.Is(err, store.ErrSCIMConnectionConfigNotFound):
		return scimErrCause(SCIMCodeConnectionInvalid, 400, "", "scim connection is not configured", err)
	case errors.Is(err, store.ErrSCIMConnectionConfigConflict):
		return scimErrCause(SCIMCodeConflict, 409, "", "scim connection configuration changed concurrently", err)
	default:
		return scimErrCause(SCIMCodeInternalError, 500, "", "scim provisioning operation failed", err)
	}
}
