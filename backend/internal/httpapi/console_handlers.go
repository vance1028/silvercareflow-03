package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"eldercare-coordination/internal/console"
	"github.com/google/uuid"
)

func (a *API) registerConsoleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", a.consoleLogin)
	mux.HandleFunc("GET /api/auth/info", a.consoleUserInfo)
	mux.HandleFunc("POST /api/auth/logout", a.consoleLogout)
	mux.HandleFunc("GET /api/dashboard/stats", a.consoleDashboard)
	mux.HandleFunc("GET /api/elder/page", a.consoleElderPage)
	mux.HandleFunc("GET /api/elder/list", a.consoleElderList)
	mux.HandleFunc("GET /api/elder/{id}", a.consoleElderByID)
	mux.HandleFunc("POST /api/elder", a.consoleCreateElder)
	mux.HandleFunc("PUT /api/elder", a.consoleUpdateElder)
	mux.HandleFunc("DELETE /api/elder/{id}", a.consoleDeleteElder)
	mux.HandleFunc("GET /api/worker/page", a.consoleWorkerPage)
	mux.HandleFunc("GET /api/worker/list", a.consoleWorkerList)
	mux.HandleFunc("POST /api/worker", a.consoleCreateWorker)
	mux.HandleFunc("PUT /api/worker", a.consoleUpdateWorker)
	mux.HandleFunc("DELETE /api/worker/{id}", a.consoleDeleteWorker)
	mux.HandleFunc("GET /api/service/page", a.consoleServicePage)
	mux.HandleFunc("GET /api/service/list", a.consoleServiceList)
	mux.HandleFunc("POST /api/service", a.consoleCreateService)
	mux.HandleFunc("PUT /api/service", a.consoleUpdateService)
	mux.HandleFunc("DELETE /api/service/{id}", a.consoleDeleteService)
	mux.HandleFunc("GET /api/order/page", a.consoleOrderPage)
	mux.HandleFunc("POST /api/order", a.consoleCreateOrder)
	mux.HandleFunc("PUT /api/order/status", a.consoleUpdateOrderStatus)
	mux.HandleFunc("GET /api/health/page", a.consoleHealthPage)
	mux.HandleFunc("GET /api/health/elder/{elderId}", a.consoleHealthByElder)
	mux.HandleFunc("POST /api/health", a.consoleCreateHealth)
	mux.HandleFunc("GET /api/log/page", a.consoleLogPage)
}

type consoleEnvelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func consoleSuccess(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(consoleEnvelope{Code: 200, Message: "success", Data: data})
}

func consoleError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(consoleEnvelope{Code: status, Message: err.Error()})
}

func decodeConsole(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		consoleError(w, http.StatusBadRequest, fmt.Errorf("请求数据格式错误"))
		return false
	}
	return true
}

func consolePageParams(r *http.Request) (int, int) {
	current, _ := strconv.Atoi(r.URL.Query().Get("current"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	return current, size
}

func consoleClientIP(r *http.Request) string {
	if forwarded := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0]); forwarded != "" {
		return forwarded
	}
	if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
		return realIP
	}
	host, _, found := strings.Cut(r.RemoteAddr, ":")
	if found {
		return host
	}
	return r.RemoteAddr
}

func (a *API) recordConsoleOperation(r *http.Request, operation string) {
	_ = a.consoleStore.WriteLog(r.Context(), operation, r.Method+" "+r.URL.Path, consoleClientIP(r))
}

func (a *API) consoleLogin(w http.ResponseWriter, r *http.Request) {
	var request struct{ Username, Password string }
	if !decodeConsole(w, r, &request) {
		return
	}
	user, err := a.consoleStore.Login(r.Context(), request.Username, request.Password)
	if err != nil {
		consoleError(w, http.StatusUnauthorized, err)
		return
	}
	a.recordConsoleOperation(r, "用户登录")
	consoleSuccess(w, map[string]any{"token": uuid.NewString(), "user": user})
}

func (a *API) consoleUserInfo(w http.ResponseWriter, r *http.Request) {
	user, err := a.consoleStore.UserInfo(r.Context(), "admin")
	if err != nil {
		consoleError(w, http.StatusInternalServerError, err)
		return
	}
	consoleSuccess(w, user)
}

func (a *API) consoleLogout(w http.ResponseWriter, _ *http.Request) { consoleSuccess(w, nil) }

func (a *API) consoleDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := a.consoleStore.Dashboard(r.Context())
	if err != nil {
		consoleError(w, http.StatusInternalServerError, err)
		return
	}
	consoleSuccess(w, stats)
}

func (a *API) consoleElderPage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.ElderPage(r.Context(), current, size, r.URL.Query().Get("keyword"))
	consoleWriteResult(w, page, err)
}

func (a *API) consoleElderList(w http.ResponseWriter, r *http.Request) {
	items, err := a.consoleStore.ElderList(r.Context())
	consoleWriteResult(w, items, err)
}

func (a *API) consoleElderByID(w http.ResponseWriter, r *http.Request) {
	item, err := a.consoleStore.ElderByID(r.Context(), r.PathValue("id"))
	consoleWriteResult(w, item, err)
}

func (a *API) consoleCreateElder(w http.ResponseWriter, r *http.Request) {
	var item console.Elder
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Name) {
		return
	}
	created, err := a.consoleStore.CreateElder(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "新增老人")
	}
	consoleWriteResult(w, created, err)
}

