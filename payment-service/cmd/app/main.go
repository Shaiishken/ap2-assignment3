package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	paymentpb "github.com/Shaiishken/assignment-proto/paymentpb"
	"github.com/Shaiishken/payment-service/internal/repository"

	_ "github.com/lib/pq"
	"github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type PaymentEvent struct {
	OrderID       string `json:"order_id"`
	Amount        int64  `json:"amount"`
	CustomerEmail string `json:"customer_email"`
	Status        string `json:"status"`
}

type server struct {
	paymentpb.UnimplementedPaymentServiceServer
	repo *repository.PaymentRepository

	rabbitChannel *amqp091.Channel
}

func (s *server) ListPayments(ctx context.Context, req *paymentpb.ListPaymentsRequest) (*paymentpb.ListPaymentsResponse, error) {

	if req.MinAmount > 0 && req.MaxAmount > 0 && req.MinAmount > req.MaxAmount {
		return nil, fmt.Errorf("min_amount cannot be greater than max_amount")
	}

	paymentsFromDB, err := s.repo.FindByAmountRange(req.MinAmount, req.MaxAmount)
	if err != nil {
		return nil, err
	}

	var payments []*paymentpb.PaymentResponse

	for _, p := range paymentsFromDB {
		payments = append(payments, &paymentpb.PaymentResponse{
			Status: p.Status,
		})
	}

	return &paymentpb.ListPaymentsResponse{
		Payments: payments,
	}, nil
}

func (s *server) ProcessPayment(ctx context.Context, req *paymentpb.PaymentRequest) (*paymentpb.PaymentResponse, error) {

	status := "Authorized"

	if req.Amount > 100000 {
		status = "Declined"
	}

	err := s.repo.Save(req.OrderId, req.Amount, status)
	if err != nil {
		return nil, err
	}

	event := PaymentEvent{
		OrderID:       req.OrderId,
		Amount:        req.Amount,
		CustomerEmail: "user@example.com",
		Status:        status,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}

	err = s.rabbitChannel.Publish(
		"",
		"payment.completed",
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		return nil, err
	}

	log.Println("Event published to RabbitMQ")

	return &paymentpb.PaymentResponse{
		Status: status,
	}, nil
}

func main() {

	connStr := "host=localhost port=5432 user=postgres password=369Zaq57 dbname=payment_db sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewPaymentRepository(db)

	rabbitConn, err := amqp091.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}

	defer rabbitConn.Close()

	ch, err := rabbitConn.Channel()
	if err != nil {
		log.Fatal(err)
	}

	defer ch.Close()

	_, err = ch.QueueDeclare(
		"payment.completed",
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		log.Fatal(err)
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	s := grpc.NewServer()

	paymentpb.RegisterPaymentServiceServer(s, &server{
		repo:          repo,
		rabbitChannel: ch,
	})

	reflection.Register(s)

	go func() {
		log.Println("Payment Service running on :50051")

		if err := s.Serve(lis); err != nil {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)

	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop

	log.Println("Shutting down Payment Service...")
}
