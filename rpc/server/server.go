package main

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
)

type PrimeService struct{}

type Args struct {
	Limit int
}

type Reply struct {
	Primes []int
}

func (p *PrimeService) GetPrimes(args *Args, reply *Reply) error {
	primes := []int{}

	isPrime := func(n int) bool {
		if n <= 1 {
			return false
		}
		if n <= 3 {
			return true
		}
		if n%2 == 0 || n%3 == 0 {
			return false
		}
		for i := 5; i*i <= n; i += 6 {
			if n%i == 0 || n%(i+2) == 0 {
				return false
			}
		}
		return true
	}

	for i := 2; i <= args.Limit; i++ {
		if isPrime(i) {
			primes = append(primes, i)
		}
	}

	reply.Primes = primes
	log.Printf("Request: GetPrimes(%d) -> Found %d primes", args.Limit, len(primes))
	return nil
}

func main() {
	primeService := new(PrimeService)

	err := rpc.Register(primeService)
	if err != nil {
		log.Fatal("Error registering service:", err)
	}

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal("Error starting listener:", err)
	}
	defer listener.Close()

	fmt.Println("===========================================")
	fmt.Println("RPC Prime Number Server")
	fmt.Println("===========================================")
	fmt.Println("Server berjalan pada port 8080")
	fmt.Println("Menunggu koneksi dari client...")
	fmt.Println("===========================================")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}
		fmt.Println("Client terhubung dari:", conn.RemoteAddr())
		go rpc.ServeConn(conn)
	}
}
