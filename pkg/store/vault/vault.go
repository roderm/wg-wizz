package vault

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/hashicorp/vault-client-go"
	"github.com/hashicorp/vault-client-go/schema"
	"github.com/roderm/wg-wizz/pkg/store"
	"github.com/urfave/cli/v2"
	"github.com/urfave/cli/v2/altsrc"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func init() {
	store.RegisterBackend("vault", func(ctx *cli.Context) (store.Store, error) {
		options := []Option{}
		client, err := vault.New(
			vault.WithAddress(ctx.String("storage.vault.address")),
			vault.WithRequestTimeout(30*time.Second),
		)
		if err != nil {
			return nil, err
		}
		options = append(options, WithClient(client))
		if ctx.String("storage.vault.auth.token") != "" {
			options = append(options, WithToken(ctx.String("storage.vault.auth.token")))
		}
		if ctx.String("storage.vault.mountPath") != "" {
			options = append(options, WithMountPath(ctx.String("storage.vault.mountPath")))
		}
		if ctx.String("storage.vault.path") != "" {
			options = append(options, WithPath(ctx.String("storage.vault.path")))
		}
		return newStore(options...), nil
	},
		altsrc.NewStringFlag(&cli.StringFlag{
			Name:  "storage.vault.address",
			Usage: "Vault server address",
		}),
		altsrc.NewStringFlag(&cli.StringFlag{
			Name:  "storage.vault.mountPath",
			Usage: "Vault server mount path for KV secrets engine",
			Value: "secret",
		}),
		altsrc.NewStringFlag(&cli.StringFlag{
			Name:  "storage.vault.path",
			Value: "wg-wizz/",
		}),
		altsrc.NewStringFlag(&cli.StringFlag{
			Name: "storage.vault.auth.token",
		}),
	)
}

type hc_store struct {
	client  *vault.Client
	options []vault.RequestOption
	prefix  string
}

type Option func(*hc_store)

func WithClient(client *vault.Client) Option {
	return func(s *hc_store) {
		s.client = client
	}
}
func WithPath(path string) Option {
	return func(h *hc_store) {
		h.prefix = path
	}
}
func WithMountPath(mountPath string) Option {
	return WithOption(vault.WithMountPath(mountPath))
}

func WithOption(option vault.RequestOption) Option {
	return func(s *hc_store) {
		s.options = append(s.options, option)
	}
}

func WithToken(token string) Option {
	return func(s *hc_store) {
		s.client.SetToken(token)
		s.options = append(s.options, vault.WithToken(token))
	}
}

// NewStore creates a new Vault-backed store
func newStore(options ...Option) store.Store {
	store := &hc_store{
		client: new(vault.Client),
	}

	for _, opt := range options {
		opt(store)
	}

	return store
}

func (s *hc_store) key(key string) string {
	return s.prefix + key
}
func (s *hc_store) Get(ctx context.Context, key string, value proto.Message) error {
	res, err := s.client.Secrets.KvV2Read(ctx, s.key(key), s.options...)
	if err != nil {
		slog.Warn("vault get error", "key", key, "error", err)
		return err
	}

	// Convert map back to JSON then unmarshal into proto
	jsonBytes, err := json.Marshal(res.Data.Data)
	if err != nil {
		return err
	}

	return protojson.Unmarshal(jsonBytes, value)
}

func (s *hc_store) Set(ctx context.Context, key string, value proto.Message) error {
	// Convert proto to JSON first, then to map for Vault
	jsonBytes, err := protojson.Marshal(value)
	if err != nil {
		return errors.Join(fmt.Errorf("vault: marshal value failed"), err)
	}

	var data map[string]any
	if err := json.Unmarshal(jsonBytes, &data); err != nil {
		return errors.Join(fmt.Errorf("vault: unmarshal to map failed"), err)
	}

	_, err = s.client.Secrets.KvV2Write(ctx, s.key(key), schema.KvV2WriteRequest{
		Data: data,
	}, s.options...)
	if err != nil {
		return errors.Join(fmt.Errorf("vault: write value failed"), err)
	}
	slog.Info("vault: wrote value", "key", key)
	return nil
}

func (s *hc_store) Delete(ctx context.Context, key string) error {
	_, err := s.client.Secrets.KvV2Delete(ctx, s.key(key), s.options...)
	return err
}
