package acmeissuancelease

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "acme_issuance_leases"

var ResourceDefinition = metadata.BaseResource("AcmeIssuanceLease", TableName, map[string]metadata.FieldDefinition{
	"hostname":    metadata.NullableStringField("Hostname", "hostname"),
	"worker_id":   metadata.StringField("WorkerID", "worker_id", ""),
	"lease_until": metadata.TimeField("LeaseUntil", "lease_until"),
})
