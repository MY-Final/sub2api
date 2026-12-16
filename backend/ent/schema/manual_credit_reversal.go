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

// ManualCreditReversal holds the one-time reversal record for a manual credit.
type ManualCreditReversal struct {
	ent.Schema
}

func (ManualCreditReversal) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "manual_credit_reversals"},
	}
}

func (ManualCreditReversal) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("manual_credit_id"),
		field.Int64("operator_id"),
		field.String("reason").
			MaxLen(500),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (ManualCreditReversal) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("manual_credit_id").Unique(),
		index.Fields("operator_id", "created_at"),
		index.Fields("created_at"),
	}
}
