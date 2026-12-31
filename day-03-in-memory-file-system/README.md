# Ngày 3: Design an In-Memory File System

## Đề bài

Thiết kế một hệ thống file nằm hoàn toàn trong bộ nhớ:

- Tạo thư mục, kể cả các thư mục cha còn thiếu.
- Tạo, ghi đè và đọc file văn bản.
- Liệt kê thư mục, xem dung lượng của file và thư mục.
- Di chuyển hoặc đổi tên. Không ghi đè mục đã có.
- Xóa. Thư mục có nội dung chỉ bị xóa khi được yêu cầu rõ ràng.
- Nhiều người dùng cùng lúc mà cây không hỏng.

Ngoài phạm vi: quyền truy cập, symlink, file nhị phân, tìm kiếm (có ở ngày 13).

## Chạy

```bash
docker compose up --build
```

Mở http://localhost:3000. Thử chuyển `/tai-lieu` vào `/tai-lieu/ghi-chu/x` để thấy hệ thống chặn vòng lặp.

Chạy test trong PowerShell:

```powershell
docker run --rm -v "${PWD}/server:/src" -w /src golang:1.27 go test -race ./...
```

## Mô hình

```mermaid
classDiagram
  class node {
    <<interface>>
    size() int
    count() int
    height() int
  }
  class file {
    content string
  }
  class dir {
    children map
  }
  class FS {
    List() Read()
    Write() Mkdir()
    Move() Remove()
  }
  node <|.. file
  node <|.. dir
  dir o-- node : children
  FS *-- dir : root
```

## Đọc code theo thứ tự

Tất cả nằm trong `server/internal/fs/`:

1. `node.go`: mẫu Composite.
2. `path.go`: chuẩn hóa và kiểm tra đường dẫn.
3. `fs.go`: các lỗi, giới hạn, đọc và tìm mục.
4. `write.go`: ghi, tạo thư mục, di chuyển, xóa.
5. `http.go`: API và map lỗi sang mã HTTP.

Frontend: bắt đầu từ `web/src/App.tsx`.

## Quyết định thiết kế

**Composite chỉ chứa những gì cả hai loại đều làm được.** `size`, `count` và `height` có nghĩa với cả file lẫn thư mục. `content` và `children` thì không, nên chúng không nằm trong interface. Nếu đưa `addChild` vào `node`, `file` sẽ phải có một hàm chỉ để báo lỗi.

**Node không biết tên và cha của mình.** Tên là khóa trong map của cha. Nhờ vậy di chuyển một thư mục chỉ sửa hai khóa, không phải cập nhật từng node con. Trước đó vẫn phải duyệt nhánh một lần để kiểm tra độ sâu.

**Kiểm tra hết rồi mới sửa.** `Move` và `Mkdir` kiểm tra mọi điều kiện trước khi đổi cây. Khi có lỗi thì cây vẫn nguyên, không cần hoàn tác. Test `TestErrorsLeaveTreeUntouched` so sánh cả cây trước và sau.

**Bốn trường hợp dễ sót khi di chuyển:**

- Chuyển thư mục vào con của nó sẽ cắt cả nhánh khỏi gốc.
- So sánh đường dẫn theo từng tên, không theo chuỗi: `/docs2` không nằm trong `/docs`.
- Đích đã tồn tại thì báo lỗi, không ghi đè.
- Đích hợp lệ nhưng phần sâu nhất của nhánh có thể vượt giới hạn số tầng.

**`..` được xử lý theo mặt chữ.** `/khong-co/../a` là `/a`, dù `/khong-co` không tồn tại. Linux thì báo lỗi, vì nó đi qua từng thư mục thật. Cách theo mặt chữ đơn giản hơn và đủ dùng khi không có symlink.

**Đường dẫn file nằm trong query và body.** Nếu nằm trong URL, dấu `/` và `..` có thể bị proxy hoặc router tự chuẩn hóa trước khi tới code.

**Một `RWMutex` cho cả cây.** Nhiều người đọc cùng lúc, chỉ một người ghi. Khóa riêng từng thư mục cho phép ghi song song, nhưng `Move` phải khóa hai thư mục: hai lệnh di chuyển ngược chiều dễ chờ nhau mãi (deadlock).

**Có giới hạn cho mọi thứ.** 32 KB mỗi file, 1 MB tổng nội dung, 1000 node, 32 tầng. Không có giới hạn thì client có thể làm cạn RAM, và cây quá sâu làm hàm đệ quy tốn bộ nhớ.

## Câu hỏi phỏng vấn có thể gặp

**Dung lượng thư mục trong O(1)?** Lưu sẵn tổng ở mỗi thư mục và cập nhật ngược lên gốc sau mỗi lần ghi. Ghi cũng nhanh hơn hiện tại: chỉ tốn theo độ sâu, thay vì đếm lại cả cây để kiểm tra giới hạn. Đổi lại code phức tạp hơn, vì mọi thao tác phải giữ tổng luôn đúng, và `Move` phải trừ ở nhánh cũ rồi cộng ở nhánh mới.

**Hai người cùng sửa một file?** Hiện tại người lưu sau thắng. Nếu người kia đã xóa hoặc đổi tên file, bấm lưu sẽ tạo lại file ở đường dẫn cũ. Điều tương tự xảy ra khi lệnh đổi tên của chính bạn hết giờ chờ nhưng server vẫn làm xong. Để phát hiện xung đột, thêm số phiên bản cho file. Client gửi kèm phiên bản đã đọc, server từ chối nếu phiên bản đã đổi (HTTP có sẵn `ETag` và `If-Match`).

**Lưu xuống đĩa?** Ghi từng thao tác vào log trước khi sửa cây (write-ahead log), thỉnh thoảng chụp lại cả cây. Chỉ báo thành công khi log đã thật sự xuống đĩa (`fsync`). Khi khởi động, đọc bản chụp rồi chạy lại phần log sau đó.

**Muốn khóa chi tiết hơn?** Khóa theo từng thư mục, luôn lấy khóa theo một thứ tự cố định, và thêm một khóa chung cho việc di chuyển thư mục. Linux cũng dùng một khóa riêng cho việc đổi tên giữa hai thư mục.

**File lớn?** Chia nội dung thành các khối cố định thay cho một chuỗi, để ghi thêm vào cuối hoặc ghi đè một đoạn không phải sao chép tất cả. Nếu hay chèn vào giữa thì dùng rope hoặc piece table.
