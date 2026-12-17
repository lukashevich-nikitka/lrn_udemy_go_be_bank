package db

import (
	"context"
	"testing"

	"github.com/lukashevich-nikitka/lrn_udemy_go_be_bank/util"
	"github.com/stretchr/testify/require"
)

func createTestEntry(t *testing.T) Entry {
	acc := createTestAccount(t)

	args := CreateEntryParams{
		AccountID: acc.ID, Amount: util.GenerateRandomBalance(),
	}

	entry, err := testQueries.CreateEntry(context.Background(), args)
	require.NoError(t, err)
	require.NotEmpty(t, args)
	require.Equal(t, entry.AccountID, args.AccountID)
	require.Equal(t, entry.Amount, args.Amount)

	return entry
}

func TestListEntries(t *testing.T) {
	var n int32 = 3
	newEntries := make([]Entry, n)

	for range n {
		entry := createTestEntry(t)
		newEntries = append(newEntries, entry)
	}

	args := ListEntriesParams{Limit: n, Offset: 0}
	entries, err := testQueries.ListEntries(context.Background(), args)

	require.NoError(t, err)
	require.NotEmpty(t, entries)
	require.Equal(t, int(n), len(entries))
}

func TestCreateEntry(t *testing.T) {
	createTestEntry(t)
}

func TestGetEntry(t *testing.T) {
	newEntry := createTestEntry(t)

	entry, err := testQueries.GetEntry(context.Background(), newEntry.ID)

	require.NoError(t, err)
	require.NotEmpty(t, entry)
	require.Equal(t, entry.ID, newEntry.ID)
}

func TestDeleteEntry(t *testing.T) {
	entry := createTestEntry(t)

	testQueries.DeleteEntry(context.Background(), entry.ID)
}
