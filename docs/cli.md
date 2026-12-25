# Lệnh kyuc

File này sinh từ `kyuc <lệnh> --help` bằng `make docs-cli`, không sửa tay.

```text
Lưu và tìm lại lịch sử chat, quyết định của mọi agent trên máy

Cách dùng: kyuc <LỆNH> [CỜ]

Tìm và đọc lại:
  search      Tìm trong lịch sử chat, commit và quyết định
  find        Tìm nhanh theo từ khoá bằng Meilisearch
  ask         Trả lời câu hỏi từ lịch sử, kèm ref đoạn chat gốc
  show        Mở đoạn chat quanh một ref, hoặc cả phiên
  sessions    Liệt kê phiên chat, mới nhất trước
  tree        Xem cây phiên: agent nào gọi agent nào
  blame       Xem vì sao dòng code có mặt: bạn đã yêu cầu gì, agent đã quyết định gì
  range       Xem mọi thứ giữa 2 commit: commit, file, quyết định, phiên chat
  web         Mở trang web để xem trực quan
  sql         Truy vấn SQL chỉ đọc, trên dữ liệu của máy này

Quyết định:
  decide      Ghi một quyết định đã chốt
  decisions   Liệt kê quyết định còn hiệu lực

Quản lý dữ liệu:
  project     Xem, gộp, tách, đổi tên dự án
  config      Ghi nhớ thư mục nào thuộc dự án nào, tự gộp trên mọi máy
  sync        Đồng bộ hai chiều với kyuc trên máy khác
  push        Đẩy lịch sử máy này lên server trung tâm
  export      Xuất dữ liệu ra file .jsonl.gz
  import      Nạp file đã xuất
  archive     Ẩn một phiên khỏi tìm kiếm, vẫn giữ dữ liệu
  unarchive   Đưa phiên đã lưu trữ trở lại
  forget      Xem trước hoặc xoá hẳn một phiên, một quyết định
  prune       Xem trước hoặc xoá hẳn các phiên cũ
  redact      Che lại secret trong dữ liệu đã lưu theo luật hiện tại

Cài đặt và vận hành:
  status      Xem số liệu, dung lượng, tình trạng nền
  install     Kết nối với Claude, Codex, agy và chạy nền
  login       Đăng ký máy này với server trung tâm
  logout      Thu hồi token của máy này và thôi dùng server trung tâm
  token       Xem, tạo, thu hồi token đăng nhập server trung tâm
  server      Xem, bật, tắt server trung tâm trên máy này
  uninstall   Gỡ kết nối và tiến trình nền, giữ dữ liệu
  update      Kiểm tra hoặc cài bản mới từ GitHub
  lang        Xem hoặc đổi ngôn ngữ của kyuc
  model       Tải model embedding và Meilisearch, bật model GPU
  serve       Chạy tiến trình nền ở cửa sổ này
  mcp         Chạy MCP server qua stdio cho agent

Cờ:
  -h, --help     In hướng dẫn; dùng được sau mọi lệnh
  -V, --version  In phiên bản

Kết quả in ra stdout, thông báo và lỗi in ra stderr.
Mã thoát: 0 thành công, 1 lỗi khi chạy, 2 gọi sai cú pháp.
```

## Tìm và đọc lại

### kyuc search

