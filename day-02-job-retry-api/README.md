# Ngày 2: Review a Job Submission and Retry API

## Đề bài

Đồng nghiệp gửi bạn một API nhận job chạy nền và tự thử lại khi lỗi. Hãy review `server/internal/before/before.go`: tìm lỗi, xếp mức độ, rồi sửa.

API cần đạt:

- Client gửi job và nhận phản hồi ngay, job chạy ở phía sau.
- Lỗi tạm thời được tự thử lại, với số lần có giới hạn. Lỗi vĩnh viễn thì dừng.
- Người dùng chạy lại được job đã thất bại.
- Client gửi lại cùng một request thì không tạo thêm job.
- Tải cao không làm sập server.

Danh sách gốc chỉ có tên bài, nên phần code có lỗi trong lab này được soạn riêng, dựa trên các lỗi hay gặp của loại API này.

## Chạy

```bash
docker compose up --build
```

Mở http://localhost:3000. Server chạy bản đã sửa. Thử lần lượt bốn kiểu job, rồi bấm "Gửi lại request vừa rồi" để thấy idempotency.

Chạy test trong PowerShell:

```powershell
docker run --rm -v "${PWD}/server:/src" -w /src golang:1.27 go test -race ./...
```

## Kết quả review

Tự làm trước khi đọc bảng này.

| Mức          | Vị trí            | Lỗi                                                                      | Hậu quả                                                                                | Cách sửa                                                        |
| ------------ | ----------------- | ------------------------------------------------------------------------ | -------------------------------------------------------------------------------------- | --------------------------------------------------------------- |
| Nghiêm trọng | `retry`           | Không kiểm tra job có tồn tại                                            | ID sai gây nil pointer trong goroutine, cả server sập                                  | Trả 404; chặn panic trong worker                                |
| Nghiêm trọng | `Server`, `Job`   | Map và job dùng chung không có khóa                                      | Hai request cùng lúc có thể làm Go dừng chương trình, hoặc trùng ID                    | Một mutex, trả ra ngoài bản sao                                 |
| Nghiêm trọng | `submit`, `retry` | Job dùng `r.Context()`                                                   | Job bị hủy ngay khi response trả về                                                    | Context sống cùng `Manager`                                     |
| Nghiêm trọng | `submit`          | Gửi lại request tạo job mới                                              | Gửi email hoặc trừ tiền hai lần                                                        | `Idempotency-Key`                                               |
| Nghiêm trọng | `retry`           | Nhận cả job đang chạy hoặc đã xong, và không đổi trạng thái khi chạy lại | Cùng một job chạy hai lần; job đang chạy lại vẫn hiện `FAILED`                         | Kiểm tra `FAILED` và đổi trạng thái trong cùng một lần giữ khóa |
| Cao          | `submit`, `retry` | Mỗi job một goroutine, không giới hạn                                    | Tải cao làm cạn bộ nhớ và dồn vào dịch vụ phía sau                                     | Số worker cố định, sức chứa có hạn, đầy thì trả 503             |
| Cao          | `process`         | Thử lại ngay, không chờ                                                  | Dịch vụ đang yếu bị gọi dồn thêm                                                       | Backoff lũy thừa có jitter                                      |
| Cao          | `process`         | Thử lại cả lỗi vĩnh viễn                                                 | Tốn tài nguyên cho việc chắc chắn hỏng                                                 | Tách riêng `ErrPermanent`                                       |
| Cao          | `process`         | Không có timeout cho mỗi lần thử                                         | Khi đã bỏ `r.Context()`, một lần gọi treo sẽ chiếm goroutine mãi                       | Hạn thời gian riêng cho từng lần                                |
| Vừa          | `submit`          | Bỏ qua lỗi đọc JSON, không kiểm tra `kind`, không giới hạn body          | Nhận job rỗng; body lớn tốn bộ nhớ                                                     | Trả 400, giới hạn 64 KB                                         |
| Vừa          | `Routes`          | `retry` dùng GET, mọi phản hồi đều là 200                                | Trình duyệt hoặc proxy tải trước link là chạy lại job; client không phân biệt được lỗi | POST, và 202, 400, 404, 409, 503                                |
| Vừa          | `process`         | `i <= maxRetries`                                                        | Thử 4 lần dù comment ghi tối đa 3                                                      | Đếm theo số lần thử, có test                                    |
| Vừa          | `process`         | Không xóa `Error` khi thành công                                         | Job `SUCCEEDED` vẫn mang lỗi cũ                                                        | Lưu kết quả riêng cho từng lần thử                              |
| Vừa          | Cả server         | Không có bước tắt gọn gàng                                               | Mỗi lần deploy là cắt ngang job đang chạy                                              | `Close` chờ lần thử đang chạy                                   |

