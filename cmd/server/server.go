package main

import (
	"fmt"
	"log/slog"
	"net"
	"os"

	wizzv1 "github.com/roderm/wg-wizz/pkg/generated/wg/wizz/v1"
	"github.com/roderm/wg-wizz/pkg/network"
	"github.com/roderm/wg-wizz/pkg/store"
	"github.com/urfave/cli/v2"
	"github.com/urfave/cli/v2/altsrc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	_ "github.com/roderm/wg-wizz/pkg/store/vault" // import vault store (side effect only
)

var flags = []cli.Flag{
	altsrc.NewIntFlag(&cli.IntFlag{
		Name:  "grpc.port",
		Value: 6390,
	}),
	altsrc.NewStringFlag(&cli.StringFlag{
		Name:  "grpc.address",
		Value: "0.0.0.0",
	}),
}

func main() {
	app := cli.NewApp()

	app.Flags = append(app.Flags,
		&cli.PathFlag{
			Name:  "config",
			Usage: "Path to configuration file",
			Value: "~/config.yaml",
		},
	)
	app.Flags = append(app.Flags, flags...)
	app.Flags = append(app.Flags, store.GetAppFlags()...)

	app.Before = func(ctx *cli.Context) error {
		err := altsrc.InitInputSourceWithContext(app.Flags, altsrc.NewYamlSourceFromFlagFunc("config"))(ctx)
		if err != nil {
			return err
		}
		return nil
	}

	app.Action = func(ctx *cli.Context) error {
		listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", ctx.String("grpc.address"), ctx.Int("grpc.port")))
		if err != nil {
			return err
		}
		defer listener.Close()

		srv := grpc.NewServer()
		grpc_health_v1.RegisterHealthServer(srv, health.NewServer())
		store, err := store.BuildStore(ctx)
		if err != nil {
			return err
		}
		slog.With(slog.String("store", fmt.Sprintf("%T", store))).Info("using store")
		wizzv1.RegisterWgWizzServer(srv, network.NewService(store))
		// defer srv.GracefulStop()
		slog.With("address", listener.Addr().String()).Info("serving")
		return srv.Serve(listener)
	}
	err := app.Run(os.Args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func getFlags() []cli.Flag {
	return flags
}
