package repository_test

import (
	"errors"
	"os"
	"testing"

	"github.com/kaichewy/govwallet-assignment/internal/apperrors"
	"github.com/kaichewy/govwallet-assignment/internal/repository"
)

func writeTempCSV(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "staff-*.csv")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	f.Close()
	return f.Name()
}

func TestNewCSVStaffRepository_ValidFile(t *testing.T) {
	path := writeTempCSV(t, "staff_pass_id,team_name,created_at\nSTAFF_001,TEAM_A,1623772799000\n")

	repo, err := repository.NewCSVStaffRepository(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo == nil {
		t.Fatal("expected non-nil repository")
	}
}

func TestNewCSVStaffRepository_FileNotFound(t *testing.T) {
	_, err := repository.NewCSVStaffRepository("/nonexistent/path.csv")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestNewCSVStaffRepository_EmptyFile(t *testing.T) {
	path := writeTempCSV(t, "")
	_, err := repository.NewCSVStaffRepository(path)
	if err == nil {
		t.Fatal("expected error for empty file")
	}
}

func TestNewCSVStaffRepository_MalformedRow(t *testing.T) {
	path := writeTempCSV(t, "staff_pass_id,team_name,created_at\nSTAFF_001,TEAM_A\n")
	_, err := repository.NewCSVStaffRepository(path)
	if err == nil {
		t.Fatal("expected error for malformed row")
	}
}

func TestNewCSVStaffRepository_InvalidTimestamp(t *testing.T) {
	path := writeTempCSV(t, "staff_pass_id,team_name,created_at\nSTAFF_001,TEAM_A,not-a-number\n")
	_, err := repository.NewCSVStaffRepository(path)
	if err == nil {
		t.Fatal("expected error for invalid timestamp")
	}
}

func TestFindByStaffPassID_Found(t *testing.T) {
	path := writeTempCSV(t, "staff_pass_id,team_name,created_at\nSTAFF_001,TEAM_A,1623772799000\n")

	repo, err := repository.NewCSVStaffRepository(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	staff, err := repo.FindByStaffPassID("STAFF_001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if staff.StaffPassID != "STAFF_001" {
		t.Errorf("expected STAFF_001, got %s", staff.StaffPassID)
	}
	if staff.TeamName != "TEAM_A" {
		t.Errorf("expected TEAM_A, got %s", staff.TeamName)
	}
	if staff.CreatedAt != 1623772799000 {
		t.Errorf("expected 1623772799000, got %d", staff.CreatedAt)
	}
}

func TestFindByStaffPassID_NotFound(t *testing.T) {
	path := writeTempCSV(t, "staff_pass_id,team_name,created_at\nSTAFF_001,TEAM_A,1623772799000\n")

	repo, err := repository.NewCSVStaffRepository(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = repo.FindByStaffPassID("UNKNOWN")
	if !errors.Is(err, apperrors.ErrStaffNotFound) {
		t.Errorf("expected ErrStaffNotFound, got %v", err)
	}
}

func TestCSVStaffRepository_HeaderOnlyFile(t *testing.T) {
	path := writeTempCSV(t, "staff_pass_id,team_name,created_at\n")

	repo, err := repository.NewCSVStaffRepository(path)
	if err != nil {
		t.Fatalf("unexpected error for header-only file: %v", err)
	}

	_, err = repo.FindByStaffPassID("STAFF_001")
	if !errors.Is(err, apperrors.ErrStaffNotFound) {
		t.Errorf("expected ErrStaffNotFound, got %v", err)
	}
}
