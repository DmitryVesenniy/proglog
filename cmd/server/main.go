package main

import (
	"log"

	"github.com/DmitryVesenniy/proglog/internal/adapters/http"
	"github.com/DmitryVesenniy/proglog/internal/adapters/journal"
	"github.com/DmitryVesenniy/proglog/internal/infrastructure/storage/memorylog"
)

func main() {
	srv := http.NewHTTPServer(":8080", journal.New(memorylog.NewLog()))
	log.Fatal(srv.ListenAndServe())
}
