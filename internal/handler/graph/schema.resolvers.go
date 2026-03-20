package graph

import (
	"basic-service-for-training/internal/handler/graph/model"
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/service"
	"context"
	"errors"
	"strconv"
)

func (r *queryResolver) Tasks(ctx context.Context) ([]*model.Task, error) {
	tasks := r.Service.GetList()

	result := make([]*model.Task, len(tasks))
	for i, t := range tasks {
		result[i] = &model.Task{
			ID:        strconv.Itoa(t.ID),
			Name:      t.Name,
			Completed: t.Completed,
		}
	}
	return result, nil
}

func (r *queryResolver) Task(ctx context.Context, id string) (*model.Task, error) {
	taskID, err := strconv.Atoi(id)
	if err != nil {
		return nil, errors.New("invalid task ID")
	}

	task, err := r.Service.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	return &model.Task{
		ID:        strconv.Itoa(task.ID),
		Name:      task.Name,
		Completed: task.Completed,
	}, nil
}

func (r *mutationResolver) CreateTask(ctx context.Context, input model.CreateTaskInput) (*model.Task, error) {
	task := models.Task{
		Name: input.Name,
	}
	if input.Completed != nil {
		task.Completed = *input.Completed
	}

	created, err := r.Service.Create(task)
	if err != nil {
		return nil, err
	}

	return &model.Task{
		ID:        strconv.Itoa(created.ID),
		Name:      created.Name,
		Completed: created.Completed,
	}, nil
}

func (r *mutationResolver) UpdateTask(ctx context.Context, id string, input model.UpdateTaskInput) (*model.Task, error) {
	taskID, err := strconv.Atoi(id)
	if err != nil {
		return nil, errors.New("invalid task ID")
	}

	existing, err := r.Service.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		existing.Name = *input.Name
	}
	if input.Completed != nil {
		existing.Completed = *input.Completed
	}

	updated, err := r.Service.Update(taskID, existing)
	if err != nil {
		return nil, err
	}

	return &model.Task{
		ID:        strconv.Itoa(updated.ID),
		Name:      updated.Name,
		Completed: updated.Completed,
	}, nil
}

func (r *mutationResolver) DeleteTask(ctx context.Context, id string) (bool, error) {
	taskID, err := strconv.Atoi(id)
	if err != nil {
		return false, errors.New("invalid task ID")
	}

	err = r.Service.Delete(taskID)
	if err != nil {
		return false, err
	}
	return true, nil
}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

// Resolver implementation
type Resolver struct {
	Service service.Service
}

// NewResolver creates a new Resolver with the given service.
func NewResolver(svc service.Service) *Resolver {
	return &Resolver{Service: svc}
}

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
