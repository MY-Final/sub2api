package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

type UserNotificationPreference struct {
	ent.Schema
}

func (UserNotificationPreference) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "user_notification_preferences"}}
}

func (UserNotificationPreference) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id").Immutable(),
		field.Bool("usage_report_disabled").Default(false),
		field.String("email_reminder_policy").MaxLen(16).Default("normal"),
		field.Int64("email_reminder_until").Default(0),
		field.Time("updated_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (UserNotificationPreference) Indexes() []ent.Index {
	return nil
}
