package repository_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kaichewy/govwallet-assignment/internal/models"
	"github.com/kaichewy/govwallet-assignment/internal/repository"
)

func newTempRedemptionRepo(t *testing.T) (repository.RedemptionRepository, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "redemptions.json")
	repo, err := repository.NewJSONRedemptionRepository(path)
	if err != nil {
		t.Fatalf("create redemption repo: %v", err)
	}
	return repo, path
}

func TestNewJSONRedemptionRepository_NewFile(t *testing.T) {
	repo, _ := newTempRedemptionRepo(t)
	if repo == nil {
		t.Fatal("expected non-nil repository")
	}
}

func TestNewJSONRedemptionRepository_ExistingFile(t *testing.T) {
	_, path := newTempRedemptionRepo(t)

	data := `[{"team_name":"TEAM_A","redeemed_at":1623772799000}]`
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	repo, err := repository.NewJSONRedemptionRepository(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	redemption, err := repo.FindByTeamName("TEAM_A")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if redemption == nil {
		t.Fatal("expected redemption, got nil")
	}
	if redemption.RedeemedAt != 1623772799000 {
		t.Errorf("expected 1623772799000, got %d", redemption.RedeemedAt)
	}
}

func TestNewJSONRedemptionRepository_CorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "redemptions.json")
	if err := os.WriteFile(path, []byte("not-json"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	_, err := repository.NewJSONRedemptionRepository(path)
	if err == nil {
		t.Fatal("expected error for corrupt JSON file")
	}
}

func TestFindByTeamName_NotFound(t *testing.T) {
	repo, _ := newTempRedemptionRepo(t)

	redemption, err := repo.FindByTeamName("TEAM_UNKNOWN")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if redemption != nil {
		t.Errorf("expected nil, got %+v", redemption)
	}
}

func TestSaveAndFind(t *testing.T) {
	repo, _ := newTempRedemptionRepo(t)

	r := &models.Redemption{TeamName: "TEAM_A", RedeemedAt: 1623772799000}
	if err := repo.Save(r); err != nil {
		t.Fatalf("save: %v", err)
	}

	found, err := repo.FindByTeamName("TEAM_A")
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if found == nil {
		t.Fatal("expected redemption, got nil")
	}
	if found.TeamName != "TEAM_A" {
		t.Errorf("expected TEAM_A, got %s", found.TeamName)
	}
}

func TestSave_PersistsAcrossInstances(t *testing.T) {
	_, path := newTempRedemptionRepo(t)

	repo1, err := repository.NewJSONRedemptionRepository(path)
	if err != nil {
		t.Fatalf("create repo1: %v", err)
	}
	if err := repo1.Save(&models.Redemption{TeamName: "TEAM_B", RedeemedAt: 9999}); err != nil {
		t.Fatalf("save: %v", err)
	}

	repo2, err := repository.NewJSONRedemptionRepository(path)
	if err != nil {
		t.Fatalf("create repo2: %v", err)
	}
	found, err := repo2.FindByTeamName("TEAM_B")
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if found == nil {
		t.Fatal("expected persisted redemption, got nil")
	}
}
