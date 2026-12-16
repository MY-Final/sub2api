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

type TicketAttachment struct {
	ent.Schema
}

func (TicketAttachment) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ticket_attachments"},
	}
}

func (TicketAttachment) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("ticket_id"),
		field.Int64("message_id"),
		field.String("name").
			MaxLen(160).
			NotEmpty(),
		field.String("content_type").
			MaxLen(64).
			NotEmpty(),
		field.Int64("size"),
		field.String("object_key").
			MaxLen(512).
			Default(""),
		field.String("endpoint").
			MaxLen(255).
			Default(""),
		field.String("bucket").
			MaxLen(64).
			Default(""),
		field.Time("expires_at").
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (TicketAttachment) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("ticket_id"),
		index.Fields("message_id"),
		index.Fields("object_key"),
	}
}
