Câu 1 : Đăng ký 1 môn: Email, Học phí, Thời khóa biểu có đều nhận được thông báo không?
Có 
![alt text](<Ảnh chụp màn hình 2026-12-13 210350.png>)
![alt text](<Ảnh chụp màn hình 2026-12-13 210401.png>)
![alt text](<Ảnh chụp màn hình 2026-12-13 210412.png>)
![alt text](<Ảnh chụp màn hình 2026-12-13 210436.png>)

Câu 2 : Nếu cả 3 chương trình cùng đọc một hàng đợi thì chuyện gì xảy ra? Vì sao?
Khi cả 3 cùng đọc chung một hàng đợi, mỗi thông báo chỉ được giao cho 1 trong 3 chương trình theo cơ chế chia tải luân phiên (Round-robin / Competing Consumers), 2 chương trình còn lại bị mất thông tin của lượt đăng ký đó. Vì trong RabbitMQ, mỗi message nằm trong một queue chỉ được phân phối cho một consumer duy nhất xử lý và sẽ bị xóa khỏi queue ngay sau khi consumer gửi 
![alt text](<Ảnh chụp màn hình 2026-12-13 211419.png>)
![alt text](<Ảnh chụp màn hình 2026-12-13 211432.png>)
![alt text](<Ảnh chụp màn hình 2026-12-13 211439.png>)
![alt text](<Ảnh chụp màn hình 2026-12-13 211457.png>)

Câu 3 : Tắt Học phí, đăng ký 5 môn rồi bật lại: Học phí có nhận đủ 5 không? Nếu mất thì sửa thế nào?
![alt text](<Ảnh chụp màn hình 2026-12-13 212921.png>)
![alt text](<Ảnh chụp màn hình 2026-12-13 213030.png>)


vẫn nhận đủ, nếu mất thì sửa bằng cách bật durable=true cho cả exchange và queue, gửi tin nhắn với DeliveryMode = Persistent, và dùng cơ chế xác nhận thủ công (manual ack) để chỉ xóa tin nhắn sau khi xử lý xong.

Câu 4 Thêm chương trình Thống kê sĩ số từng môn 
Không cần sửa
![alt text](<Ảnh chụp màn hình 2026-12-13 213622.png>)
![alt text](<Ảnh chụp màn hình 2026-12-13 213753.png>)

Câu 5 : 
Một thông báo bị gửi 2 lần: học phí có bị cộng 2 lần không? Sửa thế nào? 

![alt text](<Ảnh chụp màn hình 2026-12-13 214057.png>)
![alt text](<Ảnh chụp màn hình 2026-12-13 214156.png>)

Có. sửa bằng cách gắn cho mỗi thông báo một mã định danh duy nhất (message_id) từ phía Đăng ký và lưu danh sách các message_id đã xử lý ở phía Học phí; nếu nhận lại thông báo có mã đã tồn tại thì bỏ qua không cộng tiền và vẫn gửi ack để xóa tin nhắn khỏi hàng đợi.
