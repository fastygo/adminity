// Package cabinet provides the Client Cabinet & Support Tickets module built on fastygo/core/appkit.
package cabinet

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"

	"github.com/fastygo/core/appkit"
	"github.com/fastygo/core/meta"
	"github.com/fastygo/core/panel"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/service"
)

//go:embed entity.json
var entityModelJSON []byte

// EntityModel returns the Entity v3 schema for the cabinet dataset.
func EntityModel() json.RawMessage {
	return json.RawMessage(entityModelJSON)
}

func matchesOwner(s meta.Session, rec panel.Row) bool {
	owner, _ := rec.Data["ownerUser"].(string)
	owner = strings.ToLower(strings.TrimSpace(owner))
	if owner == "" {
		return false
	}
	if u := strings.ToLower(strings.TrimSpace(s.Username)); u != "" && owner == u {
		return true
	}
	if e := strings.ToLower(strings.TrimSpace(s.Email)); e != "" && owner == e {
		return true
	}
	return false
}

// Module returns the self-contained Client Cabinet appkit.Module.
func Module() appkit.Module {
	return appkit.Module{
		Name:         "cabinet",
		ManifestPath: "design/modules/cabinet/manifest.json",
		Schemas: []appkit.Schema{
			{Dataset: "cabinet", EntityModel: EntityModel()},
		},
		Dashboards: []panel.Dashboard{{
			ID:     "cabinet",
			Title:  "Support cabinet",
			Titles: map[string]string{"ru": "Кабинет поддержки"},
			Widgets: []panel.Widget{
				{ID: "tickets-count", Title: "Tickets", Titles: map[string]string{"ru": "Тикеты"}, Type: "stat", Resource: "cabinet/tickets", Query: panel.AggregateQuery{Op: "count"}},
				{ID: "tickets-by-status", Title: "Tickets by status", Titles: map[string]string{"ru": "Тикеты по статусу"}, Type: "chart", Resource: "cabinet/tickets", Query: panel.AggregateQuery{Op: "count", GroupBy: "status"}},
				{ID: "tickets-by-priority", Title: "Tickets by priority", Titles: map[string]string{"ru": "Тикеты по приоритету"}, Type: "chart", Resource: "cabinet/tickets", Query: panel.AggregateQuery{Op: "count", GroupBy: "priority"}},
				{ID: "recent-tickets", Title: "Recent tickets", Titles: map[string]string{"ru": "Последние тикеты"}, Type: "table", Resource: "cabinet/tickets", Columns: []string{"subject", "status", "priority", "assignee"}, Limit: 5},
			},
		}},
		FieldPresentations: []panel.FieldPresentation{
			{
				Dataset: "cabinet", Collection: "tickets",
				Fields: map[string]panel.FieldDisplayHint{
					"status":   {Display: "badge", Filterable: true, FilterChoices: []string{"open", "in_progress", "waiting", "resolved", "closed"}},
					"priority": {Display: "badge", Filterable: true, FilterChoices: []string{"low", "normal", "high", "urgent"}},
				},
			},
			{
				Dataset: "cabinet", Collection: "clients",
				Fields: map[string]panel.FieldDisplayHint{
					"status": {Display: "badge", Filterable: true, FilterChoices: []string{"active", "inactive"}},
				},
			},
		},
		Migrations: []appkit.Migration{{
			Name: "cabinet.seed_client_role",
			Run: func(ctx context.Context, rt *appkit.Runtime) error {
				return rt.Meta.PutRole(ctx, meta.Role{
					Name: "client",
					Grants: map[string][]string{
						"cabinet/clients":  {"read"},
						"cabinet/tickets":  {"read", "create", "update"},
						"cabinet/messages": {"read", "create"},
					},
				})
			},
		}},
		RegisterPanel: func(rt *appkit.Runtime) error {
			// Client-scoped access: non-admin/non-editor users (e.g. role "client") see only their own records.
			rt.Panel.AddRecordPolicy("cabinet", "tickets", func(_ context.Context, s meta.Session, _ string, rec panel.Row) bool {
				if s.Role == "admin" || s.Role == "editor" {
					return true
				}
				return matchesOwner(s, rec)
			})
			rt.Panel.AddRecordPolicy("cabinet", "clients", func(_ context.Context, s meta.Session, _ string, rec panel.Row) bool {
				if s.Role == "admin" || s.Role == "editor" {
					return true
				}
				return matchesOwner(s, rec)
			})
			rt.Panel.AddRecordPolicy("cabinet", "messages", func(_ context.Context, s meta.Session, _ string, rec panel.Row) bool {
				if s.Role == "admin" || s.Role == "editor" {
					return true
				}
				if internal, _ := rec.Data["internal"].(bool); internal {
					return false
				}
				return matchesOwner(s, rec)
			})
			return nil
		},
		SeedDemo: seedDemo,
	}
}

