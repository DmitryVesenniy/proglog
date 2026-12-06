package http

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
