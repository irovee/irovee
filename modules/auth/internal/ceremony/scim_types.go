package ceremony

import "time"

// SCIM 2.0 wire-adjacent service types. The HTTP layer performs strict
// fixed-shape JSON decoding into these typed inputs; the service governs
// mapping, validation, optimistic concurrency, and audit.

// SCIMEmail is one strict SCIM email element.
type SCIMEmail struct {
	Value   string
	Primary bool
	Type    string
	Display string
}

// SCIMMemberRef is one strict SCIM group member reference.
type SCIMMemberRef struct {
	Value   string
	Display string
	Ref     string
}

// SCIMUserCreateInput is a validated SCIM User create/replace payload.
type SCIMUserCreateInput struct {
	ExternalID  string
	UserName    string
	DisplayName string
	GivenName   string
	FamilyName  string
	Emails      []SCIMEmail
	Active      *bool
}

// SCIMUserReplaceInput is a full SCIM User replacement payload.
type SCIMUserReplaceInput = SCIMUserCreateInput

// SCIMUserPatch is a resolved, typed SCIM User patch operation set.
type SCIMUserPatch struct {
	SetActive        *bool
	SetUserName      *string
	SetExternalID    *string
	ClearExternalID  bool
	SetDisplayName   *string
	ClearDisplayName bool
	SetGivenName     *string
	ClearGivenName   bool
	SetFamilyName    *string
	ClearFamilyName  bool
	SetEmails        []SCIMEmail
	ReplaceEmails    bool
	ClearEmails      bool
}

// SCIMUser is the service projection of one mapped SCIM User.
type SCIMUser struct {
	ID           string
	ExternalID   string
	UserName     string
	DisplayName  string
	GivenName    string
	FamilyName   string
	Emails       []SCIMEmail
	Active       bool
	Status       string
	Version      int64
	CreatedAt    time.Time
	LastModified time.Time
}

// SCIMGroupCreateInput is a SCIM Group create payload.
type SCIMGroupCreateInput struct {
	ExternalID  string
	DisplayName string
	Members     []SCIMMemberRef
}

// SCIMGroupReplaceInput is a full SCIM Group replacement payload.
type SCIMGroupReplaceInput = SCIMGroupCreateInput

// SCIMGroupPatch is a resolved, typed SCIM Group patch operation set.
type SCIMGroupPatch struct {
	SetExternalID   *string
	ClearExternalID bool
	SetDisplayName  *string
	ReplaceMembers  *[]SCIMMemberRef
	AddMembers      []SCIMMemberRef
	RemoveMembers   []string
}

// SCIMGroup is the service projection of one mapped SCIM Group.
type SCIMGroup struct {
	ID           string
	ExternalID   string
	DisplayName  string
	Members      []SCIMMemberRef
	Status       string
	Version      int64
	CreatedAt    time.Time
	LastModified time.Time
}

// SCIMList is a bounded SCIM list response projection.
type SCIMList[T any] struct {
	TotalResults int
	StartIndex   int
	ItemsPerPage int
	Resources    []T
}

// SCIMAuthContext is produced only by SCIMService.Authenticate. Authority
// values come from the exact stored identity_connection/config row resolved
// from the request path connection id/key and verified provisioning
// credential; they never come from payload/query selectors.
type SCIMAuthContext struct {
	ConnectionID              string
	ConnectionKey             string
	ClientID                  string
	TenantID                  string
	ApplicationID             string
	RealmID                   string
	ConnectionConfigVersion   int
	GroupRoleMappings         map[string][]string
	AllowPrivilegedGroups     bool
	DeprovisionRevokeSessions bool
	CredentialSource          string
	verified                  bool
}

// SCIMConnectionConfigRequest creates or updates SCIM connection runtime
// config for one canonical identity_connections row.
type SCIMConnectionConfigRequest struct {
	ConnectionID              string              `json:"connection_id"`
	Enabled                   bool                `json:"enabled"`
	GroupRoleMappings         map[string][]string `json:"group_role_mappings,omitempty"`
	AllowPrivilegedGroups     bool                `json:"allow_privileged_groups,omitempty"`
	DeprovisionRevokeSessions *bool               `json:"deprovision_revoke_sessions,omitempty"`
	ExpectedVersion           *int                `json:"expected_version,omitempty"`
}

// SCIMConnectionConfigView is the response-safe SCIM config projection. The
// credential hash is never returned; CredentialToken is populated only once
// when a credential is minted.
type SCIMConnectionConfigView struct {
	ID                        string              `json:"id"`
	ConnectionID              string              `json:"connection_id"`
	TenantID                  string              `json:"tenant_id"`
	ApplicationID             string              `json:"application_id"`
	RealmID                   string              `json:"realm_id"`
	Enabled                   bool                `json:"enabled"`
	CredentialStatus          string              `json:"credential_status"`
	CredentialExpiresAt       *time.Time          `json:"credential_expires_at,omitempty"`
	CredentialRotatedAt       *time.Time          `json:"credential_rotated_at,omitempty"`
	CredentialRevokedAt       *time.Time          `json:"credential_revoked_at,omitempty"`
	GroupRoleMappings         map[string][]string `json:"group_role_mappings"`
	AllowPrivilegedGroups     bool                `json:"allow_privileged_groups"`
	DeprovisionRevokeSessions bool                `json:"deprovision_revoke_sessions"`
	ConfigVersion             int                 `json:"config_version"`
	CreatedAt                 time.Time           `json:"created_at"`
	UpdatedAt                 time.Time           `json:"updated_at"`
	CredentialToken           string              `json:"credential_token,omitempty"`
}

// SCIMCredentialRotationView returns a newly minted provisioning credential
// exactly once.
type SCIMCredentialRotationView struct {
	ConnectionID        string     `json:"connection_id"`
	CredentialToken     string     `json:"credential_token"`
	CredentialStatus    string     `json:"credential_status"`
	CredentialExpiresAt *time.Time `json:"credential_expires_at,omitempty"`
	CredentialRotatedAt *time.Time `json:"credential_rotated_at,omitempty"`
	ConfigVersion       int        `json:"config_version"`
}

// SCIMSecretResolver is the existing federation secret resolver signature
// reused for optional connection secret_ref credential binding.
type SCIMSecretResolver = FederationSecretResolver
