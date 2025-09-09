package api

import "github.com/gin-gonic/gin"

type Server struct {
	router *gin.Engine
}

func NewServer() *Server {
	server := &Server{}
	server.router = gin.Default()

	return server
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}
