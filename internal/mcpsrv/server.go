package mcpsrv

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/i18n"
)

const showMax = 25_000

type searchIn struct {
	Query   string   `json:"query"`
	Project string   `json:"project,omitempty"`
	All     bool     `json:"all,omitempty"`
	Agent   string   `json:"agent,omitempty"`
	Roles   []string `json:"roles,omitempty"`
	File    string   `json:"file,omitempty"`
	From    string   `json:"from,omitempty"`
	To      string   `json:"to,omitempty"`
	Limit   int      `json:"limit,omitempty"`
	Local   bool     `json:"local,omitempty"`
}

func (in searchIn) scope() app.Scope {
	return app.Scope{Project: in.Project, All: in.All, Agent: in.Agent, Roles: in.Roles, File: in.File, From: in.From, To: in.To}
}

type showIn struct {
	Ref    string   `json:"ref"`
	From   int      `json:"from,omitempty"`
	To     int      `json:"to,omitempty"`
	Format string   `json:"format,omitempty"`
	Roles  []string `json:"roles,omitempty"`
	Local  bool     `json:"local,omitempty"`
}

type decideIn struct {
	Title    string `json:"title"`
	Choice   string `json:"choice"`
	Why      string `json:"why,omitempty"`
	Rejected string `json:"rejected,omitempty"`
	Replaces string `json:"replaces,omitempty"`
}

type decisionsIn struct {
	Project string   `json:"project,omitempty"`
	All     bool     `json:"all,omitempty"`
	Old     bool     `json:"include_replaced,omitempty"`
	Roles   []string `json:"roles,omitempty"`
	Local   bool     `json:"local,omitempty"`
}

type blameIn struct {
	Target string   `json:"target"`
	Roles  []string `json:"roles,omitempty"`
}

type rangeIn struct {
	Range  string   `json:"range"`
	Repo   string   `json:"repo,omitempty"`
	Format string   `json:"format,omitempty"`
	Roles  []string `json:"roles,omitempty"`
}

type Push func(context.Context) (string, error)

type server struct {
	*mcp.Server
	app *app.App
}

func (s server) text(out string, err error) (*mcp.CallToolResult, any, error) {
	if note := s.app.TakeNote(); err == nil && note != "" {
		out = i18n.T("Lưu ý: ", "Note: ") + note + "\n\n" + out
	}
	return text(out, err)
}

func (s server) at(local bool) *app.App {
	if local {
		return s.app.OnlyHere()
	}
	return s.app
}

func text(s string, err error) (*mcp.CallToolResult, any, error) {
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}, nil, nil
}

var read = &mcp.ToolAnnotations{ReadOnlyHint: true}

func Run(ctx context.Context, a *app.App, version string, push Push) error {
	guide := i18n.T(guideVI, guideEN)
	if a.Central != nil {
		guide += i18n.T(centralVI, centralEN)
	}
	s := server{mcp.NewServer(&mcp.Implementation{Name: "kyuc", Version: version}, &mcp.ServerOptions{Instructions: guide}), a}
	s.addRead()
	s.addRest(push)
	return s.Run(ctx, &mcp.StdioTransport{})
}

func (s server) addRead() {
	mcp.AddTool(s.Server, &mcp.Tool{Name: "kyuc_search", Annotations: read, Description: i18n.T("Tìm trong lịch sử chat với mọi agent (Claude, Codex, agy), commit message và các quyết định đã chốt, theo từ khoá lẫn ý nghĩa. Mặc định chỉ trong dự án đang chạy; quyết định, lời người dùng và commit đứng trước lời agent. Trả về đoạn trích kèm ref để mở bằng kyuc_show.",
		"Search the chats with every agent (Claude, Codex, agy), commit messages and past decisions, by keyword and meaning. Only the current project by default; decisions, the user's words and commits rank above what agents said. Returns excerpts with refs to open with kyuc_show."), InputSchema: schema[searchIn](searchFields())},
		func(ctx context.Context, _ *mcp.CallToolRequest, in searchIn) (*mcp.CallToolResult, any, error) {
			rs, note, err := s.at(in.Local).Search(ctx, in.Query, in.scope(), in.Limit)
			return s.text(app.SearchText(rs, note.String()), err)
		})
	mcp.AddTool(s.Server, &mcp.Tool{Name: "kyuc_find", Annotations: read, Description: i18n.T("Tìm nhanh theo từ khoá bằng Meilisearch: chấp nhận gõ sai, thiếu dấu, gõ dở từ cuối. Dùng khi biết tên riêng, mã, tên file, thông báo lỗi hoặc từ chắc chắn có trong chat, commit. Hỏi theo ý hoặc không nhớ từ thì dùng kyuc_search. Trả về ref để mở bằng kyuc_show.",
		"Fast keyword search with Meilisearch: tolerates typos, missing diacritics and an unfinished last word. Use it for names, codes, file names, error messages or words you know are in the chat or commit. For a question, or when unsure of the words, use kyuc_search. Returns refs to open with kyuc_show."), InputSchema: schema[searchIn](findFields())},
		func(ctx context.Context, _ *mcp.CallToolRequest, in searchIn) (*mcp.CallToolResult, any, error) {
			rs, note, err := s.at(in.Local).Find(ctx, in.Query, in.scope(), in.Limit)
			return s.text(app.SearchText(rs, note.String()), err)
		})
	mcp.AddTool(s.Server, &mcp.Tool{Name: "kyuc_show", Annotations: read, Description: i18n.T("Mở đoạn chat quanh một ref, hoặc đọc trọn một phiên (ref là id phiên). Dài thì chia trang, cuối trang ghi from của trang sau.",
		"Open the chat around a ref, or read a whole session (ref is the session id). Long results are split into pages, each page ends with the from value of the next one."), InputSchema: schema[showIn](showFields())},
		func(ctx context.Context, _ *mcp.CallToolRequest, in showIn) (*mcp.CallToolResult, any, error) {
			if in.Format == "" {
				in.Format = "prose"
			}
			if !slices.Contains(app.ShowFormats, in.Format) {
				return nil, nil, i18n.Errorf("không có kiểu xem %q, chỉ có %s", "no format %q, use one of: %s", in.Format, strings.Join(app.ShowFormats, ", "))
			}
			roles, err := app.ExpandRoles(in.Roles, app.AllRoles)
			if err != nil {
				return nil, nil, err
			}
			v, err := s.at(in.Local).ShowAs(ctx, in.Ref, in.From, in.To, in.Format, roles)
			out, next := app.PageText(v, app.Page{Steps: in.Format == "steps", Max: showMax})
			if next > 0 {
				out += fmt.Sprintf(i18n.T("\nCòn tiếp: gọi lại kyuc_show với from=%d, to=%d, giữ nguyên các tham số khác.\n", "\nMore to read: call kyuc_show again with from=%d, to=%d and the same other parameters.\n"), next, v.Messages[len(v.Messages)-1].N)
			}
			return s.text(out, err)
		})
	mcp.AddTool(s.Server, &mcp.Tool{Name: "kyuc_decisions", Annotations: read, Description: i18n.T("Liệt kê quyết định còn hiệu lực của dự án, mới nhất trước.",
		"List the decisions still in effect in the project, newest first."), InputSchema: schema[decisionsIn](decisionsFields())},
		func(ctx context.Context, _ *mcp.CallToolRequest, in decisionsIn) (*mcp.CallToolResult, any, error) {
			a := s.at(in.Local)
			roles, err := app.ExpandRoles(in.Roles, app.SaidRoles[:3])
			if err != nil {
				return nil, nil, err
			}
			ds, err := a.Decisions(ctx, app.Scope{Project: in.Project, All: in.All}, in.Old, 50)
			if err == nil && len(roles) > 0 {
				out, err := a.DecisionSources(ctx, ds, roles)
				return s.text(app.DecisionSourcesText(out, app.WhyWidth), err)
			}
			return s.text(app.DecisionsText(ds), err)
		})
}

