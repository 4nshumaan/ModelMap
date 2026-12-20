package detection

import (
	"context"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	reflectpb "google.golang.org/grpc/reflection/grpc_reflection_v1alpha"
)

// EnumerateGrpc uses gRPC "server reflection" to list every service the server
// exposes. Reflection is a built-in API that lets a client ask the server to
// describe itself; when it's left on, an attacker learns every service and
// method with no prior knowledge. We only list; we don't call anything.
//
// It takes a bare address ("10.0.0.5:8500", no http://), the same form
// ScanGrpc uses. The *http.Client argument is unused but keeps the signature
// consistent with the other enumerators.
func EnumerateGrpc(_ *http.Client, address string) Finding {
	var f Finding
	f.Service = "gRPC"
	f.Base = address

	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		f.Notes = append(f.Notes, "could not connect: "+err.Error())
		return f
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	stream, err := reflectpb.NewServerReflectionClient(conn).ServerReflectionInfo(ctx)
	if err != nil {
		f.Notes = append(f.Notes, "server reflection is not available")
		return f
	}

	// Ask for the list of all services.
	request := &reflectpb.ServerReflectionRequest{
		MessageRequest: &reflectpb.ServerReflectionRequest_ListServices{ListServices: "*"},
	}
	if err := stream.Send(request); err != nil {
		f.Notes = append(f.Notes, "could not send the reflection request")
		return f
	}

	response, err := stream.Recv()
	if err != nil {
		f.Notes = append(f.Notes, "server reflection is not available (no response)")
		return f
	}

	services := response.GetListServicesResponse().GetService()
	if len(services) == 0 {
		f.Notes = append(f.Notes, "reflection returned no services")
		return f
	}

	f.Compromise = append(f.Compromise, "gRPC server reflection is enabled: every service and method is discoverable without credentials")
	for _, service := range services {
		f.addItem("service "+service.GetName(), address)
	}
	return f
}
