package main

import (
	"context"
	"example/internal/auth"
	"fmt"
	"log"
	"net/http"
	"strings"

	greetv1 "example/gen/greet/v1"
	"example/gen/greet/v1/greetv1connect"

	"connectrpc.com/connect"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

type GreetServer struct{}

func (s *GreetServer) Greet(
	ctx context.Context,
	stream *connect.ClientStream[greetv1.GreetRequest],
) (*greetv1.GreetResponse, error) {
	callInfo, _ := connect.CallInfoForHandlerContext(ctx)
	log.Println("Request headers: ", callInfo.RequestHeader())
	var greeting strings.Builder
	for stream.Receive() {
		g := fmt.Sprintf("Hello, %s!\n", stream.Msg().Name)
		if _, err := greeting.WriteString(g); err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
	}
	if err := stream.Err(); err != nil {
		return nil, connect.NewError(connect.CodeUnknown, err)
	}
	callInfo.ResponseHeader().Set("Greet-Version", "v1")
	res := &greetv1.GreetResponse{
		Greeting: greeting.String(),
	}
	return res, nil
}

func main() {
	interceptors := connect.WithInterceptors(auth.NewAuthInterceptor())
	greeter := &GreetServer{}
	mux := http.NewServeMux()
	path, handler := greetv1connect.NewGreetServiceHandler(greeter, interceptors)
	mux.Handle(path, handler)
	http.ListenAndServe(
		"localhost:8080",
		// Use h2c so we can serve HTTP/2 without TLS.
		h2c.NewHandler(mux, &http2.Server{}),
	)
}
