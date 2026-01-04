package service

import (
	"MyAPPFGO/api/proto/search"
	"context"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	searchClient search.SearchServiceClient
	once         sync.Once
	conn         *grpc.ClientConn
)

// GetSearchClient lazy-loading
func GetSearchClient() search.SearchServiceClient {
	once.Do(func() {
		var err error
		conn, err = grpc.NewClient("localhost:50051",
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			panic("No Method to Init Search Service" + err.Error())
		}
		searchClient = search.NewSearchServiceClient(conn)
	})
	return searchClient
}
func CallRemoteSearch(keyword string, limit int32) (*search.SearchResponse, error) {
	client := GetSearchClient()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	return client.DoSearch(ctx, &search.SearchRequest{
		Query: keyword,
		Limit: limit,
	})
}

// Close Func
func CloseSearchConnection() {
	if conn != nil {
		conn.Close()
	}
}
