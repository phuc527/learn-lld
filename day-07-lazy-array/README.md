# Ngày 7: Design a Lazy Array with Cached Transformations

## Đề bài

Thiết kế một mảng có phép `map` lười:

- `a.Map(f)` trả một array mới trong O(1), và chưa gọi `f` lần nào.
- Đọc một phần tử thì chỉ tính đúng phần tử đó.
- `a.Map(f).Map(g).IndexFunc(...)` dừng ở kết quả đầu tiên, không tính các phần tử phía sau.
- Phần tử đã tính thì được nhớ lại, không gọi hàm lần thứ hai.

Ngoài phạm vi: `filter`, dữ liệu vô hạn, tự viết hàm trên giao diện.

Câu hỏi chính của bài: **làm sao tính càng ít càng tốt, mà không bao giờ trả kết quả khác với cách tính ngay?**

## Chạy

```bash
docker compose up --build
```

Mở http://localhost:3000. Array `C` được tạo qua hai phép map, và chưa ô nào được tính. Bấm một ô "?" của `C`: ô cùng vị trí của `B` cũng hiện ra, vì `C` cần nó. Sau đó tìm một giá trị trong `C` và xem việc tính dừng ở đâu.

Chạy test trong PowerShell:

```powershell
docker run --rm -v "${PWD}/server:/src" -w /src golang:1.27 go test -race ./...
```

## Ví dụ từng bước

Nguồn là `A = [3, 1, 4, 1, 5, 9, 2, 6]`, rồi `B = A.Map(x × 2)` và `C = B.Map(x + 1)`.

| Lệnh            | Gọi hàm | Vì sao                                                   |
| --------------- | ------- | -------------------------------------------------------- |
| Tạo `B` và `C`  | 0       | `Map` chỉ ghi lại hàm và array cha                       |
| Tìm 9 trong `C` | 6       | Tính `C[0]`, `C[1]`, `C[2]`, mỗi phần tử qua hai hàm     |
| Tìm 9 lần nữa   | 0       | Cả ba phần tử đã được nhớ                                |
| Đọc `B[0]`      | 0       | Đã được nhớ khi tính `C[0]`                              |
| Đọc `C[7]`      | 2       | Chỉ tính phần tử 7, các phần tử từ 3 đến 6 vẫn chưa tính |

Nếu `Map` tính ngay thì riêng dòng đầu đã tốn 16 lần gọi hàm.

## Mô hình

```mermaid
flowchart LR
  A["A: dữ liệu nguồn"]
  B["B: hàm x × 2, bộ nhớ đệm"]
  C["C: hàm x + 1, bộ nhớ đệm"]
  D["D: hàm x mod 3, bộ nhớ đệm"]
  C -- "At(i) hỏi" --> B
  B -- "At(i) hỏi" --> A
  D -- "At(i) hỏi" --> B
```

Mũi tên đi từ con về cha: array con biết cha, array cha không biết con. `C` và `D` dùng chung những gì `B` đã nhớ.

## Đọc code theo thứ tự

1. `server/internal/lazy/lazy.go`: toàn bộ lời giải của bài, khoảng 100 dòng.
2. `server/internal/lazy/lazy_test.go`: cách kiểm tra rằng code thật sự lười.
3. `server/internal/workspace/workspace.go`: cây array cho giao diện, và phần đếm số lần gọi hàm.

`ops.go` là các phép biến đổi, `state.go` là dữ liệu trả cho giao diện, `http.go` là API. Frontend: `web/src/App.tsx`, rồi `ArrayRow.tsx` và `useArrays.ts`.

## Quyết định thiết kế

**Bộ nhớ đệm chỉ được cấp phát ở lần đọc đầu tiên.** Đây là chỗ dễ sai nhất. Nếu gọi `make([]cell, n)` ngay trong `Map` thì `Map` không gọi hàm nào, nhưng vẫn tốn O(n) để cấp phát. `sync.OnceValue` giữ cho việc cấp phát chỉ xảy ra một lần. Đổi lại, lần đọc đầu tiên tốn O(n) để cấp phát ở mỗi tầng, dù chỉ đọc một phần tử.

**Array không đổi, và `From` chép dữ liệu nguồn.** Nếu người gọi sửa slice gốc sau khi một nửa phần tử đã được nhớ, array sẽ trộn giá trị cũ với giá trị mới. Chép một lần O(n) lúc tạo là cái giá để không gặp lỗi đó. Bản chép là nông: nếu phần tử là con trỏ thì người gọi vẫn không được sửa thứ nó trỏ tới.

**Mỗi phần tử có khóa riêng.** Hai goroutine cùng đọc một phần tử thì hàm chỉ chạy một lần, người đến sau chờ. Hai phần tử khác nhau vẫn được tính song song. Các khóa không gây deadlock, vì luôn được lấy từ con lên cha. Điều kiện là hàm không đọc chính array mới, hay một array tạo ra từ nó.

**Không dùng `sync.Once` cho từng phần tử.** Nếu hàm bị panic, `sync.Once` vẫn coi là đã xong, và lần đọc sau nhận giá trị rỗng như thể đó là kết quả. Ở đây `done` chỉ được bật sau khi hàm chạy xong, nên lần sau sẽ tính lại.

