// Package tasks provides the Project & Task Manager module built on fastygo/core/appkit.
package tasks

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/fastygo/core/appkit"
	"github.com/fastygo/core/panel"
	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/service"
)

//go:embed entity.json
var entityModelJSON []byte

// EntityModel returns the Entity v3 schema for the projects dataset.
func EntityModel() json.RawMessage {
	return json.RawMessage(entityModelJSON)
}

// Module returns the self-contained Project & Task Manager appkit.Module.
func Module() appkit.Module {
	return appkit.Module{
		Name:         "tasks",
		ManifestPath: "design/modules/tasks/manifest.json",
		Schemas: []appkit.Schema{
			{Dataset: "projects", EntityModel: EntityModel()},
		},
		Dashboards: []panel.Dashboard{{
			ID:     "tasks",
			Title:  "Project tracker",
			Titles: map[string]string{"ru": "Трекер проектов"},
			Widgets: []panel.Widget{
				{ID: "tasks-count", Title: "Tasks", Titles: map[string]string{"ru": "Задачи"}, Type: "stat", Resource: "projects/tasks", Query: panel.AggregateQuery{Op: "count"}},
				{ID: "tasks-by-status", Title: "Tasks by status", Titles: map[string]string{"ru": "Задачи по статусу"}, Type: "chart", Resource: "projects/tasks", Query: panel.AggregateQuery{Op: "count", GroupBy: "status"}},
				{ID: "tasks-by-priority", Title: "Tasks by priority", Titles: map[string]string{"ru": "Задачи по приоритету"}, Type: "chart", Resource: "projects/tasks", Query: panel.AggregateQuery{Op: "count", GroupBy: "priority"}},
				{ID: "recent-tasks", Title: "Recent tasks", Titles: map[string]string{"ru": "Последние задачи"}, Type: "table", Resource: "projects/tasks", Columns: []string{"title", "status", "priority", "assignee", "dueDate"}, Limit: 5},
			},
		}},
		FieldPresentations: []panel.FieldPresentation{
			{
				Dataset: "projects", Collection: "projects",
				Fields: map[string]panel.FieldDisplayHint{
					"status": {Display: "badge", Filterable: true, FilterChoices: []string{"active", "on_hold", "completed", "archived"}},
				},
			},
			{
				Dataset: "projects", Collection: "tasks",
				Fields: map[string]panel.FieldDisplayHint{
					"status":   {Display: "badge", Filterable: true, FilterChoices: []string{"backlog", "todo", "in_progress", "review", "done"}},
					"priority": {Display: "badge", Filterable: true, FilterChoices: []string{"low", "medium", "high"}},
				},
			},
		},
		SeedDemo: seedDemo,
	}
}

func seedDemo(ctx context.Context, svc *service.CoreService) error {
	if err := appkit.EnsureSchemas(ctx, svc, []appkit.Module{{
		Name:    "tasks",
		Schemas: []appkit.Schema{{Dataset: "projects", EntityModel: EntityModel()}},
	}}, nil); err != nil {
		return err
	}
	admin := domain.OfflinePrincipal{}
	existing, err := svc.ListRecords(ctx, admin, "projects", "projects")
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	projects := []struct {
		id   string
		data map[string]any
	}{
		{"prj-core", map[string]any{"name": "Core Platform", "key": "CORE", "description": "Multi-module panel core and storage.", "status": "active", "lead": "elena", "dueDate": "2027-03-01"}},
		{"prj-mobile", map[string]any{"name": "Mobile App", "key": "MOB", "description": "iOS and Android client release.", "status": "active", "lead": "marco", "dueDate": "2027-04-15"}},
	}
	for _, p := range projects {
		if _, err := svc.CreateRecord(ctx, admin, "projects", "projects", p.id, p.data); err != nil {
			return fmt.Errorf("seed project %s: %w", p.id, err)
		}
	}
	tasks := []struct {
		id   string
		data map[string]any
	}{
		{"tsk-1", map[string]any{"title": "Implement streaming backups", "description": "Stream blobs in 1 MiB chunks.", "projectId": "prj-core", "status": "done", "priority": "high", "assignee": "elena", "dueDate": "2027-01-15"}},
		{"tsk-2", map[string]any{"title": "Add task board filters", "description": "Filter tasks by assignee and priority.", "projectId": "prj-core", "status": "in_progress", "priority": "medium", "assignee": "ivan", "dueDate": "2027-02-01"}},
		{"tsk-3", map[string]any{"title": "Offline sync queue", "description": "Queue mutations while offline.", "projectId": "prj-mobile", "status": "todo", "priority": "high", "assignee": "marco", "dueDate": "2027-02-20"}},
		{"tsk-4", map[string]any{"title": "Accessibility audit", "description": "Check keyboard navigation on mobile.", "projectId": "prj-mobile", "status": "review", "priority": "low", "assignee": "elena", "dueDate": "2027-02-10"}},
	}
	for _, tk := range tasks {
		if _, err := svc.CreateRecord(ctx, admin, "projects", "tasks", tk.id, tk.data); err != nil {
			return fmt.Errorf("seed task %s: %w", tk.id, err)
		}
	}
	comments := []struct {
		id   string
		data map[string]any
	}{
		{"cmt-1", map[string]any{"taskId": "tsk-2", "author": "elena", "body": "Make sure priority choices match the schema."}},
		{"cmt-2", map[string]any{"taskId": "tsk-3", "author": "marco", "body": "Drafted conflict resolution notes."}},
	}
	for _, c := range comments {
		if _, err := svc.CreateRecord(ctx, admin, "projects", "comments", c.id, c.data); err != nil {
			return fmt.Errorf("seed comment %s: %w", c.id, err)
		}
	}
	return nil
}

// Config builds the appkit.Config for the Project & Task Manager app.
func Config(ui fs.FS) appkit.Config {
	return appkit.Config{
		AppName: "tasks",
		Brand:   "Task Manager",
		Version: "0.1.0-dev",
		UI:      ui,
		Modules: []appkit.Module{Module()},
	}
}
