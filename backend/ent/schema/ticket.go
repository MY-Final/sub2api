package schema

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Ticket struct {
	ent.Schema
}

func (Ticket) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tickets"},
	}
}

func (Ticket) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id"),
		field.String("title").
			MaxLen(domain.TicketMaxTitleRunes).
			NotEmpty(),
		field.String("category").
			MaxLen(20).
			NotEmpty(),
		field.String("request_id").
			MaxLen(domain.TicketMaxRelatedFieldRune).
			Default(""),
		field.String("order_number").
			MaxLen(domain.TicketMaxRelatedFieldRune).
			Default(""),
		field.String("model_name").
			MaxLen(domain.TicketMaxRelatedFieldRune).
			Default(""),
		field.Int64("occurred_at").
			Default(0),
		field.String("status").
			MaxLen(20).
			Default(domain.TicketStatusPending),
		field.Int64("assignee_id").
			Default(0),
		field.Int64("version").
			Default(1),
		field.Int64("closed_at").
			Default(0),
		field.String("idempotency_key").
			MaxLen(domain.TicketMaxIdempotencyRunes).
			NotEmpty(),
		field.String("request_hash").
			MaxLen(64).
			NotEmpty(),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (Ticket) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "idempotency_key").Unique(),
		index.Fields("user_id", "status"),
		index.Fields("status"),
		index.Fields("category"),
		index.Fields("assignee_id"),
		index.Fields("closed_at"),
		index.Fields("status", "closed_at"),
		index.Fields("updated_at"),
	}
}
