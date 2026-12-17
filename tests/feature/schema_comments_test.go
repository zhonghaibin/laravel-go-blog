package feature_test

import (
	"strings"
	"testing"

	"app/tests"
	"go.laravel.com/db"
)

func TestAllTablesAndColumnsHaveComments(t *testing.T) {
	client := tests.New(t)
	objects, err := db.Select[struct {
		ObjectName string
		Comment    string
	}](client.Context(), `
		SELECT format('%I.%I', n.nspname, c.relname) AS object_name,
		       COALESCE(obj_description(c.oid, 'pg_class'), '') AS comment
		FROM pg_catalog.pg_class c
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema() AND c.relkind IN ('r', 'p')
		UNION ALL
		SELECT format('%I.%I.%I', n.nspname, c.relname, a.attname) AS object_name,
		       COALESCE(col_description(c.oid, a.attnum), '') AS comment
		FROM pg_catalog.pg_class c
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
		WHERE n.nspname = current_schema() AND c.relkind IN ('r', 'p')
		  AND a.attnum > 0 AND NOT a.attisdropped
		ORDER BY object_name
	`)
	if err != nil {
		t.Fatal(err)
	}
	if len(objects) == 0 {
		t.Fatal("no application tables found")
	}
	for _, object := range objects {
		if strings.TrimSpace(object.Comment) == "" {
			t.Errorf("missing database comment: %s", object.ObjectName)
		}
	}
}
