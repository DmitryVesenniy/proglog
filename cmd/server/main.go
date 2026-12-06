package main

import (
	"log"

	"github.com/DmitryVesenniy/proglog/internal/adapters/http"
	"github.com/DmitryVesenniy/proglog/internal/adapters/journal"
	"github.com/DmitryVesenniy/proglog/internal/infrastructure/storage/filelog"
)

func main() {
	_log, err := filelog.NewLog("", filelog.Config{})
	if err != nil {
		log.Fatal(err)
	}
	srv := http.NewHTTPServer(":8080", journal.New(_log))
	log.Fatal(srv.ListenAndServe())
}
