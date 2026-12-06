package admin

import (
	"context"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (t *Transport) Reload(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := t.adminSrv.Reload(ctx); err != nil {
		log.Printf("failed to call Reload: %v", err)
		return nil, status.Errorf(codes.Internal, "не удалось перечитать справочники: %v", err)
	}

	return &emptypb.Empty{}, nil
}