```text
Tìm trong lịch sử chat, commit và quyết định

Cách dùng: kyuc search [CỜ] <CÂU HỎI>...

Tham số:
  <CÂU HỎI>...  Từ cần tìm, "cụm", và bộ lọc như agent:claude

Cờ:
      --agent <AGENT>    Chỉ agent này: claude, codex hoặc agy
      --all              Ở mọi dự án
      --file <FILE>      Chỉ phiên từng sửa file này
      --from <LÚC>       Từ lúc này: 2026-11-01, 7d, yesterday
      --json             In kết quả dạng JSON
  -n, --limit <N>        Tối đa n kết quả, nhiều nhất 100 [mặc định: 10]
      --local            Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm
  -p, --project <DỰ ÁN>  Trong dự án này (tên hoặc đường dẫn); bỏ trống là dự án của thư mục hiện tại
      --role <AI>        Chỉ lời của ai, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời), decision, commit, tool; bỏ trống là mọi loại trừ tool
      --session <PHIÊN>  Chỉ trong phiên này
      --to <LÚC>         Đến hết lúc này
  -h, --help             In hướng dẫn này

Mặc định tìm trong dự án của thư mục hiện tại, đoạn khớp nhiều từ và gần nghĩa hơn đứng trước; quyết định, lời bạn và commit message được ưu tiên hơn lời agent. Viết có dấu thì mới tìm theo ngữ nghĩa; không phân biệt hoa thường.

  "nguyên cụm"          phải có đúng cụm này, theo thứ tự
  -"cụm"                bỏ đoạn có cụm này
  project:TÊN           trong dự án này
  agent:claude          claude, codex hoặc agy
  role:user             user (bạn), agent (mọi lời agent), assistant, decision, commit, tool; nhiều loại cách nhau dấu phẩy
  title:TỪ              tiêu đề phiên hoặc quyết định có từ này
  file:ĐƯỜNG_DẪN        phiên từng sửa file này
  wrote:FILE#L10-L20    phiên đã viết ra các dòng hiện có của file
  session:REF           trong một phiên
  after:7d              từ lúc đó; nhận 12h, 7d, 2w, 3mo, 2026-11-01, 2026-11, today, yesterday
  before:2026-11-01     trước lúc đó
  during:2026-11        trong khoảng đó
  is:archived           phiên đã lưu trữ

Thêm - trước bộ lọc để loại trừ, ví dụ -agent:codex (trừ bộ lọc thời gian). Giá trị có dấu cách thì đặt trong ngoặc kép: title:"hoá đơn". Chỉ có bộ lọc, không có từ nào, thì in tin mới nhất trước.

Ví dụ:
  kyuc search "vì sao bỏ squash merge"
  kyuc search --all '"tailscale" after:3mo'
  kyuc search 'wrote:scripts/ship.sh#L20-L40'
```

### kyuc find

```text
Tìm nhanh theo từ khoá bằng Meilisearch

Cách dùng: kyuc find [CỜ] <TỪ KHOÁ>...

Tham số:
  <TỪ KHOÁ>...  Từ cần tìm, "cụm", và mọi bộ lọc của kyuc search

Cờ:
      --agent <AGENT>    Chỉ agent này: claude, codex hoặc agy
      --all              Ở mọi dự án
      --file <FILE>      Chỉ phiên từng sửa file này
      --from <LÚC>       Từ lúc này: 2026-11-01, 7d, yesterday
      --json             In kết quả dạng JSON
  -n, --limit <N>        Tối đa n kết quả, nhiều nhất 100 [mặc định: 10]
      --local            Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm
  -p, --project <DỰ ÁN>  Trong dự án này (tên hoặc đường dẫn); bỏ trống là dự án của thư mục hiện tại
      --role <AI>        Chỉ lời của ai, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời), decision, commit, tool; bỏ trống là mọi loại trừ tool
      --session <PHIÊN>  Chỉ trong phiên này
      --to <LÚC>         Đến hết lúc này
  -h, --help             In hướng dẫn này

Dùng khi biết từ cần tìm: tên riêng, mã, tên file, thông báo lỗi. Chấp nhận gõ sai, thiếu dấu, gõ dở từ cuối. Không tìm theo nghĩa; hỏi theo ý thì dùng kyuc search.

Mặc định tìm trong dự án của thư mục hiện tại. Đoạn khớp nhiều từ hơn đứng trước; khớp ngang nhau thì quyết định, rồi lời bạn và commit message, rồi lời agent. Tin mới có mặt sau khoảng 15 giây. Meilisearch chưa cài, đang tắt hoặc tiến trình nền không chạy thì tìm bằng SQLite và báo rõ.

Ví dụ:
  kyuc find tailscale serve
  kyuc find "deploi oracel"
  kyuc find --all '"không tìm thấy" role:user after:1mo'
  kyuc find role:commit hoá đơn
```

