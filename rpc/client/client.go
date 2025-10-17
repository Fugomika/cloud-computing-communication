package main

import (
	"fmt"
	"log"
	"net/rpc"
	"os"
	"strconv"
)

type Args struct {
	Limit int
}

type Reply struct {
	Primes []int
}

func main() {
	serverAddr := os.Getenv("SERVER_ADDR")
	if serverAddr == "" {
		serverAddr = "localhost:8080"
	}

	// Connect to RPC server
	fmt.Println("===========================================")
	fmt.Println("RPC Prime Number Client")
	fmt.Println("===========================================")
	fmt.Printf("Mencoba connect ke server: %s\n", serverAddr)

	client, err := rpc.Dial("tcp", serverAddr)
	if err != nil {
		log.Fatal("Error connecting to server:", err)
	}
	defer client.Close()

	fmt.Println("Berhasil terhubung ke RPC Server!")
	fmt.Println("===========================================")
	fmt.Println()

	limit := 11
	if len(os.Args) > 1 {
		if val, err := strconv.Atoi(os.Args[1]); err == nil {
			limit = val
		}
	}

	args := Args{Limit: limit}
	var reply Reply

	fmt.Printf("Memanggil RPC: rpc_prima(%d)\n", limit)
	fmt.Println("-------------------------------------------")
	err = client.Call("PrimeService.GetPrimes", args, &reply)
	if err != nil {
		log.Fatal("Error calling RPC:", err)
	}

	fmt.Printf("Bilangan prima sampai %d:\n", limit)
	fmt.Print("Hasil: ")
	for i, prime := range reply.Primes {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(prime)
	}
	fmt.Println()
	fmt.Printf("Total: %d bilangan prima\n", len(reply.Primes))
	fmt.Println()

	testCases := []int{20, 50, 100}
	fmt.Println("===========================================")
	fmt.Println("Testing dengan nilai lain:")
	fmt.Println("===========================================")

	for _, testLimit := range testCases {
		args := Args{Limit: testLimit}
		var reply Reply

		err = client.Call("PrimeService.GetPrimes", args, &reply)
		if err != nil {
			log.Printf("Error calling RPC with limit %d: %v\n", testLimit, err)
			continue
		}

		fmt.Printf("\nrpc_prima(%d):\n", testLimit)
		fmt.Printf("  Hasil: %v\n", reply.Primes)
		fmt.Printf("  Total: %d bilangan\n", len(reply.Primes))
	}

	fmt.Println("\n===========================================")
	fmt.Println("Testing selesai!")
	fmt.Println("===========================================")
}
