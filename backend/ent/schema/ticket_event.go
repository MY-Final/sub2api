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

type TicketEvent struct {
	ent.Schema
}

func (TicketEvent) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ticket_events"},
	}
}

func (TicketEvent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("ticket_id"),
		field.Int64("actor_id"),
		field.String("action").
			MaxLen(32).
			NotEmpty(),
		field.String("from_status").
			MaxLen(20).
			Default(""),
		field.String("to_status").
			MaxLen(20).
			Default(""),
		field.Int64("assignee_id").
			Default(0),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (TicketEvent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("ticket_id"),
		index.Fields("actor_id"),
	}
}
