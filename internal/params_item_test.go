package golang

import (
	"context"
	"strings"
	"testing"

	"github.com/sqlc-dev/plugin-sdk-go/plugin"
)

func generateParamsItem(t *testing.T, extraOptions, cmd string, params ...*plugin.Column) (string, error) {
	t.Helper()

	query := &plugin.Query{Name: "SaveItems", Cmd: cmd, Text: "select 1", Filename: "query.sql"}
	for i, column := range params {
		query.Params = append(query.Params, &plugin.Parameter{Number: int32(i + 1), Column: column})
	}
	resp, err := Generate(context.Background(), &plugin.GenerateRequest{
		Settings: &plugin.Settings{Engine: "postgresql"},
		Catalog:  &plugin.Catalog{DefaultSchema: "public"},
		PluginOptions: []byte(`{"package":"db","sql_package":"pgx/v5","emit_params_item":true` +
			extraOptions + `}`),
		Queries: []*plugin.Query{query},
	})
	if err != nil {
		return "", err
	}
	for _, f := range resp.Files {
		if f.Name == "query.sql.go" {
			return string(f.Contents), nil
		}
	}
	t.Fatal("query.sql.go was not generated")
	return "", nil
}

func paramColumn(name, typ string, array bool) *plugin.Column {
	column := &plugin.Column{
		Name: name, NotNull: true, IsNamedParam: true, Type: &plugin.Identifier{Name: typ}, IsArray: array,
	}
	if array {
		column.ArrayDims = 1
	}
	return column
}

func TestParamsItem(t *testing.T) {
	got, err := generateParamsItem(t, `,"rename":{"param":"Params"}`, ":exec",
		paramColumn("user_ids", "text", true),
		paramColumn("updated_by", "text", false),
		paramColumn("post_bodies", "bytea", true),
		paramColumn("loyalty_bonuses", "int8", true),
		paramColumn("meta", "text", true),
		paramColumn("params", "text", true),
	)
	if err != nil {
		t.Fatal(err)
	}
	const want = `// SaveItemsItem is one element of every array parameter of SaveItemsParams.
type SaveItemsItem struct {
	UserID       string
	PostBody     []byte
	LoyaltyBonus int64
	Meta         string
	Params       string
}

// Reset empties the array parameters but keeps their memory, and sets the other parameters.
func (p *SaveItemsParams) Reset(updatedBy string) {
	p.UpdatedBy = updatedBy
	p.UserIds = p.UserIds[:0]
	p.PostBodies = p.PostBodies[:0]
	p.LoyaltyBonuses = p.LoyaltyBonuses[:0]
	p.Meta = p.Meta[:0]
	p.Params = p.Params[:0]
}

// Grow makes room for n more elements in every array parameter, so that n calls of Append do not allocate.
func (p *SaveItemsParams) Grow(n int) {
	p.UserIds = slices.Grow(p.UserIds, n)
	p.PostBodies = slices.Grow(p.PostBodies, n)
	p.LoyaltyBonuses = slices.Grow(p.LoyaltyBonuses, n)
	p.Meta = slices.Grow(p.Meta, n)
	p.Params = slices.Grow(p.Params, n)
}

// Append adds one element to every array parameter.
func (p *SaveItemsParams) Append(item SaveItemsItem) {
	p.UserIds = append(p.UserIds, item.UserID)
	p.PostBodies = append(p.PostBodies, item.PostBody)
	p.LoyaltyBonuses = append(p.LoyaltyBonuses, item.LoyaltyBonus)
	p.Meta = append(p.Meta, item.Meta)
	p.Params = append(p.Params, item.Params)
}
`
	if !strings.Contains(got, want) {
		t.Errorf("want fragment:\n%s\ngot:\n%s", want, got)
	}
	if !strings.Contains(got, "\t\"slices\"\n") {
		t.Errorf("slices must be imported:\n%s", got)
	}
}

func TestParamsItemWithoutScalars(t *testing.T) {
	got, err := generateParamsItem(t, "", ":execrows",
		paramColumn("ids", "text", true), paramColumn("sums", "int8", true))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "func (p *SaveItemsParams) Reset() {") {
		t.Errorf("Reset must have no arguments:\n%s", got)
	}
}

func TestParamsItemIsNotEmitted(t *testing.T) {
	ids, sums := paramColumn("ids", "text", true), paramColumn("sums", "int8", true)
	for _, tc := range []struct {
		name, options, cmd string
		params             []*plugin.Column
	}{
		{"option is off", `,"emit_params_item":false`, ":exec", []*plugin.Column{ids, sums}},
		{"one array", "", ":exec", []*plugin.Column{ids, paramColumn("lim", "int8", false)}},
		{"batch", "", ":batchexec", []*plugin.Column{ids, sums}},
		{"bytea is not an array", "", ":exec", []*plugin.Column{ids, paramColumn("body", "bytea", false)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := generateParamsItem(t, tc.options, tc.cmd, tc.params...)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(got, "SaveItemsItem") {
				t.Errorf("unexpected item:\n%s", got)
			}
			if strings.Contains(got, `"slices"`) {
				t.Errorf("unexpected import of slices:\n%s", got)
			}
		})
	}
}

func TestParamsItemErrors(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		params     []*plugin.Column
	}{
		{
			"same item name", "have the same item name ID",
			[]*plugin.Column{paramColumn("id", "text", true), paramColumn("ids", "text", true)},
		},
		{
			"method name", "parameter Reset conflicts",
			[]*plugin.Column{
				paramColumn("ids", "text", true), paramColumn("sums", "int8", true), paramColumn("reset", "bool", false),
			},
		},
		{
			"grow method name", "parameter Grow conflicts",
			[]*plugin.Column{
				paramColumn("ids", "text", true), paramColumn("sums", "int8", true), paramColumn("grow", "bool", false),
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := generateParamsItem(t, "", ":exec", tc.params...)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want error %q, got %v", tc.want, err)
			}
		})
	}
}
