package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/fastygo/adminity/internal/testutil"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/fastygo/core/appkit"
	"github.com/fastygo/core/meta"
	"github.com/fastygo/core/panel"
	"github.com/fastygo/server/pkg/domain"
	_ "modernc.org/sqlite"
)

func seedDealsBulkSQL(t *testing.T, dbPath string, total int) {
	t.Helper()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table'")
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	var tableName string
	for rows.Next() {
		var name string
		_ = rows.Scan(&name)
		var cnt int
		var hit string
		if err := db.QueryRow(`SELECT id FROM "` + name + `" WHERE id = 'dl-000000' LIMIT 1`).Scan(&hit); err == nil && hit == "dl-000000" {
			_ = cnt
			tableName = name
			break
		}
	}
	rows.Close()
	if tableName == "" {
		t.Fatalf("could not locate seeded deals table in %s", dbPath)
	}

	tmplRows, err := db.Query(`SELECT * FROM "` + tableName + `" LIMIT 1`)
	if err != nil {
		t.Fatalf("read template row: %v", err)
	}
	cols, err := tmplRows.Columns()
	if err != nil {
		tmplRows.Close()
		t.Fatalf("columns: %v", err)
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if !tmplRows.Next() {
		tmplRows.Close()
		t.Fatalf("template row missing")
	}
	if err := tmplRows.Scan(ptrs...); err != nil {
		tmplRows.Close()
		t.Fatalf("scan template row: %v", err)
	}
	tmplRows.Close()

	t.Logf("table=%s cols=%v", tableName, cols)
	idIdx, dataIdx, titleIdx, contactIdx, amountIdx, stageIdx, seqIdx, pkIdx := -1, -1, -1, -1, -1, -1, -1, -1
	placeholders := make([]string, len(cols))
	quotedCols := make([]string, len(cols))
	for i, c := range cols {
		placeholders[i] = "?"
		quotedCols[i] = `"` + c + `"`
		switch c {
		case "id", "record_id":
			idIdx = i
		case "public_id", "storage_id":
			pkIdx = i
		case "data", "data_json", "payload":
			dataIdx = i
		case "title":
			titleIdx = i
		case "contactId", "contact_id":
			contactIdx = i
		case "amount":
			amountIdx = i
		case "stage":
			stageIdx = i
		case "seq":
			seqIdx = i
		}
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin bulk tx: %v", err)
	}
	q := fmt.Sprintf("INSERT INTO %q (%s) VALUES (%s)", tableName,
		joinComma(quotedCols), joinComma(placeholders))
	stmt, err := tx.Prepare(q)
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("prepare %s: %v", q, err)
	}
	stages := []string{"new", "qualified", "proposal", "won", "lost"}
	rowArgs := make([]any, len(cols))
	for i := 1; i < total; i++ {
		copy(rowArgs, vals)
		id := fmt.Sprintf("dl-%06d", i)
		owner := "rep-a"
		if i%2 == 1 {
			owner = "rep-b"
		}
		if idIdx >= 0 {
			rowArgs[idIdx] = id
		}
		if seqIdx >= 0 {
			rowArgs[seqIdx] = i + 1
		}
		if pkIdx >= 0 {
			rowArgs[pkIdx] = id
		}
		if titleIdx >= 0 {
			rowArgs[titleIdx] = fmt.Sprintf("Deal %d", i)
		}
		if contactIdx >= 0 {
			rowArgs[contactIdx] = owner
		}
		if amountIdx >= 0 {
			rowArgs[amountIdx] = 1000 + (i % 5000)
		}
		if stageIdx >= 0 {
			rowArgs[stageIdx] = stages[i%len(stages)]
		}
		if dataIdx >= 0 {
			raw, _ := json.Marshal(map[string]any{
				"title":          fmt.Sprintf("Deal %d", i),
				"contactId":      owner,
				"amount":         1000 + (i % 5000),
				"currency":       "USD",
				"pipeline":       "default",
				"stage":          stages[i%len(stages)],
				"status":         "open",
				"lastActivityAt": "2027-01-01T12:00:00Z",
			})
			rowArgs[dataIdx] = string(raw)
		}
		if _, err := stmt.Exec(rowArgs...); err != nil {
			_ = stmt.Close()
			_ = tx.Rollback()
			t.Fatalf("bulk insert row %d: %v", i, err)
		}
	}
	_ = stmt.Close()
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit bulk tx: %v", err)
	}
}

