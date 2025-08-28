package cmd

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/NumericalTechnologies/nt-websocketd/ntlog"
	"github.com/NumericalTechnologies/nt-websocketd/websocketd"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/rs/zerolog"

	"github.com/urfave/cli/v2"
)

var (
	cfgFile string
	k       = koanf.New(".")
	config  websocketd.HostConfig
)

func Execute() {
	app := &cli.App{
		Name:    "nt-websocketd",
		Version: "v1.1.1",
		Usage:   "nt-websocketd wraps cli program and allow it to be accessed via websocket",
		Commands: []*cli.Command{
			{
				Name:  "listener",
				Usage: "Start as a listener",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "config",
						Usage: "config file (default is ./config.yml)",
					},
				},
				Action: func(cCtx *cli.Context) error {
					initConfig(cCtx.String("config"))

					var err error
					if exePath, err = os.Executable(); err != nil {
						ntlog.LogFatal("Failed to get executable path", err)
						return err
					}

					startListener()

					// Wait until logger finish flushing
					time.Sleep(1 * time.Second)
					return nil
				},
			},
			{
				Name:  "session",
				Usage: "Start as a session handler",
				Flags: []cli.Flag{
					&cli.IntFlag{
						Name:    "sid",
						Aliases: []string{"s"},
						Usage:   "SID",
					},
					&cli.StringFlag{
						Name:  "config",
						Usage: "config file (default is ./config.yml)",
					},
				},
				Action: func(cCtx *cli.Context) error {
					initConfig(cCtx.String("config"))

					sid := cCtx.Int("sid")
					if sid <= 0 {
						fmt.Println("Invalid SID")
						os.Exit(1)
					}

					ntlog.SetSid(sid)

					// ignore SIGINT
					discardSignals(syscall.SIGINT)
					// chan-signal
					sc := make(chan os.Signal, 1)
					signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM)

					servSessionHandler(sc)

					// wait until logger finish flushing
					time.Sleep(1 * time.Second)
					return nil
				},
			},
		},
	}
	if err := app.Run(os.Args); err != nil {
		ntlog.LogFatal("Failed to start app", err)
	}
}

func initConfig(configFile string) {
	cfgFile = configFile
	if configFile == "" {
		cfgFile = "./config.yml"
	}

	if err := k.Load(file.Provider(cfgFile), yaml.Parser()); err != nil {
		log.Fatalf("error loading file: %v", err)
	}

	k.Unmarshal("", &config)

	zerolog.SetGlobalLevel(config.LogLevel)
}