### kyuc ask

```text
Trả lời câu hỏi từ lịch sử, kèm ref đoạn chat gốc

Cách dùng: kyuc ask [CỜ] <CÂU HỎI>...

Tham số:
  <CÂU HỎI>...  Câu hỏi; dùng được mọi bộ lọc của kyuc search

Cờ:
      --agent <AGENT>    Chỉ agent này: claude, codex hoặc agy
      --all              Ở mọi dự án
      --file <FILE>      Chỉ phiên từng sửa file này
      --from <LÚC>       Từ lúc này: 2026-11-01, 7d, yesterday
  -n, --limit <N>        Trả lời từ tối đa n đoạn chat [mặc định: 12]
      --local            Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm
  -p, --project <DỰ ÁN>  Trong dự án này (tên hoặc đường dẫn); bỏ trống là dự án của thư mục hiện tại
      --role <AI>        Chỉ lời của ai, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời), decision, commit, tool; bỏ trống là mọi loại trừ tool
      --session <PHIÊN>  Chỉ trong phiên này
      --to <LÚC>         Đến hết lúc này
  -h, --help             In hướng dẫn này

Gửi các đoạn tìm được cho lệnh ask_command trong cấu hình (mặc định là Claude Haiku). Chỉ trả lời về việc đã qua, không làm việc mới.

Ví dụ:
  kyuc ask "đã chốt cách deploy thế nào?"
```

### kyuc show

```text
Mở đoạn chat quanh một ref, hoặc cả phiên

Cách dùng: kyuc show [CỜ] [REF]

Tham số:
  <REF>  claude:75ad04d0#112 là tin số 112, claude:75ad04d0 là cả phiên; id viết tắt được nếu không trùng

Cờ:
      --current            Phiên Claude Code đang chạy lệnh này
      --format <KIỂU>      Kiểu xem: prose, steps, full, raw hoặc outline [mặc định: prose]
      --json               In kết quả dạng JSON
      --local              Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm
      --max <KÝ TỰ>        Dừng trước khi vượt số ký tự này và in lệnh xem trang tiếp theo
  -m, --messages <KHOẢNG>  Khoảng tin, ví dụ 1-40
      --role <AI>          Chỉ lời của ai, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời), decision, tool
  -w, --width <KÝ TỰ>      Cắt mỗi tin ở số ký tự này
  -h, --help               In hướng dẫn này

Kiểu xem (--format):
  prose    lời người dùng và agent
  steps    thêm lệnh agent đã chạy, bỏ kết quả của tool
  full     thêm input và output của tool, phần dài bị cắt
  raw      như full nhưng không cắt, đọc lại từ log gốc của agent
  outline  chỉ các yêu cầu, quyết định và file đã sửa

Ví dụ:
  kyuc show claude:75ad04d0#112
  kyuc show 75ad04d0 --format steps --max 25000
  kyuc show 75ad04d0 --format raw > phien.txt
  kyuc show claude:75ad04d0 --format outline
  kyuc show claude:75ad04d0 --role user
  kyuc show claude:75ad04d0 -m 1-40 --format full
```

### kyuc sessions

```text
Liệt kê phiên chat, mới nhất trước

Cách dùng: kyuc sessions [CỜ]

Cờ:
      --agent <AGENT>    Chỉ agent này: claude, codex hoặc agy
      --all              Ở mọi dự án
      --archived         Chỉ phiên đã lưu trữ
      --children         Kèm phiên con do agent khác gọi
      --from <LÚC>       Từ lúc này: 2026-11-01, 7d, yesterday
      --json             In kết quả dạng JSON
  -n, --limit <N>        Tối đa n phiên [mặc định: 30]
      --local            Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm
  -p, --project <DỰ ÁN>  Trong dự án này (tên hoặc đường dẫn); bỏ trống là dự án của thư mục hiện tại
      --to <LÚC>         Đến hết lúc này
  -h, --help             In hướng dẫn này

Ví dụ:
  kyuc sessions --all --agent codex --from 7d
```

