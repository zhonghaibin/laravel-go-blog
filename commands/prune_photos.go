package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
	"app/lang"
)

type PrunePhotos struct{}

func (*PrunePhotos) Name() string        { return "photos:prune" }
func (*PrunePhotos) Description() string { return lang.Text("albums.prune_description") }
func (*PrunePhotos) Run(ctx context.Context, c *console.Console) error {
	count, err := actions.PrunePhotoFiles(ctx)
	if err != nil {
		return err
	}
	c.Line(lang.Text("albums.pruned", count))
	return nil
}
