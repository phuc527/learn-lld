# Ngày 6: Design Twitter

## Đề bài

Thiết kế một Twitter thu nhỏ:

- Đăng tweet, xóa tweet của mình.
- Follow và unfollow người khác.
- Xem feed: tweet của mình và của người mình follow, mới nhất trước, chia trang.

Ngoài phạm vi: đăng nhập, like, retweet, trả lời, ảnh, xếp hạng feed.

Câu hỏi chính của bài: **làm phần việc nặng lúc đăng, hay lúc đọc?** Lab cài cả hai cách để bạn so sánh.

## Chạy

```bash
docker compose up --build
```

Mở http://localhost:3000. Đổi giữa Pull và Push để xem feed giống nhau nhưng chi phí khác nhau. Chuyển sang Chi (được mọi người follow), đăng một tweet và xem Push phải ghi bao nhiêu hộp thư.

Chạy test trong PowerShell:

```powershell
docker run --rm -v "${PWD}/server:/src" -w /src golang:1.27 go test -race ./...
```

## Hai cách tạo feed

|                  | Pull (fan-out on read)                | Push (fan-out on write)                  |
| ---------------- | ------------------------------------- | ---------------------------------------- |
| Lúc đăng         | Ghi vào một danh sách, của tác giả    | Ghi vào hộp thư của mình và mọi follower |
| Lúc đọc          | Gộp danh sách của mọi người đã follow | Đọc thẳng hộp thư của mình               |
| Follow, unfollow | Không phải làm gì                     | Chép tweet cũ vào, hoặc gỡ ra            |
| Xóa tweet        | Xóa một chỗ                           | Gỡ khỏi mọi hộp thư                      |
| Bộ nhớ           | Mỗi tweet nằm ở một danh sách         | Mỗi tweet nằm ở nhiều hộp thư            |
| Chậm khi         | Một người follow rất nhiều người      | Một người có rất nhiều follower          |

## Mô hình

```mermaid
classDiagram
  class Service {
    accounts, tweets
    Post() Delete()
    SetFollow()
    Feed() People()
  }
  class account {
    User
    tweets []Tweet
    following, followers
  }
  class feedStrategy {
    <<interface>>
    posted() deleted()
    followed() unfollowed()
    page()
  }
  class pull {
    gộp bằng heap
  }
  class push {
    inboxes
  }
  Service o-- account
  Service --> feedStrategy
  feedStrategy <|.. pull
  feedStrategy <|.. push
  account o-- Tweet
```

## Đọc code theo thứ tự

Trong `server/internal/twitter/`:

1. `model.go`: dữ liệu, và các hàm cho danh sách đã sắp xếp.
2. `feed.go`: interface chung của hai cách tạo feed.
3. `pull.go`: gộp nhiều danh sách bằng heap. Đây là phần thuật toán của bài.
4. `push.go`: hộp thư, và mọi chỗ phải giữ cho nó đúng.
5. `service.go`: các quy tắc và khóa.
6. `feed_test.go`: chạy 5000 lệnh ngẫu nhiên và kiểm tra hai cách luôn cho cùng kết quả.

`http.go` là API, `seed.go` là dữ liệu mẫu. Frontend: `web/src/App.tsx`, rồi `Home.tsx` và `useFeed.ts`.

## Quyết định thiết kế

**Gộp bằng heap thay vì gom hết rồi sắp xếp.** Mỗi danh sách đã có thứ tự sẵn, nên chỉ cần so các tweet mới nhất của từng danh sách. Với `k` người và trang `n` tweet, chi phí là O(k + n log k), cộng một lần tìm nhị phân trong mỗi danh sách để biết bắt đầu từ đâu. Tổng số tweet của họ gần như không ảnh hưởng.

**So bằng ID, không so bằng giờ.** ID tăng dần theo thứ tự đăng. Giờ có thể trùng nhau, và có thể bị chỉnh lùi; khi đó phân trang sẽ sót hoặc lặp tweet.

