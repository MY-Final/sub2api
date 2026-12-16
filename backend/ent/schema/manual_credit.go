package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ManualCredit holds an append-only administrator balance credit record.
type ManualCredit struct {
	ent.Schema
}

func (ManualCredit) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "manual_credits"},
	}
}

func (ManualCredit) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id"),
		field.Float("paid_amount").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("bonus_amount").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.String("reason").
			MaxLen(500),
		field.String("reference").
			MaxLen(128).
			Default(""),
		field.String("remark").
			MaxLen(500).
			Default(""),
		field.String("idempotency_key").
			MaxLen(128),
		field.Int64("operator_id"),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (ManualCredit) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("operator_id", "idempotency_key").Unique(),
		index.Fields("user_id", "created_at"),
		index.Fields("operator_id", "created_at"),
		index.Fields("created_at"),
	}
}
