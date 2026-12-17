package api

import "github.com/irovee/irovee/modules/auth/internal/notifier"

// Default notifier constructors keep the email-verification, password-reset,
// and mobile-OTP routes mounted with a fail-safe no-op delivery port. Runtime
// wiring can still pass a real notifier via the handler config fields.

func NoopEmailVerificationNotifier() notifier.EmailVerificationNotifier {
	return notifier.NewNoop()
}

func NoopPasswordResetNotifier() notifier.PasswordResetNotifier {
	return notifier.NewNoop()
}

func NoopMobileOTPNotifier() notifier.MobileOTPNotifier {
	return notifier.NewNoop()
}