**Phân trang bằng cursor.** Client gửi ID tweet cuối đã thấy. Nếu dùng số trang, một tweet mới đẩy mọi thứ xuống một dòng, và trang 2 lặp lại tweet cuối của trang 1. Cursor vẫn đúng khi chính tweet đó đã bị xóa, vì server chỉ tìm "các tweet có ID nhỏ hơn".

**Lấy dư một tweet.** Để biết còn trang sau hay không mà không phải đếm tất cả. Vì vậy một trang 10 tweet hiện chi phí nhiều hơn 10.

**Hai cách chạy song song trong cùng Service.** Làm vậy để so sánh và để test đối chiếu lẫn nhau. Hệ thống thật chỉ chọn một, hoặc kết hợp như bên dưới.

**`RWMutex` ở đây, `Mutex` ở lab 5.** Đọc feed là việc nhiều nhất và phải gộp nhiều danh sách, nên cho nhiều người đọc cùng lúc là có ích. Ở lab 5 mỗi lần đọc chỉ xem một phần tử, nên `RWMutex` thường không lợi gì.

**Tweet không đổi sau khi đăng.** Nhờ vậy trả con trỏ ra ngoài khóa vẫn an toàn. Nếu cho sửa tweet, phải trả bản sao.

**Xóa tweet không còn vẫn báo thành công.** Người dùng muốn tweet biến mất và nó đã biến mất, nên gửi lại sau khi mất mạng không gây lỗi.

**Giao diện không tự chèn tweet mới.** Nó hỏi server mỗi 5 giây và chỉ hiện nút "Có 2 tweet mới", để chỗ bạn đang đọc không bị đẩy đi.

**ID người dùng nằm trên URL** để bạn đổi vai cho dễ. Hệ thống thật phải lấy ID từ phiên đăng nhập, nếu không ai cũng đăng bài thay người khác được.

## Câu hỏi phỏng vấn có thể gặp

**Người có 50 triệu follower thì sao?** Push phải ghi 50 triệu hộp thư cho một tweet. Cách thường dùng là lai: push cho người thường, còn tweet của người nổi tiếng thì không ghi vào hộp thư mà gộp vào lúc đọc. Phần gộp chính là heap trong `pull.go`, với một danh sách là hộp thư và các danh sách còn lại là của người nổi tiếng. Phần khó là lúc một người vượt ngưỡng: phải quyết định các tweet cũ nằm ở đâu.

**Hộp thư phình to thì sao?** Chỉ giữ vài trăm tweet mới nhất, và bỏ qua người lâu không mở ứng dụng. Ai cuộn xa hơn hoặc quay lại thì tạo lại bằng pull.

**Fan-out có nên làm ngay trong lệnh đăng?** Không, nếu nhiều follower. Lưu tweet rồi trả lời ngay, còn việc ghi hộp thư đưa vào hàng đợi cho worker (như lab 2). Đổi lại follower thấy tweet trễ vài giây, và worker phải chịu được việc chạy lại.

**Nhiều server thì ID tăng dần thế nào?** Dùng ID kiểu Snowflake: thời gian, rồi số máy, rồi số đếm. ID gần đúng thứ tự thời gian, và không cần một bộ đếm chung.

**Xóa tweet mà không muốn sửa mọi hộp thư?** Để hộp thư chỉ chứa ID. Lúc đọc, tweet nào không còn thì bỏ qua, và đọc thêm cho đủ trang.

**Xếp hạng thay vì mới nhất trước?** Lấy vài trăm ứng viên bằng các cách trên, chấm điểm rồi sắp xếp. Khi đó cursor theo ID không còn đủ, vì điểm thay đổi theo thời gian; thường phải lưu lại kết quả của từng phiên đọc.

**Lệnh đăng bị hết giờ chờ thì sao?** Tweet có thể đã lên, nên giao diện giữ chữ đã gõ, báo rõ là chưa chắc và tải lại feed. Muốn gửi lại an toàn thì dùng `Idempotency-Key` như lab ngày 1.
