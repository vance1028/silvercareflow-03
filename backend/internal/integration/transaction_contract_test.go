package integration

import (
	"testing"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
	"eldercare-coordination/internal/service"
	"github.com/google/uuid"
)

func TestStaffMemberCreationRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	svc := service.New(repository.NewPostgres(pool))
	missingStaffMember := uuid.NewString()
	_, err := svc.RegisterStaffMember(ctx, service.RequestMeta{RequestID: "rollback", StaffMemberID: &missingStaffMember}, "Rollback StaffMember", domain.RoleCareSupervisor)
	if err == nil {
		t.Fatal("staff creation succeeded despite rejected audit event")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM staff_members WHERE name='Rollback StaffMember'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("staff survived audit rollback: %d", count)
	}
}

func TestCareRoundTransitionRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	careRoundID, err := repo.CreateCareRound(ctx, repository.CareRoundInput{Code: "ROLLBACK-ROUND", Method: "daily-care", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	missingStaffMember := uuid.NewString()
	err = service.New(repo).StartCareRound(ctx, service.RequestMeta{RequestID: "rollback", StaffMemberID: &missingStaffMember}, careRoundID, 1)
	if err == nil {
		t.Fatal("careRound transition succeeded despite rejected audit event")
	}
	var status string
	var version int64
	if err := pool.QueryRow(ctx, `SELECT status,version FROM care_rounds WHERE id=$1`, careRoundID).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.CareRoundPlanned) || version != 1 {
		t.Fatalf("careRound survived audit rollback: status=%s version=%d", status, version)
	}
}
