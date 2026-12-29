package golang

import (
	"fmt"
	"strings"

	"github.com/sqlc-dev/plugin-sdk-go/metadata"

	"github.com/sqlc-dev/sqlc-gen-go/internal/inflection"
	"github.com/sqlc-dev/sqlc-gen-go/internal/opts"
)

// ParamsItem describes one element of every array parameter of a query.
type ParamsItem struct {
	Name   string
	Fields []ParamsItemField
	// Scalars are the parameters that are not arrays.
	Scalars []ParamsItemField
}

type ParamsItemField struct {
	Name  string // field of the item, or argument of Reset for a scalar
	Type  string
	Param string // field of the params struct
}

func (i ParamsItem) ScalarPairs() string {
	pairs := make([]string, 0, len(i.Scalars))
	for _, s := range i.Scalars {
		pairs = append(pairs, s.Name+" "+s.Type)
	}
	return strings.Join(pairs, ", ")
}

// buildParamsItem returns nil unless the query has at least two array parameters.
func buildParamsItem(cmd, methodName string, params *Struct, options *opts.Options) (*ParamsItem, error) {
	if strings.HasPrefix(cmd, ":batch") || cmd == metadata.CmdCopyFrom {
		return nil, nil
	}

	item := &ParamsItem{Name: methodName + "Item"}
	seen := map[string]string{}
	for _, f := range params.Fields {
		if !isArrayParam(f) {
			name := escape(toLowerCase(f.Name))
			if name == paramsReceiver {
				name += "_2"
			}
			item.Scalars = append(item.Scalars, ParamsItemField{Name: name, Type: f.Type, Param: f.Name})
			continue
		}
		name := StructName(singularParamName(f.DBName), options)
		if other, ok := seen[name]; ok {
			return nil, fmt.Errorf("query %s: array parameters %s and %s have the same item name %s",
				methodName, other, f.Name, name)
		}
		seen[name] = f.Name
		item.Fields = append(item.Fields, ParamsItemField{
			Name:  name,
			Type:  strings.TrimPrefix(f.Type, "[]"),
			Param: f.Name,
		})
	}
	if len(item.Fields) < 2 {
		return nil, nil
	}
	for _, f := range params.Fields {
		if f.Name == "Append" || f.Name == "Grow" || f.Name == "Reset" {
			return nil, fmt.Errorf("query %s: parameter %s conflicts with a method of %s", methodName, f.Name, params.Name)
		}
	}
	return item, nil
}

// paramsReceiver is the receiver name used in paramsItem.tmpl.
const paramsReceiver = "p"

func isArrayParam(f Field) bool {
	return f.Column.IsArray && !f.Column.IsSqlcSlice && strings.HasPrefix(f.Type, "[]")
}

// singularParamName makes only the last word singular: wbp_post_bodies becomes wbp_post_body.
func singularParamName(name string) string {
	last := strings.LastIndex(name, "_") + 1
	return name[:last] + inflection.Singular(inflection.SingularParams{Name: name[last:]})
}
