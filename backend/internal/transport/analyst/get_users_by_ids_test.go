package analyst

import (
	"context"
	"testing"

	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

func TestTransport_GetUsersByIDs(t *testing.T) {
	tests := []struct {
		name    string
		req     *pb.GetUsersByIDsRequest
		want    string
		wantErr bool
	}{
		{
			name: "success",
			req:  &pb.GetUsersByIDsRequest{Id: "42"},
			want: "Пользователь: 42",
		},
		{
			name: "empty id",
			req:  &pb.GetUsersByIDsRequest{},
			want: "Пользователь: ",
		},
		{
			name: "nil request",
			req:  nil,
			want: "Пользователь: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewTransport(nil)

			got, err := tr.GetUsersByIDs(context.Background(), tt.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetUsersByIDs() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got.GetMessage() != tt.want {
				t.Errorf("GetUsersByIDs() message = %q, want %q", got.GetMessage(), tt.want)
			}
		})
	}
}
