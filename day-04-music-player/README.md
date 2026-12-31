# Ngày 4: Design a Music Player

## Đề bài

Thiết kế một trình phát nhạc:

- Phát, tạm dừng, dừng, bài sau, bài trước, tua.
- Hàng đợi: thêm bài, xóa bài, chọn một bài để phát. Một bài có thể được thêm nhiều lần.
- Trộn bài (shuffle) mà không làm đổi bài đang nghe.
- Lặp lại: không lặp, cả hàng đợi, hoặc một bài.
- Hết bài thì tự chuyển.

Ngoài phạm vi: nhiều playlist, tài khoản, upload nhạc, tìm kiếm.

Có một player chạy trên server và mọi tab cùng điều khiển nó, giống một chiếc loa có nhiều remote. Mỗi trình duyệt phát tiếng theo trạng thái của player đó.

## Chạy

```bash
docker compose up --build
```

Mở http://localhost:3000 và bấm "Phát". Thử mở thêm một tab, rồi tạm dừng ở tab này và xem tab kia. Bấm "Tắt tiếng trên máy này" ở một tab nếu bị vọng tiếng.

Chạy test trong PowerShell:

```powershell
docker run --rm -v "${PWD}/server:/src" -w /src golang:1.27 go test -race ./...
```

## Mô hình

```mermaid
classDiagram
  class Player {
    queue []Item
    order []Item
    current int
    status Status
    offset, since
    Play() Pause() Stop()
    Next() Previous() Seek()
    Add() Remove() SetModes()
  }
  class Item {
    ID int
    Track
  }
  class repeatRule {
    onEnd moveFunc
    onNext moveFunc
    onPrevious moveFunc
  }
  class arrange {
    <<function>>
    inOrder
    shuffled
  }
  class Library {
    Tracks() Find()
  }
  Player o-- Item
  Player ..> repeatRule : chọn bài kế
  Player ..> arrange : sắp thứ tự phát
  Player --> Library
```

```mermaid
stateDiagram-v2
  [*] --> stopped
  stopped --> playing : Play
  playing --> paused : Pause
  paused --> playing : Play
  playing --> stopped : Stop, hết danh sách
  paused --> stopped : Stop, hết danh sách
```

## Đọc code theo thứ tự

Trong `server/internal/player/`:

1. `rules.go`: hai Strategy, cho repeat và shuffle.
2. `player.go`: dữ liệu, cách tính vị trí phát, và `catchUp`.
3. `commands.go`: từng lệnh của người dùng.
4. `http.go`: API và map lỗi sang mã HTTP.

`server/internal/library/` tạo âm thanh cho bài mẫu. Nó không thuộc phần thiết kế, có thể bỏ qua.

Frontend: `web/src/App.tsx`, rồi `usePlayer.ts` (hỏi server, gửi lệnh) và `useAudio.ts` (cho thẻ `<audio>` chạy theo).

## Quyết định thiết kế

**Không đếm giây.** Player chỉ nhớ "đang ở giây thứ mấy vào lúc nào", và tính vị trí khi có người hỏi. Nếu dùng goroutine đếm giờ thì phải dừng và chạy lại nó ở mỗi lệnh tua, tạm dừng, đổi bài, và test phải chờ thật. Ở đây test dùng đồng hồ giả.

**Mọi lệnh đi qua `do`.** Hàm này khóa, gọi `catchUp` để chuyển qua các bài đã hết, rồi mới chạy lệnh. Không lệnh nào có thể quên bước đó và thao tác nhầm lên bài đã hết.

**Bỏ qua các vòng giống nhau.** Nếu đang lặp và nhiều ngày không ai mở trang, đi qua từng bài sẽ rất lâu. Sau một vòng trọn vẹn, `catchUp` lấy phần dư của thời gian còn lại.

**Repeat phân biệt "bài tự hết" với "bấm bài sau".** Đây là lỗi hay gặp: nếu dùng chung một quy tắc, chế độ lặp một bài sẽ làm nút "Bài sau" mất tác dụng. Mỗi kiểu lặp là một dòng trong bảng `repeatRules`, nên thêm kiểu mới không phải sửa `Player`.

**Shuffle là một hoán vị, không phải chọn ngẫu nhiên từng bài.** Chọn ngẫu nhiên có thể phát trùng, và "Bài trước" không biết phải lùi về đâu. Player giữ hai danh sách: `queue` là thứ tự thêm vào, `order` là thứ tự phát. Tắt shuffle thì `order` lấy lại từ `queue`. Nếu bạn chọn thẳng một bài ở giữa danh sách, "Bài trước" lùi theo `order`, không theo lịch sử đã nghe.

**Mỗi mục trong hàng đợi có ID riêng.** Dùng ID bài hát hoặc vị trí trong danh sách đều sai: một bài có thể xuất hiện hai lần, còn vị trí thì đổi khi người khác xóa bài.

**Lệnh tua gửi kèm ID mục.** Nếu bài đã chuyển trong lúc lệnh đang trên đường, server từ chối thay vì tua nhầm bài mới.

**Dùng enum cho trạng thái, không dùng State pattern.** Chỉ có ba trạng thái, và phần lớn lệnh chạy giống nhau ở cả ba. Tách thành ba class sẽ có nhiều hàm lặp lại.

## Câu hỏi phỏng vấn có thể gặp

**Khi nào nên dùng State pattern?** Khi nhiều lệnh có hành vi khác hẳn nhau theo trạng thái, ví dụ thêm "đang tải", "đang quảng cáo" (cấm tua, cấm chuyển bài), "mất mạng". Lúc đó mỗi hàm sẽ có một `switch` dài, và gom theo trạng thái dễ đọc hơn.

**Trộn lại sau mỗi vòng lặp?** Hiện tại các vòng dùng cùng một thứ tự. Nếu muốn trộn lại, làm khi `catchUp` hoặc `Next` quay về đầu, và tránh để bài vừa phát xong đứng đầu vòng mới. Khi đó các vòng không còn giống nhau, nhưng vẫn bỏ qua được các vòng trọn vẹn vì tổng thời lượng không đổi.

**Nhiều người dùng?** Mỗi phiên có một `Player` riêng, giữ trong map theo ID phiên. `Library` dùng chung vì nó chỉ đọc. Cần xóa các phiên lâu không dùng.

**Các thiết bị phát khớp nhau hơn?** Client đang hỏi mỗi giây và chỉ chỉnh khi lệch quá nửa giây. Muốn nhanh hơn, server đẩy thay đổi qua SSE hoặc WebSocket. Muốn khớp hơn, client đo độ trễ mạng rồi trừ đi, và chỉnh nhẹ tốc độ phát thay vì nhảy vị trí.

**Bấm "Bài sau" đúng lúc bài vừa hết?** Player tự chuyển, rồi lệnh lại chuyển thêm một bài nữa. Cách sửa giống lệnh tua: gửi kèm ID mục đang thấy, và bỏ qua nếu nó đã đổi.

**Thêm nguồn nhạc khác?** Player chỉ cần `Find` và thời lượng của bài. Khi có nguồn thứ hai, tách phần đó thành interface để Spotify hay file trên máy đều dùng được.
