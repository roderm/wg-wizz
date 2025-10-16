package store

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v2"
	"github.com/urfave/cli/v2/altsrc"
	"google.golang.org/protobuf/proto"
)

var (
	backends = map[string]Builder{}
	flags    = []cli.Flag{
		altsrc.NewStringFlag(&cli.StringFlag{
			Name:  "storage.backend",
			Usage: "Storage backend to use (e.g. 'vault')",
			Value: "vault",
		}),
	}
)

type Builder func(ctx *cli.Context) (Store, error)

type ResolveFunc[V proto.Message] func(V) (V, error)

type Store interface {
	// Get(ctx context.Context, key string) (ResolveFunc[proto.Message], error)
	Get(ctx context.Context, key string, values proto.Message) error
	Set(ctx context.Context, key string, value proto.Message) error
	Delete(ctx context.Context, key string) error
}

func BuildStore(ctx *cli.Context) (Store, error) {
	if builder, ok := backends[ctx.String("storage.backend")]; ok {
		return builder(ctx)
	}
	return nil, fmt.Errorf("unknown storage backend: %s", ctx.String("storage.backend"))
}
func RegisterBackend(name string, b Builder, f ...cli.Flag) {
	backends[name] = b
	flags = append(flags, f...)
}

func GetAppFlags() []cli.Flag {
	return flags
}
