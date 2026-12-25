package golang

import (
	"context"
	"strings"
	"testing"

	"github.com/sqlc-dev/plugin-sdk-go/plugin"
)

func generateSlicePointerQuery(t *testing.T, extraOptions string, columns ...*plugin.Column) string {
	t.Helper()

	resp, err := Generate(context.Background(), &plugin.GenerateRequest{
		Settings: &plugin.Settings{Engine: "postgresql"},
		Catalog:  &plugin.Catalog{DefaultSchema: "public"},
		PluginOptions: []byte(`{"package":"db","sql_package":"pgx/v5","emit_result_slice_pointer":true` +
			extraOptions + `}`),
		Queries: []*plugin.Query{{
			Name:     "ListItems",
			Cmd:      ":many",
			Text:     "select 1",
			Filename: "query.sql",
			Columns:  columns,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range resp.Files {
		if f.Name == "query.sql.go" {
			return string(f.Contents)
		}
	}
	t.Fatal("query.sql.go was not generated")
	return ""
}

func TestResultSlicePointerScan(t *testing.T) {
	id := &plugin.Column{Name: "id", NotNull: true, Type: &plugin.Identifier{Name: "text"}}
	sum := &plugin.Column{Name: "sum", NotNull: true, Type: &plugin.Identifier{Name: "int8"}}

	const inPlace = `		*dest = append(*dest, ListItemsRow{})
		i := &(*dest)[len(*dest)-1]
		if err := rows.Scan(&i.ID, &i.Sum); err != nil {
			*dest = (*dest)[:len(*dest)-1]
			return err
		}
	}
`
	for _, tc := range []struct {
		name    string
		options string
		columns []*plugin.Column
		want    string
	}{
		{"struct is scanned in place", "", []*plugin.Column{id, sum}, inPlace},
		{
			"struct pointer", `,"emit_result_struct_pointers":true`,
			[]*plugin.Column{id, sum}, "*dest = append(*dest, &i)",
		},
		{"scalar", "", []*plugin.Column{id}, "*dest = append(*dest, id)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := generateSlicePointerQuery(t, tc.options, tc.columns...)
			if !strings.Contains(got, tc.want) {
				t.Errorf("want fragment:\n%s\ngot:\n%s", tc.want, got)
			}
		})
	}
}
