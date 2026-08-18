package console

import "time"

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	RealName string `json:"realName"`
	Phone    string `json:"phone"`
	Role     int    `json:"role"`
	Status   int    `json:"status"`
}

type Elder struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Gender           int     `json:"gender"`
	BirthDate        *string `json:"birthDate"`
	IDCard           string  `json:"idCard"`
	Phone            string  `json:"phone"`
	Address          string  `json:"address"`
	EmergencyContact string  `json:"emergencyContact"`
	EmergencyPhone   string  `json:"emergencyPhone"`
	HealthStatus     int     `json:"healthStatus"`
	Status           int     `json:"status"`
}

type Worker struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Gender     int       `json:"gender"`
	Phone      string    `json:"phone"`
	Skills     string    `json:"skills"`
	Status     int       `json:"status"`
	CreateTime time.Time `json:"createTime"`
}

type ServiceItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Duration    int     `json:"duration"`
	Status      int     `json:"status"`
}

type Order struct {
	ID              string     `json:"id"`
	OrderNo         string     `json:"orderNo"`
	ElderID         string     `json:"elderId"`
	ElderName       string     `json:"elderName"`
	ServiceID       string     `json:"serviceId"`
	ServiceName     string     `json:"serviceName"`
	WorkerID        *string    `json:"workerId"`
	WorkerName      string     `json:"workerName"`
	AppointmentTime *time.Time `json:"appointmentTime"`
	Status          int        `json:"status"`
	Remark          string     `json:"remark"`
	Version         int64      `json:"version"`
}

type HealthRecord struct {
	ID                string    `json:"id"`
	ElderID           string    `json:"elderId"`
	ElderName         string    `json:"elderName"`
	BloodPressureHigh *float64  `json:"bloodPressureHigh"`
	BloodPressureLow  *float64  `json:"bloodPressureLow"`
	HeartRate         *float64  `json:"heartRate"`
	BloodSugar        *float64  `json:"bloodSugar"`
	Temperature       *float64  `json:"temperature"`
	Remark            string    `json:"remark"`
	RecordTime        time.Time `json:"recordTime"`
}

type Log struct {
	ID         string    `json:"id"`
	Username   string    `json:"username"`
	Operation  string    `json:"operation"`
	Method     string    `json:"method"`
	IP         string    `json:"ip"`
	CreateTime time.Time `json:"createTime"`
}

type Page[T any] struct {
	Records []T `json:"records"`
	Total   int `json:"total"`
	Current int `json:"current"`
	Size    int `json:"size"`
}

type DashboardStats struct {
	ElderCount      int `json:"elderCount"`
	WorkerCount     int `json:"workerCount"`
	PendingOrders   int `json:"pendingOrders"`
	CompletedOrders int `json:"completedOrders"`
}
