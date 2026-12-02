// Copyright 2018-2026 Johannes Weigend
// Licensed under the Apache License, Version 2.0

package stub

import (
	"context"

	"github.com/jweigend/concepts-of-programming-languages/dp/idserv/core"
	"github.com/jweigend/concepts-of-programming-languages/dp/idserv/remote/idserv"
)

// Server is used to implement idserv.IDServiceServer.
type Server struct{}

// NewUUID implements the idserv.IDServiceServer interface.
func (s *Server) NewUUID(c context.Context, r *idserv.IdRequest) (*idserv.IdReply, error) {
	service := core.IDServiceImpl{}
	return &idserv.IdReply{Uuid: service.NewUUID(r.GetClientId())}, nil
}
