package db

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTransferTx(t *testing.T) {
	store := NewStore(testDB)

	accountFrom := createTestAccount(t)
	accountTo := createTestAccount(t)
	fmt.Println("before:", accountFrom.Balance, accountTo.Balance)

	amount := int64(10)
	n := 5

	errs := make(chan error)
	results := make(chan TransferTxResult)

	for range n {
		go func() {
			txres, err := store.TransferTx(context.Background(), TransferTxParams{
				FromAccountID: accountFrom.ID,
				ToAccountID:   accountTo.ID,
				Amount:        amount,
			})

			errs <- err
			results <- txres
		}()
	}

	// check the results
	existed := make(map[int]bool)

	for range n {
		err := <-errs
		require.NoError(t, err)

		res := <-results
		require.NotEmpty(t, res)

		transfer := res.Transfer
		require.NotEmpty(t, transfer)
		require.Equal(t, accountFrom.ID, transfer.FromAccountID)
		require.Equal(t, accountTo.ID, transfer.ToAccountID)
		require.Equal(t, amount, transfer.Amount)

		_, err = store.GetTransfer(context.Background(), transfer.ID)
		require.NoError(t, err)

		// сheck entries
		fromEntry := res.FromEntry
		require.NotEmpty(t, fromEntry)
		require.Equal(t, accountFrom.ID, fromEntry.AccountID)
		require.Equal(t, -amount, fromEntry.Amount)

		_, err = store.GetEntry(context.Background(), fromEntry.ID)
		require.NoError(t, err)

		toEntry := res.ToEntry
		require.NotEmpty(t, toEntry)
		require.Equal(t, accountTo.ID, toEntry.AccountID)
		require.Equal(t, amount, toEntry.Amount)

		_, err = store.GetEntry(context.Background(), toEntry.ID)
		require.NoError(t, err)

		// сheck accounts
		fromAccount := res.FromAccount
		require.NotEmpty(t, fromAccount)

		toAccount := res.ToAccount
		require.NotEmpty(t, toAccount)

		// check acc balance
		diff1 := accountFrom.Balance - fromAccount.Balance
		diff2 := toAccount.Balance - accountTo.Balance
		require.Equal(t, diff1, diff2)
		require.True(t, diff1 > 0)
		require.True(t, diff1%amount == 0)

		k := int(diff1 / amount)
		require.True(t, k >= 1 && k <= n)
		require.NotContains(t, existed, k)
		existed[k] = true
	}

	updAcc1, err := testQueries.GetAccount(context.Background(), accountFrom.ID)
	require.NoError(t, err)

	updAcc2, err := testQueries.GetAccount(context.Background(), accountTo.ID)
	require.NoError(t, err)

	fmt.Println("after:", updAcc1.Balance, updAcc2.Balance)
	require.Equal(t, accountFrom.Balance-int64(n)*amount, updAcc1.Balance)
	require.Equal(t, accountTo.Balance+int64(n)*amount, updAcc2.Balance)
}
