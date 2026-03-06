package service

import (
	"fmt"
	"time"

	"github.com/kaichewy/govwallet-assignment/internal/apperrors"
	"github.com/kaichewy/govwallet-assignment/internal/models"
	"github.com/kaichewy/govwallet-assignment/internal/repository"
)

// RedemptionService defines the business logic for gift redemptions.
type RedemptionService interface {
	// LookupStaff returns the staff mapping for the given staff pass ID.
	LookupStaff(staffPassID string) (*models.StaffMapping, error)

	// CheckEligibility returns the team's redemption record if one exists, or nil if the team is eligible.
	CheckEligibility(teamName string) (*models.Redemption, error)

	// Redeem looks up the staff pass, verifies the team has not yet redeemed, and records the redemption.
	// Returns ErrStaffNotFound if the staff pass ID is unknown, or ErrTeamAlreadyRedeemed if ineligible.
	Redeem(staffPassID string) (*models.Redemption, error)
}

type redemptionService struct {
	staffRepo      repository.StaffRepository
	redemptionRepo repository.RedemptionRepository
}

// NewRedemptionService creates a RedemptionService wired to the provided repositories.
func NewRedemptionService(staffRepo repository.StaffRepository, redemptionRepo repository.RedemptionRepository) RedemptionService {
	return &redemptionService{
		staffRepo:      staffRepo,
		redemptionRepo: redemptionRepo,
	}
}

func (s *redemptionService) LookupStaff(staffPassID string) (*models.StaffMapping, error) {
	return s.staffRepo.FindByStaffPassID(staffPassID)
}

func (s *redemptionService) CheckEligibility(teamName string) (*models.Redemption, error) {
	return s.redemptionRepo.FindByTeamName(teamName)
}

func (s *redemptionService) Redeem(staffPassID string) (*models.Redemption, error) {
	staff, err := s.staffRepo.FindByStaffPassID(staffPassID)
	if err != nil {
		return nil, err
	}

	existing, err := s.redemptionRepo.FindByTeamName(staff.TeamName)
	if err != nil {
		return nil, fmt.Errorf("check existing redemption: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("%w: %s", apperrors.ErrTeamAlreadyRedeemed, staff.TeamName)
	}

	redemption := &models.Redemption{
		TeamName:   staff.TeamName,
		RedeemedAt: time.Now().UnixMilli(),
	}

	if err := s.redemptionRepo.Save(redemption); err != nil {
		return nil, fmt.Errorf("save redemption: %w", err)
	}

	return redemption, nil
}
