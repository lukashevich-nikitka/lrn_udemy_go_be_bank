package db

import (
	"context"
	"testing"

	"github.com/lukashevich-nikitka/lrn_udemy_go_be_bank/util"
	"github.com/stretchr/testify/require"
)

func createTestAccount(t *testing.T) Account {
	user := createTestUser(t)

	args := CreateAccountParams{
		Owner: user.Username, Balance: util.GenerateRandomBalance(), Currency: util.GenerateRandomCurrency(),
	}

	acc, err := testQueries.CreateAccount(context.Background(), args)

	require.NoError(t, err)
	require.NotEmpty(t, args)
	require.Equal(t, acc.Owner, args.Owner)
	require.Equal(t, acc.Balance, args.Balance)
	require.Equal(t, acc.Currency, args.Currency)
	return acc
}

func TestListAccounts(t *testing.T) {
	var n int32 = 3
	accounts := make([]Account, n)

	for range n {
		acc := createTestAccount(t)
		accounts = append(accounts, acc)
	}

	args := ListAccountsParams{Limit: n, Offset: 0}
	accs, err := testQueries.ListAccounts(context.Background(), args)

	require.NoError(t, err)
	require.NotEmpty(t, accs)
	require.Equal(t, int(n), len(accs))

	t.Cleanup(func() {
		for i := 0; i < int(n); i++ {
			err := testQueries.DeleteAccount(context.Background(), accounts[i].ID)
			require.NoError(t, err)
		}
	})
}

func TestCreateAccount(t *testing.T) {
	acc := createTestAccount(t)

	t.Cleanup(func() {
		err := testQueries.DeleteAccount(context.Background(), acc.ID)
		require.NoError(t, err)
	})
}

func TestGetAccount(t *testing.T) {
	newAcc := createTestAccount(t)

	acc, err := testQueries.GetAccount(context.Background(), newAcc.ID)

	require.NoError(t, err)
	require.NotEmpty(t, acc)
	require.Equal(t, acc.ID, newAcc.ID)
}

func TestDeleteAccount(t *testing.T) {
	acc := createTestAccount(t)

	testQueries.DeleteAccount(context.Background(), acc.ID)
}

func TestUpdateAccount(t *testing.T) {
	acc := createTestAccount(t)

	var balance int64 = 1550
	args := UpdateAccountParams{acc.ID, balance}

	updAcc, err := testQueries.UpdateAccount(context.Background(), args)
	require.NoError(t, err)
	require.NotEmpty(t, updAcc)
	require.Equal(t, acc.ID, updAcc.ID)
	require.NotEqual(t, acc.Balance, updAcc.Balance)
	require.Equal(t, updAcc.Balance, balance)
	require.Equal(t, acc.Owner, updAcc.Owner)

	t.Cleanup(func() {
		err := testQueries.DeleteAccount(context.Background(), acc.ID)
		require.NoError(t, err)
	})
}
