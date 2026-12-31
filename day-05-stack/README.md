# Ngày 5: Design a Stack Class

## Đề bài

Thiết kế một class stack:

- `Push`, `Pop`, `Peek`, `Len`.
- `Min` trả phần tử nhỏ nhất. Mọi thao tác trên đều O(1); riêng `Push` là O(1) tính trung bình, vì thỉnh thoảng slice phải nới rộng.
- Dùng được với mọi kiểu dữ liệu.
- An toàn khi nhiều goroutine cùng dùng.
- Có giới hạn sức chứa, để một bên push quá nhanh không làm hết bộ nhớ.

Ngoài phạm vi: stack lock-free, `Pop` chờ đến khi có dữ liệu, lưu xuống đĩa.

## Chạy

```bash
docker compose up --build
```

Mở http://localhost:3000. Push vài số, trong đó có số lặp lại, và xem stack phụ thay đổi. Sau đó chạy thí nghiệm ở cuối trang.

Chạy test trong PowerShell:

```powershell
docker run --rm -v "${PWD}/server:/src" -w /src golang:1.27 go test -race ./...
```

## Mô hình

```mermaid
classDiagram
  class Stack~T~ {
    items []T
    Push() Pop() Peek() Len()
  }
  class MinStack~T~ {
    items Stack~T~
    mins Stack~Run~
    compare func(a, b T) int
    Push() Pop() Peek() Min() Len()
  }
  class SyncStack~T~ {
    mu Mutex
    capacity int
    Push() Pop() Peek() Min() Len()
    Clear() Snapshot()
  }
  class Run~T~ {
    Value T
    Count int
  }
  MinStack *-- "2" Stack
  MinStack ..> Run
  SyncStack *-- MinStack
```

Mỗi kiểu thêm đúng một khả năng: lưu trữ, biết min, rồi an toàn khi chạy đồng thời.

## Stack phụ hoạt động thế nào

Stack phụ lưu từng giá trị nhỏ nhất kèm số lần gặp. Đỉnh của nó luôn là min hiện tại.

| Lệnh     | Stack chính (đỉnh bên phải) | Stack phụ    | Min |
| -------- | --------------------------- | ------------ | --- |
| `Push 5` | 5                           | 5 × 1        | 5   |
| `Push 3` | 5 3                         | 5 × 1, 3 × 1 | 3   |
| `Push 8` | 5 3 8                       | 5 × 1, 3 × 1 | 3   |
| `Push 3` | 5 3 8 3                     | 5 × 1, 3 × 2 | 3   |
| `Pop`    | 5 3 8                       | 5 × 1, 3 × 1 | 3   |
| `Pop`    | 5 3                         | 5 × 1, 3 × 1 | 3   |
| `Pop`    | 5                           | 5 × 1        | 5   |

Số 8 không cần ghi vào stack phụ. Nó nằm trên số 3, nên luôn bị lấy ra trước số 3 và không bao giờ có cơ hội là min.

## Đọc code theo thứ tự

Trong `server/internal/`:

1. `stack/stack.go`: stack generic trên slice.
2. `stack/minstack.go`: thêm stack phụ. Đây là phần chính của bài.
3. `stack/sync.go`: thêm khóa, sức chứa và ảnh chụp.
4. `race/race.go`: vì sao khóa từng method vẫn chưa đủ.
5. `stackapi/api.go`: một bộ handler generic dùng cho cả số và chữ.

Frontend: `web/src/App.tsx`, rồi `useStack.ts`.

## Quyết định thiết kế

**`Pop` trả `(T, bool)`, không panic.** Stack rỗng là chuyện bình thường, không phải lỗi lập trình. Cách này còn gộp "còn không?" và "lấy ra" vào một bước, nên dùng đúng được khi chạy đồng thời.

**Nhận hàm so sánh thay vì ràng buộc `cmp.Ordered`.** `cmp.Ordered` chỉ cho số và chuỗi. Hàm so sánh dùng được với struct, và đảo chiều nó thì có ngay stack biết max. Hàm phải nhất quán, giống yêu cầu của `slices.SortFunc`. Nếu hai phần tử so bằng nhau, `Min` trả phần tử được push trước.

**`Pop` xóa ô vừa lấy.** Slice chỉ ngắn lại chứ mảng bên dưới vẫn còn. Nếu không xóa, phần tử đã lấy ra vẫn bị giữ và bộ nhớ của nó không được thu hồi. Bản thân mảng không co lại, nên `SyncStack` giới hạn sức chứa.

