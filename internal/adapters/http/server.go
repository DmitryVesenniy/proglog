package http

import (
	"net/http"
	"time"

	"github.com/DmitryVesenniy/proglog/internal/domain/entities"
)

type Log interface {
	Append(record entities.Record) (uint64, error)
	Read(offset uint64) (entities.Record, error)
}

func NewHTTPServer(addr string, journal Log) *http.Server {
	httpsrv := &Controller{log: journal}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /", httpsrv.handleProduce)
	mux.HandleFunc("GET /", httpsrv.handleConsume)

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
