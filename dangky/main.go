package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"pubsub-rabbitmq/shared"

	amqp "github.com/rabbitmq/amqp091-go"
)

func publishEvent(ch *amqp.Channel, ev shared.RegistrationEvent) {
	body, err := json.Marshal(ev)
	if err != nil {
		log.Printf("Lỗi marshal JSON: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = ch.PublishWithContext(
		ctx,
		shared.ExchangeName,
		"",
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			MessageId:    ev.MessageID,
			Body:         body,
		},
	)
	if err != nil {
		log.Printf("Gửi thất bại: %v", err)
		return
	}
	fmt.Printf(">> Đã phát sự kiện: %+v\n", ev)
}

func main() {
	conn, ch := shared.ConnectAndSetupChannel()
	defer conn.Close()
	defer ch.Close()

	reader := bufio.NewReader(os.Stdin)
	var history []shared.RegistrationEvent
	counter := 1

	for {
		fmt.Println("\n=== SERVICE ĐĂNG KÝ MÔN HỌC ===")
		fmt.Println("1. Đăng ký 1 môn mới")
		fmt.Println("2. Gửi lại một thông báo cũ (test gửi trùng)")
		fmt.Println("3. Đăng ký nhanh 5 môn mẫu (test tắt/bật Học phí)")
		fmt.Println("0. Thoát")
		fmt.Print("Chọn chức năng: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("Mã sinh viên (vd: 23020001): ")
			sv, _ := reader.ReadString('\n')
			fmt.Print("Mã môn (vd: INT3306): ")
			mon, _ := reader.ReadString('\n')
			fmt.Print("Số tín chỉ (vd: 3): ")
			tcStr, _ := reader.ReadString('\n')
			tc, _ := strconv.Atoi(strings.TrimSpace(tcStr))

			ev := shared.RegistrationEvent{
				MessageID: fmt.Sprintf("MSG-%03d", counter),
				StudentID: strings.TrimSpace(sv),
				CourseID:  strings.TrimSpace(mon),
				Credits:   tc,
			}
			counter++
			history = append(history, ev)
			publishEvent(ch, ev)

		case "2":
			if len(history) == 0 {
				fmt.Println("Chưa có thông báo cũ nào để gửi lại.")
				continue
			}
			for i, item := range history {
				fmt.Printf("[%d] %+v\n", i, item)
			}
			fmt.Print("Nhập số thứ tự thông báo muốn gửi lại: ")
			idxStr, _ := reader.ReadString('\n')
			idx, err := strconv.Atoi(strings.TrimSpace(idxStr))
			if err != nil || idx < 0 || idx >= len(history) {
				fmt.Println("Lựa chọn không hợp lệ.")
				continue
			}
			publishEvent(ch, history[idx])

		case "3":
			sampleCourses := []string{"INT3306", "INT3401", "INT2204", "INT3110", "INT3507"}
			for _, c := range sampleCourses {
				ev := shared.RegistrationEvent{
					MessageID: fmt.Sprintf("MSG-%03d", counter),
					StudentID: "23020001",
					CourseID:  c,
					Credits:   3,
				}
				counter++
				history = append(history, ev)
				publishEvent(ch, ev)
			}

		case "0":
			return
		}
	}
}
