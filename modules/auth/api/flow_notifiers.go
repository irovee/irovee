package api

import "github.com/irovee/irovee/modules/auth/internal/notifier"

// Default notifier constructors keep the email-verification, password-reset,
// and mobile-OTP routes mounted with a fail-safe no-op delivery port. Runtime
// wiring passes the configured notifier gateway through Wave5MountOptions
// (EmailVerificationNotifier, PasswordResetNotifier, MobileOTPNotifier); the
// no-op defaults apply only when those options are absent/nil.

func NoopEmailVerificationNotifier() notifier.EmailVerificationNotifier {
	return notifier.NewNoop()
}

func NoopPasswordResetNotifier() notifier.PasswordResetNotifier {
	return notifier.NewNoop()
}

func NoopMobileOTPNotifier() notifier.MobileOTPNotifier {
	return notifier.NewNoop()
}
