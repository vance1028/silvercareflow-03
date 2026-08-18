package console

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"eldercare-coordination/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Store struct {
	pool *db.Pool
}

func NewStore(pool *db.Pool) *Store { return &Store{pool: pool} }

func (s *Store) Login(ctx context.Context, username, password string) (User, error) {
	hash := sha256.Sum256([]byte(password))
	var user User
	var passwordHash string
	err := s.pool.QueryRow(ctx, `SELECT id,username,password_hash,real_name,phone,role,status FROM console_users WHERE username=$1`, strings.TrimSpace(username)).Scan(
		&user.ID, &user.Username, &passwordHash, &user.RealName, &user.Phone, &user.Role, &user.Status,
	)
	if errors.Is(err, pgx.ErrNoRows) || passwordHash != hex.EncodeToString(hash[:]) {
		return User{}, fmt.Errorf("用户名或密码错误")
	}
	if err != nil {
		return User{}, fmt.Errorf("查询用户: %w", err)
	}
	if user.Status != 1 {
		return User{}, fmt.Errorf("账号已被禁用")
	}
	return user, nil
}

func (s *Store) UserInfo(ctx context.Context, username string) (User, error) {
	if strings.TrimSpace(username) == "" {
		username = "admin"
	}
	var user User
	err := s.pool.QueryRow(ctx, `SELECT id,username,real_name,phone,role,status FROM console_users WHERE username=$1`, username).Scan(
		&user.ID, &user.Username, &user.RealName, &user.Phone, &user.Role, &user.Status,
	)
	return user, wrap("查询用户", err)
}

func (s *Store) Dashboard(ctx context.Context) (DashboardStats, error) {
	var stats DashboardStats
	err := s.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM console_elders WHERE deleted_at IS NULL AND status=1),
		(SELECT count(*) FROM console_workers WHERE deleted_at IS NULL AND status=1),
		(SELECT count(*) FROM console_orders WHERE status=0),
		(SELECT count(*) FROM console_orders WHERE status=2)`).Scan(
		&stats.ElderCount, &stats.WorkerCount, &stats.PendingOrders, &stats.CompletedOrders,
	)
	return stats, wrap("统计首页数据", err)
}

func pageBounds(current, size int) (int, int, int) {
	if current < 1 {
		current = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	return current, size, (current - 1) * size
}

func wrap(action string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: 记录不存在", action)
	}
	return fmt.Errorf("%s: %w", action, err)
}

func (s *Store) WriteLog(ctx context.Context, operation, method, ip string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO console_logs(id,username,operation,method,ip) VALUES($1,'admin',$2,$3,$4)`, uuid.NewString(), operation, method, ip)
	return wrap("记录操作日志", err)
}

func parseBirthDate(value *string) any {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	return strings.TrimSpace(*value)
}

func birthDate(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format("2006-01-02")
	return &formatted
}
