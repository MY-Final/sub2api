package schema

import (
	"fmt"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// FinancialOperation holds an append-only balance movement ledger entry.
type FinancialOperation struct {
	ent.Schema
}

func (FinancialOperation) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "financial_operations"},
	}
}

func (FinancialOperation) Fields() []ent.Field {
	return []ent.Field{
		field.String("operation_type").
			MaxLen(32).
			Validate(func(value string) error {
				switch value {
				case "manual_credit", "manual_credit_reversal":
					return nil
				default:
					return fmt.Errorf("financial operation type must be manual_credit or manual_credit_reversal")
				}
			}),
		field.Int64("operator_id"),
		field.Int64("target_user_id"),
		field.Int64("manual_credit_id"),
		field.Int64("reversal_id").
			Optional().
			Nillable(),
		field.Float("paid_delta").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("bonus_delta").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("paid_before").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("bonus_before").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("paid_after").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("bonus_after").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.String("reason").
			MaxLen(500),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (FinancialOperation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("manual_credit_id", "id"),
		index.Fields("target_user_id", "id"),
		index.Fields("operator_id", "id"),
		index.Fields("created_at"),
	}
}
