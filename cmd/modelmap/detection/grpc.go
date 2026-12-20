package detection

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// One entry per gRPC service: its name and one method it is known to have.
type GrpcService struct {
	Name   string
	Method string
}

var grpcServices = []GrpcService{
	{Name: "TensorFlow Serving", Method: "/tensorflow.serving.ModelService/GetModelStatus"},
	{Name: "Triton", Method: "/inference.GRPCInferenceService/ServerLive"},
	{Name: "Qdrant", Method: "/qdrant.Qdrant/HealthCheck"},
	{Name: "Milvus", Method: "/milvus.proto.milvus.MilvusService/GetComponentStates"},
}

// ScanGrpc checks one address (like "10.0.0.5:8500", no "http://") for gRPC services.
func ScanGrpc(address string) []string {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil
	}
	defer conn.Close()
	found := []string{}
	for _, service := range grpcServices {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := conn.Invoke(ctx, service.Method, &emptypb.Empty{}, &emptypb.Empty{})
		cancel()

		code := status.Code(err) // code is OK when err is nil
		if code == codes.OK || code == codes.InvalidArgument {
			found = append(found, service.Name)
			fmt.Println("gRPC service found:", service.Name)
		}
	}
	return found
}
