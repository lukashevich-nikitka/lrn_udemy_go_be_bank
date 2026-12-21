package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
	"github.com/lukashevich-nikitka/lrn_udemy_go_be_bank/api"
	db "github.com/lukashevich-nikitka/lrn_udemy_go_be_bank/db/sqlc"
	"github.com/lukashevich-nikitka/lrn_udemy_go_be_bank/util"
)

func main() {
	config, err := util.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	conn, err := sql.Open(config.DBDriver, config.DBSource)
	if err != nil {
		log.Fatal("Cannot connect to db:", err)
	}

	store := db.NewStore(conn)
	server := api.NewServer(store)

	err = server.Start(config.ServerAddress)
	if err != nil {
		log.Fatal("Could not start server:", err)
	}
}
