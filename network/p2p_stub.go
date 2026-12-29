//go:build !p2p

package network

import (
	"context"
	"errors"

	"github.com/soden46/hyperlux-chain/ledger"
)

// Stub: no-op P2P so local tests can run without libp2p.

func StartP2P(_ []string) error { return nil }

func BroadcastBlock(_ ledger.Block) error { return nil }

func PublishMiniBlockP2P(_ MiniBlock) error { return nil }

func BroadcastProposal(_ ledger.Proposal) error { return nil }

func BroadcastVote(_ ledger.Vote) error { return nil }

func BroadcastTx(_ ledger.Transaction) error { return nil }

func getSubs() (*subAdapter, *subAdapter, *subAdapter, *subAdapter, *subAdapter) {
	return nil, nil, nil, nil, nil
}

type subAdapter struct{}

func (a *subAdapter) Next(context.Context) (interface{}, error) { return nil, nil }

// GetGossipNodeID returns the in-memory node ID used for self-message filtering.
func GetGossipNodeID() string {
	return GetNodeID()
}

var ErrP2PDisabled = errors.New("p2p disabled")
