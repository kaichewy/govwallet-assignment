package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/kaichewy/govwallet-assignment/internal/models"
)

// RedemptionRepository defines the interface for accessing redemption data.
type RedemptionRepository interface {
	FindByTeamName(teamName string) (*models.Redemption, error)
	Save(redemption *models.Redemption) error
}

type jsonRedemptionRepository struct {
	mu          sync.RWMutex
	redemptions map[string]*models.Redemption
	filePath    string
}

// NewJSONRedemptionRepository creates a RedemptionRepository backed by a JSON file.
// If the file does not exist, it starts with an empty store and creates the file on first save.
func NewJSONRedemptionRepository(filePath string) (RedemptionRepository, error) {
	repo := &jsonRedemptionRepository{
		redemptions: make(map[string]*models.Redemption),
		filePath:    filePath,
	}
	if err := repo.load(); err != nil {
		return nil, err
	}
	return repo, nil
}

func (r *jsonRedemptionRepository) load() error {
	data, err := os.ReadFile(r.filePath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read redemption file: %w", err)
	}

	var redemptions []*models.Redemption
	if err := json.Unmarshal(data, &redemptions); err != nil {
		return fmt.Errorf("parse redemption file: %w", err)
	}

	for _, redemption := range redemptions {
		r.redemptions[redemption.TeamName] = redemption
	}
	return nil
}

// persist writes all redemptions to the backing JSON file.
// Must be called while holding the write lock.
func (r *jsonRedemptionRepository) persist() error {
	redemptions := make([]*models.Redemption, 0, len(r.redemptions))
	for _, redemption := range r.redemptions {
		redemptions = append(redemptions, redemption)
	}

	data, err := json.MarshalIndent(redemptions, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal redemptions: %w", err)
	}

	if err := os.WriteFile(r.filePath, data, 0644); err != nil {
		return fmt.Errorf("write redemption file: %w", err)
	}
	return nil
}

func (r *jsonRedemptionRepository) FindByTeamName(teamName string) (*models.Redemption, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	redemption, ok := r.redemptions[teamName]
	if !ok {
		return nil, nil
	}
	return redemption, nil
}

func (r *jsonRedemptionRepository) Save(redemption *models.Redemption) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.redemptions[redemption.TeamName] = redemption
	return r.persist()
}
