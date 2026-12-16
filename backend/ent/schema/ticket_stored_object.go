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

type TicketStoredObject struct {
	ent.Schema
}

func (TicketStoredObject) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ticket_stored_objects"},
	}
}

func (TicketStoredObject) Fields() []ent.Field {
	return []ent.Field{
		field.String("object_key").
			MaxLen(512).
			NotEmpty().
			Unique(),
		field.String("endpoint").
			MaxLen(255).
			NotEmpty(),
		field.String("bucket").
			MaxLen(64).
			NotEmpty(),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("expires_at").
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (TicketStoredObject) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("created_at"),
		index.Fields("expires_at"),
	}
}
