package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type DailyUsageReportRecipient struct {
	ent.Schema
}

func (DailyUsageReportRecipient) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "daily_usage_report_recipients"}}
}

func (DailyUsageReportRecipient) Fields() []ent.Field {
	pg := func(pgType string) map[string]string {
		return map[string]string{dialect.Postgres: pgType}
	}
	return []ent.Field{
		field.Int64("report_id").Immutable(),
		field.String("email").MaxLen(320).Immutable(),
		field.String("status").MaxLen(16).Default("pending"),
		field.Int("attempts").Default(0),
		field.String("last_error").MaxLen(500).Default(""),
		field.Time("sent_at").Optional().Nillable().SchemaType(pg("timestamptz")),
		field.Time("updated_at").SchemaType(pg("timestamptz")),
	}
}

func (DailyUsageReportRecipient) Indexes() []ent.Index {
	return []ent.Index{index.Fields("report_id", "email").Unique()}
}
