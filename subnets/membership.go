// Copyright (C) 2019, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package subnets

import "github.com/ava-labs/avalanchego/ids"

// MembershipChecker reports whether a peer's staking certificate chain made it a
// member of a subnet when it connected. It is implemented by the network layer,
// which verifies the chain during the TLS handshake. [Subnet.IsAllowed] knows
// only the subnet's config, so its callers must also admit certified peers.
type MembershipChecker interface {
	IsCertified(subnetID ids.ID, nodeID ids.NodeID) bool
}

// NoOpMembershipChecker certifies no peer.
var NoOpMembershipChecker MembershipChecker = noOpMembershipChecker{}

type noOpMembershipChecker struct{}

func (noOpMembershipChecker) IsCertified(ids.ID, ids.NodeID) bool {
	return false
}
