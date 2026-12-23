package app

import (
	"context"
	"regexp"
	"strings"

	"github.com/mihb123/kyuc/internal/textx"
)

const titleWidth = 100

var mention = regexp.MustCompile(`@\[(?:[^\]]*/)?([^\]/]*)\]`)

func (a *App) Titles(ctx context.Context, uids []string) (map[string]string, error) {
	out, err := a.Store.Openings(ctx, uids)
	for uid, text := range out {
		text = strings.TrimLeft(mention.ReplaceAllString(text, "$1 "), "#*> \n")
		out[uid] = textx.Short(text, titleWidth)
	}
	return out, err
}