**Cờ `done` riêng, không dùng giá trị rỗng để đánh dấu.** 0 là một kết quả hợp lệ. Nếu coi 0 là "chưa tính" thì các phần tử bằng 0 bị tính lại mãi.

**`IndexFunc` nhận hàm so sánh, giống `slices.IndexFunc`.** Nhờ vậy `T` có thể là kiểu bất kỳ, kể cả kiểu không so sánh được bằng `==`.

**`Map` là method có kiểu riêng.** `Map` đổi được kiểu, ví dụ từ `int` sang `string`. Go 1.27 cho method có type parameter của chính nó; ở các bản Go không cho điều này, phải viết thành hàm `Map(a, f)`.

**`Workspace` vẫn có một khóa chung.** `lazy.Array` không cần nó, nhưng danh sách array thì cần, vì tab này có thể đang đọc lúc tab kia thêm hoặc bỏ array. Khóa chung còn giúp số lần gọi hàm báo ra đúng là của lệnh đó.

**Các lệnh đọc dùng `POST`.** Thường thì đọc là `GET`. Nhưng ở lab này việc đọc làm đổi những ô mà giao diện đang hiển thị và bộ đếm, nên không được để trình duyệt tự gọi lại hay lưu kết quả.

## Câu hỏi phỏng vấn có thể gặp

**Nhớ ở mọi tầng, hay chỉ tầng cuối?** Lab nhớ ở mọi tầng, để các nhánh dùng chung kết quả của cha. Đổi lại, `k` tầng của `n` phần tử tốn O(n × k) bộ nhớ, ngay từ lần đọc phần tử đầu tiên. Có thể chia bộ nhớ đệm thành từng khối nhỏ và chỉ cấp phát khối được đọc. Nếu các tầng giữa không ai đọc trực tiếp, có thể gộp các hàm thành một và chỉ nhớ ở tầng cuối. Cách trung gian là để người gọi chọn, như `cache()` của Spark.

**Chuỗi `map` rất dài thì sao?** `At` gọi đệ quy qua từng tầng. Go tự nới stack nên 10.000 tầng vẫn chạy (có test), nhưng vài triệu tầng thì chạm giới hạn stack và cả chương trình dừng, không `recover` được. Ngôn ngữ có stack cố định còn tràn sớm hơn. Khi cần chuỗi dài như vậy, giữ một danh sách hàm và chạy bằng vòng lặp.

**Tìm cùng một array nhiều lần, có nhanh hơn được không?** Bộ nhớ đệm bỏ được việc gọi hàm, nhưng mỗi lần tìm vẫn duyệt O(n). Có thể thêm một `map[T]int` ghi vị trí đầu tiên của từng giá trị, và nhớ đã duyệt tới đâu. Lần sau tra map trước, không có mới duyệt tiếp từ chỗ dừng. Cách này cần `T` so sánh được bằng `==`.

**Hàm có tác dụng phụ thì sao?** Không nên dùng với `Map` lười. Hàm chạy muộn hơn chỗ viết ra nó, có thể theo thứ tự bất kỳ, hoặc không bao giờ chạy. Hàm phụ thuộc vào giờ hay số ngẫu nhiên thì giá trị bị giữ nguyên từ lần đọc đầu.

**Hàm có thể trả lỗi thì sao?** Đổi `At` thành `(T, error)`, rồi quyết định có nhớ lỗi không. Lỗi do dữ liệu thì nhớ được, lỗi tạm thời như mất mạng thì không nên.

**Thêm `filter` thế nào?** Khó hơn nhiều, vì chưa duyệt thì chưa biết độ dài, và cũng chưa biết phần tử thứ `i` nằm ở đâu trong array cha. Muốn đọc phần tử `i` phải duyệt cha từ đầu cho tới khi có đủ `i + 1` phần tử thỏa điều kiện. Vì vậy `filter` nên trả một kiểu khác, đọc tuần tự, không có `Len` trong O(1).

**Array cha có được giải phóng không?** Không, chừng nào còn array con, vì con giữ tham chiếu tới cha. Có thể đếm số phần tử đã tính, và khi đủ `n` thì con bỏ tham chiếu đó. Việc bỏ phải đồng bộ với các goroutine đang đọc.

**Khóa mỗi phần tử có đắt không?** Mỗi phần tử tốn thêm bộ nhớ cho khóa và cờ `done`, và mỗi lần đọc phải lấy khóa. Nếu hàm rất rẻ, tính thẳng có thể nhanh hơn nhớ. Nếu chỉ một goroutine dùng thì bỏ khóa. Nếu chấp nhận thỉnh thoảng tính trùng, dùng `atomic.Pointer` cho mỗi phần tử để đọc không cần khóa.

**Làm sao test được là code lười?** So kết quả thôi không đủ, vì cách tính ngay cũng cho kết quả đúng. Phải đếm số lần gọi hàm sau từng bước, và đo bộ nhớ mà `Map` cấp phát. Ngoài ra, một test chạy lệnh ngẫu nhiên và so với cách tính ngay để bắt lỗi sai kết quả.
