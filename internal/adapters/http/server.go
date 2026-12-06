package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/DmitryVesenniy/proglog/internal/domain"
	"github.com/DmitryVesenniy/proglog/internal/domain/entities"
)

type Log interface {
	Append(record entities.Record) (uint64, error)
	Read(offset uint64) (entities.Record, error)
}

func NewHTTPServer(addr string, journal Log) *http.Server {
	httpsrv := &httpServer{log: journal}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /", httpsrv.handleProduce)
	mux.HandleFunc("GET /", httpsrv.handleConsume)

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

type httpServer struct {
	log Log
}

type recordJSON struct {
	Value  []byte `json:"value"`
	Offset uint64 `json:"offset"`
}

type ProduceRequest struct {
	Record recordJSON `json:"record"`
}

type ProduceResponse struct {
	Offset uint64 `json:"offset"`
}

type ConsumeRequest struct {
	Offset uint64 `json:"offset"`
}

type ConsumeResponse struct {
	Record recordJSON `json:"record"`
}

func (s *httpServer) handleProduce(w http.ResponseWriter, r *http.Request) {
	var req ProduceRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	off, err := s.log.Append(entities.Record(req.Record))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res := ProduceResponse{Offset: off}
	err = json.NewEncoder(w).Encode(res)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *httpServer) handleConsume(w http.ResponseWriter, r *http.Request) {
	var req ConsumeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	record, err := s.log.Read(req.Offset)
	if errors.Is(err, domain.ErrOffsetNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res := ConsumeResponse{Record: recordJSON(record)}
	err = json.NewEncoder(w).Encode(res)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
