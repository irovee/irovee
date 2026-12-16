package portablefunctionversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "portable_function_versions"

var ResourceDefinition = metadata.BaseResource("PortableFunctionVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"app_id":                metadata.StringField("AppID", "app_id", ""),
	"portable_function_id":  metadata.StringField("PortableFunctionID", "portable_function_id", ""),
	"function_version":      metadata.IntField("FunctionVersion", "function_version", ""),
	"source_text":           metadata.TextField("SourceText", "source_text"),
	"canonical_ir_json":     metadata.JSONField("CanonicalIrJson", "canonical_ir_json"),
	"source_digest":         metadata.StringField("SourceDigest", "source_digest", ""),
	"compiler_version":      metadata.StringField("CompilerVersion", "compiler_version", ""),
	"wasm_artifact_ref":     metadata.NullableStringField("WasmArtifactRef", "wasm_artifact_ref"),
	"state":                 metadata.EnumField("State", "state", []string{"draft", "in_review", "approved", "published", "superseded", "rejected"}),
	"reviewed_by":           metadata.NullableStringField("ReviewedBy", "reviewed_by"),
	"reviewed_at":           metadata.NullableTimeField("ReviewedAt", "reviewed_at"),
	"published_at":          metadata.NullableTimeField("PublishedAt", "published_at"),
	"wasm_artifact_digest":  metadata.NullableStringField("WasmArtifactDigest", "wasm_artifact_digest"),
	"compiler_image_digest": metadata.NullableStringField("CompilerImageDigest", "compiler_image_digest"),
	"compile_state":         metadata.EnumField("CompileState", "compile_state", []string{"pending", "queued", "compiling", "succeeded", "failed"}),
	"compile_error_code":    metadata.NullableStringField("CompileErrorCode", "compile_error_code"),
	"compile_error_message": metadata.NullableStringField("CompileErrorMessage", "compile_error_message"),
	"compiled_at":           metadata.NullableTimeField("CompiledAt", "compiled_at"),
})
