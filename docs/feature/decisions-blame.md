# Quyết định và blame

## Mục tiêu

Biết đã chốt gì, đã loại gì, và dòng code này do yêu cầu nào mà có.

## Phạm vi hiện tại

- `kyuc decide` ghi vấn đề, lựa chọn, lý do, phương án bị loại; `--replaces` thay quyết định cũ.
- `kyuc blame FILE:10-20` cho biết bạn đã yêu cầu gì và agent đã nói, đề xuất, quyết định gì khi viết các dòng đó. `--role user` chỉ xem lời bạn, `--role agent,decision` chỉ xem phía agent.
- `kyuc blame FILE` liệt kê từng đoạn dòng kèm yêu cầu; `--format prose` gom cả file theo yêu cầu.
- `kyuc decisions --role user|agent` in kèm lời đã dẫn tới từng quyết định.
- `wrote:FILE#L10-L20` trong `kyuc search` tìm trong các phiên đã viết những dòng đó.

## Code map

- `internal/app/app.go` — `Decide`: gắn với đoạn chat hiện tại
- `internal/store/decisions.go` — bảng `decisions`
- `internal/blame/blame.go` — `File`; `match.go`: chọn lần sinh ra dòng; `git.go`: khoảng thời gian của từng dòng
- `internal/app/roles.go` — `ExpandRoles`: nghĩa của `--role`, dùng chung cho mọi lệnh
- `internal/app/decisions.go` — `DecisionSources`: từ quyết định về lời bạn, lời agent
- `internal/app/why.go` — `Why`: từ dòng về lời bạn, lời agent, quyết định; `why_text.go`: in ra
- `internal/source/source.go` — `shellEdits`: nhận ra lệnh shell có ghi file
- `internal/store/blame.go` — `EditsOf`, `CommitCall`

## Luồng blame

1. Lấy các lần agent sửa file (bảng `edits`) và lệnh shell có ghi file mà nhắc tới tên file, kể cả phiên mở ở dự án khác.
2. `git blame` cho biết commit của từng dòng. Chọn lần đầu tiên dòng đó xuất hiện sau commit trước của file và không muộn hơn commit này.
3. Không khớp: tìm lệnh commit chạy đúng lúc đó, ghi là đoán. Vẫn không có thì chỉ in commit.
4. Lời bạn: tin gần nhất trước lần sửa. Tin ngắn hoặc chỉ là đồng ý ("oke làm đi") thì kèm đề xuất agent nói ngay trước đó và tin trước nữa, tối đa 4 tin. Phiên của agent con thì lần lên phiên cha tới lời bạn.
5. Lời agent: tin ngay trước lần sửa, tin trong lượt có nhắc tên file hoặc định danh trong các dòng, và tin cuối lượt. Kiểu `prose` chỉ in phần có nhắc tới.
6. Quyết định: những điều ghi bằng `kyuc decide` trong cùng lượt.

## Quy tắc & lưu ý

- `--role`: `user` là lời bạn; `agent` là mọi lời agent (trả lời bạn và giao việc cho agent khác); `assistant` chỉ là lời trả lời; `decision` là quyết định đã ghi. Nghĩa này giống nhau ở `search`, `ask`, `show`, `range`, `blame`, `decisions` và MCP.
- So dòng bỏ qua khoảng trắng và dấu `\`. Dòng ngắn đi theo dòng liền kề cùng commit.
- `sed -i` và file do công cụ sinh ra không chứa nguyên dòng trong lệnh nên chỉ đoán được.
- Suy nghĩ nội bộ của agent hầu như không có trong log, nên lý do chỉ lấy từ lời agent đã nói ra và quyết định đã ghi.
- Ghi quyết định bằng CLI ngoài Claude Code có thể chỉ gắn được vào phiên hoặc không gắn; dùng `--ref` để chỉ rõ.
