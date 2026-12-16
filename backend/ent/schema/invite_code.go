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

type InviteCode struct {
	ent.Schema
}

func (InviteCode) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "invite_codes"},
	}
}

func (InviteCode) Fields() []ent.Field {
	return []ent.Field{
		field.String("code").
			MaxLen(64).
			NotEmpty().
			Unique(),
		field.String("name").
			MaxLen(100).
			NotEmpty(),
		field.String("campaign_tag").
			MaxLen(50).
			Default(""),
		field.String("remark").
			MaxLen(500).
			Default(""),
		field.Bool("enabled").
			Default(true),
		field.Int64("max_claims").
			Default(0),
		field.Int64("claimed_count").
			Default(0),
		field.Time("starts_at").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("ends_at").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Float("invitee_bonus_reward").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}).
			Default(0),
		field.Float("inviter_bonus_reward").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}).
			Default(0),
		field.Int64("inviter_user_id").
			Optional().
			Nillable(),
		field.Int64("created_by"),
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

func (InviteCode) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("enabled"),
		index.Fields("campaign_tag"),
		index.Fields("created_at"),
	}
}
