package main

import (
	"encoding/json"
	"fmt"
	"os"

	"pubsub-rabbitmq/shared"
)

func main() {
	conn, ch := shared.ConnectAndSetupChannel()
	defer conn.Close()
	defer ch.Close()

	queueName := os.Getenv("QUEUE_NAME")
	if queueName == "" {
		queueName = "queue_email"
	}

	msgs := shared.SetupSubscriberQueue(ch, queueName)
	fmt.Printf("[EMAIL] Đang lắng nghe trên queue '%s'...\n", queueName)

	for d := range msgs {
		var ev shared.RegistrationEvent
		if err := json.Unmarshal(d.Body, &ev); err == nil {
			fmt.Printf("[EMAIL] Đã gửi email cho SV %s xác nhận đăng ký môn %s (%d tín chỉ) [ID: %s]\n",
				ev.StudentID, ev.CourseID, ev.Credits, ev.MessageID)
		}
		d.Ack(false)
	}
}
