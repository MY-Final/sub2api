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

type TicketRead struct {
	ent.Schema
}

func (TicketRead) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ticket_reads"},
	}
}

func (TicketRead) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("ticket_id"),
		field.Int64("user_id"),
		field.Int64("version").
			Default(0),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (TicketRead) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("ticket_id", "user_id").Unique(),
		index.Fields("user_id"),
	}
}
