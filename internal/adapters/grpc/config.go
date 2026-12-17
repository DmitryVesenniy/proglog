package grpc

const (
	objectWildcard = "*"
	produceAction  = "produce"
	consumeAction  = "consume"
)

type Authorizer interface {
	Authorize(subject, object, action string) error
}

type Config struct {
	Port       int
	CommitLog  CommitLog
	Authorizer Authorizer
}
