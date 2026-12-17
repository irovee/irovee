package ceremony

// Typed, fail-closed errors for federation connections and ceremonies.
// Codes are stable wire identifiers; messages never contain provider
// payloads, secrets, tokens, or other sensitive material.

import (
	"errors"
	"fmt"
)

// FederationError is a coded federation/identity-connection error.
type FederationError struct {
	Code    string
	Message string
	Cause   error
}

func (e *FederationError) Error() string {
	if e == nil {
		return "federation: error"
	}
	if e.Message == "" {
		return "federation: " + e.Code
	}
	return "federation: " + e.Code + ": " + e.Message
}

func (e *FederationError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// NewFederationError builds a coded error with no underlying cause.
func NewFederationError(code, message string) error {
	return &FederationError{Code: code, Message: message}
}

func federationErr(code, message string) error {
	return &FederationError{Code: code, Message: message}
}

func federationErrCause(code, message string, cause error) error {
	return &FederationError{Code: code, Message: message, Cause: cause}
}

func federationErrf(code, format string, args ...any) error {
	return &FederationError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// FederationErrorCode extracts the coded error identifier.
func FederationErrorCode(err error) string {
	var fe *FederationError
	if errors.As(err, &fe) {
		return fe.Code
	}
	return ""
}

// IsFederationError reports whether err carries the given federation code.
func IsFederationError(err error, code string) bool {
	return err != nil && FederationErrorCode(err) == code
}

var (
	ErrFederationStateInvalid     = NewFederationError("federation.state_invalid", "federation state is invalid")
	ErrFederationStateExpired     = NewFederationError("federation.state_expired", "federation state is expired")
	ErrFederationStateReplay      = NewFederationError("federation.state_replayed", "federation state was already used")
	ErrFederationNonceMismatch    = NewFederationError("federation.nonce_mismatch", "provider nonce does not match")
	ErrFederationRedirectMismatch = NewFederationError("federation.redirect_mismatch", "redirect_uri does not match")
	ErrFederationEmailUnverified  = NewFederationError("federation.email_unverified", "provider email is not verified")
	ErrFederationSubjectMismatch  = NewFederationError("federation.subject_mismatch", "provider subject does not match")
	ErrFederationIdentityInactive = NewFederationError("federation.identity_inactive", "federated identity is not active")
	ErrFederationAccountInactive  = NewFederationError("federation.account_inactive", "linked account is not active")
)
