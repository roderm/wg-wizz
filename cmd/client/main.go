package main

import (
	"fmt"
	"os"

	clihelper "github.com/roderm/wg-wizz/pkg/cli"
	wizzv1 "github.com/roderm/wg-wizz/pkg/generated/wg/wizz/v1"
	"github.com/urfave/cli/v2"
	"github.com/urfave/cli/v2/altsrc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

func main() {

	app := cli.NewApp()
	app.Name = "wg-wizz"
	app.Usage = "WireGuard VPN management tool"
	app.Version = "0.0.1"

	app.Flags = append(app.Flags, []cli.Flag{
		&cli.PathFlag{
			Name:  "config",
			Usage: "Path to configuration file",
			Value: "~/config.yaml",
		},
		altsrc.NewStringFlag(&cli.StringFlag{
			Name:  "address",
			Value: "localhost:6390",
		}),
	}...)

	app.Commands = []*cli.Command{
		{
			Name:  "network",
			Usage: "Manage WireGuard networks",
			Subcommands: []*cli.Command{
				{
					Name:  "list",
					Usage: "List all configured networks",
					Action: func(ctx *cli.Context) error {
						client, err := getClient(ctx)
						if err != nil {
							return err
						}
						resp, err := client.GetNetworkNames(ctx.Context, &emptypb.Empty{})
						if err != nil {
							return err
						}
						for _, n := range resp.GetNames() {
							fmt.Println(n)
						}
						return nil
					},
				},
				{
					Name:  "show",
					Usage: "Show details of a specific network",
					// Action: networkShow,
				},
				{
					Name:  "add",
					Usage: "Add a new network",
					Action: func(ctx *cli.Context) error {
						client, err := getClient(ctx)
						if err != nil {
							return err
						}
						_, err = client.SetNetwork(ctx.Context, &wizzv1.SetNetworkRequest{
							Name: ctx.Args().First(),
						})
						return err
					},
				},
				{
					Name:  "remove",
					Usage: "Remove an existing network",
					// Action: networkRemove,
				},
			},
		},
		{
			Name:  "peer",
			Usage: "Run gRPC server",
			Subcommands: []*cli.Command{
				{
					Name:  "add",
					Usage: "Add a new peer",
					Args:  true,
					Flags: []cli.Flag{
						&cli.StringFlag{
							Name:  "network",
							Value: "default",
						},
					},
					ArgsUsage: "<name> <key=value> [key=value...]",
					Action: func(ctx *cli.Context) error {
						client, err := getClient(ctx)
						if err != nil {
							return err
						}

						// Use helper function for key=value mapping
						peer := new(wizzv1.Peer)
						if ctx.Args().Len() == 0 {
							return fmt.Errorf("no peer name provided")
						}
						name := ctx.Args().Get(0)
						err = clihelper.MapKeyValueArgsToProto(peer, ctx.Args().Slice()[1:])
						if err != nil {
							return fmt.Errorf("failed to map arguments to peer: %w", err)
						}

						_, err = client.SetPeer(ctx.Context, &wizzv1.SetPeerRequest{
							NetworkName: ctx.String("network"),
							PeerName:    name,
							Peer:        peer,
						})
						return err
					},
				},
				{
					Name:  "remove",
					Usage: "Remove an existing peer",
					// Action: peerRemove,
				},
			},
		},
		{
			Name: "config",
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:  "network",
					Value: "default",
				},
			},
			Action: func(c *cli.Context) error {
				client, err := getClient(c)
				if err != nil {
					return err
				}
				n, err := client.GetNetwork(c.Context, &wizzv1.NetworkRequest{
					Name: c.String("network"),
				})
				if err != nil {
					return err
				}
				fmt.Printf("Network: %s, CIDR: %s\n", n.GetName(), n.GetCidr())
				for _, p := range n.GetPeers() {
					fmt.Printf("Peer: %v \n\t => %s\n", p.AllowedIps, p.PublicKey)
					// fmt.Println(p)
				}
				return nil
			},
		},
	}

	app.Before = func(ctx *cli.Context) error {
		err := altsrc.InitInputSourceWithContext(app.Flags, altsrc.NewYamlSourceFromFlagFunc("config"))(ctx)
		if err != nil {
			return err
		}
		return nil
	}

	err := app.Run(os.Args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func getClient(c *cli.Context) (wizzv1.WgWizzClient, error) {
	client, err := grpc.NewClient(c.String("address"),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}
	return wizzv1.NewWgWizzClient(client), err
}
