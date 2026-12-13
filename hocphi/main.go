package main

import (
	"encoding/json"
	"fmt"
	"os"

	"pubsub-rabbitmq/shared"
)

const UnitPrice = 1100000

func main() {
	conn, ch := shared.ConnectAndSetupChannel()
	defer conn.Close()
	defer ch.Close()

	queueName := os.Getenv("QUEUE_NAME")
	if queueName == "" {
		queueName = "queue_hocphi"
	}
	enableDedup := os.Getenv("DEDUP") != "false"

	msgs := shared.SetupSubscriberQueue(ch, queueName)
	fmt.Printf("[HOCPHI] Đang lắng nghe trên queue '%s' (Chống trùng: %v)...\n", queueName, enableDedup)

	totalFee := make(map[string]int)
	processedIDs := make(map[string]bool)

	for d := range msgs {
		var ev shared.RegistrationEvent
		if err := json.Unmarshal(d.Body, &ev); err == nil {
			if enableDedup && processedIDs[ev.MessageID] {
				fmt.Printf("[HOCPHI] Bỏ qua thông báo trùng lặp [ID: %s] của SV %s\n", ev.MessageID, ev.StudentID)
				d.Ack(false)
				continue
			}

			processedIDs[ev.MessageID] = true
			fee := ev.Credits * UnitPrice
			totalFee[ev.StudentID] += fee

			fmt.Printf("[HOCPHI] SV %s + %dđ (môn %s, %d TC) => Tổng học phí: %dđ [ID: %s]\n",
				ev.StudentID, fee, ev.CourseID, ev.Credits, totalFee[ev.StudentID], ev.MessageID)
		}
		d.Ack(false)
	}
}
