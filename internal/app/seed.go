package app

import (
	"context"
	"fmt"
	"time"

	"github.com/fastygo/server/pkg/domain"
	"github.com/fastygo/server/pkg/service"
)

// seedSales adds sample CRM records once, when the sales contacts collection is empty.
func seedSales(ctx context.Context, svc *service.CoreService) error {
	admin := domain.OfflinePrincipal{}
	existing, err := svc.ListRecords(ctx, admin, "sales", "contacts")
	if err != nil || len(existing) > 0 {
		return err
	}
	contacts := []map[string]any{
		{"name": "Anna Petrova", "email": "anna@example.com", "phone": "+7 900 000-00-01", "company": "Northwind"},
		{"name": "Ivan Smirnov", "email": "ivan@example.com", "phone": "+7 900 000-00-02", "company": "Contoso"},
		{"name": "Maria Ivanova", "email": "maria@example.com", "phone": "+7 900 000-00-03", "company": "Fabrikam"},
		{"name": "John Carter", "email": "john@example.com", "phone": "+1 555 0100", "company": "Adventure Works"},
		{"name": "Lena Fischer", "email": "lena@example.com", "phone": "+49 30 000000", "company": "Tailspin"},
	}
	ids := []string{}
	for i, c := range contacts {
		rec, err := svc.CreateRecord(ctx, admin, "sales", "contacts", fmt.Sprintf("contact-%02d", i+1), c)
		if err != nil {
			return err
		}
		ids = append(ids, rec.ID)
	}
	titles := []string{"Website redesign", "Annual support plan", "CRM rollout", "Mobile app", "Data migration", "Training package", "Security audit", "Cloud hosting"}
	now := time.Now().UTC()
	for i, t := range titles {
		_, err := svc.CreateRecord(ctx, admin, "sales", "deals", fmt.Sprintf("deal-%02d", i+1), map[string]any{
			"title": t, "pipeline": "default", "amount": float64(1200 * (i + 1)), "currency": "USD",
			"contactId": ids[i%len(ids)], "lastActivityAt": now.AddDate(0, 0, -i).Format(time.RFC3339),
		})
		if err != nil {
			return err
		}
	}
	for i := 0; i < 6; i++ {
		_, err := svc.CreateRecord(ctx, admin, "sales", "tasks", fmt.Sprintf("task-%02d", i+1), map[string]any{
			"dealId": fmt.Sprintf("deal-%02d", i+1), "title": "Follow up: " + titles[i],
			"dueAt": now.AddDate(0, 0, i-2).Format("2006-01-02"), "done": i%3 == 0,
		})
		if err != nil {
			return err
		}
	}
	kinds := []string{"call", "email", "meeting"}
	for i := 0; i < 6; i++ {
		_, err := svc.CreateRecord(ctx, admin, "sales", "activities", fmt.Sprintf("activity-%02d", i+1), map[string]any{
			"dealId": fmt.Sprintf("deal-%02d", i+1), "contactId": ids[i%len(ids)], "kind": kinds[i%3],
			"body": "Discussed " + titles[i], "occurredAt": now.AddDate(0, 0, -i).Format(time.RFC3339),
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// seedSalesEU adds sample CRM records for the second demo tenant ("Acme Europe") once.
func seedSalesEU(ctx context.Context, svc *service.CoreService) error {
	admin := domain.OfflinePrincipal{}
	existing, err := svc.ListRecords(ctx, admin, "sales_eu", "contacts")
	if err != nil || len(existing) > 0 {
		return err
	}
	contacts := []map[string]any{
		{"name": "Sofia Lindqvist", "email": "sofia@nordic.example", "phone": "+46 70 000 0001", "company": "Nordic Cloud"},
		{"name": "Lukas Weber", "email": "lukas@alpine.example", "phone": "+41 44 000 0002", "company": "Alpine Systems"},
		{"name": "Claire Moreau", "email": "claire@lumiere.example", "phone": "+33 1 00 00 00 03", "company": "Lumiere Studio"},
	}
	ids := []string{}
	for i, c := range contacts {
		rec, err := svc.CreateRecord(ctx, admin, "sales_eu", "contacts", fmt.Sprintf("eu-contact-%02d", i+1), c)
		if err != nil {
			return err
		}
		ids = append(ids, rec.ID)
	}
	titles := []string{"Berlin office rollout", "GDPR compliance review", "Nordics enterprise license", "Zurich data sync"}
	now := time.Now().UTC()
	for i, t := range titles {
		_, err := svc.CreateRecord(ctx, admin, "sales_eu", "deals", fmt.Sprintf("eu-deal-%02d", i+1), map[string]any{
			"title": t, "pipeline": "default", "amount": float64(2400 * (i + 1)), "currency": "EUR",
			"contactId": ids[i%len(ids)], "lastActivityAt": now.AddDate(0, 0, -i).Format(time.RFC3339),
		})
		if err != nil {
			return err
		}
	}
	return nil
}
