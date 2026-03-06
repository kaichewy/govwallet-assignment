package service_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/kaichewy/govwallet-assignment/internal/apperrors"
	"github.com/kaichewy/govwallet-assignment/internal/models"
	"github.com/kaichewy/govwallet-assignment/internal/service"
)

// --- mock repositories ---

type mockStaffRepo struct {
	staff map[string]*models.StaffMapping
}

func (m *mockStaffRepo) FindByStaffPassID(staffPassID string) (*models.StaffMapping, error) {
	s, ok := m.staff[staffPassID]
	if !ok {
		return nil, fmt.Errorf("%w: %s", apperrors.ErrStaffNotFound, staffPassID)
	}
	return s, nil
}

type mockRedemptionRepo struct {
	redemptions map[string]*models.Redemption
	saveErr     error
}

func (m *mockRedemptionRepo) FindByTeamName(teamName string) (*models.Redemption, error) {
	r, ok := m.redemptions[teamName]
	if !ok {
		return nil, nil
	}
	return r, nil
}

func (m *mockRedemptionRepo) Save(r *models.Redemption) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.redemptions[r.TeamName] = r
	return nil
}

// --- helpers ---

func newService(staffData map[string]*models.StaffMapping, redemptionData map[string]*models.Redemption) service.RedemptionService {
	return service.NewRedemptionService(
		&mockStaffRepo{staff: staffData},
		&mockRedemptionRepo{redemptions: redemptionData},
	)
}

// --- LookupStaff ---

func TestLookupStaff_Found(t *testing.T) {
	svc := newService(
		map[string]*models.StaffMapping{"STAFF_001": {StaffPassID: "STAFF_001", TeamName: "TEAM_A"}},
		map[string]*models.Redemption{},
	)

	staff, err := svc.LookupStaff("STAFF_001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if staff.TeamName != "TEAM_A" {
		t.Errorf("expected TEAM_A, got %s", staff.TeamName)
	}
}

func TestLookupStaff_NotFound(t *testing.T) {
	svc := newService(map[string]*models.StaffMapping{}, map[string]*models.Redemption{})

	_, err := svc.LookupStaff("UNKNOWN")
	if !errors.Is(err, apperrors.ErrStaffNotFound) {
		t.Errorf("expected ErrStaffNotFound, got %v", err)
	}
}

// --- CheckEligibility ---

func TestCheckEligibility_Eligible(t *testing.T) {
	svc := newService(map[string]*models.StaffMapping{}, map[string]*models.Redemption{})

	redemption, err := svc.CheckEligibility("TEAM_A")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if redemption != nil {
		t.Errorf("expected nil (eligible), got %+v", redemption)
	}
}

func TestCheckEligibility_AlreadyRedeemed(t *testing.T) {
	svc := newService(
		map[string]*models.StaffMapping{},
		map[string]*models.Redemption{"TEAM_A": {TeamName: "TEAM_A", RedeemedAt: 1}},
	)

	redemption, err := svc.CheckEligibility("TEAM_A")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if redemption == nil {
		t.Error("expected redemption record, got nil")
	}
}

// --- Redeem ---

func TestRedeem_Success(t *testing.T) {
	svc := newService(
		map[string]*models.StaffMapping{"STAFF_001": {StaffPassID: "STAFF_001", TeamName: "TEAM_A"}},
		map[string]*models.Redemption{},
	)

	before := time.Now().UnixMilli()
	redemption, err := svc.Redeem("STAFF_001")
	after := time.Now().UnixMilli()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if redemption.TeamName != "TEAM_A" {
		t.Errorf("expected TEAM_A, got %s", redemption.TeamName)
	}
	if redemption.RedeemedAt < before || redemption.RedeemedAt > after {
		t.Errorf("RedeemedAt %d not in range [%d, %d]", redemption.RedeemedAt, before, after)
	}
}

func TestRedeem_StaffNotFound(t *testing.T) {
	svc := newService(map[string]*models.StaffMapping{}, map[string]*models.Redemption{})

	_, err := svc.Redeem("UNKNOWN")
	if !errors.Is(err, apperrors.ErrStaffNotFound) {
		t.Errorf("expected ErrStaffNotFound, got %v", err)
	}
}

func TestRedeem_TeamAlreadyRedeemed(t *testing.T) {
	svc := newService(
		map[string]*models.StaffMapping{"STAFF_001": {StaffPassID: "STAFF_001", TeamName: "TEAM_A"}},
		map[string]*models.Redemption{"TEAM_A": {TeamName: "TEAM_A", RedeemedAt: 1}},
	)

	_, err := svc.Redeem("STAFF_001")
	if !errors.Is(err, apperrors.ErrTeamAlreadyRedeemed) {
		t.Errorf("expected ErrTeamAlreadyRedeemed, got %v", err)
	}
}

func TestRedeem_SaveError(t *testing.T) {
	svc := service.NewRedemptionService(
		&mockStaffRepo{staff: map[string]*models.StaffMapping{"STAFF_001": {StaffPassID: "STAFF_001", TeamName: "TEAM_A"}}},
		&mockRedemptionRepo{redemptions: map[string]*models.Redemption{}, saveErr: errors.New("disk full")},
	)

	_, err := svc.Redeem("STAFF_001")
	if err == nil {
		t.Fatal("expected error from save failure")
	}
}

func TestRedeem_DifferentTeamsCanRedeemIndependently(t *testing.T) {
	svc := newService(
		map[string]*models.StaffMapping{
			"STAFF_001": {StaffPassID: "STAFF_001", TeamName: "TEAM_A"},
			"STAFF_002": {StaffPassID: "STAFF_002", TeamName: "TEAM_B"},
		},
		map[string]*models.Redemption{},
	)

	if _, err := svc.Redeem("STAFF_001"); err != nil {
		t.Fatalf("first redemption failed: %v", err)
	}
	if _, err := svc.Redeem("STAFF_002"); err != nil {
		t.Fatalf("second redemption failed: %v", err)
	}
}
