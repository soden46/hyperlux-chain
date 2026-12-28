//go:build p2p

package network

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	libp2p "github.com/libp2p/go-libp2p"
	pubsub "github.com/libp2p/go-libp2p-pubsub"
	host "github.com/libp2p/go-libp2p/core/host"
	peer "github.com/libp2p/go-libp2p/core/peer"
	ma "github.com/multiformats/go-multiaddr"

	"github.com/soden46/hyperlux-chain/ledger"
)

var (
	Host        host.Host
	PubSub      *pubsub.PubSub
	TopicBlocks *pubsub.Topic
	TopicMini   *pubsub.Topic
	TopicProposal *pubsub.Topic
	TopicVote   *pubsub.Topic
	TopicTx     *pubsub.Topic

	subBlocks *pubsub.Subscription
	subMini   *pubsub.Subscription
	subProposal *pubsub.Subscription
	subVote   *pubsub.Subscription
	subTx     *pubsub.Subscription
)

const (
	topicBlocks   = "hyperlux/blocks/v1"
	topicMini     = "hyperlux/miniblocks/v1"
	topicProposal = "hyperlux/proposal/v1"
	topicVote     = "hyperlux/vote/v1"
	topicTx       = "hyperlux/tx/v1"
)

func StartP2P(bootstrap []string) error {
	opts := []libp2p.Option{}
	if listen := strings.TrimSpace(os.Getenv("HYPERLUX_P2P_LISTEN")); listen != "" {
		opts = append(opts, libp2p.ListenAddrStrings(listen))
	}
	h, err := libp2p.New(opts...)
	if err != nil {
		return err
	}
	Host = h

	for _, a := range h.Addrs() {
		addr := fmt.Sprintf("%s/p2p/%s", a.String(), h.ID().String())
		RegisterPeerRemote(GetNodeID(), GetRole(), addr, GetRole() == RoleBoot)
		fmt.Println("📡 Listening on", addr)
	}

	for _, bs := range bootstrap {
		_ = connectMultiaddr(h, bs)
	}

	ps, err := pubsub.NewGossipSub(context.Background(), h, pubsub.WithMaxMessageSize(4*1024*1024))
	if err != nil {
		return err
	}
	PubSub = ps

	if TopicBlocks, err = ps.Join(topicBlocks); err != nil {
		return err
	}
	if TopicMini, err = ps.Join(topicMini); err != nil {
		return err
	}
	if TopicProposal, err = ps.Join(topicProposal); err != nil {
		return err
	}
	if TopicVote, err = ps.Join(topicVote); err != nil {
		return err
	}
	if TopicTx, err = ps.Join(topicTx); err != nil {
		return err
	}

	if subBlocks, err = TopicBlocks.Subscribe(); err != nil {
		return err
	}
	if subMini, err = TopicMini.Subscribe(); err != nil {
		return err
	}
	if subProposal, err = TopicProposal.Subscribe(); err != nil {
		return err
	}
	if subVote, err = TopicVote.Subscribe(); err != nil {
		return err
	}
	if subTx, err = TopicTx.Subscribe(); err != nil {
		return err
	}

	return nil
}

func connectMultiaddr(h host.Host, addr string) error {
	maddr, err := ma.NewMultiaddr(addr)
	if err != nil {
		return err
	}
	info, err := peer.AddrInfoFromP2pAddr(maddr)
	if err != nil {
		return err
	}
	if err := h.Connect(context.Background(), *info); err != nil {
		return err
	}
	fmt.Println("🤝 Connected to", addr)
	return nil
}

func BroadcastBlock(block ledger.Block) error {
	if Host == nil || PubSub == nil || TopicBlocks == nil {
		return errors.New("p2p not ready")
	}
	data, _ := json.Marshal(block)
	if err := TopicBlocks.Publish(context.Background(), data); err != nil {
		return err
	}
	fmt.Printf("🌐 Broadcasted block %d (hash=%.12s...)\n", block.Index, block.Hash)
	return nil
}

func PublishMiniBlockP2P(mb MiniBlock) error {
	if Host == nil || PubSub == nil || TopicMini == nil {
		return errors.New("p2p not ready")
	}
	return TopicMini.Publish(context.Background(), encodeMiniBlock(mb))
}

func BroadcastProposal(block ledger.Block) error {
	if Host == nil || PubSub == nil || TopicProposal == nil {
		return errors.New("p2p not ready")
	}
	data, err := jsonMsg("proposal", block)
	if err != nil {
		return err
	}
	if err := TopicProposal.Publish(context.Background(), data); err != nil {
		return err
	}
	fmt.Printf("🌐 Broadcasted proposal %d (hash=%.12s...)\n", block.Index, block.Hash)
	return nil
}

func BroadcastVote(v ledger.Vote) error {
	if Host == nil || PubSub == nil || TopicVote == nil {
		return errors.New("p2p not ready")
	}
	data, err := jsonMsg("vote", v)
	if err != nil {
		return err
	}
	if err := TopicVote.Publish(context.Background(), data); err != nil {
		return err
	}
	fmt.Printf("🌐 Broadcasted vote height %d\n", v.Height)
	return nil
}

func BroadcastTx(tx ledger.Transaction) error {
	if Host == nil || PubSub == nil || TopicTx == nil {
		return errors.New("p2p not ready")
	}
	data, err := jsonMsg("tx", tx)
	if err != nil {
		return err
	}
	if err := TopicTx.Publish(context.Background(), data); err != nil {
		return err
	}
	fmt.Printf("🌐 Broadcasted tx from %s\n", tx.From)
	return nil
}

type subAdapter struct {
	sub *pubsub.Subscription
}

func (a *subAdapter) Next(ctx context.Context) (interface{}, error) {
	if a == nil || a.sub == nil {
		return nil, nil
	}
	m, err := a.sub.Next(ctx)
	if err != nil {
		return nil, err
	}
	return receivedMsg{Data: m.Data, From: m.GetFrom().String()}, nil
}

func getSubs() (*subAdapter, *subAdapter, *subAdapter, *subAdapter, *subAdapter) {
	return &subAdapter{sub: subBlocks}, &subAdapter{sub: subMini},
		&subAdapter{sub: subProposal}, &subAdapter{sub: subVote}, &subAdapter{sub: subTx}
}

// GetGossipNodeID returns the libp2p peer ID used for self-message filtering.
func GetGossipNodeID() string {
	if Host == nil {
		return ""
	}
	return Host.ID().String()
}
