package shared

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	RabbitURL    = "amqp://guest:guest@localhost:5672/"
	ExchangeName = "course_registration_fanout"
)

type RegistrationEvent struct {
	MessageID string `json:"message_id"`
	StudentID string `json:"student_id"`
	CourseID  string `json:"course_id"`
	Credits   int    `json:"credits"`
}

func ConnectAndSetupChannel() (*amqp.Connection, *amqp.Channel) {
	conn, err := amqp.Dial(RabbitURL)
	if err != nil {
		log.Fatalf("Không thể kết nối RabbitMQ: %v", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Không thể mở channel: %v", err)
	}

	err = ch.ExchangeDeclare(
		ExchangeName,
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Lỗi khai báo exchange: %v", err)
	}
	return conn, ch
}

func SetupSubscriberQueue(ch *amqp.Channel, queueName string) <-chan amqp.Delivery {
	q, err := ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Lỗi khai báo queue %s: %v", queueName, err)
	}

	err = ch.QueueBind(q.Name, "", ExchangeName, false, nil)
	if err != nil {
		log.Fatalf("Lỗi bind queue %s: %v", queueName, err)
	}

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("Lỗi đăng ký consumer: %v", err)
	}
	return msgs
}
