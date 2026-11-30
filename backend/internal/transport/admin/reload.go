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
		log.Println("Reload справочников:", err)
		return nil, status.Error(codes.Internal, "не удалось перечитать справочники")
	}

	return &emptypb.Empty{}, nil
}
