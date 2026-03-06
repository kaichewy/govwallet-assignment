package repository

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"github.com/kaichewy/govwallet-assignment/internal/apperrors"
	"github.com/kaichewy/govwallet-assignment/internal/models"
)

// StaffRepository defines the interface for accessing staff mapping data.
type StaffRepository interface {
	FindByStaffPassID(staffPassID string) (*models.StaffMapping, error)
}

type csvStaffRepository struct {
	mappings map[string]*models.StaffMapping
}

// NewCSVStaffRepository creates a StaffRepository backed by the given CSV file.
// The CSV must have headers: staff_pass_id, team_name, created_at.
func NewCSVStaffRepository(filePath string) (StaffRepository, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open staff mapping file: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read staff mapping file: %w", err)
	}

	if len(records) < 1 {
		return nil, fmt.Errorf("staff mapping file is empty")
	}

	mappings := make(map[string]*models.StaffMapping, len(records)-1)
	for i, record := range records[1:] {
		if len(record) < 3 {
			return nil, fmt.Errorf("malformed record at row %d: expected 3 columns, got %d", i+2, len(record))
		}

		createdAt, err := strconv.ParseInt(record[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid created_at at row %d: %w", i+2, err)
		}

		mappings[record[0]] = &models.StaffMapping{
			StaffPassID: record[0],
			TeamName:    record[1],
			CreatedAt:   createdAt,
		}
	}

	return &csvStaffRepository{mappings: mappings}, nil
}

func (r *csvStaffRepository) FindByStaffPassID(staffPassID string) (*models.StaffMapping, error) {
	mapping, ok := r.mappings[staffPassID]
	if !ok {
		return nil, fmt.Errorf("%w: %s", apperrors.ErrStaffNotFound, staffPassID)
	}
	return mapping, nil
}
