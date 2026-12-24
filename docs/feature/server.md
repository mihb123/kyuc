# Server trung tâm

## Mục tiêu

Một máy giữ lịch sử của mọi máy. Đăng nhập xong thì CLI, MCP và `kyuc web` ở mọi máy đều dùng dữ liệu đó.

## Dùng thế nào

| Ở đâu | Lệnh |
|---|---|
| Máy làm server, một lần | `kyuc server on` |
| Máy đã có kyuc | `kyuc login` |
| Máy chưa có kyuc | `curl -fsSL https://<server>:7443/install.sh \| sh` |
| Trình duyệt | Mở `https://<server>:7443`, bấm Đăng nhập bằng Tailscale |
| Máy ngoài tài khoản được phép | `kyuc token create <tên>` ở máy đã đăng nhập, rồi `kyuc login https://<server>:7443 --token -` |

Server cần Tailscale có MagicDNS và HTTPS. Máy server gắn tag thì không có chủ, phải chỉ rõ: `kyuc server on --allow me@example.com`.

## Sau khi đăng nhập

| Việc | Dữ liệu |
|---|---|
| `search`, `ask`, `show`, `sessions`, `tree`, `blame`, `range`, `decisions`, `web`, MCP | Server. Thêm `--local` (MCP: `local: true`) thì chỉ đọc máy này |
| `decide`, `archive`, `unarchive`, `forget` | Cả server và máy này |
| `project` | Server |
| `sql`, `prune`, `redact`, `export` | Chỉ máy này |
| Commit, diff, nội dung file | Repo trên máy này; server chỉ nhận phần cần để tìm |

- Phần mới được tự đẩy lên sau mỗi lần nạp log và trước mỗi lệnh đọc. Tắt: `"auto_push": false` trong cấu hình, rồi tự chạy `kyuc push`.
- Mất kết nối, hoặc server chưa có phần cần xem: lệnh đọc dùng dữ liệu máy này và báo ở stderr. `project`, `archive`, `forget` thì báo lỗi; `decide` lưu ở máy này rồi gửi sau.

## Luồng đăng nhập

```mermaid
sequenceDiagram
  participant M as "kyuc login"
  participant T as "tailscale serve"
  participant S as "kyuc server"
  M->>M: "tìm máy có kyuc trong mạng Tailscale"
  M->>T: "https, cổng 7443"
  T->>S: "unix socket, kèm IP Tailscale của máy gọi"
  S->>S: "tailscale whois: đúng tailnet, tài khoản nằm trong allow"
  S-->>M: "token, server chỉ giữ sha256"
  M->>S: "đẩy lịch sử còn thiếu"
```

## Code map

- `internal/server/server.go` — đường dẫn, gzip, `install.sh`; `auth.go` — đăng nhập, token, cookie
- `internal/tailnet/tailnet.go` — gọi `tailscale`: danh sách máy, `whois`, `serve`
- `internal/remote/remote.go` — client, tìm server
- `internal/app/ops.go` — bảng lệnh chạy được trên server, luật quay về dữ liệu máy này; `central.go` — đẩy, đọc từ web
- `internal/transfer/push.go` — so danh sách, chỉ gửi phần thêm
- `internal/store/tokens.go` — bảng `tokens`
- `cmd/kyuc/central.go` — `login`, `logout`, `token`, `server`, `--local`
- `web/src/features/account/` — trang đăng nhập, trang thiết bị

## Quy tắc & lưu ý

- Server chỉ nghe trên unix socket `0600` và chỉ mở ra qua `tailscale serve`, không ra internet.
- Token của máy không hết hạn; phiên trình duyệt hết hạn sau 30 ngày không dùng. Thu hồi token thì trình duyệt đăng nhập bằng token đó cũng bị thoát.
- Ai đăng nhập được thì đọc được toàn bộ lịch sử: server dành cho một người hoặc một nhóm tin nhau.
- Token ở máy nằm trong file riêng quyền `0600`, không nằm trong `config.json`.
- `redact` trên máy này không che phần đã đẩy: chạy thêm trên server.
- Server cũ hơn máy gọi thì có thể báo thiếu chức năng: chạy `kyuc update` trên server trước.
- Thêm lệnh đọc mới: khai một `op` trong `internal/app/ops.go`, không gọi thẳng `store` từ `cmd`.
