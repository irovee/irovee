package ceremony

// Wave-5 partner customer continuity: idempotent, partner-scoped tenant
// suspend/reactivate/transfer/terminate commands with immutable receipt and
// evidence digests. Partner and tenant authority come from trusted caller
// context; payloads only reference the command, customer, action, evidence,
// and reason.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrPartnerContinuityInvalid  = errors.New("ceremony: continuity command is invalid")
	ErrPartnerContinuityNotFound = errors.New("ceremony: continuity evidence not found")
)

type PartnerContinuityAction string

const (
	PartnerContinuitySuspend    PartnerContinuityAction = "suspend"
	PartnerContinuityReactivate PartnerContinuityAction = "reactivate"
	PartnerContinuityTransfer   PartnerContinuityAction = "transfer"
	PartnerContinuityTerminate  PartnerContinuityAction = "terminate"
)

// PartnerContinuityRequest carries only opaque references; operating tenant
// and source partner come from trusted caller context.
type PartnerContinuityRequest struct {
	CommandID        string
	CustomerRef      string
	Action           PartnerContinuityAction
	TargetPartnerRef string
	EvidenceRef      string
	Reason           string
}

// PartnerContinuityReceipt is the immutable command outcome.
type PartnerContinuityReceipt struct {
	CommandID    string `json:"command_id"`
	CustomerRef  string `json:"customer_ref"`
	Status       string `json:"status"`
	PartnerRef   string `json:"partner_ref"`
	SalesBlocked bool   `json:"sales_blocked"`
	EvidenceRef  string `json:"evidence_ref"`
	Replay       bool   `json:"replay"`
	Digest       string `json:"digest"`
}

// PartnerContinuityEvidence is the owner-authoritative projection.
type PartnerContinuityEvidence struct {
	ReceiptID        string `json:"receipt_id"`
	CustomerRef      string `json:"customer_ref"`
	Action           string `json:"action"`
	SourcePartnerRef string `json:"source_partner_ref"`
	TargetPartnerRef string `json:"target_partner_ref"`
	Status           string `json:"status"`
	EvidenceRef      string `json:"evidence_ref"`
	Digest           string `json:"digest"`
	CommittedAt      string `json:"committed_at"`
}

func partnerIsUUIDValue(value string) bool {
	return partnerUUIDPattern.MatchString(strings.TrimSpace(value))
}

// ApplyPartnerCustomerContinuity validates and applies one continuity
// command. Idempotency-Key must equal command_id; replaying the same
// partner + command_id returns the stored receipt with Replay=true.
func ApplyPartnerCustomerContinuity(ctx context.Context, st *store.Store, actorID, partnerID string, req PartnerContinuityRequest, idempotencyKey string, now time.Time) (*PartnerContinuityReceipt, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	actorID, partnerID = strings.TrimSpace(actorID), strings.TrimSpace(partnerID)
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	commandID, customerRef := strings.TrimSpace(req.CommandID), strings.TrimSpace(req.CustomerRef)
	targetPartnerStep := strings.TrimSpace(req.TargetPartnerRef)
	evidenceRef, reason := strings.TrimSpace(req.EvidenceRef), strings.TrimSpace(req.Reason)
	if idempotencyKey == "" || idempotencyKey != commandID {
		return nil, fmt.Errorf("%w: Idempotency-Key must equal command_id", ErrPartnerContinuityInvalid)
	}
	if !partnerIsUUIDValue(commandID) || !partnerIsUUIDValue(customerRef) {
		return nil, fmt.Errorf("%w: UUIDv7 command and customer references are required", ErrPartnerContinuityInvalid)
	}
	if !partnerIsUUIDValue(partnerID) {
		return nil, fmt.Errorf("%w: trusted partner is required", ErrPartnerContinuityInvalid)
	}
	if actorID == "" || evidenceRef == "" || reason == "" {
		return nil, fmt.Errorf("%w: actor, partner, evidence and reason are required", ErrPartnerContinuityInvalid)
	}
	switch req.Action {
	case PartnerContinuitySuspend, PartnerContinuityReactivate, PartnerContinuityTransfer, PartnerContinuityTerminate:
	default:
		return nil, fmt.Errorf("%w: unsupported continuity action", ErrPartnerContinuityInvalid)
	}
	if req.Action == PartnerContinuityTransfer && !partnerIsUUIDValue(targetPartnerStep) {
		return nil, fmt.Errorf("%w: target partner is required", ErrPartnerContinuityInvalid)
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	now = now.UTC()
	tx, err := st.Pool().Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	receipt, err := st.ApplyPartnerCustomerContinuity(ctx, tx, partnerID, actorID,
		commandID, customerRef, string(req.Action), targetPartnerStep, evidenceRef, reason, now)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPartnerContinuityNotFound
		}
		return nil, err
	}
	evidence, err := st.VerifyPartnerCustomerContinuity(ctx, tx, customerRef, partnerID, commandID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	return &PartnerContinuityReceipt{
		CommandID: receipt.CommandID, CustomerRef: receipt.CustomerRef,
		Status: receipt.Status, PartnerRef: receipt.PartnerRef,
		SalesBlocked: receipt.SalesBlocked, EvidenceRef: receipt.EvidenceRef,
		Replay: receipt.Replay, Digest: evidence.Digest,
	}, nil
}

// VerifyPartnerCustomerContinuity returns the immutable continuity evidence
// for the exact tenant, source partner, and receipt/command id.
func VerifyPartnerCustomerContinuity(ctx context.Context, st *store.Store, tenantID, partnerID, receiptID string) (*PartnerContinuityEvidence, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	tenantID, partnerID, receiptID = strings.TrimSpace(tenantID), strings.TrimSpace(partnerID), strings.TrimSpace(receiptID)
	if !partnerIsUUIDValue(receiptID) || !partnerIsUUIDValue(tenantID) || !partnerIsUUIDValue(partnerID) {
		return nil, fmt.Errorf("%w: UUIDv7 receipt and trusted partner are required", ErrPartnerContinuityInvalid)
	}
	evidence, err := st.VerifyPartnerCustomerContinuity(ctx, st.Pool(), tenantID, partnerID, receiptID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPartnerContinuityNotFound
		}
		return nil, err
	}
	return &PartnerContinuityEvidence{
		ReceiptID: evidence.ReceiptID, CustomerRef: evidence.CustomerRef,
		Action: evidence.Action, SourcePartnerRef: evidence.SourcePartnerRef,
		TargetPartnerRef: evidence.TargetPartnerRef, Status: evidence.Status,
		EvidenceRef: evidence.EvidenceRef, Digest: evidence.Digest,
		CommittedAt: evidence.CommittedAt,
	}, nil
}
