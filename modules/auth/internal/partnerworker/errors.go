package partnerworker

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/partneradapters"
)

// ErrTerminal marks an error as non-retryable. Builders and contract
// validation failures are wrapped with Terminal so the worker records a
// terminal run failure instead of retrying forever.
var ErrTerminal = errors.New("partnerworker: terminal error")

type terminalError struct {
	err error
}

func (e *terminalError) Error() string {
	if e == nil || e.err == nil {
		return ErrTerminal.Error()
	}
	return ErrTerminal.Error() + ": " + e.err.Error()
}

func (e *terminalError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}

func (e *terminalError) Is(target error) bool {
	return target == ErrTerminal
}

// Terminal wraps err so classification records a terminal failure while
// preserving errors.Is/As for the original cause.
func Terminal(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrTerminal) {
		return err
	}
	return &terminalError{err: err}
}

// errorClass is the worker's fail-closed classification of an orchestration
// error.
type errorClass struct {
	code        string
	retryable   bool
	terminal    bool
	stale       bool
	portUnavail bool
	canceled    bool
}

type retryableError interface {
	Retryable() bool
}

type temporaryError interface {
	Temporary() bool
}

func classifyError(err error) errorClass {
	if err == nil {
		return errorClass{code: "none"}
	}
	if errors.Is(err, context.Canceled) {
		return errorClass{code: "canceled", canceled: true}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errorClass{code: "timeout", retryable: true}
	}
	if errors.Is(err, ErrTerminal) {
		return errorClass{code: "terminal", terminal: true}
	}
	if errors.Is(err, ceremony.ErrPartnerOnboardingPortUnavailable) {
		return errorClass{code: "port_unavailable", portUnavail: true}
	}
	if errors.Is(err, ceremony.ErrPartnerOnboardingVersionStale) ||
		errors.Is(err, ceremony.ErrPartnerOnboardingInvalidTransition) ||
		errors.Is(err, ceremony.ErrPartnerOnboardingNotFound) {
		return errorClass{code: "stale", stale: true}
	}
	if errors.Is(err, ceremony.ErrPartnerOnboardingReceiptConflict) ||
		errors.Is(err, ceremony.ErrPartnerOnboardingReceiptInvalid) ||
		errors.Is(err, ceremony.ErrPartnerOnboardingReceiptForbidden) ||
		errors.Is(err, ceremony.ErrPartnerOnboardingInvalid) {
		return errorClass{code: "contract", terminal: true}
	}
	var participantErr *partneradapters.PartnerParticipantError
	if errors.As(err, &participantErr) && participantErr != nil {
		return classifyParticipantError(participantErr)
	}
	var retryable retryableError
	if errors.As(err, &retryable) {
		if retryable.Retryable() {
			return errorClass{code: "retryable", retryable: true}
		}
		return errorClass{code: "terminal", terminal: true}
	}
	var temporary temporaryError
	if errors.As(err, &temporary) {
		if temporary.Temporary() {
			return errorClass{code: "retryable", retryable: true}
		}
		return errorClass{code: "terminal", terminal: true}
	}
	if errors.Is(err, ceremony.ErrPartnerOnboardingProvisioningFailed) {
		// The service wraps the participant error; when no participant error
		// is in the chain the underlying cause is an ordinary transient
		// failure unless it explicitly said otherwise above.
		return errorClass{code: "provisioning_failed", retryable: true}
	}
	// Unknown participant/probe failures default to retryable with a bounded
	// attempt budget; repeated failures become terminal via MaxAttempts.
	return errorClass{code: "transient", retryable: true}
}

func classifyParticipantError(err *partneradapters.PartnerParticipantError) errorClass {
	switch err.Kind {
	case partneradapters.PartnerParticipantErrorConfig,
		partneradapters.PartnerParticipantErrorContract,
		partneradapters.PartnerParticipantErrorDecode,
		partneradapters.PartnerParticipantErrorResponseTooLarge:
		return errorClass{code: string(err.Kind), terminal: true}
	case partneradapters.PartnerParticipantErrorCanceled:
		return errorClass{code: string(err.Kind), canceled: true}
	case partneradapters.PartnerParticipantErrorHTTPStatus:
		status := err.StatusCode
		if status == http.StatusRequestTimeout || status == http.StatusConflict ||
			status == http.StatusTooEarly || status == http.StatusTooManyRequests || status >= 500 {
			return errorClass{code: "http_retryable", retryable: true}
		}
		if status >= 400 && status < 500 {
			return errorClass{code: "http_terminal", terminal: true}
		}
		return errorClass{code: "http_retryable", retryable: true}
	case partneradapters.PartnerParticipantErrorTimeout,
		partneradapters.PartnerParticipantErrorTransport,
		partneradapters.PartnerParticipantErrorAuth:
		return errorClass{code: string(err.Kind), retryable: true}
	default:
		return errorClass{code: "participant", retryable: true}
	}
}

func truncateMessage(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 || len(value) <= limit {
		return value
	}
	return value[:limit]
}

func formatErrorCode(code string) string {
	if strings.TrimSpace(code) == "" {
		return "partner_worker_failure"
	}
	return "partner_worker_" + strings.TrimSpace(code)
}
