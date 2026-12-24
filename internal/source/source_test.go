package source

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func parseAll(t *testing.T, p Parser, path, body string) Batch {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := p.Parse(File{Path: path}, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestClaude(t *testing.T) {
	body := `{"type":"user","uuid":"u1","timestamp":"2026-12-01T01:00:00Z","cwd":"/w","message":{"role":"user","content":"<system-reminder>x</system-reminder>làm đi"}}
{"type":"user","uuid":"u2","isMeta":true,"message":{"content":"bỏ qua"}}
{"type":"user","uuid":"u3","isMeta":true,"origin":{"kind":"peer"},"message":{"content":"tin từ agent"}}
{"type":"assistant","uuid":"a1","message":{"model":"m","content":[{"type":"tool_use","id":"t1","name":"Edit","input":{"file_path":"/w/a.go","old_string":"x\ny","new_string":"x\nz"}}]}}
{"type":"assistant","uuid":"a2","message":{"content":[{"type":"tool_use","id":"t2","name":"AskUserQuestion","input":{}}]}}
{"type":"user","uuid":"u4","message":{"content":[{"type":"tool_result","tool_use_id":"t2","content":"chọn A"}]}}
{"type":"user","uuid":"dở`
	b := parseAll(t, claude{}, filepath.Join(t.TempDir(), "s1.jsonl"), body)
	want := []struct{ role, text string }{{"user", "làm đi"}, {"agent", "tin từ agent"}, {"tool", ""}, {"tool", ""}, {"user", "chọn A"}}
	if len(b.Messages) != len(want) {
		t.Fatalf("%d tin: %+v", len(b.Messages), b.Messages)
	}
	for i, w := range want {
		if b.Messages[i].Role != w.role || b.Messages[i].Text != w.text {
			t.Errorf("tin %d = %+v", i, b.Messages[i])
		}
	}
	if e := b.Messages[2].Edits; len(e) != 1 || e[0].Added != "z" {
		t.Errorf("edit = %+v", e)
	}
	if int(b.Offset) != len(body)-len(`{"type":"user","uuid":"dở`) {
		t.Errorf("offset %d không dừng trước dòng ghi dở", b.Offset)
	}
}

func TestGitCommits(t *testing.T) {
	root := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	run("commit", "-q", "--allow-empty", "-m", "feat: hoá đơn", "-m", "vì khách cần\n\nCo-Authored-By: x <x@example.com>")
	run("commit", "-q", "--allow-empty", "-m", "develop_20261010")
	g := Git{Host: "h", Roots: func() []string { return []string{root, "/khong/co"} }}
	fs := g.Files()
	if len(fs) != 1 {
		t.Fatalf("%+v", fs)
	}
	b, err := g.Parse(fs[0], 0, nil)
	if err != nil || len(b.Messages) != 1 || b.Messages[0].Text != "feat: hoá đơn\n\nvì khách cần" || b.Results[0].Output == "" {
		t.Fatalf("%+v %v", b, err)
	}
	run("commit", "-q", "--allow-empty", "-m", "fix: in hoá đơn")
	next, err := g.Parse(fs[0], 0, b.State)
	if err != nil || len(next.Messages) != 1 || next.Messages[0].Text != "fix: in hoá đơn" {
		t.Fatalf("chỉ được đọc commit mới: %+v %v", next, err)
	}
}

func TestCodexPatchInScript(t *testing.T) {
	in, _ := json.Marshal(`const p = "*** Begin Patch\n*** Update File: a.sh\n@@\n-cũ\n+mới \"x\"\n*** End Patch";`)
	b := parseAll(t, codex{}, filepath.Join(t.TempDir(), "rollout-2026-12-22T18-55-19-01a29d9b-2171-7901-9eb8-44271938a5e3.jsonl"),
		`{"type":"session_meta","payload":{"id":"c1","cwd":"/w","source":{"subagent":{"thread_spawn":{"parent_thread_id":"c0","agent_nickname":"N"}}}}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"text":"# AGENTS.md instructions for /w"},{"text":"việc thật"}]}}
{"type":"response_item","payload":{"type":"custom_tool_call","call_id":"k","name":"exec","input":`+string(in)+`}}
`)
	if b.Session.ParentUID != "codex:c0" || !b.Session.Child || len(b.Messages) != 2 || b.Messages[0].Text != "việc thật" {
		t.Fatalf("%+v", b)
	}
	if e := b.Messages[1].Edits; len(e) != 1 || e[0].Path != "a.sh" || e[0].Added != `mới "x"` {
		t.Errorf("edit = %+v", e)
	}
}

func TestAgy(t *testing.T) {
	h := t.TempDir()
	b := parseAll(t, &agy{home: h}, filepath.Join(h, ".gemini/antigravity-cli/brain/g1/.system_generated/logs/transcript_full.jsonl"),
		`{"step_index":0,"type":"USER_INPUT","content":"<USER_REQUEST>\nhỏi\n</USER_REQUEST><ADDITIONAL_METADATA>x</ADDITIONAL_METADATA>"}
{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","tool_calls":[{"name":"run_command","args":{"CommandLine":"\"ls -la\"","Cwd":"\"`+h+`/app\""}}]}
{"step_index":2,"source":"MODEL","type":"GENERIC","content":"kết quả"}
`)
	if b.Session.NativeID != "g1" || b.Session.Cwd != h+"/app" || len(b.Messages) != 2 || b.Messages[0].Text != "hỏi" || b.Messages[1].Input != "ls -la" {
		t.Fatalf("%+v", b)
	}
	if len(b.Results) != 1 || b.Results[0].Key != "s1.0" || b.Results[0].Output != "kết quả" {
		t.Errorf("results = %+v", b.Results)
	}
}