### kyuc tree

```text
Xem cây phiên: agent nào gọi agent nào

Cách dùng: kyuc tree [CỜ] [REF]

Tham số:
  <REF>  claude:75ad04d0#112 là tin số 112, claude:75ad04d0 là cả phiên; id viết tắt được nếu không trùng

Cờ:
      --json   In kết quả dạng JSON
      --local  Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm
  -h, --help   In hướng dẫn này

In từ phiên gốc xuống. Bỏ trống ref thì lấy phiên hiện tại khi chạy trong Claude Code.
```

### kyuc blame

```text
Xem vì sao dòng code có mặt: bạn đã yêu cầu gì, agent đã quyết định gì

Cách dùng: kyuc blame [CỜ] <FILE>[:DÒNG[-DÒNG]]

Tham số:
  <FILE>  File cần xem, tính từ thư mục hiện tại

Cờ:
      --format <KIỂU>  Kiểu xem: outline, prose hoặc full; bỏ trống thì chỉ rõ dòng là prose, cả file là outline
      --json           In kết quả dạng JSON
  -L, --lines <DÒNG>   Các dòng cần xem như git blame -L: 40,60 hoặc 40,+20
      --local          Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm
      --role <AI>      Chỉ lời của ai, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời), decision; có cờ này thì kiểu xem là prose
  -h, --help           In hướng dẫn này

Dòng khớp với phần agent đã ghi thì chỉ đúng lần sinh ra nó. Không khớp thì đoán theo giờ commit và ghi rõ là đoán.

Kiểu xem (--format):
  outline  từng đoạn dòng và yêu cầu ngắn gọn
  prose    gom theo yêu cầu: lời bạn, đề xuất bạn đã duyệt, lời agent có nhắc tới đoạn code, quyết định
  full     như prose, không cắt

Ví dụ:
  kyuc blame scripts/ship.sh:28
  kyuc blame -L 40,60 internal/store/store.go
  kyuc blame scripts/ship.sh:28 --role user
  kyuc blame scripts/ship.sh:28 --role agent,decision
  kyuc blame scripts/ship.sh --format prose
```

### kyuc range

```text
Xem mọi thứ giữa 2 commit: commit, file, quyết định, phiên chat

Cách dùng: kyuc range [CỜ] <TỪ>[..<ĐẾN>]

Tham số:
  <TỪ>[..<ĐẾN>]  Hash, tag hoặc branch, commit cũ đứng trước; bỏ trống ĐẾN thì lấy HEAD. Viết <TỪ> <ĐẾN> cũng được

Cờ:
      --format <KIỂU>   Kiểu xem: outline, prose hoặc full; bỏ trống là outline, có --role thì là prose
      --json            In kết quả dạng JSON
      --local           Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm
  -C, --repo <THƯ MỤC>  Thư mục của repo git [mặc định: .]
      --role <AI>       Chỉ lời của ai, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời), decision, tool
  -w, --width <KÝ TỰ>   Cắt mỗi tin ở số ký tự này, với prose và full
  -h, --help            In hướng dẫn này

Lấy các phiên có tin từ lúc viết commit TỪ đến lúc commit ĐẾN vào nhánh: phiên của dự án này, phiên con của chúng, và phiên ở dự án khác có sửa file hoặc commit vào đây. Bỏ qua phiên đã lưu trữ.

Kiểu xem (--format):
  outline  commit, file, quyết định, yêu cầu của từng phiên
  prose    thêm toàn bộ lời người dùng và agent
  full     thêm lệnh, output của tool, và diff

Có --role thì chỉ in commit và lời của người được chọn, bỏ danh sách file và diff.

Ví dụ:
  kyuc range v0.1.0..v0.2.0
  kyuc range HEAD~5
  kyuc range v0.1.0..v0.2.0 --role user
  kyuc range v0.1.0..v0.2.0 --role agent,decision
  kyuc range a27a3e7..HEAD --format full > giua-2-commit.txt
```

### kyuc web

