package service

import (
	"bubble/internal/biz"
	"context"

	"github.com/go-kratos/kratos/v2/errors"

	pb "bubble/api/bubble/v1"
	v1 "bubble/api/bubble/v1"
)

type TodoService struct {
	pb.UnimplementedTodoServer
	uc *biz.TodoUsecase
}

func NewTodoService(uc *biz.TodoUsecase) *TodoService {
	return &TodoService{
		uc: uc,
	}
}

func (s *TodoService) CreateTodo(ctx context.Context, req *pb.CreateTodoRequest) (*pb.CreateTodoReply, error) {
	if len(req.GetTitle()) == 0 {
		return &pb.CreateTodoReply{}, errors.New(404, "INVALID_ARGUMENT", "title is required")
	}
	// 调用业务逻辑层的函数
	data, err := s.uc.CreateTodo(ctx, &biz.Todo{Title: req.Title})
	if err != nil {
		return nil, err
	}
	return &pb.CreateTodoReply{
		Id:     data.ID,
		Title:  data.Title,
		Status: data.Status,
	}, nil
}
func (s *TodoService) UpdateTodo(ctx context.Context, req *pb.UpdateTodoRequest) (*pb.UpdateTodoReply, error) {
	err := s.uc.Update(ctx, &biz.Todo{
		ID:     req.Id,
		Title:  req.Title,
		Status: req.Status,
	})
	return &pb.UpdateTodoReply{}, err
}
func (s *TodoService) DeleteTodo(ctx context.Context, req *pb.DeleteTodoRequest) (*pb.DeleteTodoReply, error) {
	err := s.uc.Delete(ctx, req.Id)
	return &pb.DeleteTodoReply{}, err
}
func (s *TodoService) GetTodo(ctx context.Context, req *pb.GetTodoRequest) (*pb.GetTodoReply, error) {
	// 参数校验
	if req.Id <= 0 {
		return &pb.GetTodoReply{}, errors.New(404, "INVALID_ARGUMENT", "id is required and must be greater than 0")
	}
	// 调用biz层的函数
	data, err := s.uc.Get(ctx, req.GetId())
	if err != nil {
		return nil, v1.ErrorTodoNotFound("id:%v todo is not found", req.GetId())
	}
	// 返回结果
	return &pb.GetTodoReply{
		Id:     data.ID,
		Title:  data.Title,
		Status: data.Status,
	}, nil
}
func (s *TodoService) ListTodo(ctx context.Context, req *pb.ListTodoRequest) (*pb.ListTodoReply, error) {
	dataList, err := s.uc.List(ctx)
	if err != nil {
		return nil, err
	}
	reply := &pb.ListTodoReply{}
	for _, data := range dataList {
		reply.Data = append(reply.Data, &pb.Todo{
			Id:     data.ID,
			Title:  data.Title,
			Status: data.Status,
		})
	}
	return reply, nil
}
