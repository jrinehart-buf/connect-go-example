package main

import (
	"connectrpc.com/connect"
	"context"
	"example/internal/auth"
	"log"
	"net/http"

	greetv1 "example/gen/greet/v1"
	"example/gen/greet/v1/greetv1connect"
)

func main() {
	interceptors := connect.WithInterceptors(auth.NewAuthInterceptor())
	client := greetv1connect.NewGreetServiceClient(
		http.DefaultClient,
		"http://localhost:8080",
		interceptors,
	)

	str, err := client.Greet(context.Background())
	if err != nil {
		log.Fatalf("failed create stream: %v", err)
	}

	names := []string{"John", "Paul", "George", "Ringo"}
	for _, name := range names {
		if err := str.Send(&greetv1.GreetRequest{Name: name}); err != nil {
			log.Fatalf("failed to send name %s: %v", name, err)
			return
		}
	}

	res, err := str.CloseAndReceive()
	if err != nil {
		log.Fatalf("failed to close stream: %v", err)
		return
	}

	log.Println(res.Greeting)
}
