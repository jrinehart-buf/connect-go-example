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
	res, err := client.Greet(
		context.Background(),
		&greetv1.GreetRequest{Name: "Jane"},
	)
	if err != nil {
		log.Println(err)
		return
	}
	log.Println(res.Greeting)
}
