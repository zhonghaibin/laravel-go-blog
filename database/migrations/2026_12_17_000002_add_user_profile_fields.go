package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addUserProfileFields(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("bio").Length(500).Default("")
		table.String("avatar_url").Length(2000).Default("")
		table.String("website").Length(2000).Default("")
		table.BigInteger("profile_version").Default(1)
	})
}