```text
Mở trang web để xem trực quan

Cách dùng: kyuc web [CỜ]

Cờ:
      --host <ĐỊA CHỈ>  Địa chỉ để máy khác mở được, ví dụ IP Tailscale hoặc IP LAN của máy này [mặc định: 127.0.0.1]
      --local           Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm
      --no-open         Không tự mở trình duyệt
      --port <CỔNG>     Dùng cổng này; bỏ trống thì chọn ngẫu nhiên lần đầu rồi nhớ lại
  -h, --help            In hướng dẫn này

Chỉ đọc. Đã đăng nhập server trung tâm thì xem dữ liệu của mọi máy, còn commit và diff lấy từ repo trên máy này. Xem hoạt động theo ngày, danh sách commit, mọi thứ giữa 2 commit trên trục thời gian, phiên chat, quyết định, tìm kiếm. Link in ra có khoá riêng. Dùng --host thì chỉ nên chọn mạng bạn tin (Tailscale, LAN), vì kết nối là http.

Ví dụ:
  kyuc web
  kyuc web --host 100.64.0.1
```

### kyuc sql

```text
Truy vấn SQL chỉ đọc, trên dữ liệu của máy này

Cách dùng: kyuc sql [CỜ] <CÂU SQL>

Tham số:
  <CÂU SQL>  Bảng và view: v_messages, v_decisions, sessions, edits…

Cờ:
      --json  In kết quả dạng JSON
  -h, --help  In hướng dẫn này

Có thêm hàm fold(x) để so sánh không dấu, không phân biệt hoa thường.

Ví dụ:
  kyuc sql "select agent, count(*) from sessions group by 1"
```

## Quyết định

### kyuc decide

```text
Ghi một quyết định đã chốt

Cách dùng: kyuc decide [CỜ] <VẤN ĐỀ> --choice <CHỌN>

Tham số:
  <VẤN ĐỀ>  Vấn đề cần quyết, một dòng

Cờ:
      --choice <CHỌN>    Đã chọn gì (bắt buộc)
      --ref <REF>        Ref đoạn chat gốc; bỏ trống thì tự tìm phiên hiện tại
      --rejected <LOẠI>  Phương án đã loại và lý do loại
      --replaces <ID>    ID quyết định cũ bị thay
      --why <LÝ DO>      Lý do chính
  -h, --help             In hướng dẫn này

Tự gắn với đoạn chat hiện tại. Quyết định đứng cao hơn khi tìm kiếm.

Ví dụ:
  kyuc decide "Hàng đợi" --choice "NATS" --why "đã có sẵn" --rejected "Redis: thêm một dịch vụ"
```

### kyuc decisions

```text
Liệt kê quyết định còn hiệu lực

Cách dùng: kyuc decisions [CỜ]

Cờ:
      --all              Ở mọi dự án
      --json             In kết quả dạng JSON
  -n, --limit <N>        Tối đa n quyết định [mặc định: 50]
      --local            Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm
      --old              Kèm quyết định đã bị thay
  -p, --project <DỰ ÁN>  Trong dự án này (tên hoặc đường dẫn); bỏ trống là dự án của thư mục hiện tại
      --role <AI>        Kèm lời của ai đã dẫn tới quyết định, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời)
  -h, --help             In hướng dẫn này

Có --role thì in kèm lời đã dẫn tới từng quyết định.

Ví dụ:
  kyuc decisions --role user
  kyuc decisions --role agent
```

## Quản lý dữ liệu

### kyuc project

```text
Xem, gộp, tách, đổi tên dự án

Cách dùng: kyuc project [CỜ] [merge|split|rename] ...

Tham số:
  (bỏ trống)            Liệt kê, gợi ý gộp khi cùng git remote
  merge <GIỮ> <GỘP>...  Gộp các dự án sau vào dự án đầu
  merge --same-name     Gộp mọi dự án trùng tên; cùng tên mà khác git remote thì bỏ qua và báo
  split <ĐƯỜNG DẪN>     Tách một đường dẫn ra lại thành dự án riêng
  rename <DỰ ÁN> <TÊN>  Đổi tên hiển thị

Cờ:
      --json       In kết quả dạng JSON
      --same-name  Dùng với merge: gộp mọi dự án trùng tên, trừ khi khác git remote
  -h, --help       In hướng dẫn này

Dự án là tên, đường dẫn trên máy này, hoặc host:đường/dẫn của máy khác.

Ví dụ:
  kyuc project merge ~/shop server2:/var/www/shop
```