func (a *API) consoleUpdateElder(w http.ResponseWriter, r *http.Request) {
	var item console.Elder
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Name) {
		return
	}
	err := a.consoleStore.UpdateElder(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "编辑老人")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleDeleteElder(w http.ResponseWriter, r *http.Request) {
	err := a.consoleStore.DeleteElder(r.Context(), r.PathValue("id"))
	if err == nil {
		a.recordConsoleOperation(r, "删除老人")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleWorkerPage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.WorkerPage(r.Context(), current, size, r.URL.Query().Get("keyword"))
	consoleWriteResult(w, page, err)
}

func (a *API) consoleWorkerList(w http.ResponseWriter, r *http.Request) {
	items, err := a.consoleStore.WorkerList(r.Context())
	consoleWriteResult(w, items, err)
}

func (a *API) consoleCreateWorker(w http.ResponseWriter, r *http.Request) {
	var item console.Worker
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Name) {
		return
	}
	created, err := a.consoleStore.CreateWorker(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "新增护工")
	}
	consoleWriteResult(w, created, err)
}

func (a *API) consoleUpdateWorker(w http.ResponseWriter, r *http.Request) {
	var item console.Worker
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Name) {
		return
	}
	err := a.consoleStore.UpdateWorker(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "编辑护工")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleDeleteWorker(w http.ResponseWriter, r *http.Request) {
	err := a.consoleStore.DeleteWorker(r.Context(), r.PathValue("id"))
	if err == nil {
		a.recordConsoleOperation(r, "删除护工")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleServicePage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.ServicePage(r.Context(), current, size, r.URL.Query().Get("keyword"))
	consoleWriteResult(w, page, err)
}

func (a *API) consoleServiceList(w http.ResponseWriter, r *http.Request) {
	items, err := a.consoleStore.ServiceList(r.Context())
	consoleWriteResult(w, items, err)
}

func (a *API) consoleCreateService(w http.ResponseWriter, r *http.Request) {
	var item console.ServiceItem
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Name) {
		return
	}
	created, err := a.consoleStore.CreateService(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "新增服务")
	}
	consoleWriteResult(w, created, err)
}

func (a *API) consoleUpdateService(w http.ResponseWriter, r *http.Request) {
	var item console.ServiceItem
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Name) {
		return
	}
	err := a.consoleStore.UpdateService(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "编辑服务")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleDeleteService(w http.ResponseWriter, r *http.Request) {
	err := a.consoleStore.DeleteService(r.Context(), r.PathValue("id"))
	if err == nil {
		a.recordConsoleOperation(r, "删除服务")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleOrderPage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.OrderPage(r.Context(), current, size)
	consoleWriteResult(w, page, err)
}

type consoleOrderRequest struct {
	ElderID         string  `json:"elderId"`
	ServiceID       string  `json:"serviceId"`
	WorkerID        *string `json:"workerId"`
	AppointmentTime string  `json:"appointmentTime"`
	Remark          string  `json:"remark"`
}

func (a *API) consoleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var request consoleOrderRequest
	if !decodeConsole(w, r, &request) {
		return
	}
	appointment, err := parseConsoleTime(request.AppointmentTime)
	if err != nil {
		consoleError(w, http.StatusBadRequest, err)
		return
	}
	created, err := a.consoleStore.CreateOrder(r.Context(), console.Order{ElderID: request.ElderID, ServiceID: request.ServiceID, WorkerID: request.WorkerID, AppointmentTime: appointment, Remark: request.Remark})
	if err == nil {
		a.recordConsoleOperation(r, "创建订单")
	}
	consoleWriteResult(w, created, err)
}

func (a *API) consoleUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID     string `json:"id"`
		Status int    `json:"status"`
	}
	if !decodeConsole(w, r, &request) {
		return
	}
	err := a.consoleStore.UpdateOrderStatus(r.Context(), request.ID, request.Status)
	if err == nil {
		a.recordConsoleOperation(r, "更新订单状态")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleHealthPage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.HealthPage(r.Context(), current, size, "")
	consoleWriteResult(w, page, err)
}

func (a *API) consoleHealthByElder(w http.ResponseWriter, r *http.Request) {
	page, err := a.consoleStore.HealthPage(r.Context(), 1, 100, r.PathValue("elderId"))
	consoleWriteResult(w, page.Records, err)
}

func (a *API) consoleCreateHealth(w http.ResponseWriter, r *http.Request) {
	var item console.HealthRecord
	if !decodeConsole(w, r, &item) {
		return
	}
	created, err := a.consoleStore.CreateHealth(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "新增健康记录")
	}
	consoleWriteResult(w, created, err)
}

func (a *API) consoleLogPage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.LogPage(r.Context(), current, size)
	consoleWriteResult(w, page, err)
}

func consoleWriteResult(w http.ResponseWriter, data any, err error) {
	if err != nil {
		consoleError(w, http.StatusConflict, err)
		return
	}
	consoleSuccess(w, data)
}

func validateConsoleName(w http.ResponseWriter, name string) bool {
	if strings.TrimSpace(name) == "" {
		consoleError(w, http.StatusBadRequest, fmt.Errorf("名称不能为空"))
		return false
	}
	return true
}

func parseConsoleTime(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			utc := parsed.UTC()
			return &utc, nil
		}
	}
	return nil, fmt.Errorf("预约时间格式错误")
}
