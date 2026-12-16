package appidentitydomain

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_identity_domains"

var ResourceDefinition = metadata.BaseResource("AppIdentityDomain", TableName, map[string]metadata.FieldDefinition{
	"application_id":  metadata.UUIDField("ApplicationID", "application_id", false),
	"app_identity_id": metadata.UUIDField("AppIdentityID", "app_identity_id", false),
	"environment_key": metadata.StringField("EnvironmentKey", "environment_key", ""),
	"surface_key":     metadata.StringField("SurfaceKey", "surface_key", ""),
	"hostname":        metadata.StringField("Hostname", "hostname", ""),
	"origin":          metadata.TextField("Origin", "origin"),
	"status":          metadata.StringField("Status", "status", ""),
})
