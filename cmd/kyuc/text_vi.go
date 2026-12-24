package main

var vietnamese = map[string]help{
	"search": {
		args:   "<CÂU HỎI>...",
		short:  "Tìm trong lịch sử chat và quyết định",
		params: [][2]string{{"<CÂU HỎI>...", "Từ cần tìm, \"cụm\", và bộ lọc như agent:claude"}},
		long: `Mặc định tìm trong dự án của thư mục hiện tại, đoạn khớp nhiều từ và gần nghĩa hơn đứng trước. Viết có dấu thì mới tìm theo ngữ nghĩa; không phân biệt hoa thường.

  "nguyên cụm"          phải có đúng cụm này, theo thứ tự
  -"cụm"                bỏ đoạn có cụm này
  project:TÊN           trong dự án này
  agent:claude          claude, codex hoặc agy
  role:user             user (bạn), agent (mọi lời agent), assistant, decision, tool; nhiều loại cách nhau dấu phẩy
  title:TỪ              tiêu đề phiên hoặc quyết định có từ này
  file:ĐƯỜNG_DẪN        phiên từng sửa file này
  wrote:FILE#L10-L20    phiên đã viết ra các dòng hiện có của file
  session:REF           trong một phiên
  after:7d              từ lúc đó; nhận 12h, 7d, 2w, 3mo, 2026-11-01, 2026-11, today, yesterday
  before:2026-11-01     trước lúc đó
  during:2026-11        trong khoảng đó
  is:archived           phiên đã lưu trữ

Thêm - trước bộ lọc để loại trừ, ví dụ -agent:codex (trừ bộ lọc thời gian). Giá trị có dấu cách thì đặt trong ngoặc kép: title:"hoá đơn". Chỉ có bộ lọc, không có từ nào, thì in tin mới nhất trước.`,
		examples: []string{`kyuc search "vì sao bỏ squash merge"`, `kyuc search --all '"tailscale" after:3mo'`, `kyuc search 'wrote:scripts/ship.sh#L20-L40'`, `kyuc search --central '"tailscale"'`},
	},
	"ask": {
		args:     "<CÂU HỎI>...",
		short:    "Trả lời câu hỏi từ lịch sử, kèm ref đoạn chat gốc",
		params:   [][2]string{{"<CÂU HỎI>...", "Câu hỏi; dùng được mọi bộ lọc của kyuc search"}},
		long:     "Gửi các đoạn tìm được cho lệnh ask_command trong cấu hình (mặc định là Claude Haiku). Chỉ trả lời về việc đã qua, không làm việc mới.",
		examples: []string{`kyuc ask "đã chốt cách deploy thế nào?"`},
	},
	"show": {
		args:   "[REF]",
		short:  "Mở đoạn chat quanh một ref, hoặc cả phiên",
		params: [][2]string{{"<REF>", "claude:75ad04d0#112 là tin số 112, claude:75ad04d0 là cả phiên; id viết tắt được nếu không trùng"}},
		long: `Kiểu xem (--format):
  prose    lời người dùng và agent
  steps    thêm lệnh agent đã chạy, bỏ kết quả của tool
  full     thêm input và output của tool, phần dài bị cắt
  raw      như full nhưng không cắt, đọc lại từ log gốc của agent
  outline  chỉ các yêu cầu, quyết định và file đã sửa`,
		examples: []string{"kyuc show claude:75ad04d0#112", "kyuc show 75ad04d0 --format steps --max 25000", "kyuc show 75ad04d0 --format raw > phien.txt", "kyuc show claude:75ad04d0 --format outline", "kyuc show claude:75ad04d0 --role user", "kyuc show claude:75ad04d0 -m 1-40 --format full"},
	},
	"sessions": {
		short:    "Liệt kê phiên chat, mới nhất trước",
		examples: []string{"kyuc sessions --all --agent codex --from 7d"},
	},
	"tree": {
		args:   "[REF]",
		short:  "Xem cây phiên: agent nào gọi agent nào",
		params: [][2]string{{"<REF>", "claude:75ad04d0#112 là tin số 112, claude:75ad04d0 là cả phiên; id viết tắt được nếu không trùng"}},
		long:   "In từ phiên gốc xuống. Bỏ trống ref thì lấy phiên hiện tại khi chạy trong Claude Code.",
	},
	"blame": {
		args:   "<FILE>[:DÒNG[-DÒNG]]",
		short:  "Xem vì sao dòng code có mặt: bạn đã yêu cầu gì, agent đã quyết định gì",
		params: [][2]string{{"<FILE>", "File cần xem, tính từ thư mục hiện tại"}},
		long: `Dòng khớp với phần agent đã ghi thì chỉ đúng lần sinh ra nó. Không khớp thì đoán theo giờ commit và ghi rõ là đoán.

Kiểu xem (--format):
  outline  từng đoạn dòng và yêu cầu ngắn gọn
  prose    gom theo yêu cầu: lời bạn, đề xuất bạn đã duyệt, lời agent có nhắc tới đoạn code, quyết định
  full     như prose, không cắt`,
		examples: []string{"kyuc blame scripts/ship.sh:28", "kyuc blame -L 40,60 internal/store/store.go", "kyuc blame scripts/ship.sh:28 --role user", "kyuc blame scripts/ship.sh:28 --role agent,decision", "kyuc blame scripts/ship.sh --format prose"},
	},
	"range": {
		args:   "<TỪ>[..<ĐẾN>]",
		short:  "Xem mọi thứ giữa 2 commit: commit, file, quyết định, phiên chat",
		params: [][2]string{{"<TỪ>[..<ĐẾN>]", "Hash, tag hoặc branch, commit cũ đứng trước; bỏ trống ĐẾN thì lấy HEAD. Viết <TỪ> <ĐẾN> cũng được"}},
		long: `Lấy các phiên có tin từ lúc viết commit TỪ đến lúc commit ĐẾN vào nhánh: phiên của dự án này, phiên con của chúng, và phiên ở dự án khác có sửa file hoặc commit vào đây. Bỏ qua phiên đã lưu trữ.

Kiểu xem (--format):
  outline  commit, file, quyết định, yêu cầu của từng phiên
  prose    thêm toàn bộ lời người dùng và agent
  full     thêm lệnh, output của tool, và diff

Có --role thì chỉ in commit và lời của người được chọn, bỏ danh sách file và diff.`,
		examples: []string{"kyuc range v0.1.0..v0.2.0", "kyuc range HEAD~5", "kyuc range v0.1.0..v0.2.0 --role user", "kyuc range v0.1.0..v0.2.0 --role agent,decision", "kyuc range a27a3e7..HEAD --format full > giua-2-commit.txt"},
	},
	"web": {
		short:    "Mở trang web để xem trực quan",
		long:     "Chỉ đọc. Xem hoạt động theo ngày, danh sách commit, mọi thứ giữa 2 commit trên trục thời gian, phiên chat, quyết định, tìm kiếm. Link in ra có khoá riêng. Dùng --host thì chỉ nên chọn mạng bạn tin (Tailscale, LAN), vì kết nối là http.",
		examples: []string{"kyuc web", "kyuc web --host 100.64.0.1"},
	},
	"sql": {
		args:     "<CÂU SQL>",
		short:    "Truy vấn SQL chỉ đọc",
		params:   [][2]string{{"<CÂU SQL>", "Bảng và view: v_messages, v_decisions, sessions, edits…"}},
		long:     "Có thêm hàm fold(x) để so sánh không dấu, không phân biệt hoa thường.",
		examples: []string{`kyuc sql "select agent, count(*) from sessions group by 1"`},
	},
	"decide": {
		args:     "<VẤN ĐỀ> --choice <CHỌN>",
		short:    "Ghi một quyết định đã chốt",
		params:   [][2]string{{"<VẤN ĐỀ>", "Vấn đề cần quyết, một dòng"}},
		long:     "Tự gắn với đoạn chat hiện tại. Quyết định đứng cao hơn khi tìm kiếm.",
		examples: []string{`kyuc decide "Hàng đợi" --choice "NATS" --why "đã có sẵn" --rejected "Redis: thêm một dịch vụ"`},
	},
	"decisions": {
		short:    "Liệt kê quyết định còn hiệu lực",
		long:     "Có --role thì in kèm lời đã dẫn tới từng quyết định.",
		examples: []string{"kyuc decisions --role user", "kyuc decisions --role agent"},
	},
	"project": {
		args:  "[merge|split|rename] ...",
		short: "Xem, gộp, tách, đổi tên dự án",
		params: [][2]string{
			{"(bỏ trống)", "Liệt kê, gợi ý gộp khi cùng git remote"},
			{"merge <GIỮ> <GỘP>...", "Gộp các dự án sau vào dự án đầu"},
			{"merge --same-name", "Gộp mọi dự án trùng tên; cùng tên mà khác git remote thì bỏ qua và báo"},
			{"split <ĐƯỜNG DẪN>", "Tách một đường dẫn ra lại thành dự án riêng"},
			{"rename <DỰ ÁN> <TÊN>", "Đổi tên hiển thị"},
		},
		long:     "Dự án là tên, đường dẫn trên máy này, hoặc host:đường/dẫn của máy khác.",
		examples: []string{"kyuc project merge ~/shop server2:/var/www/shop"},
	},
	"sync": {
		args:   "<SSH HOST>",
		short:  "Đồng bộ hai chiều với kyuc trên máy khác",
		params: [][2]string{{"<SSH HOST>", "Host ssh; máy đó cũng cần cài kyuc"}},
		long:   "Chỉ gửi phiên còn thiếu. Xoá và lưu trữ không lan sang máy kia.",
	},
	"push": {
		args:     "[SSH HOST]",
		short:    "Đẩy lịch sử máy này lên server trung tâm",
		params:   [][2]string{{"[SSH HOST]", "Bỏ trống thì dùng server đã đặt bằng kyuc install --central"}},
		long:     "Một chiều: chỉ gửi phiên còn thiếu và quyết định, dữ liệu trên máy này giữ nguyên. Gửi xong thì gộp các dự án trùng tên trên server, kể cả dự án từng tách ra mà chưa đổi tên.",
		examples: []string{"kyuc push", "kyuc push myserver"},
	},
	"export": {
		args:   "[FILE]",
		short:  "Xuất dữ liệu ra file .jsonl.gz",
		params: [][2]string{{"[FILE]", "Mặc định kyuc-<ngày giờ>.jsonl.gz; không ghi đè file có sẵn"}},
	},
	"import": {
		args:   "<FILE>",
		short:  "Nạp file đã xuất",
		params: [][2]string{{"<FILE>", "File export, hoặc - để đọc stdin"}},
		long:   "Nạp lại nhiều lần không bị trùng.",
	},
	"archive": {
		args:   "<REF>",
		short:  "Ẩn một phiên khỏi tìm kiếm, vẫn giữ dữ liệu",
		params: [][2]string{{"<REF>", "claude:75ad04d0#112 là tin số 112, claude:75ad04d0 là cả phiên; id viết tắt được nếu không trùng"}},
		long:   "Tìm lại bằng is:archived hoặc kyuc sessions --archived.",
	},
	"unarchive": {
		args:   "<REF>",
		short:  "Đưa phiên đã lưu trữ trở lại",
		params: [][2]string{{"<REF>", "claude:75ad04d0#112 là tin số 112, claude:75ad04d0 là cả phiên; id viết tắt được nếu không trùng"}},
	},
	"forget": {
		args:  "<REF|ID QUYẾT ĐỊNH>",
		short: "Xem trước hoặc xoá hẳn một phiên, một quyết định",
		long:  "Không có --force thì chỉ in những gì sẽ bị xoá. Log gốc của agent không bị đụng tới, và phiên đã xoá không bị nạp lại.",
	},
	"prune": {
		args:     "<SỐ NGÀY>d",
		short:    "Xem trước hoặc xoá hẳn các phiên cũ",
		params:   [][2]string{{"<SỐ NGÀY>d", "Xoá phiên không có tin mới trong số ngày này"}},
		long:     "Không có --force thì chỉ đếm số phiên sẽ bị xoá.",
		examples: []string{"kyuc prune 365d"},
	},
	"redact": {
		short: "Che lại secret trong dữ liệu đã lưu theo luật hiện tại",
		long:  "Chạy sau khi thêm redact_extra vào cấu hình. Phần đã che không khôi phục được.",
	},
	"status": {
		short: "Xem số liệu, dung lượng, tình trạng nền",
	},
	"install": {
		short:    "Kết nối với Claude, Codex, agy và chạy nền",
		long:     "Đăng ký MCP, cài skill kyuc (hướng dẫn sử dụng) và thêm lời dặn vào file chỉ dẫn của từng agent. Chạy lại được nhiều lần.",
		examples: []string{"kyuc install", "kyuc install --central myserver"},
	},
	"uninstall": {
		short: "Gỡ kết nối và tiến trình nền, giữ dữ liệu",
	},
	"update": {
		short: "Kiểm tra hoặc cài bản mới từ GitHub",
		long:  "Tải bản mới nhất, kiểm sha256, thay binary, cài lại hướng dẫn cho các agent đã kết nối rồi khởi động lại tiến trình nền. Bản cũ giữ ở kyuc.old.",
	},
	"model": {
		args:  "pull",
		short: "Tải model embedding",
	},
	"serve": {
		short: "Chạy tiến trình nền ở cửa sổ này",
	},
	"mcp": {
		short: "Chạy MCP server qua stdio cho agent",
		long:  "Đã đặt server trung tâm thì có thêm công cụ kyuc_push, và central: true để đọc trên server đó.",
	},
	"lang": {
		args:     "[vi|en]",
		short:    "Xem hoặc đổi ngôn ngữ của kyuc",
		params:   [][2]string{{"[vi|en]", "Bỏ trống thì in ngôn ngữ đang dùng"}},
		long:     "Chưa chọn thì theo ngôn ngữ của máy (LANG): tiếng Việt hoặc tiếng Anh. KYUC_LANG=en đổi cho riêng một lệnh. Trang web có nút đổi riêng ở thanh bên. Đổi xong chạy kyuc install để hướng dẫn cho agent cũng đổi theo.",
		examples: []string{"kyuc lang vi", "KYUC_LANG=en kyuc --help"},
	},
	"manifest": {short: "Danh sách phiên cho kyuc sync"},
}
