package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/config"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skip2/go-qrcode"
)

func checkinPNG(session, code string) ([]byte, error) {
	return qrcode.Encode("itam-checkin:"+session+":"+code, qrcode.Medium, 512)
}

func runCheckin(ctx context.Context, cfg config.Config, args []string) error {
	flags := flag.NewFlagSet("checkin-create", flag.ContinueOnError)
	session := flags.String("session", "", "activity session ID")
	ttl := flags.Duration("ttl", 20*time.Minute, "how long the code remains valid")
	output := flags.String("output", "checkin.png", "private PNG path")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *session == "" || *output == "" {
		return errors.New("usage: itam-api checkin-create -session ID [-ttl 20m] [-output checkin.png]")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()
	f, err := os.CreateTemp(filepath.Dir(*output), ".checkin-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	svc := service.NewCheckins(postgres.NewParticipationRepository(pool), cfg.CheckinSecret)
	code, expires, err := svc.Issue(ctx, *session, *ttl)
	if err != nil {
		return err
	}
	png, err := checkinPNG(*session, code)
	if err != nil {
		return err
	}
	if _, err = f.Write(png); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), *output); err != nil {
		return err
	}
	fmt.Printf("code=%s expires=%s png=%s\n", code, expires.In(moscow).Format(time.RFC3339), *output)
	return nil
}
