package sendjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "send_jobs"

var ResourceDefinition = metadata.BaseResource("SendJob", TableName, map[string]metadata.FieldDefinition{
	"status":        metadata.EnumField("Status", "status", []string{"pending", "running", "done", "failed"}),
	"scheduled_at":  {Name: "ScheduledAt", JSONName: "scheduled_at", DBColumn: "scheduled_at", DataType: metadata.Datetime, GoType: "*time.Time", Nullable: true, Responseable: true},
	"started_at":    {Name: "StartedAt", JSONName: "started_at", DBColumn: "started_at", DataType: metadata.Datetime, GoType: "*time.Time", Nullable: true, Responseable: true},
	"finished_at":   {Name: "FinishedAt", JSONName: "finished_at", DBColumn: "finished_at", DataType: metadata.Datetime, GoType: "*time.Time", Nullable: true, Responseable: true},
	"total_count":   {Name: "TotalCount", JSONName: "total_count", DBColumn: "total_count", DataType: metadata.Long, GoType: "int", Responseable: true},
	"success_count": {Name: "SuccessCount", JSONName: "success_count", DBColumn: "success_count", DataType: metadata.Long, GoType: "int", Responseable: true},
	"failed_count":  {Name: "FailedCount", JSONName: "failed_count", DBColumn: "failed_count", DataType: metadata.Long, GoType: "int", Responseable: true},
})
