package mcpsrv

import (
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/i18n"
)

type Central struct {
	Command []string
	Push    func(context.Context) (string, error)
}

func (c *Central) call(ctx context.Context, tool string, in any) (*mcp.CallToolResult, any, error) {
	if c == nil {
		return nil, nil, app.ErrNoCentral
	}
	r, w, err := os.Pipe()
	if err != nil {
		return nil, nil, err
	}
	defer r.Close()
	cmd := exec.CommandContext(ctx, c.Command[0], c.Command[1:]...)
	cmd.Stderr = w
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "kyuc"}, nil).Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	_ = w.Close()
	if err != nil {
		_ = r.SetReadDeadline(time.Now().Add(time.Second))
		why, _ := io.ReadAll(r)
		return nil, nil, i18n.Errorf("server trung tâm: %w: %s", "central server: %w: %s", err, strings.TrimSpace(string(why)))
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: in})
	_ = cs.Close()
	if err != nil {
		return nil, nil, i18n.Errorf("server trung tâm: %w", "central server: %w", err)
	}
	return res, nil, nil
}
