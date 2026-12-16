package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

type DailyUsageReportRun struct {
	ent.Schema
}

func (DailyUsageReportRun) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "daily_usage_report_runs"}}
}

func (DailyUsageReportRun) Fields() []ent.Field {
	pg := func(pgType string) map[string]string {
		return map[string]string{dialect.Postgres: pgType}
	}
	return []ent.Field{
		field.Time("report_date").SchemaType(pg("date")).Immutable(),
		field.String("status").MaxLen(16).Default("running"),
		field.Int("attempts").Default(0),
		field.String("lease_owner").MaxLen(128).Default(""),
		field.Time("lease_expires_at").SchemaType(pg("timestamptz")),
		field.Time("started_at").SchemaType(pg("timestamptz")),
		field.Time("finished_at").Optional().Nillable().SchemaType(pg("timestamptz")),
		field.String("last_error").MaxLen(500).Default(""),
		field.Time("updated_at").SchemaType(pg("timestamptz")),
	}
}

func (DailyUsageReportRun) Indexes() []ent.Index {
	return nil
}
