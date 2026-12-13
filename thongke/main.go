package main

import (
	"encoding/json"
	"fmt"

	"pubsub-rabbitmq/shared"
)

func main() {
	conn, ch := shared.ConnectAndSetupChannel()
	defer conn.Close()
	defer ch.Close()

	msgs := shared.SetupSubscriberQueue(ch, "queue_thongke")
	fmt.Println("[THONGKE] Đang lắng nghe trên queue 'queue_thongke'...")

	courseCounts := make(map[string]int)

	for d := range msgs {
		var ev shared.RegistrationEvent
		if err := json.Unmarshal(d.Body, &ev); err == nil {
			courseCounts[ev.CourseID]++
			fmt.Printf("[THONGKE] Môn %s vừa có SV %s đăng ký => Sĩ số hiện tại: %d [ID: %s]\n",
				ev.CourseID, ev.StudentID, courseCounts[ev.CourseID], ev.MessageID)
		}
		d.Ack(false)
	}
}
