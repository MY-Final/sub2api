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

type AnnouncementImage struct {
	ent.Schema
}

func (AnnouncementImage) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "announcement_images"},
	}
}

func (AnnouncementImage) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("announcement_id").
			Optional().
			Nillable(),
		field.String("object_key").
			MaxLen(512).
			NotEmpty(),
		field.String("content_type").
			MaxLen(32).
			NotEmpty(),
		field.Int64("size").
			Positive(),
		field.Int("width").
			Positive(),
		field.Int("height").
			Positive(),
		field.Int("position").
			Default(0).
			Range(0, 8).
			SchemaType(map[string]string{dialect.Postgres: "smallint"}),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (AnnouncementImage) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("object_key").Unique(),
		index.Fields("announcement_id", "position").
			Unique().
			Annotations(entsql.IndexWhere("announcement_id IS NOT NULL")),
		index.Fields("created_at", "id").
			Annotations(entsql.IndexWhere("announcement_id IS NULL")),
	}
}
