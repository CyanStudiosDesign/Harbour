package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/CyanStudiosDesign/Go-Backend/internal/auth"
	"github.com/CyanStudiosDesign/Go-Backend/internal/db"
	"github.com/CyanStudiosDesign/Go-Backend/internal/httpx"
	"github.com/CyanStudiosDesign/Go-Backend/internal/permissions"
	"github.com/CyanStudiosDesign/Go-Backend/internal/projectauth"
	"github.com/CyanStudiosDesign/Go-Backend/internal/projectconfig"
	"github.com/graphql-go/graphql"
)

type graphQLRequest struct {
	Query         string                 `json:"query"`
	Variables     map[string]interface{} `json:"variables"`
	OperationName string                 `json:"operationName"`
}

// GraphQLHandler exposes configured collections as read-only GraphQL fields.
// It intentionally reuses Harbour's collection visibility rules and only
// exposes collections opted into .harbour/config.yaml.
func GraphQLHandler(projectDir string, adminAuth *auth.Service, userAuth *projectauth.Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg, err := projectconfig.Load(projectDir)
		if err != nil {
			httpx.WriteError(w, 500, err.Error())
			return
		}
		if !cfg.API.GraphQL.Enabled {
			http.NotFound(w, r)
			return
		}
		var input graphQLRequest
		if !httpx.ReadJSON(w, r, &input) || strings.TrimSpace(input.Query) == "" {
			return
		}
		schema, err := buildGraphQLSchema(cfg, r, adminAuth, userAuth)
		if err != nil {
			httpx.WriteError(w, 500, err.Error())
			return
		}
		result := graphql.Do(graphql.Params{Schema: schema, RequestString: input.Query, VariableValues: input.Variables, OperationName: input.OperationName, Context: r.Context()})
		status := http.StatusOK
		if len(result.Errors) > 0 {
			status = http.StatusBadRequest
		}
		httpx.WriteJSON(w, status, result)
	})
}

func buildGraphQLSchema(cfg projectconfig.Config, r *http.Request, adminAuth *auth.Service, userAuth *projectauth.Service) (graphql.Schema, error) {
	fields := graphql.Fields{}
	tables, err := db.GetTables()
	if err != nil {
		return graphql.Schema{}, err
	}
	for _, table := range tables {
		if !cfg.ExposesGraphQL(table) {
			continue
		}
		if !graphQLReadAllowed(r, table, adminAuth, userAuth) {
			continue
		}
		columns, err := db.GetColumns(table)
		if err != nil {
			continue
		}
		allowed := map[string]bool{}
		configured := cfg.GraphQLFields(table)
		for _, name := range configured {
			allowed[name] = true
		}
		objectFields := graphql.Fields{}
		for _, column := range columns {
			if len(allowed) > 0 && !allowed[column.Name] {
				continue
			}
			name := column.Name
			objectFields[name] = &graphql.Field{Type: graphql.String}
		}
		object := graphql.NewObject(graphql.ObjectConfig{Name: graphQLTypeName(table), Fields: objectFields})
		tableName := table
		fields[table] = &graphql.Field{Type: graphql.NewList(object), Resolve: func(p graphql.ResolveParams) (interface{}, error) {
			rows, err := db.GetRows(tableName)
			if err != nil {
				return nil, err
			}
			out := make([]map[string]interface{}, 0, len(rows))
			for _, row := range rows {
				value := map[string]interface{}{}
				for key, item := range row {
					if len(allowed) > 0 && !allowed[key] {
						continue
					}
					value[key] = fmt.Sprint(item)
				}
				out = append(out, value)
			}
			return out, nil
		}}
	}
	return graphql.NewSchema(graphql.SchemaConfig{Query: graphql.NewObject(graphql.ObjectConfig{Name: "Query", Fields: fields})})
}

func graphQLTypeName(table string) string {
	parts := strings.FieldsFunc(table, func(r rune) bool { return r == '_' || r == '-' })
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "") + "Record"
}

func graphQLReadAllowed(r *http.Request, table string, adminAuth *auth.Service, userAuth *projectauth.Service) bool {
	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		if _, err := adminAuth.Validate(r.Context(), cookie.Value); err == nil {
			return true
		}
	}
	rule, _, err := permissions.GetRule(table, "read")
	if err != nil {
		return false
	}
	if rule == permissions.RulePublic {
		return true
	}
	if rule != permissions.RuleAuthenticated {
		return false
	}
	_, err = userAuth.Validate(r.Context(), projectauth.BearerToken(r))
	return err == nil
}