func seedDemo(ctx context.Context, svc *service.CoreService) error {
	if err := appkit.EnsureSchemas(ctx, svc, []appkit.Module{{
		Name:    "cabinet",
		Schemas: []appkit.Schema{{Dataset: "cabinet", EntityModel: EntityModel()}},
	}}, nil); err != nil {
		return err
	}
	admin := domain.OfflinePrincipal{}
	existing, err := svc.ListRecords(ctx, admin, "cabinet", "clients")
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	clients := []struct {
		id   string
		data map[string]any
	}{
		{"cli-acme", map[string]any{"name": "Alice Mercer", "email": "alice@acme.test", "company": "Acme Corp", "status": "active", "ownerUser": "alice"}},
		{"cli-nordic", map[string]any{"name": "Bob Lindqvist", "email": "bob@nordic.test", "company": "Nordic Labs", "status": "active", "ownerUser": "bob"}},
	}
	for _, c := range clients {
		if _, err := svc.CreateRecord(ctx, admin, "cabinet", "clients", c.id, c.data); err != nil {
			return fmt.Errorf("seed client %s: %w", c.id, err)
		}
	}
	tickets := []struct {
		id   string
		data map[string]any
	}{
		{"tkt-101", map[string]any{"subject": "SSO callback returns 400", "description": "Redirect URI mismatch in staging.", "status": "open", "priority": "high", "clientId": "cli-acme", "assignee": "support-1", "ownerUser": "alice"}},
		{"tkt-102", map[string]any{"subject": "Invoice PDF export", "description": "Need quarterly invoice bundle.", "status": "waiting", "priority": "normal", "clientId": "cli-acme", "assignee": "support-2", "ownerUser": "alice"}},
		{"tkt-103", map[string]any{"subject": "Webhook retry timeout", "description": "Deliveries pause after 3 retries.", "status": "in_progress", "priority": "urgent", "clientId": "cli-nordic", "assignee": "support-1", "ownerUser": "bob"}},
	}
	for _, tk := range tickets {
		if _, err := svc.CreateRecord(ctx, admin, "cabinet", "tickets", tk.id, tk.data); err != nil {
			return fmt.Errorf("seed ticket %s: %w", tk.id, err)
		}
	}
	messages := []struct {
		id   string
		data map[string]any
	}{
		{"msg-1", map[string]any{"ticketId": "tkt-101", "author": "alice", "body": "We updated the staging callback URL and still see 400.", "ownerUser": "alice", "internal": false}},
		{"msg-2", map[string]any{"ticketId": "tkt-101", "author": "support-1", "body": "Internal note: check client secret rotation.", "ownerUser": "alice", "internal": true}},
		{"msg-3", map[string]any{"ticketId": "tkt-103", "author": "bob", "body": "Can we increase the webhook timeout to 15s?", "ownerUser": "bob", "internal": false}},
	}
	for _, m := range messages {
		if _, err := svc.CreateRecord(ctx, admin, "cabinet", "messages", m.id, m.data); err != nil {
			return fmt.Errorf("seed message %s: %w", m.id, err)
		}
	}
	return nil
}

// Config builds the appkit.Config for the Client Cabinet app.
func Config(ui fs.FS) appkit.Config {
	return appkit.Config{
		AppName: "cabinet",
		Brand:   "Client Cabinet",
		Version: "0.1.0-dev",
		UI:      ui,
		Modules: []appkit.Module{Module()},
	}
}