func joinComma(ss []string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += ","
		}
		out += s
	}
	return out
}

func TestDashboardScaleBenchmark(t *testing.T) {
	if os.Getenv("ADMINITY_BENCH_DASHBOARD") != "1" {
		t.Skip("set ADMINITY_BENCH_DASHBOARD=1 to run 10k/100k dashboard scale benchmark")
	}
	for _, n := range []int{10_000, 100_000} {
		t.Run(fmt.Sprintf("records_%d", n), func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("ADMINITY_DATA", dir)
			t.Setenv("ADMINITY_ENV", "dev")
			t.Setenv("ADMINITY_DEMO", "0")

			ctx := context.Background()
			cfg := AppConfig(nil)
			if err := appkit.Install(ctx, cfg, false); err != nil {
				t.Fatalf("install: %v", err)
			}
			rt, err := appkit.Open(ctx, cfg)
			if err != nil {
				t.Fatalf("open: %v", err)
			}
			defer rt.Close()

			if err := rt.Meta.PutRole(ctx, meta.Role{
				Name:   "rep",
				Grants: map[string][]string{"sales/deals": {"read"}},
			}); err != nil {
				t.Fatalf("put role rep: %v", err)
			}
			if _, err := rt.Users.UpsertUser(ctx, "rep@example.test", "rep-a", "rep", "RepPass!1"); err != nil {
				t.Fatalf("upsert rep: %v", err)
			}
			if err := rt.Meta.PutUser(ctx, "rep-a", "Rep A", "rep"); err != nil {
				t.Fatalf("meta rep: %v", err)
			}
			rt.Panel.AddRecordPredicate("sales", "deals", panel.PolicyFieldEqualsUser("contactId"))

			seedStart := time.Now()
			if _, err := rt.Svc.CreateRecord(ctx, domain.OfflinePrincipal{}, "sales", "deals", "dl-000000", map[string]any{
				"title":          "Deal 0",
				"contactId":      "rep-a",
				"amount":         1000,
				"currency":       "USD",
				"lastActivityAt": "2027-01-01T12:00:00Z",
			}); err != nil {
				t.Fatalf("seed initial deal: %v", err)
			}
			_ = rt.Close()
			seedDealsBulkSQL(t, filepath.Join(dir, "adminity.db"), n)
			rt, err = appkit.Open(ctx, cfg)
			if err != nil {
				t.Fatalf("reopen: %v", err)
			}
			defer rt.Close()
			rt.Panel.AddRecordPredicate("sales", "deals", panel.PolicyFieldEqualsUser("contactId"))
			t.Logf("seeded %d deals in %v", n, time.Since(seedStart).Round(time.Millisecond))

			h, err := rt.Handler()
			if err != nil {
				t.Fatalf("handler: %v", err)
			}
			adminCookies, _ := httpLogin(t, h, "admin", "admin@123")
			repCookies, _ := httpLogin(t, h, "rep-a", "RepPass!1")

			measure := func(roleName string, cookies []*http.Cookie, wantCount int) {
				widgets := []string{"deals", "amount", "by-stage", "created", "recent"}
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				timings := make([]string, 0, len(widgets))
				bodies := map[string][]byte{}
				for _, wid := range widgets {
					req := httptest.NewRequest(http.MethodGet, "/admin/api/dashboards/crm/widgets/"+wid, nil)
					for _, c := range cookies {
						req.AddCookie(c)
					}
					rec := httptest.NewRecorder()
					wStart := time.Now()
					testutil.Serve(h, rec, req)
					timings = append(timings, fmt.Sprintf("%s=%v", wid, time.Since(wStart).Round(time.Millisecond)))
					if rec.Code != http.StatusOK {
						t.Fatalf("role=%s widget=%s status=%d body=%s", roleName, wid, rec.Code, rec.Body.String())
					}
					bodies[wid] = append([]byte(nil), rec.Body.Bytes()...)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&after)
				allocMB := float64(after.TotalAlloc-before.TotalAlloc) / (1024 * 1024)
				heapMB := float64(after.HeapAlloc) / (1024 * 1024)
				checkDashboardWidgets(t, roleName, n, wantCount, bodies)
				t.Logf("BENCH n=%d role=%s widgets=5 elapsed=%v totalAlloc=%.1fMB heap=%.1fMB per-widget[%s] deals-count=%d (allowed=%d, exactMatch=true)",
					n, roleName, elapsed.Round(time.Millisecond), allocMB, heapMB, strings.Join(timings, " "), wantCount, wantCount)
			}

			measure("admin", adminCookies, n)
			measure("rep-a", repCookies, n/2)
		})
	}
}

