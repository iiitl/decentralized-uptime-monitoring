package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/datmedevil17/gopher-uptime/internal/models"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/token"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/google/uuid"
	"github.com/streadway/amqp"
	"gorm.io/gorm"
)

type PayoutWorker struct {
	db             *gorm.DB
	rabbitMQ       *amqp.Channel
	solanaClient   *rpc.Client
	platformWallet solana.PrivateKey
	rewardMint     solana.PublicKey
}

type PayoutRequest struct {
	ValidatorID string  `json:"validator_id"`
	Amount      float64 `json:"amount"`
	PublicKey   string  `json:"public_key"`
}

func NewPayoutWorker(db *gorm.DB, rabbitMQ *amqp.Channel, platformPrivateKey string, rewardMintStr string) (*PayoutWorker, error) {
	solanaClient := rpc.New(rpc.DevNet_RPC)

	privateKey, err := solana.PrivateKeyFromBase58(platformPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid platform private key: %w", err)
	}

	rewardMint, err := solana.PublicKeyFromBase58(rewardMintStr)
	if err != nil {
		return nil, fmt.Errorf("invalid reward mint: %w", err)
	}

	log.Printf("✅ Payout worker initialized with wallet: %s, Reward Mint: %s", privateKey.PublicKey().String(), rewardMint.String())

	return &PayoutWorker{
		db:             db,
		rabbitMQ:       rabbitMQ,
		solanaClient:   solanaClient,
		platformWallet: privateKey,
		rewardMint:     rewardMint,
	}, nil
}

func (w *PayoutWorker) Start() error {
	q, err := w.rabbitMQ.QueueDeclare("payout_queue", true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	err = w.rabbitMQ.Qos(1, 0, false)
	if err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	msgs, err := w.rabbitMQ.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	log.Println("💰 Payout worker started (SPL Token Mode), waiting for messages...")

	forever := make(chan bool)
	go func() {
		for d := range msgs {
			w.processPayoutRequest(d)
		}
	}()

	<-forever
	return nil
}

func (w *PayoutWorker) processPayoutRequest(delivery amqp.Delivery) {
	var req PayoutRequest
	if err := json.Unmarshal(delivery.Body, &req); err != nil {
		log.Printf("❌ Error unmarshaling payout request: %v", err)
		delivery.Nack(false, false)
		return
	}

	log.Printf("💸 Processing SPL Payout for validator %s: %.2f tokens", req.ValidatorID, req.Amount)

	txRecord := &models.PayoutTransaction{
		ID:          uuid.New().String(),
		ValidatorID: req.ValidatorID,
		Amount:      req.Amount,
		Status:      "processing",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := w.db.Create(txRecord).Error; err != nil {
		log.Printf("❌ Failed to create transaction record: %v", err)
		delivery.Nack(false, true)
		return
	}

	signature, err := w.executeSPLTransfer(req.PublicKey, uint64(req.Amount))
	if err != nil {
		log.Printf("❌ SPL transfer failed: %v", err)
		w.db.Model(txRecord).Updates(map[string]interface{}{
			"status":        "failed",
			"error_message": err.Error(),
			"updated_at":    time.Now(),
		})
		delivery.Nack(false, false)
		return
	}

	confirmed, err := w.waitForConfirmation(signature, 30*time.Second)
	if err != nil || !confirmed {
		log.Printf("❌ Transaction confirmation failed: %v", err)
		w.db.Model(txRecord).Updates(map[string]interface{}{
			"status":        "failed",
			"error_message": "Transaction confirmation timeout",
			"tx_signature":  signature,
			"updated_at":    time.Now(),
		})
		delivery.Nack(false, false)
		return
	}

	w.db.Model(txRecord).Updates(map[string]interface{}{
		"status":       "completed",
		"tx_signature": signature,
		"updated_at":   time.Now(),
	})

	log.Printf("✅ SPL Payout completed. TX: %s", signature)
	delivery.Ack(false)
}

func (w *PayoutWorker) executeSPLTransfer(recipientPublicKey string, amount uint64) (string, error) {
	ctx := context.Background()
	recipient, err := solana.PublicKeyFromBase58(recipientPublicKey)
	if err != nil {
		return "", err
	}

	// ATA for source and destination
	sourceATA, _, _ := solana.FindAssociatedTokenAddress(w.platformWallet.PublicKey(), w.rewardMint)
	destATA, _, _ := solana.FindAssociatedTokenAddress(recipient, w.rewardMint)

	recent, err := w.solanaClient.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return "", err
	}

	instruction := token.NewTransferInstruction(
		amount,
		sourceATA,
		destATA,
		w.platformWallet.PublicKey(),
		[]solana.PublicKey{},
	).Build()

	tx, err := solana.NewTransaction([]solana.Instruction{instruction}, recent.Value.Blockhash, solana.TransactionPayer(w.platformWallet.PublicKey()))
	if err != nil {
		return "", err
	}

	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(w.platformWallet.PublicKey()) {
			return &w.platformWallet
		}
		return nil
	})

	return w.solanaClient.SendTransaction(ctx, tx)
}

func (w *PayoutWorker) waitForConfirmation(signature string, timeout time.Duration) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	sig := solana.MustSignatureFromBase58(signature)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done(): return false, fmt.Errorf("timeout")
		case <-ticker.C:
			status, err := w.solanaClient.GetSignatureStatuses(ctx, true, sig)
			if err == nil && len(status.Value) > 0 && status.Value[0] != nil && status.Value[0].ConfirmationStatus == rpc.ConfirmationStatusFinalized {
				return true, nil
			}
		}
	}
}
