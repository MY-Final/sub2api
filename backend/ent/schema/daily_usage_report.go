package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type DailyUsageReport struct {
	ent.Schema
}

func (DailyUsageReport) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "daily_usage_reports"}}
}

func (DailyUsageReport) Fields() []ent.Field {
	pg := func(pgType string) map[string]string {
		return map[string]string{dialect.Postgres: pgType}
	}
	return []ent.Field{
		field.Int64("user_id").Immutable(),
		field.Time("report_date").SchemaType(pg("date")).Immutable(),
		field.Time("window_start").SchemaType(pg("timestamptz")).Immutable(),
		field.Time("window_end").SchemaType(pg("timestamptz")).Immutable(),
		field.Int64("request_count").Default(0),
		field.Float("wallet_cost").SchemaType(pg("decimal(20, 10)")).Default(0),
		field.Float("subscription_usage").SchemaType(pg("decimal(20, 10)")).Default(0),
		field.Float("total_cost").SchemaType(pg("decimal(20, 10)")).Default(0),
		field.Int64("total_tokens").Default(0),
		field.JSON("group_breakdown", []map[string]any{}).SchemaType(pg("jsonb")),
		field.Int("stats_version").Default(1),
		field.String("status").MaxLen(16).Default("pending"),
		field.Int("attempts").Default(0),
		field.Time("next_attempt_at").Optional().Nillable().SchemaType(pg("timestamptz")),
		field.String("last_error").MaxLen(500).Default(""),
		field.Time("generated_at").SchemaType(pg("timestamptz")),
		field.Time("sent_at").Optional().Nillable().SchemaType(pg("timestamptz")),
		field.Time("created_at").SchemaType(pg("timestamptz")),
		field.Time("updated_at").SchemaType(pg("timestamptz")),
	}
}

func (DailyUsageReport) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "report_date").Unique(),
		index.Fields("status", "next_attempt_at"),
		index.Fields("report_date"),
	}
}
