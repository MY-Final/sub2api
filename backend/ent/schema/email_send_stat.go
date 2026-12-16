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

type EmailSendStat struct {
	ent.Schema
}

func (EmailSendStat) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "email_send_stats"},
	}
}

func (EmailSendStat) Fields() []ent.Field {
	return []ent.Field{
		field.Time("stat_date").
			SchemaType(map[string]string{dialect.Postgres: "date"}).
			Comment("统计日期"),
		field.String("purpose").
			MaxLen(32).
			NotEmpty().
			Comment("邮件用途"),
		field.String("provider").
			MaxLen(16).
			NotEmpty().
			Comment("实际传输"),
		field.Int64("delivered").
			Default(0).
			Comment("投递成功次数"),
		field.Int64("failed").
			Default(0).
			Comment("投递失败次数"),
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

func (EmailSendStat) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("stat_date", "purpose", "provider").Unique(),
		index.Fields("stat_date"),
	}
}
