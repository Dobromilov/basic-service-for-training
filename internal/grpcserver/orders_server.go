package grpcserver

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/service"
	"basic-service-for-training/proto/likes/v1"
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
)

type LikesServer struct {
	likev1.UnimplementedLikesServiceServer
	likeService *service.LikeService
}

func NewLikesServer(likeService *service.LikeService) *LikesServer {
	return &LikesServer{
		likeService: likeService,
	}
}

func (s *LikesServer) GetLike(ctx context.Context, req *likev1.GetLikeRequest) (*likev1.LikeResponse, error) {
	like, err := s.likeService.GetByID(int(req.GetId()))
	if err != nil {
		return nil, fmt.Errorf("like not found: %w", err)
	}

	return &likev1.LikeResponse{
		Like: modelToProto(like),
	}, nil
}

func (s *LikesServer) GetAllLikes(ctx context.Context, req *likev1.GetAllLikesRequest) (*likev1.LikesListResponse, error) {
	likes := s.likeService.GetAll()
	protoLikes := make([]*likev1.Like, 0, len(likes))

	for _, like := range likes {
		protoLikes = append(protoLikes, modelToProto(like))
	}

	return &likev1.LikesListResponse{
		Likes: protoLikes,
	}, nil
}

func (s *LikesServer) CreateLike(ctx context.Context, req *likev1.CreateLikeRequest) (*likev1.LikeResponse, error) {
	like := models.Like{
		User:   req.GetUser(),
		Target: req.GetTarget(),
	}

	createdLike, err := s.likeService.Create(like)
	if err != nil {
		return nil, fmt.Errorf("failed to create like: %w", err)
	}

	return &likev1.LikeResponse{
		Like: modelToProto(createdLike),
	}, nil
}

func (s *LikesServer) UpdateLike(ctx context.Context, req *likev1.UpdateLikeRequest) (*likev1.LikeResponse, error) {
	like := models.Like{
		User:   req.GetUser(),
		Target: req.GetTarget(),
	}

	updatedLike, err := s.likeService.Update(int(req.GetId()), like)
	if err != nil {
		return nil, fmt.Errorf("failed to update like: %w", err)
	}

	return &likev1.LikeResponse{
		Like: modelToProto(updatedLike),
	}, nil
}

func (s *LikesServer) DeleteLike(ctx context.Context, req *likev1.DeleteLikeRequest) (*likev1.LikesListResponse, error) {
	err := s.likeService.Delete(int(req.GetId()))
	if err != nil {
		return nil, fmt.Errorf("failed to delete like: %w", err)
	}

	likes := s.likeService.GetAll()
	protoLikes := make([]*likev1.Like, 0, len(likes))

	for _, like := range likes {
		protoLikes = append(protoLikes, modelToProto(like))
	}

	return &likev1.LikesListResponse{
		Likes: protoLikes,
	}, nil
}

func (s *LikesServer) Subscribe(req *likev1.SubscribeRequest, stream grpc.ServerStreamingServer[likev1.LikeUpdate]) error {
	intervalMs := req.GetIntervalMs()
	if intervalMs <= 0 {
		intervalMs = 1000
	}

	interval := time.Duration(intervalMs) * time.Millisecond
	ctx := stream.Context()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	sequence := int64(0)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			likes := s.likeService.GetAll()
			for _, like := range likes {
				update := &likev1.LikeUpdate{
					Like:     modelToProto(like),
					Action:    "snapshot",
					Timestamp: time.Now().UnixMilli(),
				}
				if err := stream.Send(update); err != nil {
					return fmt.Errorf("failed to send update: %w", err)
				}
				sequence++
			}
		}
	}
}

func modelToProto(like models.Like) *likev1.Like {
	return &likev1.Like{
		Id:     int32(like.ID),
		User:   like.User,
		Target: like.Target,
	}
}
