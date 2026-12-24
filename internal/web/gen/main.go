package main

import (
	"fmt"
	"os"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/web"
)

func main() {
	s, err := web.TypeScript()
	if err != nil {
		fmt.Fprintln(os.Stderr, i18n.T("lỗi:", "error:"), err)
		os.Exit(1)
	}
	fmt.Print(s)
}