**Tách khóa ra `SyncStack`.** Code chỉ có một goroutine dùng `MinStack` mà không tốn chi phí khóa. `SyncStack` không để lộ stack bên trong, nên không ai đi vòng qua khóa được.

**`Snapshot` chép mọi thứ trong một lần khóa.** Gọi `Peek`, `Min` và `Len` riêng lẻ có thể cho ba con số ở ba thời điểm khác nhau. `Snapshot` tốn O(n), nên chỉ dùng để hiển thị.

**Thí nghiệm tranh chấp ép lỗi xảy ra.** Các worker đợi nhau giữa bước kiểm tra và bước lấy. Nếu không đợi, lỗi chỉ xuất hiện thỉnh thoảng và khó thấy. `go test -race` không báo gì ở đây, vì mọi truy cập đều có khóa: đây là lỗi logic, không phải data race.

## Câu hỏi phỏng vấn có thể gặp

**Vì sao không chỉ lưu một biến `min`?** Khi min bị pop, ta phải biết min trước đó là gì. Chỉ có một biến thì phải duyệt lại cả stack, tức là O(n).

**Nén giá trị lặp có lợi gì?** Push một triệu số 0 thì stack phụ chỉ có một ô. Trường hợp xấu nhất vẫn là O(n), khi dãy push vào giảm dần.

**Đã khóa từng method, sao vẫn sai?** Khóa chỉ bảo vệ bên trong một method. Trong `if s.Len() > 0 { s.Pop() }`, goroutine khác có thể chen vào giữa. Cách sửa là đưa cả thao tác vào một method, như `Pop` trả thêm `ok`.

**Dùng `RWMutex` có nhanh hơn không?** Thường là không. `RWMutex` có lợi khi đọc nhiều hơn ghi và mỗi lần đọc đủ lâu. Ở đây `Peek` chỉ đọc một phần tử, còn `Push` và `Pop` đều là ghi. Hãy đo trước khi đổi.

**Stack lock-free thì sao?** Chỉ nên nghĩ tới khi đã đo và thấy khóa là chỗ nghẽn, vì nó khó viết đúng hơn nhiều. Treiber stack là danh sách liên kết, dùng compare-and-swap để đổi đỉnh. Lỗi kinh điển là ABA: đỉnh đổi từ A sang B rồi về A, nên phép so sánh tưởng không có gì thay đổi. Go có GC nên không gặp lỗi này nếu mỗi lần push tạo một node mới. Muốn có `Min`, mỗi node lưu luôn min từ nó xuống đáy.

**Muốn `Pop` chờ đến khi có dữ liệu?** Cần khi worker phải đợi việc thay vì hỏi đi hỏi lại. Dùng `sync.Cond`, hoặc channel nếu cần hủy bằng `context`. Nếu không bắt buộc LIFO, channel có buffer là đủ.

**Muốn dữ liệu còn sau khi khởi động lại?** Cần khi mất phần tử là mất việc thật. Ghi mỗi lệnh vào một file log trước khi đổi stack, rồi chạy lại log lúc khởi động. Nếu nhiều server cùng dùng một stack thì chuyển sang Redis hoặc database.

**Lệnh hết giờ chờ thì có nên gửi lại?** Không tự gửi lại: server có thể đã chạy lệnh đầu, và gửi lại sẽ push hoặc pop hai lần. Giao diện báo rõ là chưa chắc và tải lại stack để người dùng xem. Muốn gửi lại an toàn thì dùng `Idempotency-Key` như lab ngày 1.

**Thêm `Max`?** Thêm một stack phụ nữa với hàm so sánh đảo chiều. Nếu cần cả hai, tách stack phụ thành một kiểu riêng để dùng hai lần.

**Hai người cùng bấm Pop trên web?** Mỗi người nhận một phần tử khác nhau; nếu chỉ còn một phần tử, người đến sau được báo là stack rỗng. Trong API, `Pop` và `Snapshot` là hai lần khóa, nên stack trả về có thể đã gồm thay đổi của người kia, nhưng luôn là một trạng thái có thật. Vì vậy câu "Min đổi từ… thành…" so với những gì màn hình đang hiện, và có thể gồm cả thay đổi của người khác. Nếu cần đúng trạng thái ngay sau lệnh, thêm một method làm cả hai trong một lần khóa.
