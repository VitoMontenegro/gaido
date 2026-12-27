package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/vitomonte/experts-tourister/internal/app"
	"github.com/vitomonte/experts-tourister/internal/config"
)

func main() {
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")

	demo := flag.Bool("demo", true, "run full demo seed (users, guides, excursions)")
	reference := flag.Bool("reference", false, "run reference seed only (geo, categories, service catalog)")
	tours := flag.Bool("tours", false, "create 40 demo tours for local testing (see internal/seed/demo_tours.go)")
	toursReset := flag.Bool("tours-reset", false, "delete demo tours and create them again")
	toursClean := flag.Bool("tours-clean", false, "delete demo tours only")
	services := flag.Bool("services", false, "create 8 demo businesses and 6 forum classifieds for /servis/ (see internal/seed/demo_services.go)")
	servicesReset := flag.Bool("services-reset", false, "delete demo businesses and classifieds and create them again")
	servicesClean := flag.Bool("services-clean", false, "delete demo businesses and classifieds only")
	flag.Parse()

	cfg := config.Load()
	if cfg.AppEnv == "production" && *demo {
		slog.Error("refusing demo seed in production; use -reference for catalog only")
		os.Exit(1)
	}

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	application, err := app.New(ctx, cfg, log)
	if err != nil {
		log.Error("startup failed", "error", err)
		os.Exit(1)
	}
	defer application.Close()

	if *tours || *toursReset || *toursClean {
		if cfg.AppEnv == "production" {
			log.Error("refusing demo tours in production")
			os.Exit(1)
		}
		var err error
		if *toursClean {
			err = application.CleanToursDemoSeed(ctx)
		} else {
			err = application.RunToursDemoSeed(ctx, *toursReset)
		}
		if err != nil {
			log.Error("tours demo seed failed", "error", err)
			os.Exit(1)
		}
		log.Info("tours demo seed completed")
		return
	}

	if *services || *servicesReset || *servicesClean {
		// Лише локальна середа (APP_ENV=development або test): інші значення вважаються production.
		if !cfg.IsDevelopment() {
			log.Error("refusing demo businesses outside development; APP_ENV must be development or test", "app_env", cfg.AppEnv)
			os.Exit(1)
		}
		var err error
		if *servicesClean {
			err = application.CleanServicesDemoSeed(ctx)
		} else {
			err = application.RunServicesDemoSeed(ctx, *servicesReset)
		}
		if err != nil {
			log.Error("services demo seed failed", "error", err)
			os.Exit(1)
		}
		log.Info("services demo seed completed")
		return
	}

	if *reference {
		if err := application.RunReferenceSeed(ctx); err != nil {
			log.Error("reference seed failed", "error", err)
			os.Exit(1)
		}
		log.Info("reference seed completed")
		return
	}
	if !*demo {
		log.Info("nothing to do (pass -demo or -reference)")
		return
	}
	if err := application.RunDemoSeed(ctx); err != nil {
		log.Error("seed failed", "error", err)
		os.Exit(1)
	}
	log.Info("demo seed completed")
}
