package golang

import (
	"testing"

	"github.com/sqlc-dev/plugin-sdk-go/plugin"

	"github.com/sqlc-dev/sqlc-gen-go/internal/opts"
)

func TestGoType_NullArrayElements(t *testing.T) {
	enabled := opts.Options{SqlPackage: "pgx/v5", EmitPointersForNullArrayElements: true}
	tests := []struct {
		name    string
		options opts.Options
		dbType  string
		column  *plugin.Column
		want    string
	}{
		{"narg", enabled, "text", &plugin.Column{IsNamedParam: true, IsArray: true, ArrayDims: 1}, "[]*string"},
		{"narg bool", enabled, "bool", &plugin.Column{IsNamedParam: true, IsArray: true, ArrayDims: 1}, "[]*bool"},
		{"narg bytea", enabled, "bytea", &plugin.Column{IsNamedParam: true, IsArray: true, ArrayDims: 1}, "[][]byte"},
		{"arg", enabled, "text", &plugin.Column{IsNamedParam: true, IsArray: true, ArrayDims: 1, NotNull: true}, "[]string"},
		{"result column", enabled, "text", &plugin.Column{IsArray: true, ArrayDims: 1}, "[]string"},
		{"disabled", opts.Options{SqlPackage: "pgx/v5"}, "text", &plugin.Column{IsNamedParam: true, IsArray: true, ArrayDims: 1}, "[]string"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := &plugin.GenerateRequest{
				Settings: &plugin.Settings{Engine: "postgresql"},
				Catalog:  &plugin.Catalog{DefaultSchema: "public"},
			}
			tc.column.Type = &plugin.Identifier{Name: tc.dbType}
			if got := goType(req, &tc.options, tc.column); got != tc.want {
				t.Errorf("want %s, got %s", tc.want, got)
			}
		})
	}
}
