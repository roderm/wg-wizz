package network

import (
	"context"
	"fmt"

	wizzv1 "github.com/roderm/wg-wizz/pkg/generated/wg/wizz/v1"
	"github.com/samber/lo"
)

func (ctrl *Controller) getNetworkCfg(ctx context.Context, networkName string) (*wizzv1.Network, error) {
	networks := new(wizzv1.StringList)
	err := ctrl.store.Get(ctx, "networks", networks)
	if err != nil {
		return nil, err
	}
	if !lo.Contains(networks.GetNames(), networkName) {
		return nil, fmt.Errorf("network not defined (?)")
	}
	network := new(wizzv1.Network)
	err = ctrl.store.Get(ctx, fmt.Sprintf("network/%s/cfg", networkName), network)
	return network, err
}
func (ctrl *Controller) saveNetwork(ctx context.Context, network *wizzv1.Network) error {
	networks := new(wizzv1.StringList)
	err := ctrl.store.Get(ctx, "networks", networks)
	if err != nil {
		networks = &wizzv1.StringList{
			Names: []string{},
		}
	}
	networks.Names = lo.Uniq(append(networks.Names, network.Name))
	err = ctrl.store.Set(ctx, "networks", networks)
	if err != nil {
		return err
	}
	return ctrl.store.Set(ctx, fmt.Sprintf("network/%s/cfg", network.Name), network)
}

// func (ctrl *Controller) addPeerToNetwork(ctx context.Context, networkName string, peerPath string) error {
// 	network, err := ctrl.getNetworkCfg(ctx, networkName)
// 	if err != nil {
// 		return err
// 	}
// 	network["peers"] = lo.Uniq(append(network["peers"].([]string), peerPath))
// 	return ctrl.saveNetwork(ctx, network)
// }
