package app

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/fastygo/core/panel"
)

// ExternalWidget describes a runtime-registered custom element served from the
// panel's same origin (so strict script-src 'self' CSP stays intact without rebuilds).
type ExternalWidget struct {
	Name      string `json:"name"`
	Tag       string `json:"tag"`
	Title     string `json:"title"`
	ScriptURL string `json:"scriptUrl"`
}

var (
	extMu          sync.Mutex
	extNamePattern = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,63}$")
	extTagPattern  = regexp.MustCompile("^[a-z][a-z0-9]*-[a-z0-9-]+$")
)

func extensionsDir() string {
	return filepath.Join(DataDir(), "extensions")
}

func readExtensionRegistry() ([]ExternalWidget, error) {
	dir := extensionsDir()
	b, err := os.ReadFile(filepath.Join(dir, "registry.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return []ExternalWidget{}, nil
		}
		return nil, err
	}
	var list []ExternalWidget
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []ExternalWidget{}
	}
	return list, nil
}

func writeExtensionRegistry(list []ExternalWidget) error {
	dir := extensionsDir()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "registry.json"), b, 0o640)
}

func registerExtensionRoutes(p *panel.Panel) {
	p.HandleAPI("crm", "GET /api/modules/crm/extensions/widgets", func(w http.ResponseWriter, r *http.Request, _ panel.Session) {
		extMu.Lock()
		list, err := readExtensionRegistry()
		extMu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{"widgets": list})
	})

	p.HandleAPI("crm", "POST /api/modules/crm/extensions/widgets", func(w http.ResponseWriter, r *http.Request, s panel.Session) {
		if s.Role != "admin" && s.Role != "super_admin" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		var req struct {
			Name  string `json:"name"`
			Tag   string `json:"tag"`
			Title string `json:"title"`
			Code  string `json:"code"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		req.Tag = strings.TrimSpace(req.Tag)
		req.Title = strings.TrimSpace(req.Title)
		if !extNamePattern.MatchString(req.Name) {
			http.Error(w, "invalid widget name", http.StatusBadRequest)
			return
		}
		if !extTagPattern.MatchString(req.Tag) {
			http.Error(w, "invalid custom element tag (must contain a hyphen)", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(req.Code) == "" || len(req.Code) > 64<<10 {
			http.Error(w, "widget code required (<= 64KB)", http.StatusBadRequest)
			return
		}

		extMu.Lock()
		defer extMu.Unlock()
		dir := extensionsDir()
		if err := os.MkdirAll(dir, 0o750); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(filepath.Join(dir, req.Name+".js"), []byte(req.Code), 0o640); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		list, err := readExtensionRegistry()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		basePath := strings.TrimRight(env("ADMINITY_PATH", "/admin"), "/")
		item := ExternalWidget{
			Name:      req.Name,
			Tag:       req.Tag,
			Title:     req.Title,
			ScriptURL: basePath + "/api/modules/crm/extensions/scripts/" + req.Name + ".js",
		}
		replaced := false
		for i := range list {
			if list[i].Name == item.Name {
				list[i] = item
				replaced = true
				break
			}
		}
		if !replaced {
			list = append(list, item)
		}
		if err := writeExtensionRegistry(list); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(item)
	})

	p.HandleAPI("crm", "DELETE /api/modules/crm/extensions/widgets/{name}", func(w http.ResponseWriter, r *http.Request, s panel.Session) {
		if s.Role != "admin" && s.Role != "super_admin" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		name := strings.TrimSpace(r.PathValue("name"))
		if !extNamePattern.MatchString(name) {
			http.Error(w, "invalid widget name", http.StatusBadRequest)
			return
		}
		extMu.Lock()
		defer extMu.Unlock()
		list, err := readExtensionRegistry()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		out := make([]ExternalWidget, 0, len(list))
		for _, item := range list {
			if item.Name != name {
				out = append(out, item)
			}
		}
		_ = os.Remove(filepath.Join(extensionsDir(), name+".js"))
		if err := writeExtensionRegistry(out); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	p.HandleAPI("crm", "GET /api/modules/crm/extensions/scripts/{file}", func(w http.ResponseWriter, r *http.Request, _ panel.Session) {
		file := strings.TrimSpace(r.PathValue("file"))
		if !strings.HasSuffix(file, ".js") {
			http.NotFound(w, r)
			return
		}
		name := strings.TrimSuffix(file, ".js")
		if !extNamePattern.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		b, err := os.ReadFile(filepath.Join(extensionsDir(), name+".js"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
}
