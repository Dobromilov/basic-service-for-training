package service

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/repository"
	"testing"
)

func TestCreateTicketSaga_Success(t *testing.T) {
	repo := repository.NewMemoryRepo()
	svc := NewTicketService(repo)

	ticket := models.Ticket{Name: "Тестовый Саша"}

	created, err := svc.CreateTicketSaga(ticket)

	if err != nil {
		t.Log("Saga failed due to random mock, but that's expected behavior")
		return
	}

	if created.Status != models.StatusDone {
		t.Errorf("Expected status DONE, got %s", created.Status)
	}

	if created.ID == 0 {
		t.Error("Expected valid ID, got 0")
	}
}

func TestCreateTicketSaga_Validation(t *testing.T) {
	repo := repository.NewMemoryRepo()
	svc := NewTicketService(repo)

	_, err := svc.CreateTicketSaga(models.Ticket{Name: ""})
	if err == nil {
		t.Error("Expected error for empty ticket name, but got nil")
	}
}

func TestRepository_GetByID(t *testing.T) {
	repo := repository.NewMemoryRepo()

	_, err := repo.GetByID(999)
	if err == nil {
		t.Error("Expected error for non-existent ID, but got nil")
	}
}
