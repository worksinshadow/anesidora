package store

import (
	"strings"
	"testing"

	"github.com/RyannKim327/constellation/db"
	"github.com/RyannKim327/constellation/schema"
)

func TestDeleteFileSQLUsesDialectPlaceholders(t *testing.T) {
	conn := &db.DB{Dialect: schema.Postgres}
	query, args, err := db.Delete[File](conn).Where("id = ? AND user_id = ?", 7, 3).SQL()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, `DELETE FROM "tbl_files"`) || !strings.Contains(query, `id = $1`) || !strings.Contains(query, `user_id = $2`) {
		t.Fatalf("unexpected postgres delete SQL: %s", query)
	}
	if len(args) != 2 || args[0] != 7 || args[1] != 3 {
		t.Fatalf("unexpected args: %v", args)
	}
}
