package pool


import (
	"time"
	"log/slog"
)

type Server struct{
	isHealthy bool
	Host string
	Port int
	TLS bool
	Timeout time.Duration
	Logger *slog.Logger
}

type Options func(*Server)



func NewServer(ops ...options) *Server {

	server:= &Server{
		Host:"localhost",
		Port :80 ,
		TLS: true,
		
	}

	for -,opt :=range ops{
		opt(s)
	}


	return server
}



