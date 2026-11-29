package internal

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/OshanDAS/collina-api/common"
	appConfig "github.com/OshanDAS/collina-api/config"
	"github.com/OshanDAS/collina-api/pkg/cache"
	"github.com/OshanDAS/collina-api/pkg/database"
	error_handler "github.com/OshanDAS/collina-api/pkg/error_handler"
	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/pkg/queue"
	"github.com/OshanDAS/collina-api/repositories"
	"github.com/OshanDAS/collina-api/repositories/domain"
	"github.com/OshanDAS/collina-api/usecases"
)

const seedUsage = `Seed tasks:
  seed superadmin                                  Create the first Super Admin from SEED_ADMIN_NAME,
                                                   SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD (runs once)
  seed invite --name N --email E --role R [--by E] Invite a member (role: admin | editor | sales) and
                                                   email the link; --by = inviter's email (default:
                                                   the first Super Admin)
`

var authUsecase = usecases.AuthUsecase{}

// runSeed runs one-off setup tasks from the command line (FR-AUTH-08; staff invites at launch).
func runSeed(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, seedUsage)
		return 2
	}
	task, args := args[0], args[1:]
	switch task {
	case "superadmin", "invite":
	default:
		fmt.Fprintf(os.Stderr, "unknown seed task %q\n\n%s", task, seedUsage)
		return 2
	}

	initCore()
	l := logger.Base()
	if err := database.Init(); err != nil {
		l.Error("Failed to connect to MySQL", logger.SetError(err))
		return 1
	}
	defer database.Close(database.Connections.Write)
	repositories.InitRepositories(database.Connections.Write)

	switch task {
	case "superadmin":
		return seedSuperAdmin()
	default:
		return seedInvite(args)
	}
}

func seedSuperAdmin() int {
	member, err := authUsecase.CreateSuperAdmin(context.Background(),
		os.Getenv("SEED_ADMIN_NAME"), os.Getenv("SEED_ADMIN_EMAIL"), os.Getenv("SEED_ADMIN_PASSWORD"))
	if err != nil {
		printSeedError(err)
		return 1
	}
	fmt.Printf("Super Admin created: %s <%s>\nSign in at %s\n", member.Name, member.Email, appConfig.AppConfig.Service.AdminURL)
	fmt.Println("You can now remove SEED_ADMIN_PASSWORD from .env.")
	return 0
}

func seedInvite(args []string) int {
	fs := flag.NewFlagSet("seed invite", flag.ContinueOnError)
	name := fs.String("name", "", "full name")
	email := fs.String("email", "", "work email")
	role := fs.String("role", "", "admin | editor | sales")
	by := fs.String("by", "", "inviter's email (default: the first Super Admin)")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	// The email is sent by the worker through the Redis queue.
	if err := cache.Init(appConfig.AppConfig.Redis); err != nil {
		logger.Base().Warn("Redis is not reachable; the invitation email can't be queued", logger.SetError(err))
	}
	defer cache.Close()
	queue.Init(appConfig.AppConfig.Redis)
	defer queue.Close()

	inviter, err := findInviter(*by)
	if err != nil {
		printSeedError(err)
		return 1
	}

	link, queueErr, err := authUsecase.InviteMember(context.Background(), *name, *email, strings.ToLower(*role), inviter)
	if err != nil {
		printSeedError(err)
		return 1
	}
	fmt.Printf("Invitation created for %s (%s).\nLink (valid %s): %s\n", *email, *role,
		appConfig.AppConfig.Security.InviteTTL, link)
	if queueErr != nil {
		fmt.Printf("Warning: the email could not be queued (%v). Send the link above by hand, or run the command again once Redis is up.\n", queueErr)
	} else {
		fmt.Println("The invitation email is queued; the worker (go run ./cmd/main.go worker) sends it.")
	}
	return 0
}

// findInviter returns the member named by --by, or the first Super Admin, or nil when none exists.
func findInviter(email string) (*domain.Member, error) {
	repo := repositories.DataRepository.Member
	if email != "" {
		m, err := repo.FindByEmail(common.NormalizeEmail(email), nil)
		if err != nil {
			return nil, fmt.Errorf("--by %s: no member with this email", email)
		}
		return m, nil
	}
	m, err := repo.FindFirstSuperAdmin(nil)
	if err != nil {
		if repositories.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return m, nil
}

func printSeedError(err error) {
	if appErr, ok := error_handler.As(err); ok {
		fmt.Fprintln(os.Stderr, "Error: "+appErr.Message)
		for field, msg := range appErr.Fields {
			fmt.Fprintf(os.Stderr, "  %s: %s\n", field, msg)
		}
		if appErr.Detail != "" {
			fmt.Fprintln(os.Stderr, "  detail: "+appErr.Detail)
		}
		return
	}
	fmt.Fprintln(os.Stderr, "Error: "+err.Error())
}
