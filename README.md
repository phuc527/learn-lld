# Low-Level Design: 28 ngày, mỗi ngày 1 lab

Mỗi ngày là một folder độc lập, gồm backend Go, frontend React + TypeScript, và README giải thích thiết kế. Dữ liệu lưu trong RAM, nên khởi động lại là về ban đầu.

## Chạy một lab

```bash
cd day-01-food-ordering
docker compose up --build
```

Mở http://localhost:3000. Mọi lab dùng chung cổng 3000, nên hãy chạy `docker compose down` trước khi sang lab khác.

## Cách học một ngày

1. Đọc phần **Đề bài** trong README của lab, tự phác các class và luồng chính.
2. Chạy lab và thử hết các luồng trên giao diện.
3. Đọc code theo thứ tự README gợi ý, rồi so với bản phác của bạn.

## Roadmap

Thứ tự giữ đúng như danh sách của neetcode.io. Ngày nào có link là đã có code.

### Tuần 1

| Ngày                              | Bài                                             | Công ty       | Trọng tâm                             |
| --------------------------------- | ----------------------------------------------- | ------------- | ------------------------------------- |
| [1](day-01-food-ordering)         | Design a Food Ordering and Delivery System      | BookMyShow    | State machine, Strategy, Observer     |
| [2](day-02-job-retry-api)         | Review a Job Submission and Retry API           | Apple         | Review code, idempotency, backoff     |
| [3](day-03-in-memory-file-system) | Design an In-Memory File System                 | Goldman Sachs | Composite, xử lý đường dẫn            |
| [4](day-04-music-player)          | Design a Music Player                           | Microsoft     | State, Strategy cho shuffle và repeat |
| [5](day-05-stack)                 | Design a Stack Class                            | TikTok        | Generics, min-stack, thread safety    |
| [6](day-06-twitter)               | Design Twitter                                  | Okta          | Fan-out, gộp feed bằng heap           |
| 7                                 | Design a Lazy Array with Cached Transformations | Databricks    | Lazy evaluation, memoize              |

### Tuần 2

| Ngày | Bài                                                       | Công ty   | Trọng tâm                          |
| ---- | --------------------------------------------------------- | --------- | ---------------------------------- |
| 8    | Design a Review Workflow State Machine                    | Linear    | Bảng transition, guard, audit log  |
| 9    | Design a Multithreaded Image Processing Job Service       | Anthropic | Worker pool, hủy job, backpressure |
| 10   | Design Annotated Employee, Department, and Address Models | Oracle    | Struct tag, reflection, validation |
| 11   | Design a Transaction Risk Scoring Engine                  | Ripple    | Rule engine, giải thích điểm       |
| 12   | Design a Notification System with Channel Preferences     | Amazon    | Strategy theo kênh, giờ yên lặng   |
| 13   | Design the Linux find Command                             | Amazon    | Specification, duyệt cây           |
| 14   | Design a Rule-Based Event Routing Engine                  | Amazon    | Cây điều kiện, độ ưu tiên          |

### Tuần 3

| Ngày | Bài                                       | Công ty   | Trọng tâm                               |
| ---- | ----------------------------------------- | --------- | --------------------------------------- |
| 15   | Design a Reusable Retry Mechanism in Java | Amazon    | Backoff, jitter, context (viết bằng Go) |
| 16   | Design a Poker Game                       | OpenAI    | So bài, vòng cược                       |
| 17   | Design a Tennis Scoring System            | Reddit    | State, deuce, tie-break                 |
| 18   | Design a Robot Simulator on a Grid        | Shopify   | Command, undo                           |
| 19   | Design a Jigsaw Puzzle                    | Asana     | Ghép cạnh, kiểm tra hoàn thành          |
| 20   | Design a Stock Trading Platform           | Angel One | Order book, ưu tiên giá rồi thời gian   |
| 21   | Design a Coupon and Discount Engine       | Amazon    | Chuỗi luật, cộng dồn, làm tròn tiền     |

### Tuần 4

| Ngày | Bài                                                    | Công ty       | Trọng tâm                                  |
| ---- | ------------------------------------------------------ | ------------- | ------------------------------------------ |
| 22   | Design a Product Return and Refund System              | Amazon        | State machine, hoàn tiền idempotent        |
| 23   | Design a Custom Pizza Ordering System                  | Amazon        | Builder, Decorator, tính giá               |
| 24   | Design a Ticket Reservation System with Expiring Holds | Amazon        | Giữ chỗ có hạn, chống đặt trùng            |
| 25   | Design a Hotel Vending Machine                         | Amazon        | State, tính tiền vào phòng                 |
| 26   | Design a Parking Lot                                   | Amazon        | Một tầng: cấp chỗ, vé, tính giá            |
| 27   | Design Parking System                                  | Goldman Sachs | Nhiều tầng và cổng, đặt trước, concurrency |
| 28   | Design a Movie Ticket Booking System like BookMyShow   | BookMyShow    | Tổng hợp: suất chiếu, giữ ghế, thanh toán  |