`before_test.go` tái hiện năm lỗi tiêu biểu: tạo job trùng, job bị hủy theo request, thử lại lỗi vĩnh viễn, thử thừa một lần, và chạy lại job đã xong. Lỗi race và lỗi sập server không có test, vì chúng làm hỏng cả lượt chạy.

Khi phỏng vấn, hãy nói lỗi theo thứ tự hậu quả: sập server và làm sai dữ liệu trước, phong cách code sau cùng.

## Luồng trạng thái

```mermaid
stateDiagram-v2
  [*] --> QUEUED: gửi job
  QUEUED --> RUNNING: worker nhận
  RUNNING --> SUCCEEDED: xong
  RUNNING --> WAITING_RETRY: lỗi tạm thời, còn lượt
  RUNNING --> FAILED: lỗi vĩnh viễn hoặc hết lượt
  WAITING_RETRY --> QUEUED: hết thời gian chờ
  FAILED --> QUEUED: người dùng chạy lại
```

## Đọc code theo thứ tự

1. `server/internal/before/before.go`: đề bài.
2. `server/internal/jobs/model.go`: dữ liệu và trạng thái.
3. `server/internal/jobs/manager.go`: nhận job, sức chứa, chạy lại, đóng.
4. `server/internal/jobs/worker.go`: chạy, thử lại, backoff.
5. `server/internal/jobs/http.go`: map lỗi sang mã HTTP.

Công việc thật được thay bằng `server/internal/task/task.go`.

## Quyết định thiết kế

**Sức chứa tính theo số job chưa xong, không theo độ dài queue.** Nếu chỉ giới hạn queue, job đang chờ thử lại có thể quay về đúng lúc queue đầy, và ta phải bỏ job hoặc bắt worker chờ. Ở đây mỗi job giữ một chỗ cho đến khi xong, nên luôn có chỗ để quay về.

**Chờ thử lại bằng timer, không bằng `Sleep` trong worker.** Nếu worker ngủ, hai job lỗi là đủ chặn mọi job khác.

**Jitter cho thời gian chờ.** Nhiều job hỏng cùng lúc sẽ quay lại cùng lúc nếu thời gian chờ giống nhau. Chọn ngẫu nhiên trong khoảng từ một nửa đến toàn bộ thời gian chờ giúp tải trải đều.

**Trả 202 kèm `Location`.** Job mới được nhận chứ chưa xong. Client hỏi kết quả ở địa chỉ đó.

**Mỗi job có thể chạy hơn một lần (at-least-once).** Một lần thử có thể đã gửi email rồi mới quá thời gian. Vì vậy công việc bên trong cũng phải idempotent, ví dụ gửi kèm ID của job cho dịch vụ email.

**Polling thay cho SSE.** Lab 1 cần mọi màn hình đổi ngay nên dùng SSE. Ở đây chậm một giây không sao, và polling đơn giản hơn, không phải giữ kết nối lâu.

**Timeout chỉ có tác dụng khi công việc tôn trọng `ctx`.** Go không dừng được một goroutine từ bên ngoài. Công việc bỏ qua `ctx` vẫn chiếm worker, nên mọi lệnh gọi mạng bên trong phải nhận `ctx`.

**Sức chứa không giới hạn job đã xong.** Job cũ và key nằm lại trong RAM cho đến khi server tắt. Hệ thống thật cần lưu bền vững và có hạn xóa.

**Khi tắt, server chờ lần thử đang chạy.** Dữ liệu nằm trong RAM, nên job còn trong queue hoặc đang chờ thử lại sẽ mất.

## Câu hỏi phỏng vấn có thể gặp

**Làm sao để không mất job khi server sập?** Lưu job vào database trước khi trả 202. Worker nhận job bằng `SELECT ... FOR UPDATE SKIP LOCKED` và ghi hạn giữ job. Quá hạn mà chưa xong thì worker khác nhận lại.

**Có đảm bảo chạy đúng một lần không?** Không thể khi công việc gọi ra hệ thống khác. Cách thực tế là at-least-once cộng với công việc idempotent.

**Job thất bại hẳn thì sao?** Giữ lại cùng lý do lỗi (dead letter), cảnh báo khi số lượng tăng, và cho chạy lại sau khi sửa nguyên nhân.

**Một loại job chiếm hết worker?** Tách queue hoặc giới hạn số worker theo từng loại job.
