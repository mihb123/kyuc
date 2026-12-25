package main

import (
	"context"

	"github.com/mihb123/kyuc/internal/i18n"
)

type group string

type help struct {
	args, short string
	params      [][2]string
	long        string
	examples    []string
}

type command struct {
	group group
	name  string
	run   func(ctx context.Context, args []string) error
	help
}

const (
	groupFind   group = "find"
	groupDecide group = "decide"
	groupManage group = "manage"
	groupSetup  group = "setup"
)

var groups = []group{groupFind, groupDecide, groupManage, groupSetup}

func (g group) title() string {
	switch g {
	case groupFind:
		return i18n.T("Tìm và đọc lại", "Search and read")
	case groupDecide:
		return i18n.T("Quyết định", "Decisions")
	case groupManage:
		return i18n.T("Quản lý dữ liệu", "Manage data")
	}
	return i18n.T("Cài đặt và vận hành", "Set up and run")
}

func commands() []command {
	texts := vietnamese
	if i18n.Current() == i18n.EN {
		texts = english
	}
	list := []command{
		{group: groupFind, name: "search", run: cmdSearch},
		{group: groupFind, name: "find", run: cmdFind},
		{group: groupFind, name: "ask", run: cmdAsk},
		{group: groupFind, name: "show", run: cmdShow},
		{group: groupFind, name: "sessions", run: cmdSessions},
		{group: groupFind, name: "tree", run: cmdTree},
		{group: groupFind, name: "blame", run: cmdBlame},
		{group: groupFind, name: "range", run: cmdRange},
		{group: groupFind, name: "web", run: cmdWeb},
		{group: groupFind, name: "sql", run: cmdSQL},

		{group: groupDecide, name: "decide", run: cmdDecide},
		{group: groupDecide, name: "decisions", run: cmdDecisions},

		{group: groupManage, name: "project", run: cmdProject},
		{group: groupManage, name: "config", run: cmdConfig},
		{group: groupManage, name: "sync", run: cmdSync},
		{group: groupManage, name: "push", run: cmdPush},
		{group: groupManage, name: "export", run: cmdExport},
		{group: groupManage, name: "import", run: cmdImport},
		{group: groupManage, name: "archive", run: cmdArchive},
		{group: groupManage, name: "unarchive", run: cmdUnarchive},
		{group: groupManage, name: "forget", run: cmdForget},
		{group: groupManage, name: "prune", run: cmdPrune},
		{group: groupManage, name: "redact", run: cmdRedact},

		{group: groupSetup, name: "status", run: cmdStatus},
		{group: groupSetup, name: "install", run: cmdInstall},
		{group: groupSetup, name: "login", run: cmdLogin},
		{group: groupSetup, name: "logout", run: cmdLogout},
		{group: groupSetup, name: "token", run: cmdToken},
		{group: groupSetup, name: "server", run: cmdServer},
		{group: groupSetup, name: "uninstall", run: cmdUninstall},
		{group: groupSetup, name: "update", run: cmdUpdate},
		{group: groupSetup, name: "lang", run: cmdLang},
		{group: groupSetup, name: "model", run: cmdModel},
		{group: groupSetup, name: "serve", run: cmdServe},
		{group: groupSetup, name: "mcp", run: cmdMCP},

		{name: "manifest", run: cmdManifest},
	}
	for i := range list {
		list[i].help = texts[list[i].name]
	}
	return list
}
