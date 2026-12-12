package admin

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (t *Transport) Reload(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := t.adminSrv.Reload(ctx); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