func (s server) addRest(push Push) {
	mcp.AddTool(s.Server, &mcp.Tool{Name: "kyuc_decide", Description: i18n.T("Ghi một quyết định người dùng vừa chốt: chọn gì, vì sao, đã loại gì. Tự gắn link về đoạn chat hiện tại.",
		"Record a decision the user just made: what was chosen, why, what was rejected. Linked to the current chat automatically."), InputSchema: schema[decideIn](decideFields())},
		func(ctx context.Context, _ *mcp.CallToolRequest, in decideIn) (*mcp.CallToolResult, any, error) {
			d, err := s.app.Decide(ctx, app.DecisionInput{Title: in.Title, Choice: in.Choice, Why: in.Why, Rejected: in.Rejected, Replaces: in.Replaces})
			return s.text(i18n.T("Đã ghi quyết định ", "Recorded decision ")+d.UID, err)
		})
	if push != nil {
		mcp.AddTool(s.Server, &mcp.Tool{Name: "kyuc_push", Description: i18n.T("Đẩy ngay lịch sử chat và quyết định của máy này lên server trung tâm. Bình thường việc này tự chạy; chỉ gọi khi người dùng yêu cầu.",
			"Push the chats and decisions of this machine to the central server right now. This normally happens by itself; only call it when the user asks.")},
			func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
				return s.text(push(ctx))
			})
	}
	mcp.AddTool(s.Server, &mcp.Tool{Name: "kyuc_blame", Annotations: read, Description: i18n.T("Vì sao dòng code này có mặt: người dùng đã yêu cầu gì, agent đã đề xuất, giải thích và quyết định gì khi viết nó. Chỉ đưa file thì liệt kê từng đoạn dòng kèm yêu cầu.",
		"Why this line of code exists: what the user asked for, what the agent proposed, explained and decided while writing it. With only a file, lists each line range with its request."), InputSchema: schema[blameIn](blameFields())},
		func(ctx context.Context, _ *mcp.CallToolRequest, in blameIn) (*mcp.CallToolResult, any, error) {
			roles, err := app.ExpandRoles(in.Roles, app.SaidRoles)
			if err != nil {
				return nil, nil, err
			}
			os, err := s.app.Why(ctx, in.Target, roles)
			if len(in.Roles) == 0 && !app.HasLines(in.Target) {
				return s.text(app.BlameText(app.Ranges(os)), err)
			}
			return s.text(app.WhyText(os, app.WhyWidth), err)
		})
	mcp.AddTool(s.Server, &mcp.Tool{Name: "kyuc_range", Annotations: read, Description: i18n.T("Mọi thứ giữa 2 commit: commit, file đã đổi, quyết định, các phiên chat và yêu cầu trong khoảng đó.",
		"Everything between 2 commits: commits, changed files, decisions, and the sessions and requests in that period."), InputSchema: schema[rangeIn](rangeFields())},
		func(ctx context.Context, _ *mcp.CallToolRequest, in rangeIn) (*mcp.CallToolResult, any, error) {
			if in.Format != "prose" {
				in.Format = "outline"
			}
			roles, err := app.ExpandRoles(in.Roles, app.AllRoles)
			if err != nil {
				return nil, nil, err
			}
			v, err := s.app.Range(ctx, in.Repo, in.Range, in.Format, roles)
			return s.text(app.RangeText(v, in.Format, 3000, roles), err)
		})
}
