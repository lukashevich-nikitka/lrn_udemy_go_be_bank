package db

import (
	"context"
	"fmt"
	"testing"

	"github.com/lukashevich-nikitka/lrn_udemy_go_be_bank/util"
	"github.com/stretchr/testify/require"
)

func createTestUser(t *testing.T) User {
	hashedPassword, err := util.HashPassword(util.GenerateRandomString(10))
	require.NoError(t, err)

	args := CreateUserParams{
		Username:       util.GenerateRandomString(5),
		FullName:       fmt.Sprintf("%s %s", util.GenerateRandomString(5), util.GenerateRandomString(5)),
		Email:          fmt.Sprintf("%s%s", util.GenerateRandomString(5), "@email.com"),
		HashedPassword: hashedPassword,
	}

	user, err := testQueries.CreateUser(context.Background(), args)

	require.NoError(t, err)
	require.NotEmpty(t, args)
	require.Equal(t, user.Username, args.Username)
	require.Equal(t, user.FullName, args.FullName)
	require.Equal(t, user.Email, args.Email)
	require.Equal(t, user.HashedPassword, args.HashedPassword)
	return user
}

func TestCreateUser(t *testing.T) {
	createTestUser(t)
}

func TestListUsers(t *testing.T) {
	var n int32 = 3
	users := make([]User, n)

	for range n {
		user := createTestUser(t)
		users = append(users, user)
	}

	args := ListUsersParams{Limit: n, Offset: 0}
	users, err := testQueries.ListUsers(context.Background(), args)

	require.NoError(t, err)
	require.NotEmpty(t, users)
	require.Equal(t, int(n), len(users))
}
func TestGetUser(t *testing.T) {
	newUser := createTestUser(t)

	user, err := testQueries.GetUser(context.Background(), newUser.Username)

	require.NoError(t, err)
	require.NotEmpty(t, user)
	require.Equal(t, newUser.Username, user.Username)
}
