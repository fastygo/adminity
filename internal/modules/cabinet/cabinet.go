// Package cabinet provides the Client Cabinet & Support Tickets module built on fastygo/core/appkit.
package cabinet

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"sync"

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

// cabinetRecordPredicate returns a declarative, SQL-pushable RecordPredicate for
// cabinet collections (admin/editor: allow all; manager-<group>: group OR assignee;
// client: ownerUser equals current user, plus non-internal filter on messages).
func cabinetRecordPredicate(collection string) panel.RecordPredicate {
	ownerPred := panel.PolicyFieldEqualsUser("ownerUser")
	return func(ctx context.Context, s meta.Session, op string) panel.PolicyFilter {
		if s.Role == "admin" || s.Role == "editor" {
			return panel.AllowAll()
		}
		if s.Role == "manager" {
			u := strings.ToLower(strings.TrimSpace(s.Username))
			var branches []panel.PolicyFilter
			if strings.HasPrefix(u, "manager-") {
				if g := strings.TrimPrefix(u, "manager-"); g != "" {
					branches = append(branches, panel.FieldEq("group", g))
				}
			}
			if u != "" && collection == "tickets" {
				branches = append(branches, panel.FieldEq("assignee", u))
			}
			return panel.AnyOf(branches...)
		}
		pf := ownerPred(ctx, s, op)
		if collection == "messages" {
			return panel.AllOf(pf, panel.FieldNeq("internal", "true"))
		}
		return pf
	}
}

// NotificationDeliverer ensures redelivery of the same ticket event key is idempotent.
type NotificationDeliverer struct {
	mu        sync.Mutex
	delivered map[string]bool
}

// NewNotificationDeliverer returns a deduplicating notification deliverer.
func NewNotificationDeliverer() *NotificationDeliverer {
	return &NotificationDeliverer{delivered: map[string]bool{}}
}

// Deliver sends a panel notification at most once per (tenant, user, eventKey).
// Returns true if the notification was newly delivered, false if deduplicated.
func (d *NotificationDeliverer) Deliver(ctx context.Context, m *meta.Store, tenantID, user, eventKey, title, body, link string) (bool, error) {
	if tenantID == "" {
		tenantID = meta.DefaultTenant
	}
	key := tenantID + "|" + strings.ToLower(strings.TrimSpace(user)) + "|" + strings.TrimSpace(eventKey)
	d.mu.Lock()
	if d.delivered[key] {
		d.mu.Unlock()
		return false, nil
	}
	d.delivered[key] = true
	d.mu.Unlock()

	if err := m.AddNotification(ctx, tenantID, user, title, body, link); err != nil {
		d.mu.Lock()
		delete(d.delivered, key)
		d.mu.Unlock()
		return false, err
	}
	return true, nil
}

// Module returns the self-contained Client Cabinet appkit.Module.
func Module() appkit.Module {
	deliverer := NewNotificationDeliverer()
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
				if err := rt.Meta.PutRole(ctx, meta.Role{
					Name: "client",
					Grants: map[string][]string{
						"cabinet/clients":  {"read", "export"},
						"cabinet/tickets":  {"read", "create", "update", "export"},
						"cabinet/messages": {"read", "create", "export"},
						"media":            {"read"},
					},
				}); err != nil {
					return err
				}
				return rt.Meta.PutRole(ctx, meta.Role{
					Name: "manager",
					Grants: map[string][]string{
						"cabinet/clients":  {"read", "create", "update", "export"},
						"cabinet/tickets":  {"read", "create", "update", "export"},
						"cabinet/messages": {"read", "create", "export"},
						"media":            {"read"},
					},
				})
			},
		}},
		RegisterPanel: func(rt *appkit.Runtime) error {
			for _, col := range []string{"tickets", "clients", "messages"} {
				rt.Panel.AddRecordPredicate("cabinet", col, cabinetRecordPredicate(col))
			}
			rt.Panel.SetFieldPrivate("cabinet", "tickets", "attachment")
			rt.Panel.HandleAPI("cabinet", "POST /api/modules/cabinet/notify", func(w http.ResponseWriter, r *http.Request, s panel.Session) {
				if s.Role != "admin" && s.Role != "editor" && s.Role != "manager" {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				var req struct {
					EventKey string `json:"eventKey"`
					User     string `json:"user"`
					Title    string `json:"title"`
					Body     string `json:"body"`
					Link     string `json:"link"`
				}
				if err := panel.DecodeJSON(w, r, &req, false, 0); err != nil || strings.TrimSpace(req.EventKey) == "" || strings.TrimSpace(req.User) == "" {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				sent, err := deliverer.Deliver(r.Context(), rt.Meta, meta.DefaultTenant, req.User, req.EventKey, req.Title, req.Body, req.Link)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{"delivered": sent, "deduplicated": !sent})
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
		{"cli-acme", map[string]any{"name": "Alice Mercer", "email": "alice@acme.test", "company": "Acme Corp", "status": "active", "ownerUser": "alice", "group": "north"}},
		{"cli-nordic", map[string]any{"name": "Bob Lindqvist", "email": "bob@nordic.test", "company": "Nordic Labs", "status": "active", "ownerUser": "bob", "group": "south"}},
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
		{"tkt-101", map[string]any{"subject": "SSO callback returns 400", "description": "Redirect URI mismatch in staging.", "status": "open", "priority": "high", "clientId": "cli-acme", "assignee": "support-1", "ownerUser": "alice", "group": "north"}},
		{"tkt-102", map[string]any{"subject": "Invoice PDF export", "description": "Need quarterly invoice bundle.", "status": "waiting", "priority": "normal", "clientId": "cli-acme", "assignee": "support-2", "ownerUser": "alice", "group": "north"}},
		{"tkt-103", map[string]any{"subject": "Webhook retry timeout", "description": "Deliveries pause after 3 retries.", "status": "in_progress", "priority": "urgent", "clientId": "cli-nordic", "assignee": "support-1", "ownerUser": "bob", "group": "south"}},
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
		{"msg-1", map[string]any{"ticketId": "tkt-101", "author": "alice", "body": "We updated the staging callback URL and still see 400.", "ownerUser": "alice", "group": "north", "internal": false}},
		{"msg-2", map[string]any{"ticketId": "tkt-101", "author": "support-1", "body": "Internal note: check client secret rotation.", "ownerUser": "alice", "group": "north", "internal": true}},
		{"msg-3", map[string]any{"ticketId": "tkt-103", "author": "bob", "body": "Can we increase the webhook timeout to 15s?", "ownerUser": "bob", "group": "south", "internal": false}},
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
