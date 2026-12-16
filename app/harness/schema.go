package harness

import _ "embed"

//go:embed schema.sql
var outboxDDL string

func outboxSchema() (string, error) {
	if outboxDDL == "" {
		return "", errEmpty("outbox schema")
	}
	return outboxDDL, nil
}

type appError struct{ msg string }

func (e *appError) Error() string { return e.msg }

func errEmpty(what string) error { return &appError{msg: "app: empty " + what} }
