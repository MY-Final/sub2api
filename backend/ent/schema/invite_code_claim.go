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

type InviteCodeClaim struct {
	ent.Schema
}

func (InviteCodeClaim) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "invite_code_claims"},
	}
}

func (InviteCodeClaim) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("invite_code_id"),
		field.Int64("user_id").
			Unique(),
		field.Int64("inviter_user_id").
			Optional().
			Nillable(),
		field.Time("claimed_at").
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.String("reward_status").
			MaxLen(20).
			Default(domain.InviteCodeRewardStatusNoReward),
		field.String("failure_reason").
			MaxLen(500).
			Default(""),
		field.Float("invitee_reward_amount").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}).
			Default(0),
		field.Float("inviter_reward_amount").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}).
			Default(0),
		field.String("source_ip").
			MaxLen(64).
			Default(""),
	}
}

func (InviteCodeClaim) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("invite_code_id", "claimed_at", "id").
			Annotations(entsql.DescColumns("claimed_at", "id")),
		index.Fields("inviter_user_id"),
	}
}
