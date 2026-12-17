package db

import (
	"context"
	"testing"

	"github.com/lukashevich-nikitka/lrn_udemy_go_be_bank/util"
	"github.com/stretchr/testify/require"
)

func createTestTransfer(t *testing.T) Transfer {
	var accounts []Account
	for range 2 {
		acc := createTestAccount(t)
		accounts = append(accounts, acc)
	}

	args := CreateTransferParams{
		FromAccountID: accounts[0].ID, ToAccountID: accounts[1].ID, Amount: util.GenerateRandomBalance(),
	}

	transfer, err := testQueries.CreateTransfer(context.Background(), args)
	require.NoError(t, err)
	require.NotEmpty(t, args)
	require.Equal(t, transfer.FromAccountID, args.FromAccountID)
	require.Equal(t, transfer.ToAccountID, args.ToAccountID)
	require.Equal(t, transfer.Amount, args.Amount)

	return transfer
}

func TestListTransfers(t *testing.T) {
	var n int32 = 1
	var newTransfers []Transfer

	for range n {
		transfer := createTestTransfer(t)
		newTransfers = append(newTransfers, transfer)
	}

	args := ListTransfersParams{
		Limit:         n,
		Offset:        0,
		FromAccountID: newTransfers[0].FromAccountID,
		ToAccountID:   newTransfers[0].FromAccountID,
	}
	transfers, err := testQueries.ListTransfers(context.Background(), args)

	require.NoError(t, err)
	require.NotEmpty(t, transfers)
	require.Equal(t, int(n), len(transfers))
}

func TestCreateTransfer(t *testing.T) {
	createTestTransfer(t)
}

func TestGetTransfer(t *testing.T) {
	newTransfer := createTestTransfer(t)

	transfer, err := testQueries.GetTransfer(context.Background(), newTransfer.ID)

	require.NoError(t, err)
	require.NotEmpty(t, transfer)
	require.Equal(t, transfer.ID, newTransfer.ID)
}

func TestDeleteTransfer(t *testing.T) {
	transfer := createTestTransfer(t)

	testQueries.DeleteTransfer(context.Background(), transfer.ID)
}