### kyuc config

```text
Ghi nhớ thư mục nào thuộc dự án nào, tự gộp trên mọi máy

Cách dùng: kyuc config [CỜ] [project [<DỰ ÁN> <THƯ MỤC>...]]

Tham số:
  (bỏ trống)                     In các luật đang có
  project <DỰ ÁN> <THƯ MỤC>...   Thư mục có tên này, và mọi thứ bên trong, luôn thuộc dự án đó
  project --remove <THƯ MỤC>...  Bỏ luật; phần đã gộp giữ nguyên, tách bằng kyuc project split

Cờ:
      --json    In kết quả dạng JSON
      --remove  Bỏ luật của các thư mục này
  -h, --help    In hướng dẫn này

Luật áp dụng cho thư mục đã có lẫn thư mục mới. Tên không phân biệt hoa thường, dùng được * và ? (đặt trong ngoặc đơn). Đã kyuc login thì luật nằm trên server trung tâm, máy khác tự nhận ở lần đẩy kế tiếp.

Ví dụ:
  kyuc config project shop shop-old 'shop-wt*'
  kyuc config project --remove shop-old
```

### kyuc sync

```text
Đồng bộ hai chiều với kyuc trên máy khác

Cách dùng: kyuc sync [CỜ] <SSH HOST>

Tham số:
  <SSH HOST>  Host ssh; máy đó cũng cần cài kyuc

Cờ:
  -h, --help  In hướng dẫn này

Chỉ gửi phiên còn thiếu. Xoá và lưu trữ không lan sang máy kia.
```

### kyuc push

```text
Đẩy lịch sử máy này lên server trung tâm

Cách dùng: kyuc push [CỜ] [SSH HOST]

Tham số:
  [SSH HOST]  Bỏ trống thì dùng server đã kyuc login; có host thì đẩy qua ssh, máy đó cũng cần kyuc

Cờ:
  -h, --help  In hướng dẫn này

Một chiều: chỉ gửi phần còn thiếu, dữ liệu trên máy này giữ nguyên. Sau kyuc login, tiến trình nền tự đẩy phần mới; đặt auto_push là false trong cấu hình để tắt. Dự án mới trùng tên với dự án trên server thì được gộp vào, trừ khi khác git remote.

Ví dụ:
  kyuc push
  kyuc push myserver
```

### kyuc export

```text
Xuất dữ liệu ra file .jsonl.gz

Cách dùng: kyuc export [CỜ] [FILE]

Tham số:
  [FILE]  Mặc định kyuc-<ngày giờ>.jsonl.gz; không ghi đè file có sẵn

Cờ:
      --stdin  Đọc danh sách phiên từ stdin, xuất ra stdout
  -h, --help   In hướng dẫn này
```

### kyuc import

```text
Nạp file đã xuất

Cách dùng: kyuc import [CỜ] <FILE>

Tham số:
  <FILE>  File export, hoặc - để đọc stdin

Cờ:
  -h, --help  In hướng dẫn này

Nạp lại nhiều lần không bị trùng.
```

### kyuc archive

```text
Ẩn một phiên khỏi tìm kiếm, vẫn giữ dữ liệu

Cách dùng: kyuc archive [CỜ] <REF>

Tham số:
  <REF>  claude:75ad04d0#112 là tin số 112, claude:75ad04d0 là cả phiên; id viết tắt được nếu không trùng

Cờ:
  -h, --help  In hướng dẫn này

Tìm lại bằng is:archived hoặc kyuc sessions --archived. Đã đăng nhập server trung tâm thì ẩn cả ở đó.
```

### kyuc unarchive

