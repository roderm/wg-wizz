package network

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	wizzv1 "github.com/roderm/wg-wizz/pkg/generated/wg/wizz/v1"
	"github.com/samber/lo"
)

func (ctrl *Controller) GetPeerNames(ctx context.Context, networkName string) ([]string, error) {
	peers := new(wizzv1.StringList)
	err := ctrl.store.Get(ctx, fmt.Sprintf("network/%s/peer_names", networkName), peers)
	return peers.GetNames(), err
}

func (ctrl *Controller) GetPeers(ctx context.Context, networkName string) ([]*wizzv1.Peer, error) {
	names, err := ctrl.GetPeerNames(ctx, networkName)
	if err != nil {
		slog.Warn("failed to get peer names", "network", networkName, "error", err)
		err = nil
	}
	return lo.Map(names, func(name string, _ int) *wizzv1.Peer {
		peer, e := ctrl.GetPeer(ctx, networkName, name)
		if e != nil {
			err = errors.Join(e, err)
		}
		return peer
	}), err
}

func (ctrl *Controller) addPeerName(ctx context.Context, network, peer string) error {
	peerNames, _ := ctrl.GetPeerNames(ctx, network)
	if lo.Contains(peerNames, peer) {
		return nil
	}

	peers := append(peerNames, peer)
	return ctrl.store.Set(ctx, fmt.Sprintf("network/%s/peer_names", network), &wizzv1.StringList{Names: peers})
}
