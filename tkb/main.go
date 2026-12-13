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
		queueName = "queue_tkb"
	}

	msgs := shared.SetupSubscriberQueue(ch, queueName)
	fmt.Printf("[TKB] Đang lắng nghe trên queue '%s'...\n", queueName)

	schedules := make(map[string][]string)

	for d := range msgs {
		var ev shared.RegistrationEvent
		if err := json.Unmarshal(d.Body, &ev); err == nil {
			schedules[ev.StudentID] = append(schedules[ev.StudentID], ev.CourseID)
			fmt.Printf("[TKB] Đã thêm môn %s cho SV %s. Danh sách môn: %v [ID: %s]\n",
				ev.CourseID, ev.StudentID, schedules[ev.StudentID], ev.MessageID)
		}
		d.Ack(false)
	}
}
