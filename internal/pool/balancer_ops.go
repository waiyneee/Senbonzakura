package pool

import "time"



func withPort(port int) Options{

	return func(s *Server){
		s.Port= port
	}
	
}

func withTLS() Options{
	return func(s *Server){
		s.TLS= true
	}
}


func withTimeout(timeout time.Duration) Options{

	return func(s *Server){
		s.Timeout=timeout
	}

	
}