// expectedDealStats recomputes the seeded deals visible to a role straight from the seed rules in
// seedDealsBulkSQL: dl-000000 belongs to rep-a, and dl-i belongs to rep-b when i is odd.
func expectedDealStats(n int, rep bool) (count int, byStage map[string]int, amountByCurrency map[string]float64) {
	stages := []string{"new", "qualified", "proposal", "won", "lost"}
	byStage = map[string]int{}
	amountByCurrency = map[string]float64{}
	for i := 0; i < n; i++ {
		owner := "rep-a"
		if i > 0 && i%2 == 1 {
			owner = "rep-b"
		}
		if rep && owner != "rep-a" {
			continue
		}
		count++
		amount := 1000.0
		stage := "new" // the seeded template deal has the default stage
		if i > 0 {
			amount = float64(1000 + (i % 5000))
			stage = stages[i%len(stages)]
		}
		byStage[stage]++
		amountByCurrency["USD"] += amount
	}
	return count, byStage, amountByCurrency
}

type benchBucket struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"`
}

// checkDashboardWidgets fails the benchmark when a widget disagrees with the seeded data visible to the role.
func checkDashboardWidgets(t *testing.T, roleName string, n, wantCount int, bodies map[string][]byte) {
	t.Helper()
	count, byStage, amountByCurrency := expectedDealStats(n, roleName != "admin")
	if count != wantCount {
		t.Fatalf("role=%s seed rules give %d visible deals, test expects %d", roleName, count, wantCount)
	}
	var stat struct {
		Result struct {
			Count int `json:"count"`
		} `json:"result"`
	}
	if err := json.Unmarshal(bodies["deals"], &stat); err != nil {
		t.Fatalf("role=%s deals widget: %v", roleName, err)
	}
	if stat.Result.Count != wantCount {
		t.Errorf("role=%s deals count=%d, want %d", roleName, stat.Result.Count, wantCount)
	}
	buckets := func(wid string) []benchBucket {
		var out struct {
			Result struct {
				Buckets []benchBucket `json:"buckets"`
			} `json:"result"`
		}
		if err := json.Unmarshal(bodies[wid], &out); err != nil {
			t.Fatalf("role=%s %s widget: %v", roleName, wid, err)
		}
		return out.Result.Buckets
	}
	gotStage := map[string]int{}
	for _, b := range buckets("by-stage") {
		gotStage[b.Key] += int(b.Value)
	}
	if fmt.Sprint(gotStage) != fmt.Sprint(byStage) {
		t.Errorf("role=%s deals by stage=%v, want %v", roleName, gotStage, byStage)
	}
	gotAmount := map[string]float64{}
	for _, b := range buckets("amount") {
		gotAmount[b.Key] += b.Value
	}
	for k, want := range amountByCurrency {
		// Dashboard amounts use the same units as the stored deal amount.
		if got := gotAmount[k]; got != want {
			t.Errorf("role=%s pipeline amount %s=%v, want %v", roleName, k, got, want)
		}
	}
	if len(gotAmount) != len(amountByCurrency) {
		t.Errorf("role=%s pipeline amount buckets=%v, want currencies %v", roleName, gotAmount, amountByCurrency)
	}
	created := 0
	for _, b := range buckets("created") {
		created += int(b.Value)
	}
	if created != wantCount {
		t.Errorf("role=%s created-by-day total=%d, want %d", roleName, created, wantCount)
	}
	var table struct {
		Rows []struct {
			Data map[string]any `json:"data"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(bodies["recent"], &table); err != nil {
		t.Fatalf("role=%s recent widget: %v", roleName, err)
	}
	if len(table.Rows) == 0 || len(table.Rows) > 5 {
		t.Errorf("role=%s recent deals rows=%d, want 1..5", roleName, len(table.Rows))
	}
	if roleName != "admin" {
		for _, row := range table.Rows {
			if c, _ := row.Data["contactId"].(string); c != "rep-a" {
				t.Errorf("role=%s recent deals include a deal of %q", roleName, c)
			}
		}
	}
}
