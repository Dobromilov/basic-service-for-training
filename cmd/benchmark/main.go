package main

import (
	"basic-service-for-training/proto/likes/v1"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"google.golang.org/grpc"
)

const (
	grpcAddr = "localhost:8254"
	httpAddr = "http://localhost:8255"
	numReqs  = 1000
)

type likePayload struct {
	User   string `json:"user"`
	Target string `json:"target"`
}

func main() {
	fmt.Printf("=== Benchmark: REST HTTP vs gRPC (%d requests each) ===\n\n", numReqs)

	fmt.Println("--- REST HTTP (POST /api/likes) ---")
	restTimes := benchmarkREST(numReqs)
	restTotal := time.Duration(0)
	for _, d := range restTimes {
		restTotal += d
	}
	restAvg := restTotal / time.Duration(len(restTimes))
	restMin := restTimes[0]
	restMax := restTimes[0]
	for _, d := range restTimes {
		if d < restMin {
			restMin = d
		}
		if d > restMax {
			restMax = d
		}
	}
	fmt.Printf("  Total:   %v\n", restTotal)
	fmt.Printf("  Avg:     %v\n", restAvg)
	fmt.Printf("  Min:     %v\n", restMin)
	fmt.Printf("  Max:     %v\n", restMax)
	fmt.Printf("  RPS:     %.0f\n", float64(numReqs)/restTotal.Seconds())
	fmt.Println()

	fmt.Println("--- gRPC (CreateLike unary RPC) ---")
	grpcTimes := benchmarkGRPC(numReqs)
	grpcTotal := time.Duration(0)
	for _, d := range grpcTimes {
		grpcTotal += d
	}
	grpcAvg := grpcTotal / time.Duration(len(grpcTimes))
	grpcMin := grpcTimes[0]
	grpcMax := grpcTimes[0]
	for _, d := range grpcTimes {
		if d < grpcMin {
			grpcMin = d
		}
		if d > grpcMax {
			grpcMax = d
		}
	}
	fmt.Printf("  Total:   %v\n", grpcTotal)
	fmt.Printf("  Avg:     %v\n", grpcAvg)
	fmt.Printf("  Min:     %v\n", grpcMin)
	fmt.Printf("  Max:     %v\n", grpcMax)
	fmt.Printf("  RPS:     %.0f\n", float64(numReqs)/grpcTotal.Seconds())
	fmt.Println()

	fmt.Println("--- gRPC Streaming (Subscribe, 5 seconds) ---")
	benchmarkStreaming(5 * time.Second)
	fmt.Println()

	fmt.Println("=== Summary ===")
	speedup := float64(restTotal) / float64(grpcTotal)
	fmt.Printf("REST total:  %v\n", restTotal)
	fmt.Printf("gRPC total:  %v\n", grpcTotal)
	fmt.Printf("gRPC is %.2fx faster than REST\n", speedup)
}

func benchmarkREST(n int) []time.Duration {
	durations := make([]time.Duration, 0, n)
	client := &http.Client{Timeout: 5 * time.Second}

	for i := 0; i < n; i++ {
		payload := likePayload{
			User:   fmt.Sprintf("user_%d", i),
			Target: fmt.Sprintf("post_%d", i),
		}
		body, _ := json.Marshal(payload)

		start := time.Now()
		resp, err := client.Post(httpAddr+"/api/likes", "application/json", bytes.NewReader(body))
		elapsed := time.Since(start)
		durations = append(durations, elapsed)

		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}
	return durations
}

func benchmarkGRPC(n int) []time.Duration {
	durations := make([]time.Duration, 0, n)

	conn, err := grpc.NewClient(grpcAddr, grpc.WithInsecure())
	if err != nil {
		panic(fmt.Sprintf("failed to connect: %v", err))
	}
	defer conn.Close()

	client := likev1.NewLikesServiceClient(conn)
	ctx := context.Background()

	for i := 0; i < n; i++ {
		req := &likev1.CreateLikeRequest{
			User:   fmt.Sprintf("user_%d", i),
			Target: fmt.Sprintf("post_%d", i),
		}

		start := time.Now()
		_, err := client.CreateLike(ctx, req)
		elapsed := time.Since(start)
		durations = append(durations, elapsed)

		if err != nil {
			fmt.Printf("  gRPC error: %v\n", err)
		}
	}
	return durations
}

func benchmarkStreaming(duration time.Duration) {
	conn, err := grpc.NewClient(grpcAddr, grpc.WithInsecure())
	if err != nil {
		panic(fmt.Sprintf("failed to connect: %v", err))
	}
	defer conn.Close()

	client := likev1.NewLikesServiceClient(conn)
	ctx := context.Background()

	req := &likev1.SubscribeRequest{
		IntervalMs: 100,
	}

	start := time.Now()
	stream, err := client.Subscribe(ctx, req)
	if err != nil {
		fmt.Printf("  Subscribe error: %v\n", err)
		return
	}

	count := 0
	go func() {
		for {
			_, err := stream.Recv()
			if err != nil {
				return
			}
			count++
		}
	}()

	time.Sleep(duration)
	elapsed := time.Since(start)

	fmt.Printf("  Duration: %v\n", elapsed)
	fmt.Printf("  Messages received: %d\n", count)
	fmt.Printf("  Messages/sec: %.0f\n", float64(count)/elapsed.Seconds())
}
