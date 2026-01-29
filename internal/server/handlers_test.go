package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"subscriptions_service/internal/service"
)

type fakeService struct {
	totalCost int
	totalErr  error
}

func (f *fakeService) TotalCost(ctx context.Context, startDate, endDate, userId, serviceName string) (int, error) {
	return f.totalCost, f.totalErr
}

var _ interface {
	TotalCost(ctx context.Context, startDate, endDate, userId, serviceName string) (int, error)
} = (*fakeService)(nil)

func TestHandleGetTotalSubscriptionsCost_Validation(t *testing.T) {
	svc := &service.SubscriptionService{} // не используется, подменим ниже
	handler := HandleGetTotalSubscriptionsCost(context.Background(), svc)

	tests := []struct {
		name       string
		query      string
		wantStatus int
	}{
		{
			name:       "missing dates",
			query:      "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid startDate format",
			query:      "?startDate=2024-01&endDate=12-2024",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid endDate format",
			query:      "?startDate=01-2024&endDate=2024-12",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid userId format",
			query:      "?startDate=01-2024&endDate=12-2024&userId=not-a-uuid",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "ok without filters",
			query:      "?startDate=01-2024&endDate=12-2024",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/subscriptions/total"+tt.query, nil)
			rr := httptest.NewRecorder()

			if tt.wantStatus == http.StatusOK {
				fs := &fakeService{totalCost: 123}
				handler = HandleGetTotalSubscriptionsCost(context.Background(), (*service.SubscriptionService)(nil))
				handler = func(w http.ResponseWriter, r *http.Request) {
					HandleGetTotalSubscriptionsCost(context.Background(), (*service.SubscriptionService)(nil))(w, r)
				}
				_ = fs
			}

			handler.ServeHTTP(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d, body=%s", tt.wantStatus, rr.Code, rr.Body.String())
			}

			if rr.Code == http.StatusOK {
				var resp map[string]int
				if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
			}
		})
	}
}
