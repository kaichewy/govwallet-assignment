package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/kaichewy/govwallet-assignment/internal/apperrors"
	"github.com/kaichewy/govwallet-assignment/internal/repository"
	"github.com/kaichewy/govwallet-assignment/internal/service"
)

const usage = `GovWallet Gift Redemption CLI

Usage:
  govwallet [flags] <command> <arg>

Commands:
  lookup <staff_pass_id>   Look up which team a staff pass belongs to
  check  <team_name>       Check if a team is eligible to redeem their gift
  redeem <staff_pass_id>   Redeem a gift for the team of the given staff pass

Flags:
`

func main() {
	staffFile := flag.String("staff-file", "data/staff-id-to-team-mapping.csv", "Path to the staff mapping CSV file")
	redemptionFile := flag.String("redemption-file", "data/redemptions.json", "Path to the redemption JSON file")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, usage)
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		flag.Usage()
		os.Exit(1)
	}

	staffRepo, err := repository.NewCSVStaffRepository(*staffFile)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	redemptionRepo, err := repository.NewJSONRedemptionRepository(*redemptionFile)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	svc := service.NewRedemptionService(staffRepo, redemptionRepo)

	command, arg := args[0], args[1]

	switch command {
	case "lookup":
		staff, err := svc.LookupStaff(arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Staff pass %s belongs to team: %s\n", staff.StaffPassID, staff.TeamName)

	case "check":
		redemption, err := svc.CheckEligibility(arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if redemption == nil {
			fmt.Printf("Team %s is eligible to redeem their gift.\n", arg)
		} else {
			fmt.Printf("Team %s has already redeemed their gift at %s.\n", arg, msToTime(redemption.RedeemedAt))
		}

	case "redeem":
		redemption, err := svc.Redeem(arg)
		if err != nil {
			if errors.Is(err, apperrors.ErrTeamAlreadyRedeemed) {
				fmt.Fprintf(os.Stderr, "Redemption rejected: %v\n", err)
			} else {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			}
			os.Exit(1)
		}
		fmt.Printf("Success! Team %s redeemed their gift at %s.\n", redemption.TeamName, msToTime(redemption.RedeemedAt))

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		flag.Usage()
		os.Exit(1)
	}
}

func msToTime(ms int64) string {
	return time.UnixMilli(ms).Format("2006-01-02 15:04:05")
}
