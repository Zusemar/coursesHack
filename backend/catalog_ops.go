package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/Zusemar/coursesHack/backend/internal/config"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func runCatalogOperation(ctx context.Context, cfg config.Config, command string, args []string) error {
	pool, err := pgxpool.NewWithConfig(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	if command == "catalog-counts" {
		catalog := service.NewCatalog(postgres.NewCatalogRepository(pool))
		listing, err := catalog.List(ctx, 0, "", "", "external")
		if err != nil {
			return err
		}
		fmt.Printf("Внешний каталог: митапы %d, стажировки %d, хакатоны %d\n",
			listing.Counts["meetup"], listing.Counts["internship"], listing.Counts["hackathon"])
		return nil
	}

	session := ""
	if len(args) > 0 {
		session = args[0]
	}
	sessions, err := postgres.NewParticipationRepository(pool).ListCheckinSessions(ctx, session)
	if err != nil {
		return err
	}
	if session != "" {
		if len(sessions) == 0 {
			return errors.New("ID внутренней опубликованной сессии не найден")
		}
		fmt.Println(sessions[0].Title)
		return nil
	}

	fmt.Println("Session ID | Дата (МСК) | Занятие")
	for _, session := range sessions {
		fmt.Printf("%s | %s | %s\n", session.ID, session.StartsAt.In(moscow).Format("2006-01-02 15:04"), session.Title)
	}
	if len(sessions) == 0 {
		fmt.Println("Опубликованных внутренних занятий пока нет.")
	}
	return nil
}
