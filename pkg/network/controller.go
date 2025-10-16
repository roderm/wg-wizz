package network

import (
	"context"
	"fmt"

	wizzv1 "github.com/roderm/wg-wizz/pkg/generated/wg/wizz/v1"
	"github.com/roderm/wg-wizz/pkg/store"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Controller struct {
	wizzv1.UnimplementedWgWizzServer
	store store.Store
}

func NewService(store store.Store) *Controller {
	return &Controller{
		store: store,
	}
}

func (ctrl *Controller) GetNetworkNames(ctx context.Context, _ *emptypb.Empty) (*wizzv1.StringList, error) {
	var networks *wizzv1.StringList
	err := ctrl.store.Get(ctx, "networks", networks)
	return networks, err
}

func (ctrl *Controller) GetNetwork(ctx context.Context, req *wizzv1.NetworkRequest) (*wizzv1.Network, error) {

	network, err := ctrl.getNetworkCfg(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	network.Peers, err = ctrl.GetPeers(ctx, req.Name)
	return network, err
}

func (ctrl *Controller) SetNetwork(ctx context.Context, req *wizzv1.SetNetworkRequest) (*wizzv1.Network, error) {
	network, err := ctrl.getNetworkCfg(ctx, req.Name)
	if err != nil {
		network = &wizzv1.Network{
			Name:  req.Name,
			Cidr:  req.Cidr,
			Peers: []*wizzv1.Peer{},
		}
	}

	if req.GetCidr() != "" {
		network.Cidr = req.Cidr
	}
	err = ctrl.saveNetwork(ctx, network)
	if err != nil {
		return nil, err
	}
	network.Peers, err = ctrl.GetPeers(ctx, network.Name)
	return network, err
}

func (ctrl *Controller) DeleteNetwork(ctx context.Context, req *wizzv1.NetworkRequest) (*emptypb.Empty, error) {
	// err := ctrl.store.Delete(ctx, "network/config/"+req.Name)
	return &emptypb.Empty{}, nil
}

func (ctrl *Controller) SetPeer(ctx context.Context, req *wizzv1.SetPeerRequest) (*wizzv1.Peer, error) {
	network, err := ctrl.getNetworkCfg(ctx, req.GetNetworkName())
	if err != nil {
		return nil, err
	}
	err = ctrl.addPeerName(ctx, network.Name, req.PeerName)
	if err != nil {
		return nil, err
	}
	peer, err := ctrl.GetPeer(ctx, network.Name, req.PeerName)
	if err != nil {
		peer = &wizzv1.Peer{}
	}
	mergeSetFields(peer, req.Peer)

	ctrl.store.Set(ctx, fmt.Sprintf("network/%s/peers/%s", network.Name, req.PeerName), peer)
	return peer, nil
}

func (ctrl *Controller) GetPeer(ctx context.Context, network, name string) (*wizzv1.Peer, error) {
	peer := new(wizzv1.Peer)
	err := ctrl.store.Get(ctx, fmt.Sprintf("network/%s/peers/%s", network, name), peer)
	return peer, err
}

// mergeSetFields merges only fields that are explicitly set (non-default values) from src to dst
func mergeSetFields(dst, src proto.Message) {
	srcRefl := src.ProtoReflect()
	srcRefl.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		// Only merge if the field is actually set in src
		if srcRefl.Has(fd) {
			dst.ProtoReflect().Set(fd, v)
		}
		return true
	})
}