```text
Đưa phiên đã lưu trữ trở lại

Cách dùng: kyuc unarchive [CỜ] <REF>

Tham số:
  <REF>  claude:75ad04d0#112 là tin số 112, claude:75ad04d0 là cả phiên; id viết tắt được nếu không trùng

Cờ:
  -h, --help  In hướng dẫn này
```

### kyuc forget

```text
Xem trước hoặc xoá hẳn một phiên, một quyết định

Cách dùng: kyuc forget [CỜ] <REF|ID QUYẾT ĐỊNH>

Cờ:
      --force  Xoá thật; không có cờ này thì chỉ xem trước
  -h, --help   In hướng dẫn này

Không có --force thì chỉ in những gì sẽ bị xoá. Đã đăng nhập server trung tâm thì xoá ở cả máy này và server. Log gốc của agent không bị đụng tới, và phiên đã xoá không bị nạp lại.
```

### kyuc prune

```text
Xem trước hoặc xoá hẳn các phiên cũ

Cách dùng: kyuc prune [CỜ] <SỐ NGÀY>d

Tham số:
  <SỐ NGÀY>d  Xoá phiên không có tin mới trong số ngày này

Cờ:
      --force  Xoá thật; không có cờ này thì chỉ xem trước
  -h, --help   In hướng dẫn này

Chỉ xoá trên máy này, không xoá trên server trung tâm. Không có --force thì chỉ đếm số phiên sẽ bị xoá.

Ví dụ:
  kyuc prune 365d
```

### kyuc redact

```text
Che lại secret trong dữ liệu đã lưu theo luật hiện tại

Cách dùng: kyuc redact [CỜ]

Cờ:
  -h, --help  In hướng dẫn này

Chạy sau khi thêm redact_extra vào cấu hình. Chỉ che trên máy này; phần đã đẩy lên server trung tâm thì chạy lệnh này trên server. Phần đã che không khôi phục được.
```

## Cài đặt và vận hành

### kyuc status

```text
Xem số liệu, dung lượng, tình trạng nền

Cách dùng: kyuc status [CỜ]

Cờ:
      --json  In kết quả dạng JSON
  -h, --help  In hướng dẫn này
```

### kyuc install

```text
Kết nối với Claude, Codex, agy và chạy nền

Cách dùng: kyuc install [CỜ]

Cờ:
      --agents <AGENT>  Chỉ các agent này, cách nhau dấu phẩy; bỏ trống là mọi agent có trên máy
      --no-model        Không tải model embedding và Meilisearch
      --no-service      Không cài tiến trình nền systemd
  -h, --help            In hướng dẫn này

Đăng ký MCP, cài skill kyuc (hướng dẫn sử dụng) và thêm lời dặn vào file chỉ dẫn của từng agent. Chạy lại được nhiều lần.

Ví dụ:
  kyuc install
```

### kyuc login

```text
Đăng ký máy này với server trung tâm

Cách dùng: kyuc login [CỜ] [SERVER]

Tham số:
  [SERVER]  Tên máy Tailscale hoặc địa chỉ https; bỏ trống thì tự tìm trong mạng Tailscale

Cờ:
      --no-push        Không đẩy lịch sử ngay; tiến trình nền sẽ đẩy sau
      --token <TOKEN>  Đăng nhập bằng token đã có; ghi - để đọc từ stdin
  -h, --help           In hướng dẫn này

Máy cùng mạng Tailscale được server cho phép thì không cần nhập gì: server nhận ra máy, cấp token và lưu ở đây. Sau đó mọi lệnh đọc, MCP và kyuc web dùng dữ liệu trên server; lịch sử mới của máy này được tự đẩy lên. Mất kết nối thì tự đọc dữ liệu trên máy này.

Ví dụ:
  kyuc login
  kyuc login myserver
  kyuc login https://kyuc.example.com --token -
```

### kyuc logout

```text
Thu hồi token của máy này và thôi dùng server trung tâm

Cách dùng: kyuc logout [CỜ]

Cờ:
  -h, --help  In hướng dẫn này

Dữ liệu trên máy này và trên server đều giữ nguyên.
```

