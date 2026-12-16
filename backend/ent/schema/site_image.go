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

type SiteImage struct {
	ent.Schema
}

func (SiteImage) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "site_images"},
	}
}

func (SiteImage) Fields() []ent.Field {
	return []ent.Field{
		field.String("purpose").
			MaxLen(20).
			NotEmpty().
			Validate(func(value string) error {
				if domain.IsValidSiteImagePurpose(value) {
					return nil
				}
				return domain.ErrSiteImagePurposeInvalid
			}),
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
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (SiteImage) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("object_key").Unique(),
		index.Fields("created_at", "id"),
	}
}
