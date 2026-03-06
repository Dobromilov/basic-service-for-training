package service

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/repository"
	"errors"
	"fmt"
	"time"
)

type TicketService struct {
	repo *repository.MemoryRepo
}

func NewTicketService(repo *repository.MemoryRepo) *TicketService {
	return &TicketService{repo: repo}
}

func (s *TicketService) CreateTicketSaga(ticket models.Ticket) (models.Ticket, error) {
	if ticket.Name == "" {
		return models.Ticket{}, errors.New("ticket name is required")
	}

	ticket.Status = models.StatusNew
	ticketID := s.repo.Create(ticket)

	err := s.callPaymentService(ticketID)
	if err != nil {
		_ = s.repo.UpdateStatus(ticketID, models.StatusCancelled)
		return models.Ticket{}, fmt.Errorf("payment failed, saga aborted: %v", err)
	}
	_ = s.repo.UpdateStatus(ticketID, models.StatusPaid)

	err = s.callBookingService(ticketID)
	if err != nil {
		s.refundPayment(ticketID)
		_ = s.repo.UpdateStatus(ticketID, models.StatusCancelled)
		return models.Ticket{}, fmt.Errorf("booking failed, saga rolled back: %v", err)
	}
	_ = s.repo.UpdateStatus(ticketID, models.StatusDone)

	return s.repo.GetByID(ticketID)
}

func (s *TicketService) callPaymentService(ticketID int) error {
	time.Sleep(100 * time.Millisecond)
	if time.Now().UnixNano()%3 == 0 {
		return errors.New("insufficient funds")
	}
	return nil
}

func (s *TicketService) refundPayment(ticketID int) {
	fmt.Printf("Refunded payment for ticket ID: %d\n", ticketID)
}

func (s *TicketService) callBookingService(ticketID int) error {
	time.Sleep(100 * time.Millisecond)
	if time.Now().UnixNano()%2 == 0 {
		return errors.New("no seats available")
	}
	return nil
}

func (s *TicketService) Create(ticket models.Ticket) (models.Ticket, error) {
	if ticket.Name == "" {
		return models.Ticket{}, errors.New("ticket name is required")
	}
	switch ticket.Status {
	case models.StatusNew, models.StatusPaid, models.StatusDone, models.StatusCancelled:
	case "":
		ticket.Status = models.StatusNew
	default:
		return models.Ticket{}, errors.New("invalid status")
	}

	id := s.repo.Create(ticket)
	return s.repo.GetByID(id)
}

func (s *TicketService) GetAll() []models.Ticket {
	return s.repo.GetAll()
}

func (s *TicketService) GetByID(id int) (models.Ticket, error) {
	return s.repo.GetByID(id)
}

func (s *TicketService) Delete(id int) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.repo.Delete(id)
	return nil
}

func (s *TicketService) UpdateStatus(id int, status models.Status) (models.Ticket, error) {
	err := s.repo.UpdateStatus(id, status)
	if err != nil {
		return models.Ticket{}, err
	}
	return s.repo.GetByID(id)
}