### kyuc token

```text
Xem, tạo, thu hồi token đăng nhập server trung tâm

Cách dùng: kyuc token [CỜ] [create|revoke] ...

Tham số:
  (bỏ trống)    Liệt kê thiết bị và trình duyệt đang đăng nhập
  create <TÊN>  Tạo token cho máy ngoài mạng Tailscale
  revoke <ID>   Thu hồi, có hiệu lực ngay, kể cả với trình duyệt đã đăng nhập bằng token đó

Cờ:
      --json  In kết quả dạng JSON
  -h, --help  In hướng dẫn này

Chạy ở máy đã đăng nhập hoặc ngay trên server.

Ví dụ:
  kyuc token
  kyuc token create may-ci
  kyuc token revoke 1a2b3c4d
```

### kyuc server

```text
Xem, bật, tắt server trung tâm trên máy này

Cách dùng: kyuc server [CỜ] [on|off]

Cờ:
      --allow <TÀI KHOẢN>  Tài khoản Tailscale được tự đăng ký, cách nhau dấu phẩy, nhận cả tag:TÊN; bỏ trống là chủ của máy này
  -h, --help               In hướng dẫn này

Mở kyuc cho mạng Tailscale bằng https qua tailscale serve, cổng 7443. Chỉ tài khoản trong --allow được tự đăng ký; máy khác cần token.

Ví dụ:
  kyuc server on
  kyuc server on --allow me@example.com
```

### kyuc uninstall

```text
Gỡ kết nối và tiến trình nền, giữ dữ liệu

Cách dùng: kyuc uninstall [CỜ]

Cờ:
  -h, --help  In hướng dẫn này
```

### kyuc update

```text
Kiểm tra hoặc cài bản mới từ GitHub

Cách dùng: kyuc update [CỜ]

Cờ:
      --check  Chỉ xem có bản mới không, không tải
  -h, --help   In hướng dẫn này

Tải bản mới nhất, kiểm sha256, thay binary, cài lại hướng dẫn cho các agent đã kết nối rồi khởi động lại tiến trình nền. Bản cũ giữ ở kyuc.old.
```

### kyuc lang

```text
Xem hoặc đổi ngôn ngữ của kyuc

Cách dùng: kyuc lang [CỜ] [vi|en]

Tham số:
  [vi|en]  Bỏ trống thì in ngôn ngữ đang dùng

Cờ:
  -h, --help  In hướng dẫn này

Chưa chọn thì theo ngôn ngữ của máy (LANG): tiếng Việt hoặc tiếng Anh. KYUC_LANG=en đổi cho riêng một lệnh. Trang web có nút đổi riêng ở thanh bên. Đổi xong chạy kyuc install để hướng dẫn cho agent cũng đổi theo.

Ví dụ:
  kyuc lang vi
  KYUC_LANG=en kyuc --help
```

### kyuc model

```text
Tải model embedding và Meilisearch, bật model GPU

Cách dùng: kyuc model [CỜ] pull | gpu on | gpu off

Cờ:
  -h, --help  In hướng dẫn này

gpu on tải model lớn (khoảng 12 GB, cần khoảng 16 GB bộ nhớ GPU NVIDIA) rồi dùng nó để tìm theo nghĩa và xếp hạng lại kết quả.
Máy đã kyuc login thì tính luôn cho server trung tâm, nên server không cần GPU. Máy GPU tắt thì kyuc tự dùng lại model nhẹ.
gpu off chỉ ngừng dùng; xoá file ở thư mục gpu trong thư mục dữ liệu.
```

### kyuc serve

```text
Chạy tiến trình nền ở cửa sổ này

Cách dùng: kyuc serve [CỜ]

Cờ:
  -h, --help  In hướng dẫn này
```

### kyuc mcp

```text
Chạy MCP server qua stdio cho agent

Cách dùng: kyuc mcp [CỜ]

Cờ:
  -h, --help  In hướng dẫn này

Đã đăng nhập server trung tâm thì đọc trên server; local: true để chỉ đọc máy này.
```
