package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"eldercare-coordination/internal/console"
	"eldercare-coordination/internal/httpapi"
	"eldercare-coordination/internal/repository"
	"eldercare-coordination/internal/service"
)

type consoleResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func consoleRequest(t *testing.T, handler http.Handler, method, path string, body any, target any) {
	t.Helper()
	var payload *bytes.Reader
	if body == nil {
		payload = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		payload = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, payload)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("%s %s status=%d body=%s", method, path, response.Code, response.Body.String())
	}
	var envelope consoleResponse
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Code != 200 || envelope.Message != "success" {
		t.Fatalf("response=%+v", envelope)
	}
	if target != nil && len(envelope.Data) > 0 {
		if err := json.Unmarshal(envelope.Data, target); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOriginalConsolePagesUseGoAndPostgreSQLContracts(t *testing.T) {
	pool, _ := openDatabase(t)
	defer pool.Close()
	store := console.NewStore(pool)
	handler := httpapi.New(service.New(repository.NewPostgres(pool)), pool.Ping).WithConsole(store).Handler()

	var login struct {
		Token string       `json:"token"`
		User  console.User `json:"user"`
	}
	consoleRequest(t, handler, http.MethodPost, "/api/auth/login", map[string]any{"username": "admin", "password": "admin123"}, &login)
	if login.Token == "" || login.User.RealName != "系统管理员" {
		t.Fatalf("login=%+v", login)
	}

	elder := console.Elder{Name: "接口测试老人", Gender: 1, Phone: "13900139999", HealthStatus: 1, Status: 1}
	consoleRequest(t, handler, http.MethodPost, "/api/elder", elder, &elder)
	if elder.ID == "" {
		t.Fatal("elder id is empty")
	}

	worker := console.Worker{Name: "接口测试护工", Gender: 2, Phone: "13800139999", Skills: "日常照护", Status: 1}
	consoleRequest(t, handler, http.MethodPost, "/api/worker", worker, &worker)
	serviceItem := console.ServiceItem{Name: "接口测试服务", Description: "照护流程验证", Price: 80, Duration: 30, Status: 1}
	consoleRequest(t, handler, http.MethodPost, "/api/service", serviceItem, &serviceItem)

	appointment := time.Now().UTC().Add(time.Hour).Format("2006-01-02 15:04:05")
	var order console.Order
	consoleRequest(t, handler, http.MethodPost, "/api/order", map[string]any{
		"elderId": elder.ID, "serviceId": serviceItem.ID, "workerId": worker.ID,
		"appointmentTime": appointment, "remark": "接口测试",
	}, &order)
	if order.ID == "" || order.Status != 0 {
		t.Fatalf("order=%+v", order)
	}
	consoleRequest(t, handler, http.MethodPut, "/api/order/status", map[string]any{"id": order.ID, "status": 1}, nil)

	high, low, temperature := 128.0, 82.0, 36.5
	record := console.HealthRecord{ElderID: elder.ID, BloodPressureHigh: &high, BloodPressureLow: &low, Temperature: &temperature, Remark: "状态平稳"}
	consoleRequest(t, handler, http.MethodPost, "/api/health", record, &record)
	if record.ID == "" {
		t.Fatal("health record id is empty")
	}

	var page console.Page[console.Order]
	consoleRequest(t, handler, http.MethodGet, "/api/order/page?current=1&size=20", nil, &page)
	if page.Total < 1 {
		t.Fatalf("order page=%+v", page)
	}
	var stats console.DashboardStats
	consoleRequest(t, handler, http.MethodGet, "/api/dashboard/stats", nil, &stats)
	if stats.ElderCount < 1 || stats.WorkerCount < 1 || stats.PendingOrders < 1 {
		t.Fatalf("stats=%+v", stats)
	}
}
