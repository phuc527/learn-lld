# Ngày 1: Food Ordering and Delivery System

## Đề bài

Khách đặt món, nhà hàng nhận và nấu, hệ thống gán tài xế, tài xế giao. Yêu cầu:

- Đơn chỉ được đi đúng luồng, và mỗi bước chỉ đúng vai trò mới làm được.
- Khách hoặc nhà hàng được hủy đơn trước khi bắt đầu nấu.
- Mỗi tài xế chỉ giao một đơn mỗi lúc. Hết tài xế thì đơn phải chờ.
- Đổi được cách chọn tài xế mà không sửa luồng đơn hàng.
- Bấm đặt hai lần không tạo hai đơn.
- Mọi màn hình thấy thay đổi ngay.

Ngoài phạm vi: đăng nhập, thanh toán, bản đồ. Vai trò do giao diện gửi lên, và server không kiểm tra ai là chủ đơn hay tài xế nào đang bấm; hệ thống thật phải lấy các thông tin này từ phiên đăng nhập. Vị trí tài xế chỉ đổi khi đến quán lấy món.

## Chạy

```bash
docker compose up --build
```

Mở http://localhost:3000. Thử mở hai tab để thấy cập nhật realtime, và tạo ba đơn "Nấu xong" để thấy đơn thứ ba chờ tài xế.

Chạy test trong PowerShell, có kiểm tra data race:

```powershell
docker run --rm -v "${PWD}/server:/src" -w /src golang:1.27 go test -race ./...
```

## Luồng trạng thái

```mermaid
stateDiagram-v2
  [*] --> PLACED: khách đặt
  PLACED --> ACCEPTED: nhà hàng
  ACCEPTED --> PREPARING: nhà hàng
  PREPARING --> READY: nhà hàng
  READY --> PICKED_UP: tài xế (đã được gán)
  PICKED_UP --> DELIVERED: tài xế
  PLACED --> CANCELLED: khách hoặc nhà hàng
  ACCEPTED --> CANCELLED: khách hoặc nhà hàng
```

## Đọc code theo thứ tự

Backend nằm trong `server/internal/food/`:

1. `model.go`: các đối tượng chính.
2. `state.go`: bảng transition, nơi duy nhất định nghĩa luồng đơn.
3. `assign.go`: hai cách chọn tài xế.
4. `service.go`: đặt đơn, chuyển trạng thái, gán tài xế.
5. `events.go` và `http.go`: đẩy thay đổi ra ngoài qua SSE và API.

Frontend: bắt đầu từ `web/src/App.tsx` và `web/src/useFoodState.ts`.

## Quyết định thiết kế

**State machine là một bảng, không phải mỗi trạng thái một class.** Các trạng thái ở đây chỉ khác nhau ở việc được đi đâu và ai được đi. Một bảng cho thấy cả luồng trong 7 dòng. State pattern đáng dùng khi mỗi trạng thái có hành vi riêng phức tạp.

**Server gửi kèm `actions` cho mỗi đơn.** Giao diện chỉ vẽ nút theo danh sách này, nên luật không bị viết lại ở frontend. Server vẫn kiểm tra lại khi nhận lệnh.

**Strategy là một kiểu hàm.** Chọn tài xế không cần giữ dữ liệu riêng, nên trong Go một hàm là đủ, không cần interface và struct. Thêm cách mới ở backend là thêm một hàm và một dòng trong map.

**Gán tài xế khi món nấu xong.** Gán sớm hơn sẽ giữ tài xế trong lúc bếp còn nấu. Đổi lại, khách phải chờ tài xế đi đến quán; hệ thống thật có thể gán sớm dựa trên thời gian nấu dự kiến.

**Observer gửi cả trạng thái, không gửi phần thay đổi.** Nhờ vậy client chậm có thể bỏ qua bản cũ, và kết nối lại là có ngay dữ liệu đúng. Cách này tốn băng thông hơn khi có nhiều đơn. Mỗi tab cũng giữ một kết nối SSE, mà trình duyệt chỉ cho khoảng 6 kết nối HTTP/1.1 tới một địa chỉ, nên đừng mở quá 5 tab; HTTP/2 bỏ được giới hạn này.

**Tiền là số nguyên VND, tính ở server.** Đơn chụp lại tên và giá món lúc đặt, nên đổi menu không ảnh hưởng đơn cũ.

**`Idempotency-Key` khi đặt đơn.** Cùng key và cùng nội dung trả lại đơn cũ. Cùng key nhưng khác nội dung bị từ chối, vì đó là lỗi của client.

**Một mutex cho cả service.** Đổi trạng thái và gán tài xế phải xảy ra cùng nhau, nếu không hai đơn có thể nhận cùng một tài xế. Cách này chỉ đúng khi chạy một instance.

## Câu hỏi phỏng vấn có thể gặp

**Chạy nhiều instance thì sao?** Chuyển đơn và tài xế sang database. Gán tài xế trong một transaction, ví dụ `SELECT ... FOR UPDATE SKIP LOCKED`, cộng thêm ràng buộc unique để một tài xế chỉ có một đơn đang giao.

**Tài xế được gán đơn rồi biến mất?** Thêm hạn chót cho bước lấy món. Quá hạn thì gỡ tài xế khỏi đơn và gán lại, vì đơn vẫn đang ở `READY`.

**Có hàng nghìn tài xế?** Không duyệt hết danh sách. Dùng chỉ mục địa lý như geohash hoặc Redis GEO để lấy vài chục người gần nhất, rồi mới áp dụng strategy.
